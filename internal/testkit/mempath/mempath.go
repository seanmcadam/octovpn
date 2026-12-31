// SPDX-License-Identifier: GPL-2.0-only

// Package mempath is an in-memory Transport pair. Each datagram is one
// wire frame. An optional per-direction MTU limit drops oversize
// datagrams on that direction.
package mempath

import (
	"context"
	"fmt"
	"net"
	"sync"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

const (
	defaultLinkMTU = 1500
	defaultQueue   = 256

	metricTx      = "testkit_mempath_tx_total"
	metricRx      = "testkit_mempath_rx_total"
	metricDropped = "testkit_mempath_dropped_total"
)

// Options configures a pair. Family selects loopback addresses. MTUAB
// drops A-to-B datagrams larger than that size; MTUBA does the reverse.
// A zero MTU means no directional drop. LinkMTU is reported by both ends
// and rejects a send larger than itself with ErrMsgTooBig.
type Options struct {
	Family   family.Family
	MTUAB    int
	MTUBA    int
	LinkMTU  int
	Queue    int
	Registry *metrics.Registry
}

// Pair is two connected in-memory transports.
type Pair struct {
	A testkit.Transport
	B testkit.Transport

	closeOnce sync.Once
	done      chan struct{}
}

type endpoint struct {
	pair    *Pair
	tx      chan []byte
	rx      chan []byte
	dropMTU int
	linkMTU int
	local   net.Addr
	remote  net.Addr
	family  string
	txDir   string
	rxDir   string
	reg     *metrics.Registry
	mu      sync.Mutex
}

// New returns a connected pair. Datagrams are copied on Send.
func New(opts Options) (*Pair, error) {
	if opts.Family == "" {
		opts.Family = family.IPv4
	}
	if !opts.Family.Valid() {
		return nil, fmt.Errorf("mempath: family %q is not ipv4 or ipv6", opts.Family)
	}
	if opts.LinkMTU <= 0 {
		opts.LinkMTU = defaultLinkMTU
	}
	if opts.Queue <= 0 {
		opts.Queue = defaultQueue
	}
	if opts.MTUAB < 0 || opts.MTUBA < 0 {
		return nil, fmt.Errorf("mempath: negative MTU limit")
	}

	p := &Pair{done: make(chan struct{})}
	ab := make(chan []byte, opts.Queue)
	ba := make(chan []byte, opts.Queue)
	addrA := family.LoopbackUDP(opts.Family, 1)
	addrB := family.LoopbackUDP(opts.Family, 2)
	fam := string(opts.Family)

	p.A = &endpoint{
		pair: p, tx: ab, rx: ba, dropMTU: opts.MTUAB, linkMTU: opts.LinkMTU,
		local: addrA, remote: addrB, family: fam, txDir: "ab", rxDir: "ba", reg: opts.Registry,
	}
	p.B = &endpoint{
		pair: p, tx: ba, rx: ab, dropMTU: opts.MTUBA, linkMTU: opts.LinkMTU,
		local: addrB, remote: addrA, family: fam, txDir: "ba", rxDir: "ab", reg: opts.Registry,
	}
	if err := register(opts.Registry, fam); err != nil {
		return nil, err
	}
	return p, nil
}

// Close unblocks Send and Recv on both ends. It is safe to call twice.
func (p *Pair) Close() error {
	if p == nil {
		return nil
	}
	p.closeOnce.Do(func() { close(p.done) })
	return nil
}

func (e *endpoint) Send(ctx context.Context, b []byte) error {
	if err := e.pair.closed(); err != nil {
		return err
	}
	e.mu.Lock()
	linkMTU, dropMTU := e.linkMTU, e.dropMTU
	e.mu.Unlock()
	if linkMTU > 0 && len(b) > linkMTU {
		e.incDrop("too_big")
		return testkit.ErrMsgTooBig
	}
	e.incTx(metricTx)
	if dropMTU > 0 && len(b) > dropMTU {
		e.incDrop("mtu")
		return nil
	}
	pkt := testkit.Clone(b)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-e.pair.done:
		return testkit.ErrClosed
	case e.tx <- pkt:
		return nil
	}
}

func (e *endpoint) Recv(ctx context.Context) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-e.pair.done:
		return nil, testkit.ErrClosed
	case pkt := <-e.rx:
		e.incRx()
		return pkt, nil
	}
}

func (e *endpoint) LinkMTU() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.linkMTU
}

// SetLinkMTU changes the reported link MTU and the local too-big limit.
func (p *Pair) SetLinkMTU(n int) {
	if p == nil {
		return
	}
	for _, end := range []testkit.Transport{p.A, p.B} {
		if e, ok := end.(*endpoint); ok {
			e.mu.Lock()
			e.linkMTU = n
			e.mu.Unlock()
		}
	}
}

// SetDropMTU changes the per-direction silent drop limits. Zero disables a limit.
func (p *Pair) SetDropMTU(ab, ba int) {
	if p == nil {
		return
	}
	if e, ok := p.A.(*endpoint); ok {
		e.mu.Lock()
		e.dropMTU = ab
		e.mu.Unlock()
	}
	if e, ok := p.B.(*endpoint); ok {
		e.mu.Lock()
		e.dropMTU = ba
		e.mu.Unlock()
	}
}
func (e *endpoint) LocalAddr() net.Addr  { return e.local }
func (e *endpoint) RemoteAddr() net.Addr { return e.remote }
func (e *endpoint) Close() error         { return e.pair.Close() }

func (p *Pair) closed() error {
	select {
	case <-p.done:
		return testkit.ErrClosed
	default:
		return nil
	}
}

func (e *endpoint) incTx(name string) {
	e.inc(name, e.txDir, "")
}

func (e *endpoint) incRx() {
	e.inc(metricRx, e.rxDir, "")
}

func (e *endpoint) incDrop(reason string) {
	e.inc(metricDropped, e.txDir, reason)
}

func (e *endpoint) inc(name, dir, reason string) {
	if e.reg == nil {
		return
	}
	labels := metrics.Labels{"family": e.family, "dir": dir}
	if reason != "" {
		labels["reason"] = reason
	}
	c, err := e.reg.Counter(name, labels)
	if err != nil {
		return
	}
	c.Inc()
}

func register(r *metrics.Registry, fam string) error {
	if r == nil {
		return nil
	}
	for _, dir := range []string{"ab", "ba"} {
		base := metrics.Labels{"family": fam, "dir": dir}
		if _, err := r.Counter(metricTx, base); err != nil {
			return err
		}
		if _, err := r.Counter(metricRx, base); err != nil {
			return err
		}
		for _, reason := range []string{"mtu", "too_big"} {
			labels := metrics.Labels{"family": fam, "dir": dir, "reason": reason}
			if _, err := r.Counter(metricDropped, labels); err != nil {
				return err
			}
		}
	}
	return nil
}
