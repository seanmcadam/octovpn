// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// ipv6ListenWait is how long ListenUDP retries when the address is still
// tentative during IPv6 duplicate address detection.
var ipv6ListenWait = 5 * time.Second

const (
	roleServer = "server"
	roleClient = "client"
)

// UDP is one connected or accepting UDP socket. Each Send or Recv is one
// datagram, which is one wire frame.
type UDP struct {
	conn      *net.UDPConn
	role      string
	family    string
	ipv6      bool
	linkMTU   int
	maxPay    int
	path      string
	logger    *log.Logger
	stats     *stats
	closed    chan struct{}
	closeOnce sync.Once

	mu       sync.Mutex
	remote   *net.UDPAddr
	accepted chan struct{}
	recvBuf  []byte
	reading  atomic.Bool
}

// ListenUDP binds listen and accepts datagrams from the first peer only.
func ListenUDP(listen string, opt Options) (*UDP, error) {
	network, family, err := networkFamily(listen)
	if err != nil {
		noteDialError(opt.Registry, familyHint(listen))
		return nil, err
	}
	laddr, err := net.ResolveUDPAddr(network, listen)
	if err != nil {
		noteDialError(opt.Registry, family)
		return nil, err
	}
	if network == "udp6" {
		waitIPv6DAD()
	}
	conn, err := listenUDP(network, laddr)
	if err != nil {
		noteDialError(opt.Registry, family)
		if opt.Logger != nil {
			opt.Logger.Error(msgcode.UnderlayDialFailed, "underlay", err.Error(), "", "path", opt.Path, "listen", listen)
		}
		return nil, err
	}
	u, err := newUDP(conn, roleServer, family, opt)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return u, nil
}

