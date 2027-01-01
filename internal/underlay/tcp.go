// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// TCP is one length-framed TCP connection. Each Send or Recv is one wire
// frame. The 2-byte big-endian prefix counts only the frame bytes.
type TCP struct {
	role     string
	family   string
	path     string
	logger   *log.Logger
	stats    *stats
	maxMTU   int
	frameCap atomic.Int32
	linkMTU  int

	ln     *net.TCPListener
	closed chan struct{}
	once   sync.Once

	mu       sync.Mutex
	conn     *net.TCPConn
	remote   net.Addr
	accepted chan struct{}
	reading  atomic.Bool
	writeMu  sync.Mutex
	acceptMu sync.Mutex
}

// ListenTCP binds listen and accepts one TCP connection at a time.
func ListenTCP(listen string, opt Options) (*TCP, error) {
	network, family, err := tcpNetwork(listen)
	if err != nil {
		noteDialError(opt.Registry, familyHint(listen))
		return nil, err
	}
	laddr, err := net.ResolveTCPAddr(network, listen)
	if err != nil {
		noteDialError(opt.Registry, family)
		return nil, err
	}
	if network == "tcp6" {
		waitIPv6DAD()
	}
	ln, err := listenTCP(network, laddr)
	if err != nil {
		noteDialError(opt.Registry, family)
		if opt.Logger != nil {
			opt.Logger.Error(msgcode.UnderlayDialFailed, "underlay", err.Error(), "", "path", opt.Path, "listen", listen)
		}
		return nil, err
	}
	t, err := newTCP(ln, nil, roleServer, family, opt)
	if err != nil {
		_ = ln.Close()
		return nil, err
	}
	return t, nil
}

// DialTCP connects to remote and talks only to that peer.
func DialTCP(remote string, opt Options) (*TCP, error) {
	network, family, err := tcpNetwork(remote)
	if err != nil {
		noteDialError(opt.Registry, familyHint(remote))
		return nil, err
	}
	raddr, err := net.ResolveTCPAddr(network, remote)
	if err != nil {
		noteDialError(opt.Registry, family)
		return nil, err
	}
	if network == "tcp6" {
		waitIPv6DAD()
	}
	conn, err := dialTCP(network, raddr)
	if err != nil {
		noteDialError(opt.Registry, family)
		if opt.Logger != nil {
			opt.Logger.Error(msgcode.UnderlayDialFailed, "underlay", err.Error(), "", "path", opt.Path, "remote", remote)
		}
		return nil, err
	}
	if err := conn.SetNoDelay(true); err != nil {
		_ = conn.Close()
		return nil, err
	}
	t, err := newTCP(nil, conn, roleClient, family, opt)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return t, nil
}

