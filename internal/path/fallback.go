// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/underlay"
	"github.com/seanmcadam/octovpn/internal/wire"
)

const (
	fallbackHelloMisses = 3
	fallbackDownFor     = 10 * time.Second
	udpProbeEvery       = 60 * time.Second
	udpReturnHold       = 30 * time.Second

	MetricUnderlayInfo = "path_underlay_info"
	MetricFallbacks    = "path_fallbacks_total"
	MetricUDPReturns   = "path_udp_returns_total"
	MetricReconnects   = "underlay_reconnects_total"
)

type inbound struct {
	kind string
	raw  []byte
	err  error
}

// fallbackMachine is the UDP/TCP switch policy. Tests drive it with a fake clock.
type fallbackMachine struct {
	mu          sync.Mutex
	helloMisses int
	wasUp       bool
	downAt      time.Time
	onTCP       bool
	udpUp       bool
	udpBand     int
	udpSince    time.Time
	lastProbe   time.Time
}

func (m *fallbackMachine) noteHelloMiss() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.onTCP {
		return false
	}
	m.helloMisses++
	return m.helloMisses >= fallbackHelloMisses
}

func (m *fallbackMachine) noteState(up bool, now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.onTCP {
		return false
	}
	if up {
		m.wasUp = true
		m.downAt = time.Time{}
		m.helloMisses = 0
		return false
	}
	if !m.wasUp {
		return false
	}
	if m.downAt.IsZero() {
		m.downAt = now
		return false
	}
	return !now.Before(m.downAt.Add(fallbackDownFor))
}

func (m *fallbackMachine) fellBack(now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onTCP = true
	m.helloMisses = 0
	m.downAt = time.Time{}
	m.udpUp = false
	m.udpSince = time.Time{}
	m.lastProbe = now
}

func (m *fallbackMachine) noteUDP(up bool, band int, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.onTCP {
		return
	}
	if !up || band != QualityUP {
		m.udpUp = false
		m.udpSince = time.Time{}
		return
	}
	if !m.udpUp {
		m.udpUp = true
		m.udpSince = now
		m.udpBand = band
	}
}

func (m *fallbackMachine) shouldReturn(now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.onTCP || !m.udpUp || m.udpSince.IsZero() {
		return false
	}
	return !now.Before(m.udpSince.Add(udpReturnHold))
}

func (m *fallbackMachine) returned() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onTCP = false
	m.wasUp = true
	m.udpUp = false
	m.udpSince = time.Time{}
	m.helloMisses = 0
	m.downAt = time.Time{}
}

func (m *fallbackMachine) probeDue(now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.onTCP {
		return false
	}
	if m.lastProbe.IsZero() || !now.Before(m.lastProbe.Add(udpProbeEvery)) {
		m.lastProbe = now
		return true
	}
	return false
}

type udpProbe struct {
	mu        sync.Mutex
	up        bool
	seq       uint32
	pending   map[uint32]time.Time
	completed int
	lost      int
}

func (p *Path) onTCP() bool {
	kind, _ := p.kind.Load().(string)
	return kind == "tcp"
}

func (p *Path) active() Transport {
	p.tcpMu.Lock()
	tcp := p.tcp
	p.tcpMu.Unlock()
	if p.onTCP() && tcp != nil {
		return tcp
	}
	if p.udp != nil {
		return p.udp
	}
	p.switchMu.Lock()
	tr := p.tr
	p.switchMu.Unlock()
	return tr
}

func (p *Path) emitUnderlay() {
	if p.reg == nil {
		return
	}
	kind, _ := p.kind.Load().(string)
	if kind == "" {
		kind = "udp"
	}
	for _, k := range []string{"udp", "tcp"} {
		g, err := p.reg.Gauge(MetricUnderlayInfo, metrics.Labels{"path": p.name, "kind": k})
		if err != nil {
			continue
		}
		if k == kind {
			g.Set(1)
		} else {
			g.Set(0)
		}
	}
}

func (p *Path) closeTransports() error {
	var err error
	seen := map[Transport]bool{}
	p.switchMu.Lock()
	current := p.tr
	p.switchMu.Unlock()
	p.tcpMu.Lock()
	tcp := p.tcp
	p.tcpMu.Unlock()
	for _, tr := range []Transport{current, p.udp, tcp} {
		if tr == nil || seen[tr] {
			continue
		}
		seen[tr] = true
		if cerr := tr.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}
	return err
}