func listenUDP(network string, laddr *net.UDPAddr) (*net.UDPConn, error) {
	deadline := time.Now().Add(ipv6ListenWait)
	for {
		conn, err := net.ListenUDP(network, laddr)
		if err == nil {
			return conn, nil
		}
		if network != "udp6" || !errors.Is(err, syscall.EADDRNOTAVAIL) || time.Now().After(deadline) {
			return nil, err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// DialUDP dials remote and talks only to that peer.
func DialUDP(remote string, opt Options) (*UDP, error) {
	network, family, err := networkFamily(remote)
	if err != nil {
		noteDialError(opt.Registry, familyHint(remote))
		return nil, err
	}
	raddr, err := net.ResolveUDPAddr(network, remote)
	if err != nil {
		noteDialError(opt.Registry, family)
		return nil, err
	}
	if network == "udp6" {
		waitIPv6DAD()
	}
	conn, err := net.DialUDP(network, nil, raddr)
	if err != nil {
		noteDialError(opt.Registry, family)
		if opt.Logger != nil {
			opt.Logger.Error(msgcode.UnderlayDialFailed, "underlay", err.Error(), "", "path", opt.Path, "remote", remote)
		}
		return nil, err
	}
	u, err := newUDP(conn, roleClient, family, opt)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	u.remote = raddr
	close(u.accepted)
	return u, nil
}

func newUDP(conn *net.UDPConn, role, family string, opt Options) (*UDP, error) {
	ipv6 := family == "ipv6"
	if err := setDontFragment(conn, ipv6); err != nil {
		return nil, fmt.Errorf("underlay: set DF: %w", err)
	}
	path := opt.Path
	if path == "" {
		path = "udp"
	}
	st, err := registerStats(opt.Registry, path, family)
	if err != nil {
		return nil, err
	}
	mtu := linkMTU(conn.LocalAddr())
	u := &UDP{
		conn:     conn,
		role:     role,
		family:   family,
		ipv6:     ipv6,
		linkMTU:  mtu,
		maxPay:   maxPayload(mtu, family),
		path:     path,
		logger:   opt.Logger,
		stats:    st,
		closed:   make(chan struct{}),
		accepted: make(chan struct{}),
		recvBuf:  make([]byte, maxUDPPayload),
	}
	return u, nil
}

// Family is ipv4 or ipv6.
func (u *UDP) Family() string { return u.family }

// Role is server or client.
func (u *UDP) Role() string { return u.role }

// DF reports the Don't Fragment socket value.
func (u *UDP) DF() (int, error) { return dontFragment(u.conn, u.ipv6) }

// Send writes one datagram. An oversize payload fails locally.
func (u *UDP) Send(ctx context.Context, b []byte) error {
	if err := u.closedErr(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(b) > u.maxPay {
		u.stats.noteTooBig()
		return ErrMsgTooBig
	}
	remote, err := u.peer(ctx)
	if err != nil {
		return err
	}
	stop := u.armContext(ctx, true)
	var n int
	if u.role == roleClient {
		n, err = u.conn.Write(b)
	} else {
		n, err = u.conn.WriteToUDP(b, remote)
	}
	stop()
	if err != nil {
		if u.closedErr() != nil {
			return ErrClosed
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if isMsgTooBig(err) {
			u.stats.noteTooBig()
			return ErrMsgTooBig
		}
		return err
	}
	u.stats.noteTx(n)
	return nil
}

// Recv reads one datagram. A server accepts the first peer and then
// drops datagrams from any other address.
func (u *UDP) Recv(ctx context.Context) ([]byte, error) {
	if err := u.closedErr(); err != nil {
		return nil, err
	}
	if !u.reading.CompareAndSwap(false, true) {
		return nil, fmt.Errorf("underlay: concurrent Recv")
	}
	defer u.reading.Store(false)

	for {
		if err := u.closedErr(); err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		stop := u.armContext(ctx, false)
		n, addr, err := u.readOnce()
		stop()
		if err != nil {
			if u.closedErr() != nil {
				return nil, ErrClosed
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return nil, err
		}
		if u.role == roleServer && !u.acceptOrMatch(addr) {
			continue
		}
		u.stats.noteRx(n)
		out := make([]byte, n)
		copy(out, u.recvBuf[:n])
		return out, nil
	}
}

func (u *UDP) readOnce() (int, *net.UDPAddr, error) {
	if u.role == roleClient {
		n, err := u.conn.Read(u.recvBuf)
		return n, u.remote, err
	}
	return u.conn.ReadFromUDP(u.recvBuf)
}

func (u *UDP) acceptOrMatch(addr *net.UDPAddr) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.remote == nil {
		u.remote = cloneUDPAddr(addr)
		close(u.accepted)
		return true
	}
	return udpAddrEqual(u.remote, addr)
}

func (u *UDP) peer(ctx context.Context) (*net.UDPAddr, error) {
	u.mu.Lock()
	remote := cloneUDPAddr(u.remote)
	u.mu.Unlock()
	if remote != nil {
		return remote, nil
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-u.closed:
		return nil, ErrClosed
	case <-u.accepted:
		u.mu.Lock()
		remote = cloneUDPAddr(u.remote)
		u.mu.Unlock()
		if remote == nil {
			return nil, ErrNoPeer
		}
		return remote, nil
	}
}

// LinkMTU is the MTU of the local interface that holds the bound address.
func (u *UDP) LinkMTU() int {
	if u.conn != nil {
		if mtu := linkMTU(u.conn.LocalAddr()); mtu > 0 {
			return mtu
		}
	}
	return u.linkMTU
}

// LocalAddr is the bound local address.
func (u *UDP) LocalAddr() net.Addr { return u.conn.LocalAddr() }

// RemoteAddr is the dialed or accepted peer, or nil before accept.
func (u *UDP) RemoteAddr() net.Addr {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.remote == nil {
		return nil
	}
	return cloneUDPAddr(u.remote)
}

// Close unblocks Send and Recv. It is safe to call twice.
func (u *UDP) Close() error {
	var err error
	u.closeOnce.Do(func() {
		close(u.closed)
		err = u.conn.Close()
	})
	return err
}

func (u *UDP) closedErr() error {
	select {
	case <-u.closed:
		return ErrClosed
	default:
		return nil
	}
}

func (u *UDP) armContext(ctx context.Context, write bool) func() {
	done := make(chan struct{})
	if deadline, ok := ctx.Deadline(); ok {
		if write {
			_ = u.conn.SetWriteDeadline(deadline)
		} else {
			_ = u.conn.SetReadDeadline(deadline)
		}
	}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		select {
		case <-ctx.Done():
			if write {
				_ = u.conn.SetWriteDeadline(pastTime)
			} else {
				_ = u.conn.SetReadDeadline(pastTime)
			}
		case <-u.closed:
		case <-done:
		}
	}()
	return func() {
		close(done)
		<-finished
		if write {
			_ = u.conn.SetWriteDeadline(zeroTime)
		} else {
			_ = u.conn.SetReadDeadline(zeroTime)
		}
	}
}