// dialTCP retries briefly so a client can start before the peer finishes
// binding the TCP listener. UDP dial does not need the peer to be up.
func dialTCP(network string, raddr *net.TCPAddr) (*net.TCPConn, error) {
	deadline := time.Now().Add(ipv6ListenWait)
	for {
		conn, err := net.DialTCP(network, nil, raddr)
		if err == nil {
			return conn, nil
		}
		if !errors.Is(err, syscall.ECONNREFUSED) || time.Now().After(deadline) {
			return nil, err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func listenTCP(network string, laddr *net.TCPAddr) (*net.TCPListener, error) {
	deadline := time.Now().Add(ipv6ListenWait)
	for {
		ln, err := net.ListenTCP(network, laddr)
		if err == nil {
			return ln, nil
		}
		if network != "tcp6" || !errors.Is(err, syscall.EADDRNOTAVAIL) || time.Now().After(deadline) {
			return nil, err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func newTCP(ln *net.TCPListener, conn *net.TCPConn, role, family string, opt Options) (*TCP, error) {
	path := opt.Path
	if path == "" {
		path = "tcp"
	}
	st, err := registerStats(opt.Registry, path, family)
	if err != nil {
		return nil, err
	}
	var local net.Addr
	if conn != nil {
		local = conn.LocalAddr()
	} else if ln != nil {
		local = ln.Addr()
	}
	mtu := linkMTU(local)
	maxMTU := opt.MaxMTU
	if maxMTU <= 0 {
		maxMTU = 1500
	}
	t := &TCP{
		role:     role,
		family:   family,
		path:     path,
		logger:   opt.Logger,
		stats:    st,
		maxMTU:   maxMTU,
		linkMTU:  mtu,
		ln:       ln,
		conn:     conn,
		closed:   make(chan struct{}),
		accepted: make(chan struct{}),
	}
	t.frameCap.Store(int32(FrameCap(maxMTU, mtu, family)))
	if conn != nil {
		t.remote = conn.RemoteAddr()
		close(t.accepted)
	}
	return t, nil
}

// Family is ipv4 or ipv6.
func (t *TCP) Family() string { return t.family }

// Role is server or client.
func (t *TCP) Role() string { return t.role }

// SetFrameCap sets the local TCP frame cap used by Send and Recv.
func (t *TCP) SetFrameCap(n int) {
	if n < 0 {
		n = 0
	}
	if n > 65535 {
		n = 65535
	}
	t.frameCap.Store(int32(n))
}

// FrameCap is the current local TCP frame cap.
func (t *TCP) FrameCap() int { return int(t.frameCap.Load()) }

// Send writes one length-prefixed frame.
func (t *TCP) Send(ctx context.Context, b []byte) error {
	if err := t.closedErr(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(b) == 0 || len(b) > t.FrameCap() || len(b) > 65535 {
		t.stats.noteTooBig()
		return ErrMsgTooBig
	}
	t.writeMu.Lock()
	defer t.writeMu.Unlock()

	conn, err := t.connReady(ctx)
	if err != nil {
		return err
	}
	var prefix [2]byte
	binary.BigEndian.PutUint16(prefix[:], uint16(len(b)))
	stop := t.armContext(ctx, conn, true)
	_, err = conn.Write(prefix[:])
	if err == nil {
		_, err = conn.Write(b)
	}
	stop()
	if err != nil {
		if t.closedErr() != nil {
			return ErrClosed
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	t.stats.noteTx(len(b))
	return nil
}

// Recv reads one length-prefixed frame. A server accepts the first
// connection, then later connections after Reconnect.
func (t *TCP) Recv(ctx context.Context) ([]byte, error) {
	if err := t.closedErr(); err != nil {
		return nil, err
	}
	if !t.reading.CompareAndSwap(false, true) {
		return nil, fmt.Errorf("underlay: concurrent Recv")
	}
	defer t.reading.Store(false)

	conn, err := t.connReady(ctx)
	if err != nil {
		return nil, err
	}
	stop := t.armContext(ctx, conn, false)
	frame, err := t.readFrame(conn)
	stop()
	if err != nil {
		if t.closedErr() != nil {
			return nil, ErrClosed
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	t.stats.noteRx(len(frame))
	return frame, nil
}

func (t *TCP) readFrame(conn net.Conn) ([]byte, error) {
	var prefix [2]byte
	if _, err := io.ReadFull(conn, prefix[:]); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, ErrConnLost
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			t.dropConn()
			return nil, fmt.Errorf("%w: eof mid-frame", ErrFrameInvalid)
		}
		return nil, err
	}
	n := int(binary.BigEndian.Uint16(prefix[:]))
	cap := t.FrameCap()
	if n == 0 || n > cap {
		t.dropConn()
		return nil, fmt.Errorf("%w: length %d cap %d", ErrFrameInvalid, n, cap)
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.dropConn()
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, fmt.Errorf("%w: eof mid-frame", ErrFrameInvalid)
		}
		return nil, err
	}
	return buf, nil
}

// Reconnect closes the current connection and dials or accepts again.
func (t *TCP) Reconnect(ctx context.Context) error {
	if err := t.closedErr(); err != nil {
		return err
	}
	t.dropConn()
	if t.role == roleClient {
		remote := t.RemoteAddr()
		if remote == nil {
			return ErrNoPeer
		}
		network, _, err := tcpNetwork(remote.String())
		if err != nil {
			return err
		}
		raddr, err := net.ResolveTCPAddr(network, remote.String())
		if err != nil {
			return err
		}
		conn, err := dialTCP(network, raddr)
		if err != nil {
			noteDialError(t.stats.reg, t.family)
			return err
		}
		if err := conn.SetNoDelay(true); err != nil {
			_ = conn.Close()
			return err
		}
		t.mu.Lock()
		t.conn = conn
		t.remote = conn.RemoteAddr()
		t.mu.Unlock()
		return nil
	}
	t.acceptMu.Lock()
	defer t.acceptMu.Unlock()
	_, err := t.accept(ctx)
	return err
}

func (t *TCP) connReady(ctx context.Context) (*net.TCPConn, error) {
	t.mu.Lock()
	conn := t.conn
	t.mu.Unlock()
	if conn != nil {
		return conn, nil
	}
	if t.role != roleServer {
		return nil, ErrConnLost
	}
	t.acceptMu.Lock()
	defer t.acceptMu.Unlock()
	t.mu.Lock()
	conn = t.conn
	t.mu.Unlock()
	if conn != nil {
		return conn, nil
	}
	return t.accept(ctx)
}

func (t *TCP) accept(ctx context.Context) (*net.TCPConn, error) {
	if t.ln == nil {
		return nil, ErrClosed
	}
	type accepted struct {
		conn *net.TCPConn
		err  error
	}
	ch := make(chan accepted, 1)
	go func() {
		c, err := t.ln.AcceptTCP()
		ch <- accepted{c, err}
	}()
	select {
	case <-ctx.Done():
		_ = t.ln.SetDeadline(pastTime)
		got := <-ch
		_ = t.ln.SetDeadline(zeroTime)
		if got.conn != nil {
			_ = got.conn.Close()
		}
		if t.closedErr() != nil {
			return nil, ErrClosed
		}
		return nil, ctx.Err()
	case <-t.closed:
		_ = t.ln.SetDeadline(pastTime)
		got := <-ch
		if got.conn != nil {
			_ = got.conn.Close()
		}
		return nil, ErrClosed
	case got := <-ch:
		if got.err != nil {
			if t.closedErr() != nil {
				return nil, ErrClosed
			}
			return nil, got.err
		}
		if err := got.conn.SetNoDelay(true); err != nil {
			_ = got.conn.Close()
			return nil, err
		}
		t.mu.Lock()
		t.conn = got.conn
		t.remote = got.conn.RemoteAddr()
		select {
		case <-t.accepted:
		default:
			close(t.accepted)
		}
		t.mu.Unlock()
		return got.conn, nil
	}
}

func (t *TCP) dropConn() {
	t.mu.Lock()
	conn := t.conn
	t.conn = nil
	t.mu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
}

// LinkMTU is the MTU of the local interface that holds the bound address.
func (t *TCP) LinkMTU() int {
	var local net.Addr
	t.mu.Lock()
	if t.conn != nil {
		local = t.conn.LocalAddr()
	} else if t.ln != nil {
		local = t.ln.Addr()
	}
	t.mu.Unlock()
	if local != nil {
		if mtu := linkMTU(local); mtu > 0 {
			return mtu
		}
	}
	return t.linkMTU
}

// LocalAddr is the bound local address.
func (t *TCP) LocalAddr() net.Addr {
	if t.ln != nil {
		return t.ln.Addr()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.conn != nil {
		return t.conn.LocalAddr()
	}
	return nil
}

// RemoteAddr is the dialed or accepted peer, or nil before accept.
func (t *TCP) RemoteAddr() net.Addr {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.remote
}

// Close unblocks Send and Recv. It is safe to call twice.
func (t *TCP) Close() error {
	var err error
	t.once.Do(func() {
		close(t.closed)
		t.dropConn()
		if t.ln != nil {
			err = t.ln.Close()
		}
	})
	return err
}

func (t *TCP) closedErr() error {
	select {
	case <-t.closed:
		return ErrClosed
	default:
		return nil
	}
}

func (t *TCP) armContext(ctx context.Context, conn *net.TCPConn, write bool) func() {
	done := make(chan struct{})
	if deadline, ok := ctx.Deadline(); ok {
		if write {
			_ = conn.SetWriteDeadline(deadline)
		} else {
			_ = conn.SetReadDeadline(deadline)
		}
	}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		select {
		case <-ctx.Done():
			if write {
				_ = conn.SetWriteDeadline(pastTime)
			} else {
				_ = conn.SetReadDeadline(pastTime)
			}
		case <-t.closed:
			_ = conn.Close()
		case <-done:
		}
	}()
	return func() {
		close(done)
		<-finished
		if write {
			_ = conn.SetWriteDeadline(zeroTime)
		} else {
			_ = conn.SetReadDeadline(zeroTime)
		}
	}
}

func tcpNetwork(addr string) (network, family string, err error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return "", familyHint(addr), fmt.Errorf("underlay: address %q: %w", addr, err)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return "", familyHint(addr), fmt.Errorf("underlay: address %q is not an IP", addr)
	}
	if ip.To4() != nil {
		return "tcp4", "ipv4", nil
	}
	return "tcp6", "ipv6", nil
}