func (p *Path) startFallback(opt Options) error {
	clock := p.clock
	if clock == nil {
		clock = realClock{}
		p.clock = clock
	}
	p.fb = &fallbackMachine{}
	p.probe = &udpProbe{pending: make(map[uint32]time.Time)}
	p.inCh = make(chan inbound, 16)
	if p.role == "server" {
		listen := p.listen
		if p.udp != nil && p.udp.LocalAddr() != nil {
			listen = p.udp.LocalAddr().String()
		}
		tcp, err := underlay.ListenTCP(listen, underlay.Options{
			Path: p.name, Registry: p.reg, Logger: p.logger, MaxMTU: p.maxMTU,
		})
		if err != nil {
			return err
		}
		tcp.SetFrameCap(pathMTU(p.maxMTU, tcp.LinkMTU(), p.family))
		p.tcp = tcp
	}
	p.wg.Add(1)
	go p.readLane("udp", p.udp)
	if p.tcp != nil {
		p.wg.Add(1)
		go p.readLane("tcp", p.tcp)
	}
	p.wg.Add(1)
	go p.fallbackLoop()
	return nil
}

func (p *Path) readLane(kind string, tr Transport) {
	defer p.wg.Done()
	if p.logger != nil {
		defer p.logger.Recover()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-p.closed:
			cancel()
		case <-ctx.Done():
		}
	}()
	for {
		if p.isClosed() || tr == nil {
			return
		}
		raw, err := tr.Recv(ctx)
		item := inbound{kind: kind, raw: raw, err: err}
		select {
		case <-p.closed:
			return
		case p.inCh <- item:
		}
		if err != nil && kind == "tcp" && !p.isClosed() {
			p.reconnectTCP(err)
		}
		if err != nil && kind == "udp" {
			if p.isClosed() {
				return
			}
		}
	}
}

func (p *Path) recvFrame(ctx context.Context) ([]byte, string, error) {
	if !p.fallback {
		p.switchMu.Lock()
		tr := p.tr
		p.switchMu.Unlock()
		raw, err := tr.Recv(ctx)
		kind, _ := p.kind.Load().(string)
		return raw, kind, err
	}
	select {
	case <-ctx.Done():
		return nil, "", ctx.Err()
	case <-p.closed:
		return nil, "", ErrClosed
	case item := <-p.inCh:
		return item.raw, item.kind, item.err
	}
}

func (p *Path) noteHelloMiss() {
	if p.fb == nil || p.onTCP() {
		return
	}
	if p.fb.noteHelloMiss() {
		p.enterFallback()
	}
}

func (p *Path) fallbackLoop() {
	defer p.wg.Done()
	if p.logger != nil {
		defer p.logger.Recover()
	}
	for {
		if p.isClosed() {
			return
		}
		now := p.clock.Now()
		if !p.onTCP() {
			if p.fb.noteState(p.State() == StateUp, now) {
				p.enterFallback()
			}
		} else {
			if p.fb.probeDue(now) {
				p.sendUDPHello()
			}
			p.probe.mu.Lock()
			probeUp := p.probe.up
			p.probe.mu.Unlock()
			if probeUp {
				p.sendUDPPing()
			}
			p.expireProbe(now)
			p.probe.mu.Lock()
			up, completed, lost := p.probe.up, p.probe.completed, p.probe.lost
			p.probe.mu.Unlock()
			band := Classify(up, completed, lost)
			p.fb.noteUDP(up, band, now)
			if p.fb.shouldReturn(now) {
				p.returnToUDP()
			}
		}
		select {
		case <-p.closed:
			return
		case <-p.clock.After(100 * time.Millisecond):
		}
	}
}

