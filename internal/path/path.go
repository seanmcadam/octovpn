// SPDX-License-Identifier: GPL-2.0-only

// Package path is the L1 path: one read goroutine and one write
// goroutine per path (decision E). The site loop owns the scheduler.
// Handshake and ping run by default. Options.Raw keeps the M7 raw-frame
// path for tests. MTU probe lands in a later milestone.
package path

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"

	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/hello"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/underlay"
	"github.com/seanmcadam/octovpn/internal/wire"
)

const (
	defaultMaxMTU = 1500
	sendQueue     = 256
	recvQueue     = 256
	poolSize      = 65535
)

var (
	// ErrClosed is returned by Send after Close.
	ErrClosed = errors.New("path: closed")
	// ErrMsgTooBig is returned when a frame exceeds the send PathMTU.
	ErrMsgTooBig = underlay.ErrMsgTooBig
	// ErrSaturated is returned when the send queue is full.
	ErrSaturated = errors.New("path: send queue full")
	// ErrNotReady is returned when Send is called before Hello completes.
	ErrNotReady = errors.New("path: handshake not complete")
)

const (
	// StateDown is path_state 0.
	StateDown = 0
	// StateConnecting is path_state 1.
	StateConnecting = 1
	// StateHello is path_state 2.
	StateHello = 2
	// StateUp is path_state 3.
	StateUp = 3
	// StateClosing is path_state 4.
	StateClosing = 4

	defaultHelloTimeout = time.Second
	defaultHelloRetries = 5
	defaultBackoff      = time.Second
	maxBackoff          = 30 * time.Second
)

// Transport is the L0 socket the path reads and writes.
type Transport = underlay.Transport

// ID is the Path ID written into frames.
type ID uint16

// Options configure one path. Transport, when set, is used as-is so
// tests can run over a mem pair. Otherwise Open opens a UDP socket
// from Role, Listen, and Remote.
type Options struct {
	Name      string
	ID        ID
	Role      string
	Listen    string
	Remote    string
	Underlay  string
	Fallback  string
	MaxMTU    int
	Session   uint32
	Family    string
	Registry  *metrics.Registry
	Logger    *log.Logger
	Transport Transport
	// WrapTransport, when set, wraps the underlay after Open. Tests use
	// it to insert the impair shim on an in-process UDP path.
	WrapTransport func(Transport) (Transport, error)

	Raw             bool
	SiteID          uint32
	NodeID          [16]byte
	Protocol        hello.Release
	Features        uint64
	Implementation  string
	SoftwareVersion string
	Deny            []hello.Deny
	Clock           fakeclock.Clock
	HelloTimeout    time.Duration
	HelloRetries    int
	Reconnect       bool

	InFlightCap  int
	PingInterval time.Duration
	PongTimeout  time.Duration
	LostLimit    int

	// ProbeInterval is mtu.probe_interval. Zero means 10 minutes.
	ProbeInterval time.Duration
}

// Path is one underlay connection with framing at the socket boundary.
type Path struct {
	id      ID
	name    string
	session uint32
	family  string
	linkMTU atomic.Int32
	txMTU   atomic.Int32
	tr      Transport
	reg     *metrics.Registry
	logger  *log.Logger
	stats   *stats
	pool    *bufPool

	sendCh    chan *wire.Frame
	recvCh    chan *wire.Frame
	closed    chan struct{}
	wg        sync.WaitGroup
	once      sync.Once
	closeSent sync.Once

	hs     *handshake
	mtu    *mtuEngine
	maxMTU int

	role     string
	listen   string
	remote   string
	fallback bool
	kind     atomic.Value // string udp or tcp
	udp      Transport
	tcp      Transport
	tcpMu    sync.Mutex
	switchMu sync.Mutex
	inCh     chan inbound
	fb       *fallbackMachine
	probe    *udpProbe

	clock    fakeclock.Clock
	origin   time.Time
	lim      *Limiter
	live     *liveness
	events   chan PathEvent
	byteMu   sync.Mutex
	txBytes  uint64
	rxBytes  uint64
	txFrames uint64
	rxFrames uint64
}

