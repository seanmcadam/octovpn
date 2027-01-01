// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"sync"
	"time"

	"github.com/seanmcadam/octovpn/internal/hello"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/version"
	"github.com/seanmcadam/octovpn/internal/wire"
)

const (
	MetricHelloSent       = "hello_sent_total"
	MetricHelloReceived   = "hello_received_total"
	MetricHelloAccepted   = "hello_accepted_total"
	MetricHelloRejected   = "hello_rejected_total"
	MetricHelloTimeouts   = "hello_timeouts_total"
	MetricHelloRetries    = "hello_retries_total"
	MetricPathState       = "path_state"
	MetricPeerInfo        = "path_peer_info"
	MetricAgreedInfo      = "path_agreed_info"
	MetricDataBeforeHello = "path_data_before_hello_total"
)

type handshake struct {
	p         *Path
	mu        sync.Mutex
	st        int
	local     hello.Identity
	peer      *hello.Identity
	table     hello.Table
	deny      []hello.Deny
	clock     fakeclock.Clock
	timeout   time.Duration
	retries   int
	attempt   int
	backoff   time.Duration
	reconnect bool
	decides   bool
	acked     bool
	pending   *hello.Verdict
	earlyAck  *wire.HelloAck
	verdict   hello.Verdict
	done      chan struct{}
	downCh    chan struct{}
	switchCh  chan struct{}

	sent     *metrics.Counter
	recv     *metrics.Counter
	accepted *metrics.Counter
	timeouts *metrics.Counter
	retryc   *metrics.Counter
	before   *metrics.Counter
	stateG   *metrics.Gauge
}

func (p *Path) prepareHandshake(opt Options) error {
	if opt.SiteID == 0 {
		return fmt.Errorf("path: handshake requires a nonzero site id")
	}
	table, err := hello.Embedded()
	if err != nil {
		return err
	}
	node := opt.NodeID
	if node == [16]byte{} {
		if _, err := rand.Read(node[:]); err != nil {
			return err
		}
		if node == [16]byte{} {
			node[0] = 1
		}
	}
	rel := opt.Protocol
	if rel == (hello.Release{}) {
		rel = hello.LocalRelease
	}
	impl := opt.Implementation
	if impl == "" {
		impl = "octovpn"
	}
	sw := wire.StripSoftwareVersion(opt.SoftwareVersion)
	if sw == "" {
		sw = wire.StripSoftwareVersion(version.String())
	}
	var nonceBytes [8]byte
	if _, err := rand.Read(nonceBytes[:]); err != nil {
		return err
	}
	clock := opt.Clock
	if clock == nil {
		clock = realClock{}
	}
	timeout := opt.HelloTimeout
	if timeout <= 0 {
		timeout = defaultHelloTimeout
	}
	retries := opt.HelloRetries
	if retries <= 0 {
		retries = defaultHelloRetries
	}
	hs := &handshake{
		p:         p,
		st:        StateConnecting,
		table:     table,
		deny:      append([]hello.Deny(nil), opt.Deny...),
		clock:     clock,
		timeout:   timeout,
		retries:   retries,
		backoff:   defaultBackoff,
		reconnect: opt.Reconnect,
		done:      make(chan struct{}),
		downCh:    make(chan struct{}),
		switchCh:  make(chan struct{}, 1),
		local: hello.Identity{
			WireVersion:    wire.Version1,
			MinWireVersion: wire.Version1,
			Release:        rel,
			SiteID:         opt.SiteID,
			Features:       opt.Features,
			NodeID:         node,
			Nonce:          binary.BigEndian.Uint64(nonceBytes[:]),
			Implementation: impl,
			Software:       sw,
		},
	}
	if err := hs.register(opt.Registry, p.name); err != nil {
		return err
	}
	p.hs = hs
	hs.setState(StateHello)
	return nil
}

func (h *handshake) register(r *metrics.Registry, path string) error {
	if r == nil {
		return nil
	}
	labels := metrics.Labels{"path": path}
	var err error
	if h.sent, err = r.Counter(MetricHelloSent, labels); err != nil {
		return err
	}
	if h.recv, err = r.Counter(MetricHelloReceived, labels); err != nil {
		return err
	}
	if h.accepted, err = r.Counter(MetricHelloAccepted, labels); err != nil {
		return err
	}
	if h.timeouts, err = r.Counter(MetricHelloTimeouts, labels); err != nil {
		return err
	}
	if h.retryc, err = r.Counter(MetricHelloRetries, labels); err != nil {
		return err
	}
	if h.before, err = r.Counter(MetricDataBeforeHello, labels); err != nil {
		return err
	}
	if h.stateG, err = r.Gauge(MetricPathState, labels); err != nil {
		return err
	}
	return nil
}