func (p *Path) enterFallback() {
	if p.onTCP() || !p.fallback {
		return
	}
	if err := p.ensureTCP(); err != nil {
		return
	}
	p.switchMu.Lock()
	if p.onTCP() {
		p.switchMu.Unlock()
		return
	}
	p.kind.Store("tcp")
	p.tcpMu.Lock()
	p.tr = p.tcp
	p.tcpMu.Unlock()
	p.fb.fellBack(p.clock.Now())
	p.probe.mu.Lock()
	p.probe.up = false
	p.probe.seq = 0
	p.probe.pending = make(map[uint32]time.Time)
	p.probe.completed = 0
	p.probe.lost = 0
	p.probe.mu.Unlock()
	p.emitUnderlay()
	if p.reg != nil {
		if c, err := p.reg.Counter(MetricFallbacks, metrics.Labels{"path": p.name, "family": p.family}); err == nil {
			c.Inc()
		}
	}
	if p.logger != nil {
		p.logger.Warning(msgcode.TcpFallback, "path", "tcp fallback", "", "path", p.name, "family", p.family)
	}
	if p.mtu != nil {
		p.mtu.confirmTCP()
		select {
		case p.mtu.kick <- struct{}{}:
		default:
		}
	}
	p.switchMu.Unlock()
	p.restartHandshake()
	p.sendUDPHello()
}

func (p *Path) ensureTCP() error {
	p.tcpMu.Lock()
	defer p.tcpMu.Unlock()
	if p.tcp != nil {
		return nil
	}
	if p.role != "client" || p.remote == "" {
		return fmt.Errorf("path: tcp fallback is not ready")
	}
	tcp, err := underlay.DialTCP(p.remote, underlay.Options{
		Path: p.name, Registry: p.reg, Logger: p.logger, MaxMTU: p.maxMTU,
	})
	if err != nil {
		return err
	}
	tcp.SetFrameCap(pathMTU(p.maxMTU, tcp.LinkMTU(), p.family))
	p.tcp = tcp
	p.wg.Add(1)
	go p.readLane("tcp", tcp)
	return nil
}

func (p *Path) adoptTCP() {
	p.switchMu.Lock()
	if p.onTCP() || p.tcp == nil {
		p.switchMu.Unlock()
		return
	}
	// A TCP frame after a return to UDP must not pull an Up UDP path
	// back to TCP. The peer still on TCP will return on its own timer.
	if p.State() == StateUp {
		p.switchMu.Unlock()
		return
	}
	p.kind.Store("tcp")
	p.tr = p.tcp
	if p.fb != nil {
		p.fb.fellBack(p.clock.Now())
	}
	p.emitUnderlay()
	if p.reg != nil {
		if c, err := p.reg.Counter(MetricFallbacks, metrics.Labels{"path": p.name, "family": p.family}); err == nil {
			c.Inc()
		}
	}
	if p.logger != nil {
		p.logger.Warning(msgcode.TcpFallback, "path", "tcp fallback", "", "path", p.name, "family", p.family)
	}
	if p.mtu != nil {
		p.mtu.confirmTCP()
	}
	p.switchMu.Unlock()
	p.restartHandshake()
	p.sendUDPHello()
}

func (p *Path) returnToUDP() {
	p.switchMu.Lock()
	if !p.onTCP() || p.udp == nil {
		p.switchMu.Unlock()
		return
	}
	p.kind.Store("udp")
	p.tr = p.udp
	if p.fb != nil {
		p.fb.returned()
	}
	p.emitUnderlay()
	if p.reg != nil {
		if c, err := p.reg.Counter(MetricUDPReturns, metrics.Labels{"path": p.name, "family": p.family}); err == nil {
			c.Inc()
		}
	}
	if p.logger != nil {
		p.logger.Notice(msgcode.UdpReturn, "path", "returned to udp", "", "path", p.name, "family", p.family)
	}
	if p.mtu != nil {
		select {
		case p.mtu.kick <- struct{}{}:
		default:
		}
	}
	p.switchMu.Unlock()
	if p.State() != StateUp {
		p.restartHandshake()
	}
}

func (p *Path) restartHandshake() {
	if p.hs == nil {
		return
	}
	select {
	case p.hs.switchCh <- struct{}{}:
	default:
	}
}