// Open starts a path. UDP is opened from Role when Transport is nil.
func Open(opt Options) (*Path, error) {
	if opt.Name == "" {
		return nil, fmt.Errorf("path: empty name")
	}
	if opt.Session == 0 {
		session, err := randomSession()
		if err != nil {
			return nil, err
		}
		opt.Session = session
	}
	if opt.MaxMTU <= 0 {
		opt.MaxMTU = defaultMaxMTU
	}
	if opt.ID == 0 {
		opt.ID = 1
	}
	tr := opt.Transport
	family := opt.Family
	if tr == nil {
		opened, err := underlay.OpenPath(config.Path{
			Name:     opt.Name,
			Role:     opt.Role,
			Underlay: opt.Underlay,
			Listen:   opt.Listen,
			Remote:   opt.Remote,
		}, underlay.Options{Path: opt.Name, Registry: opt.Registry, Logger: opt.Logger, MaxMTU: opt.MaxMTU})
		if err != nil {
			return nil, err
		}
		tr = opened
		family = underlay.FamilyOf(opened)
	}
	if opt.WrapTransport != nil {
		wrapped, err := opt.WrapTransport(tr)
		if err != nil {
			_ = tr.Close()
			return nil, err
		}
		tr = wrapped
	}
	if family == "" {
		family = familyOf(tr)
	}
	if family == "" {
		family = "ipv4"
	}
	if err := wire.RegisterMetrics(opt.Registry); err != nil {
		_ = tr.Close()
		return nil, err
	}
	st, err := registerStats(opt.Registry, opt.Name, family)
	if err != nil {
		_ = tr.Close()
		return nil, err
	}
	pool, err := newBufPool(opt.Registry, poolSize)
	if err != nil {
		_ = tr.Close()
		return nil, err
	}
	link := tr.LinkMTU()
	txMTU := pathMTU(opt.MaxMTU, link, family)
	st.setMTU(link, 0)

	kind := opt.Underlay
	if kind == "" {
		kind = "udp"
	}
	p := &Path{
		id:       opt.ID,
		name:     opt.Name,
		session:  opt.Session,
		family:   family,
		maxMTU:   opt.MaxMTU,
		tr:       tr,
		reg:      opt.Registry,
		logger:   opt.Logger,
		stats:    st,
		pool:     pool,
		sendCh:   make(chan *wire.Frame, sendQueue),
		recvCh:   make(chan *wire.Frame, recvQueue),
		closed:   make(chan struct{}),
		role:     opt.Role,
		listen:   opt.Listen,
		remote:   opt.Remote,
		fallback: opt.Fallback == "tcp" && kind == "udp",
	}
	p.kind.Store(kind)
	if kind == "udp" {
		p.udp = tr
	} else {
		p.tcp = tr
		if tcp, ok := tr.(*underlay.TCP); ok {
			tcp.SetFrameCap(txMTU)
		}
	}
	p.linkMTU.Store(int32(link))
	p.txMTU.Store(int32(txMTU))
	if !opt.Raw {
		if err := p.prepareHandshake(opt); err != nil {
			_ = tr.Close()
			return nil, err
		}
		if err := p.prepareLiveness(opt); err != nil {
			_ = tr.Close()
			return nil, err
		}
		if err := p.prepareMTU(opt); err != nil {
			_ = tr.Close()
			return nil, err
		}
	} else {
		st.setMTU(link, txMTU)
	}
	if p.fallback {
		if err := p.startFallback(opt); err != nil {
			_ = tr.Close()
			return nil, err
		}
	}
	p.wg.Add(2)
	go p.readLoop()
	go p.writeLoop()
	if p.hs != nil {
		p.wg.Add(1)
		go p.hs.loop()
	}
	if p.live != nil {
		p.wg.Add(1)
		go p.liveLoop()
	}
	p.startMTU()
	p.emitUnderlay()
	return p, nil
}

// OpenConfig opens a path from a config path and MTU block.
func OpenConfig(p config.Path, mtu *config.MTU, opt Options) (*Path, error) {
	opt.Name = p.Name
	opt.Role = p.Role
	opt.Listen = p.Listen
	opt.Remote = p.Remote
	opt.Underlay = p.Underlay
	opt.Fallback = p.Fallback
	if mtu != nil && mtu.Max != nil {
		opt.MaxMTU = *mtu.Max
	}
	if mtu != nil && mtu.ProbeInterval != "" {
		if d, err := time.ParseDuration(mtu.ProbeInterval); err == nil {
			opt.ProbeInterval = d
		}
	}
	return Open(opt)
}

func pathMTU(max, link int, family string) int {
	overhead := underlay.Overhead(family)
	n := link - overhead
	if max > 0 {
		cap := max - overhead
		if cap < n {
			n = cap
		}
	}
	if n < 0 {
		return 0
	}
	return n
}