func (h *handshake) loop() {
	defer h.p.wg.Done()
	if h.p.logger != nil {
		defer h.p.logger.Recover()
	}
	h.sendHello()
	for {
		select {
		case <-h.p.closed:
			return
		case <-h.switchCh:
			h.mu.Lock()
			h.attempt = 0
			h.peer = nil
			h.acked = false
			h.pending = nil
			h.earlyAck = nil
			h.mu.Unlock()
			h.setState(StateHello)
			h.sendHello()
			continue
		case <-h.done:
			h.mu.Lock()
			up := h.st == StateUp
			h.mu.Unlock()
			if !up {
				return
			}
			select {
			case <-h.p.closed:
				return
			case <-h.switchCh:
				h.resetDone()
				h.mu.Lock()
				h.attempt = 0
				h.peer = nil
				h.acked = false
				h.pending = nil
				h.earlyAck = nil
				h.downCh = make(chan struct{})
				h.mu.Unlock()
				h.setState(StateHello)
				h.sendHello()
				continue
			case <-h.downCh:
				h.retryConnect()
				h.resetDone()
				continue
			}
		case <-h.clock.After(h.timeout):
			h.mu.Lock()
			up := h.st == StateUp
			down := h.st == StateDown
			h.mu.Unlock()
			if up {
				continue
			}
			if down {
				if !h.reconnect {
					return
				}
				h.retryConnect()
				continue
			}
			h.onTimeout()
		}
	}
}

func (h *handshake) onTimeout() {
	h.mu.Lock()
	h.attempt++
	attempt := h.attempt
	retries := h.retries
	h.mu.Unlock()
	if h.timeouts != nil {
		h.timeouts.Inc()
	}
	if attempt > retries {
		h.fail(msgcode.HelloTimeout, "hello retries exhausted")
		return
	}
	if h.retryc != nil {
		h.retryc.Inc()
	}
	h.sendHello()
	if h.p.fb != nil {
		h.p.noteHelloMiss()
	}
}

func (h *handshake) retryConnect() {
	h.mu.Lock()
	wait := h.backoff
	if h.backoff < maxBackoff {
		h.backoff *= 2
		if h.backoff > maxBackoff {
			h.backoff = maxBackoff
		}
	}
	h.attempt = 0
	h.peer = nil
	h.acked = false
	h.pending = nil
	h.earlyAck = nil
	h.downCh = make(chan struct{})
	h.mu.Unlock()
	select {
	case <-h.p.closed:
		return
	case <-h.clock.After(wait):
	}
	h.setState(StateHello)
	h.sendHello()
}

func (h *handshake) sendHello() {
	id := h.local
	f := &wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypeHello, PathID: uint16(h.p.id), Session: h.p.session},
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
	select {
	case <-h.p.closed:
		return
	case h.p.sendCh <- f:
		if h.sent != nil {
			h.sent.Inc()
		}
	}
}

func (h *handshake) handle(f *wire.Frame) bool {
	h.mu.Lock()
	st := h.st
	h.mu.Unlock()
	if st == StateUp {
		return true
	}
	if st == StateDown {
		return false
	}
	switch f.Type {
	case wire.TypeHello:
		h.onHello(f.Hello)
		return false
	case wire.TypeHelloAck:
		h.onAck(f.HelloAck)
		return false
	default:
		if h.before != nil {
			h.before.Inc()
		}
		if h.p.logger != nil {
			h.p.logger.Warning(msgcode.DataReceivedBeforeHello, "path", "before hello", "", "path", h.p.name, "type", int(f.Type))
		}
		return false
	}
}

func (h *handshake) onHello(peerHello wire.Hello) {
	if h.recv != nil {
		h.recv.Inc()
	}
	peer := hello.FromHello(peerHello)
	h.mu.Lock()
	h.peer = &peer
	local := h.local
	h.decides = hello.LocalDecides(local, peer)
	equal := local.Release.Cmp(peer.Release) == 0
	h.mu.Unlock()

	if h.decides || equal {
		v := hello.Decide(local, peer, h.table, h.deny)
		if h.decides || !v.Accept {
			h.sendAck(v, peer.Nonce)
			if !v.Accept {
				h.finish(v, peer)
				return
			}
			h.mu.Lock()
			h.pending = &v
			acked := h.acked
			h.mu.Unlock()
			if acked {
				h.finish(v, peer)
			}
			h.replayEarlyAck()
			return
		}
	}
	h.sendAck(hello.Verdict{Defer: true}, peer.Nonce)
	h.replayEarlyAck()
}

func (h *handshake) replayEarlyAck() {
	h.mu.Lock()
	early := h.earlyAck
	h.earlyAck = nil
	h.mu.Unlock()
	if early != nil {
		h.onAck(*early)
	}
}

func (h *handshake) onAck(ack wire.HelloAck) {
	h.mu.Lock()
	peer := h.peer
	local := h.local
	if peer == nil {
		cp := ack
		h.earlyAck = &cp
		h.mu.Unlock()
		return
	}
	h.mu.Unlock()
	if ack.Nonce != local.Nonce {
		return
	}
	if ack.Reject() {
		v := hello.Adopt(local, ack)
		if peer != nil {
			h.finish(v, *peer)
		} else {
			h.fail(v.Code, v.Reason)
		}
		return
	}
	h.mu.Lock()
	h.acked = true
	pending := h.pending
	h.mu.Unlock()
	if ack.Defer() {
		if pending != nil && peer != nil {
			h.finish(*pending, *peer)
		}
		return
	}
	if ack.VerdictPresent() {
		v := hello.Adopt(local, ack)
		if peer != nil {
			h.finish(v, *peer)
		}
	}
}