func (p *Path) reconnectTCP(err error) {
	if errors.Is(err, underlay.ErrFrameInvalid) && p.logger != nil {
		p.logger.Error(msgcode.TcpFrameInvalid, "path", err.Error(), "", "path", p.name, "family", p.family, "reason", err.Error())
	}
	tcp, _ := p.tcp.(*underlay.TCP)
	if tcp == nil {
		return
	}
	if p.reg != nil {
		if c, cerr := p.reg.Counter(MetricReconnects, metrics.Labels{"path": p.name, "family": p.family}); cerr == nil {
			c.Inc()
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = tcp.Reconnect(ctx)
	if p.onTCP() {
		p.restartHandshake()
	}
}

func (p *Path) sendUDPHello() {
	if p.udp == nil || p.hs == nil {
		return
	}
	id := p.hs.local
	f := &wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypeHello, PathID: uint16(p.id), Session: p.session},
		Hello: wire.Hello{
			WireVersion:      id.WireVersion,
			MinWireVersion:   id.MinWireVersion,
			ProtocolMajor:    id.Release.Major,
			ProtocolMinor:    id.Release.Minor,
			ProtocolPatch:    id.Release.Patch,
			SiteID:           id.SiteID,
			Features:         id.Features,
			NodeID:           id.NodeID,
			Nonce:            id.Nonce,
			ImplementationID: id.Implementation,
			SoftwareVersion:  id.Software,
		},
	}
	p.sendOn(p.udp, f)
}

func (p *Path) handleUDPProbe(raw []byte) {
	frame, ok := p.decode(raw)
	if !ok || p.probe == nil {
		return
	}
	switch frame.Type {
	case wire.TypeHello:
		p.replyUDPHello(frame.Hello.Nonce)
		p.probe.mu.Lock()
		p.probe.up = true
		p.probe.mu.Unlock()
	case wire.TypeHelloAck:
		p.probe.mu.Lock()
		p.probe.up = true
		p.probe.mu.Unlock()
	case wire.TypePing:
		p.replyUDPPong(frame)
	case wire.TypePong:
		p.probe.mu.Lock()
		if _, ok := p.probe.pending[frame.Ping.Sequence]; ok {
			delete(p.probe.pending, frame.Ping.Sequence)
			p.probe.completed++
		}
		p.probe.mu.Unlock()
	}
}

func (p *Path) replyUDPHello(nonce uint64) {
	if p.hs == nil {
		return
	}
	id := p.hs.local
	f := &wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypeHelloAck, PathID: uint16(p.id), Session: p.session},
		HelloAck: wire.HelloAck{
			WireVersion:      id.WireVersion,
			MinWireVersion:   id.MinWireVersion,
			ProtocolMajor:    id.Release.Major,
			ProtocolMinor:    id.Release.Minor,
			ProtocolPatch:    id.Release.Patch,
			SiteID:           id.SiteID,
			Features:         id.Features,
			NodeID:           id.NodeID,
			Nonce:            nonce,
			ImplementationID: id.Implementation,
			SoftwareVersion:  id.Software,
			Flags:            wire.HelloAckFlagVerdict,
			AgreedMajor:      id.Release.Major,
			AgreedMinor:      id.Release.Minor,
			AgreedPatch:      id.Release.Patch,
			AgreedFeatures:   id.Features,
		},
	}
	p.sendOn(p.udp, f)
}

func (p *Path) replyUDPPong(frame *wire.Frame) {
	f := &wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypePong, PathID: uint16(p.id), Session: p.session, Timestamp: frame.Timestamp},
		Ping:   wire.Ping{Sequence: frame.Ping.Sequence},
	}
	p.sendOn(p.udp, f)
}

func (p *Path) sendUDPPing() {
	if p.probe == nil {
		return
	}
	p.probe.mu.Lock()
	p.probe.seq++
	seq := p.probe.seq
	p.probe.pending[seq] = p.clock.Now()
	p.probe.mu.Unlock()
	f := &wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypePing, PathID: uint16(p.id), Session: p.session},
		Ping:   wire.Ping{Sequence: seq},
	}
	p.sendOn(p.udp, f)
}

func (p *Path) expireProbe(now time.Time) {
	if p.probe == nil {
		return
	}
	p.probe.mu.Lock()
	defer p.probe.mu.Unlock()
	for seq, sent := range p.probe.pending {
		if now.Sub(sent) >= defaultPongTimeout {
			delete(p.probe.pending, seq)
			p.probe.lost++
			p.probe.completed++
		}
	}
}

func (p *Path) sendOn(tr Transport, f *wire.Frame) {
	if tr == nil || f == nil {
		return
	}
	buf := p.pool.Get()
	defer p.pool.Put(buf)
	n, err := wire.Encode(buf, f)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = tr.Send(ctx, buf[:n])
}