func familyOf(tr Transport) string {
	if tr == nil || tr.LocalAddr() == nil {
		return ""
	}
	host, _, err := net.SplitHostPort(tr.LocalAddr().String())
	if err != nil {
		host = tr.LocalAddr().String()
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	if ip.To4() != nil {
		return "ipv4"
	}
	return "ipv6"
}

// ID returns the path identifier.
func (p *Path) ID() ID { return p.id }

// Name returns the config path name.
func (p *Path) Name() string { return p.name }

// Family is ipv4 or ipv6.
func (p *Path) Family() string { return p.family }

// Session is the nonzero sender session written into frames.
func (p *Path) Session() uint32 { return p.session }

// Closed reports whether Close has been called.
func (p *Path) Closed() bool { return p.isClosed() }

// LinkMTU is the local interface MTU.
func (p *Path) LinkMTU() int { return int(p.linkMTU.Load()) }

// TxMTU is the send frame cap while probing, then the confirmed send MTU.
func (p *Path) TxMTU() int { return int(p.txMTU.Load()) }

// State is the handshake lifecycle state. Raw paths stay Up.
func (p *Path) State() int {
	if p.hs == nil {
		return StateUp
	}
	return p.hs.state()
}

// LocalAddr is the underlay local address.
func (p *Path) LocalAddr() net.Addr { return p.active().LocalAddr() }

// RemoteAddr is the underlay peer address, or nil before a server accepts.
func (p *Path) RemoteAddr() net.Addr { return p.active().RemoteAddr() }

// Recv returns decoded frames. The site loop, or a test fake site, owns
// the receive side.
func (p *Path) Recv() <-chan *wire.Frame { return p.recvCh }

// Send queues one frame for the write goroutine.
func (p *Path) Send(ctx context.Context, f *wire.Frame) error {
	if p.isClosed() {
		return ErrClosed
	}
	if f == nil {
		return fmt.Errorf("path: nil frame")
	}
	clone := cloneFrame(f)
	if clone.Session == 0 {
		clone.Session = p.session
	}
	if clone.PathID == 0 {
		clone.PathID = uint16(p.id)
	}
	if clone.Version == 0 {
		clone.Version = wire.Version1
	}
	buf := p.pool.Get()
	n, err := wire.Encode(buf, clone)
	p.pool.Put(buf)
	if err != nil {
		return err
	}
	if n > p.TxMTU() && clone.Type != wire.TypeMTUProbe && clone.Type != wire.TypeMTUProbeAck {
		p.noteTooBig()
		return ErrMsgTooBig
	}
	if p.hs != nil && p.State() != StateUp && clone.Type != wire.TypeHello && clone.Type != wire.TypeHelloAck {
		return ErrNotReady
	}
	held := p.lim != nil && clone.Type != wire.TypeHello && clone.Type != wire.TypeHelloAck
	if held && !p.lim.TryAcquire() {
		p.noteSaturated()
		return ErrSaturated
	}
	select {
	case <-ctx.Done():
		if held {
			p.lim.Release()
		}
		return ctx.Err()
	case <-p.closed:
		if held {
			p.lim.Release()
		}
		return ErrClosed
	case p.sendCh <- clone:
		return nil
	default:
		if held {
			p.lim.Release()
		}
		return ErrSaturated
	}
}

// Close sends a graceful Close when the path is Up, Hello, or Connecting,
// then stops the goroutines, closes the underlay, and closes Recv.
func (p *Path) Close() error {
	var err error
	p.once.Do(func() {
		p.sendGracefulClose()
		close(p.closed)
		err = p.closeTransports()
		p.wg.Wait()
		close(p.recvCh)
		if p.events != nil {
			close(p.events)
		}
	})
	return err
}

func (p *Path) writeLoop() {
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
		select {
		case <-p.closed:
			return
		case f := <-p.sendCh:
			if f == nil {
				return
			}
			if err := p.writeFrame(ctx, f); err != nil {
				if p.isClosed() {
					p.releaseSend(f)
					return
				}
			}
			p.releaseSend(f)
		}
	}
}

