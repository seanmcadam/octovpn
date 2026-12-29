// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

// Generator emits sequenced, timestamped inner packets and checks replies
// for loss, RTT, order, and duplicates.
type Generator struct {
	*base
	mu       sync.Mutex
	family   family.Family
	size     int
	interval time.Duration
	count    int
	addrs    Addrs
	nextSeq  uint64
	nextFam  family.Family
	expect   uint64
	sent     map[uint64]sentPkt
	seen     map[uint64]struct{}
}

type sentPkt struct {
	fam string
	ts  uint64
}

// NewGenerator returns a generator endpoint named name.
func NewGenerator(name string, opt Options) (*Generator, error) {
	b, err := newBase(name, opt)
	if err != nil {
		return nil, err
	}
	fam := opt.Family
	if fam != "" && !fam.Valid() {
		return nil, fmt.Errorf("endpoint: family %q is not ipv4 or ipv6", fam)
	}
	size := opt.PacketSize
	if size <= 0 {
		size = DefaultPacketSize
	}
	need := minPacketSize(string(family.IPv4))
	if fam != family.IPv4 {
		need = minPacketSize(string(family.IPv6))
	}
	if size < need {
		return nil, fmt.Errorf("endpoint: packet size %d is below %d", size, need)
	}
	if size > b.currentMTU() {
		return nil, fmt.Errorf("endpoint: packet size %d exceeds MTU %d", size, b.currentMTU())
	}
	if opt.Interval < 0 {
		return nil, fmt.Errorf("endpoint: negative interval")
	}
	if opt.RatePPS < 0 {
		return nil, fmt.Errorf("endpoint: negative rate_pps")
	}
	if opt.Count < 0 {
		return nil, fmt.Errorf("endpoint: negative count")
	}
	interval := opt.Interval
	if interval == 0 && opt.RatePPS > 0 {
		interval = time.Second / time.Duration(opt.RatePPS)
	}
	addrs, err := ParseAddrs(opt.Addresses)
	if err != nil {
		return nil, err
	}
	start := family.IPv4
	if fam == family.IPv6 {
		start = family.IPv6
	}
	return &Generator{
		base:     b,
		family:   fam,
		size:     size,
		interval: interval,
		count:    opt.Count,
		addrs:    addrs,
		nextSeq:  1,
		nextFam:  start,
		expect:   1,
		sent:     map[uint64]sentPkt{},
		seen:     map[uint64]struct{}{},
	}, nil
}

func generatorOptions(ep config.Endpoint, opt Options) Options {
	if ep.PacketSize != nil {
		opt.PacketSize = *ep.PacketSize
	} else if opt.PacketSize <= 0 {
		opt.PacketSize = DefaultPacketSize
	}
	if ep.RatePPS != nil {
		opt.RatePPS = *ep.RatePPS
	} else if opt.RatePPS <= 0 && opt.Interval == 0 {
		opt.RatePPS = DefaultRatePPS
	}
	if ep.Family != "" && ep.Family != "both" {
		opt.Family = family.Family(ep.Family)
	} else if ep.Family == "both" {
		opt.Family = ""
	}
	if ep.Count != nil {
		opt.Count = int(*ep.Count)
	}
	if len(ep.Addresses) > 0 {
		opt.Addresses = append([]string(nil), ep.Addresses...)
	}
	return opt
}

// ReadPacket emits the next generator packet.
func (g *Generator) ReadPacket(ctx context.Context) ([]byte, error) {
	g.mu.Lock()
	if g.isClosed() {
		g.mu.Unlock()
		return nil, ErrClosed
	}
	if g.count > 0 && int(g.nextSeq-1) >= g.count {
		g.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-g.closed:
			return nil, ErrClosed
		}
	}
	interval := g.interval
	seq := g.nextSeq
	clock := g.clock
	g.mu.Unlock()

	if interval > 0 && seq > 1 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-g.closed:
			return nil, ErrClosed
		case <-clock.After(interval):
		}
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if g.isClosed() {
		return nil, ErrClosed
	}
	if g.count > 0 && int(g.nextSeq-1) >= g.count {
		return nil, ErrClosed
	}
	seq = g.nextSeq
	fam := g.nextFam
	size := g.size
	ts := uint64(clock.Now().UnixMicro())
	pkt, err := BuildPacketAddrs(fam, seq, ts, size, g.addrs)
	if err != nil {
		return nil, err
	}
	g.sent[seq] = sentPkt{fam: string(fam), ts: ts}
	g.nextSeq++
	if g.family == "" {
		if fam == family.IPv4 {
			g.nextFam = family.IPv6
		} else {
			g.nextFam = family.IPv4
		}
	}
	g.stats.noteRead(string(fam), len(pkt))
	g.stats.noteGenSent(string(fam))
	return pkt, nil
}

// WritePacket checks a reply for sequence, swapped addresses, order,
// duplicates, and RTT.
func (g *Generator) WritePacket(ctx context.Context, pkt []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fam, err := g.checkPacket(pkt)
	if err != nil {
		return err
	}
	g.stats.noteWrite(fam, len(pkt))
	parsedFam, seq, ts, ok := ParsePacket(pkt)
	if !ok || !IsLoopReply(pkt, g.addrs) {
		g.stats.discard()
		return fmt.Errorf("endpoint: packet is not a generator reply")
	}
	if parsedFam != fam {
		g.stats.discard()
		return fmt.Errorf("endpoint: reply family mismatch")
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if _, dup := g.seen[seq]; dup {
		g.stats.discard()
		return nil
	}
	info, known := g.sent[seq]
	if !known {
		g.stats.discard()
		return fmt.Errorf("endpoint: reply sequence %d was not sent", seq)
	}
	g.seen[seq] = struct{}{}
	delete(g.sent, seq)
	if seq != g.expect {
		g.stats.outOfOrder()
	}
	if seq >= g.expect {
		g.expect = seq + 1
	}
	now := uint64(g.clock.Now().UnixMicro())
	if now >= ts {
		g.stats.setRTT(float64(now-ts) / 1e6)
	} else if now >= info.ts {
		g.stats.setRTT(float64(now-info.ts) / 1e6)
	}
	g.stats.noteGenRecv(fam)
	return nil
}

// Close unblocks ReadPacket.
func (g *Generator) Close() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.closeBase()
	return nil
}

// SetMTU stores the MTU.
func (g *Generator) SetMTU(mtu int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if mtu < g.size {
		return fmt.Errorf("endpoint: MTU %d is below packet size %d", mtu, g.size)
	}
	return g.base.SetMTU(mtu)
}