func (h *handshake) sendAck(v hello.Verdict, nonce uint64) {
	id := h.local
	ack := wire.HelloAck{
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
	}
	switch {
	case v.Defer:
		ack.Flags = wire.HelloAckFlagDefer
	case v.Accept:
		ack.Flags = wire.HelloAckFlagVerdict
		ack.AgreedMajor = v.Agreed.Major
		ack.AgreedMinor = v.Agreed.Minor
		ack.AgreedPatch = v.Agreed.Patch
		ack.AgreedFeatures = v.AgreedFeatures
	default:
		ack.Flags = wire.HelloAckFlagVerdict | wire.HelloAckFlagReject
		ack.RejectCode = v.Number
		ack.Reason = v.Reason
	}
	f := &wire.Frame{
		Header:   wire.Header{Version: wire.Version1, Type: wire.TypeHelloAck, PathID: uint16(h.p.id), Session: h.p.session},
		HelloAck: ack,
	}
	select {
	case <-h.p.closed:
	case h.p.sendCh <- f:
	}
}

func (h *handshake) finish(v hello.Verdict, peer hello.Identity) {
	h.mu.Lock()
	down := h.st == StateDown
	h.mu.Unlock()
	if down {
		return
	}
	h.logVerdict(peer, v)
	if v.Accept {
		h.mu.Lock()
		h.verdict = v
		h.acked = true
		h.mu.Unlock()
		h.setState(StateUp)
		if h.accepted != nil {
			h.accepted.Inc()
		}
		h.notePeer(peer, v)
		if h.p.logger != nil {
			h.p.logger.Info(msgcode.PathUp, "path", "up", "", "path", h.p.name)
		}
		h.closeDone()
		if h.p.live != nil {
			h.p.live.noteUp()
		}
		if h.p.mtu != nil {
			h.p.mtu.kickSearch()
		}
		return
	}
	code := v.Code
	if code == "" {
		code = msgcode.IncompatiblePeerVersion
	}
	h.fail(code, v.Reason)
}

func (h *handshake) fail(code msgcode.Code, reason string) {
	h.mu.Lock()
	already := h.st == StateDown
	h.earlyAck = nil
	h.mu.Unlock()
	if already {
		return
	}
	h.setState(StateDown)
	if h.p.reg != nil {
		c, err := h.p.reg.Counter(MetricHelloRejected, metrics.Labels{"reason": string(code)})
		if err == nil {
			c.Inc()
		}
	}
	if h.p.logger != nil {
		h.p.logger.Error(code, "path", reason, "", "path", h.p.name)
	}
	if !h.reconnect {
		h.closeDone()
	}
}

func (h *handshake) logVerdict(peer hello.Identity, v hello.Verdict) {
	if h.p.logger == nil {
		return
	}
	code := msgcode.PathUp
	if !v.Accept {
		code = v.Code
		if code == "" {
			code = msgcode.IncompatiblePeerVersion
		}
	}
	h.p.logger.Info(code, "path", "handshake", v.Reason,
		"local_release", h.local.Release.String(),
		"peer_release", peer.Release.String(),
		"local_id", h.local.Implementation,
		"peer_id", peer.Implementation,
		"local_version", h.local.Software,
		"peer_version", peer.Software,
		"local_wire", h.local.WireVersion,
		"peer_wire", peer.WireVersion,
		"verdict", verdictName(v),
	)
}

func verdictName(v hello.Verdict) string {
	if v.Defer {
		return "defer"
	}
	if v.Accept {
		return "accept"
	}
	return "reject"
}

func (h *handshake) notePeer(peer hello.Identity, v hello.Verdict) {
	if h.p.reg == nil {
		return
	}
	g, err := h.p.reg.Gauge(MetricPeerInfo, metrics.Labels{
		"path":    h.p.name,
		"version": peer.Software,
		"wire":    fmt.Sprintf("%d", peer.WireVersion),
	})
	if err == nil {
		g.Set(1)
	}
	a, err := h.p.reg.Gauge(MetricAgreedInfo, metrics.Labels{
		"path":     h.p.name,
		"protocol": v.Agreed.String(),
	})
	if err == nil {
		a.Set(1)
	}
}

func (h *handshake) signalDown() {
	h.mu.Lock()
	defer h.mu.Unlock()
	closeOnce(h.downCh)
}

func (h *handshake) closeDone() {
	h.mu.Lock()
	defer h.mu.Unlock()
	closeOnce(h.done)
}

func (h *handshake) resetDone() {
	h.mu.Lock()
	h.done = make(chan struct{})
	h.mu.Unlock()
}

func (h *handshake) setState(st int) {
	h.mu.Lock()
	h.st = st
	h.mu.Unlock()
	if h.stateG != nil {
		h.stateG.Set(float64(st))
	}
}

func (h *handshake) state() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.st
}

func closeOnce(ch chan struct{}) {
	select {
	case <-ch:
	default:
		close(ch)
	}
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time {
	return time.After(d)
}