func (p *Path) writeFrame(ctx context.Context, f *wire.Frame) error {
	buf := p.pool.Get()
	defer p.pool.Put(buf)
	n, err := wire.Encode(buf, f)
	if err != nil {
		return err
	}
	if n > p.TxMTU() && f.Type != wire.TypeMTUProbe && f.Type != wire.TypeMTUProbeAck {
		p.noteTooBig()
		return ErrMsgTooBig
	}
	if err := p.active().Send(ctx, buf[:n]); err != nil {
		if isTooBig(err) {
			if p.mtu != nil {
				p.mtu.noteTooBig()
			}
			return ErrMsgTooBig
		}
		return err
	}
	p.stats.noteTx(n)
	p.byteMu.Lock()
	p.txBytes += uint64(n)
	p.txFrames++
	p.byteMu.Unlock()
	return nil
}

func (p *Path) releaseSend(f *wire.Frame) {
	if p.lim == nil || f == nil {
		return
	}
	if f.Type == wire.TypeHello || f.Type == wire.TypeHelloAck || f.Type == wire.TypePing || f.Type == wire.TypePong {
		return
	}
	p.lim.Release()
	if p.live != nil {
		p.live.noteInflight()
	}
}

func (p *Path) readLoop() {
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
		if p.isClosed() {
			return
		}
		raw, src, err := p.recvFrame(ctx)
		if err != nil {
			if p.isClosed() || errors.Is(err, context.Canceled) {
				return
			}
			if p.onTCP() && !p.fallback {
				p.reconnectTCP(err)
			}
			continue
		}
		if p.fallback && src == "udp" && p.onTCP() {
			p.handleUDPProbe(raw)
			continue
		}
		if p.fallback && src == "tcp" && !p.onTCP() {
			p.adoptTCP()
		}
		frame, ok := p.decode(raw)
		if !ok {
			continue
		}
		p.stats.noteRx(len(raw))
		p.byteMu.Lock()
		p.rxBytes += uint64(len(raw))
		p.rxFrames++
		p.byteMu.Unlock()
		if p.handleClose(frame) {
			continue
		}
		if p.hs != nil && !p.hs.handle(frame) {
			continue
		}
		if p.live != nil && p.live.handle(frame) {
			continue
		}
		if p.mtu != nil && p.mtu.handle(frame, len(raw)) {
			continue
		}
		select {
		case <-p.closed:
			return
		case p.recvCh <- frame:
		}
	}
}

func (p *Path) decode(raw []byte) (*wire.Frame, bool) {
	var decoded wire.Frame
	err := wire.Decode(&decoded, raw)
	_ = wire.RecordDecode(p.reg, &decoded, err)
	if err != nil {
		return nil, false
	}
	return cloneDecoded(&decoded), true
}

func (p *Path) noteTooBig() {
	if p.reg == nil {
		return
	}
	c, err := p.reg.Counter(underlay.MetricMsgTooBig, metrics.Labels{"path": p.name, "family": p.family})
	if err != nil {
		return
	}
	c.Inc()
}

func (p *Path) isClosed() bool {
	select {
	case <-p.closed:
		return true
	default:
		return false
	}
}

func randomSession() (uint32, error) {
	var b [4]byte
	for {
		if _, err := rand.Read(b[:]); err != nil {
			return 0, fmt.Errorf("path: session: %w", err)
		}
		session := binary.BigEndian.Uint32(b[:])
		if session != 0 {
			return session, nil
		}
	}
}

func isTooBig(err error) bool {
	return errors.Is(err, underlay.ErrMsgTooBig) || errors.Is(err, testkit.ErrMsgTooBig)
}

func cloneFrame(f *wire.Frame) *wire.Frame {
	out := *f
	out.Payload = cloneBytes(f.Payload)
	out.Data = cloneBytes(f.Data)
	out.Ext = cloneBytes(f.Ext)
	if f.Type == wire.TypeData && out.Payload == nil {
		out.Payload = cloneBytes(f.Data)
		out.Data = out.Payload
	}
	return &out
}

func cloneDecoded(f *wire.Frame) *wire.Frame {
	out := *f
	rawExt := cloneBytes(f.Ext)
	rawPay := cloneBytes(f.Payload)
	out.Ext = rawExt
	out.Payload = rawPay
	out.Data = rawPay
	out.Extensions = append([]wire.TLV(nil), f.Extensions...)
	out.Reserved = append([]wire.Reserved(nil), f.Reserved...)
	if f.MTUProbe.Padding != nil {
		out.MTUProbe.Padding = cloneBytes(f.MTUProbe.Padding)
	}
	if f.Fragment.Bytes != nil {
		out.Fragment.Bytes = rawPay
	}
	return &out
}

func cloneBytes(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}
