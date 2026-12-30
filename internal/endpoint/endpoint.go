// SPDX-License-Identifier: GPL-2.0-only

// Package endpoint is the L4 local packet source and sink: loop, sink,
// generator, and fauxtun. OS TUN, TAP, and proxy land in later milestones.
// Packets are inner IPv4 or IPv6 datagrams. The package opens no sockets.
package endpoint

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

const (
	// DefaultMTU is the endpoint MTU when Options.MTU is unset.
	DefaultMTU = 1500
	// DefaultPacketSize is the generator inner-packet size when unset.
	DefaultPacketSize = 128
	// DefaultRatePPS is the generator send rate when unset.
	DefaultRatePPS = 100
	queueSize      = 1024
)

var (
	// ErrClosed is returned by ReadPacket and WritePacket after Close.
	ErrClosed = errors.New("endpoint: closed")
	// ErrTooBig is returned when a packet exceeds the endpoint MTU.
	ErrTooBig = errors.New("endpoint: packet exceeds MTU")
	// ErrFull is returned when the loop bounce queue cannot accept a packet.
	ErrFull = errors.New("endpoint: bounce queue full")
	// ErrUnsupported is returned for OS tun, tap, and proxy.
	ErrUnsupported = errors.New("endpoint: type not implemented")
)

// Endpoint is the L4 packet interface from docs/PLAN.md.
type Endpoint interface {
	ReadPacket(ctx context.Context) ([]byte, error)
	WritePacket(ctx context.Context, pkt []byte) error
	MTU() int
	SetMTU(mtu int) error
	Name() string
	Close() error
}

// Options configure one endpoint. Family empty means the generator
// alternates ipv4 and ipv6. Count 0 means the generator runs until Close.
// Interval 0 and RatePPS 0 emit without waiting. RatePPS > 0 sets the
// emit interval to 1s/RatePPS when Interval is 0. Clock nil uses the
// process clock.
type Options struct {
	Registry   *metrics.Registry
	Logger     *log.Logger
	Clock      fakeclock.Clock
	MTU        int
	Family     family.Family
	PacketSize int
	RatePPS    int
	Interval   time.Duration
	Count      int
	Addresses  []string
}

type base struct {
	name   string
	clock  fakeclock.Clock
	mu     sync.Mutex
	mtu    int
	closed chan struct{}
	stats  *stats
}

func newBase(name string, opt Options) (*base, error) {
	if name == "" {
		return nil, fmt.Errorf("endpoint: empty name")
	}
	mtu := opt.MTU
	if mtu <= 0 {
		mtu = DefaultMTU
	}
	clock := opt.Clock
	if clock == nil {
		clock = fakeclock.Real{}
	}
	b := &base{
		name:   name,
		clock:  clock,
		mtu:    mtu,
		closed: make(chan struct{}),
	}
	st, err := registerStats(opt.Registry, name)
	if err != nil {
		return nil, err
	}
	b.stats = st
	st.setMTU(mtu)
	if opt.Logger != nil {
		opt.Logger.Info(msgcode.EndpointStarted, "endpoint", "start", "endpoint started", "endpoint", name)
	}
	return b, nil
}

func (b *base) Name() string { return b.name }

func (b *base) MTU() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.mtu
}

func (b *base) SetMTU(mtu int) error {
	if mtu <= 0 {
		return fmt.Errorf("endpoint: MTU %d is invalid", mtu)
	}
	b.mu.Lock()
	b.mtu = mtu
	b.mu.Unlock()
	b.stats.setMTU(mtu)
	return nil
}

func (b *base) currentMTU() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.mtu
}

func (b *base) isClosed() bool {
	select {
	case <-b.closed:
		return true
	default:
		return false
	}
}

func (b *base) closeBase() {
	select {
	case <-b.closed:
	default:
		close(b.closed)
	}
}

func (b *base) checkPacket(pkt []byte) (string, error) {
	if b.isClosed() {
		return "", ErrClosed
	}
	if len(pkt) == 0 {
		b.stats.discard()
		return "", fmt.Errorf("endpoint: empty packet")
	}
	if len(pkt) > b.currentMTU() {
		b.stats.discard()
		return "", ErrTooBig
	}
	fam := FamilyOf(pkt)
	if fam == "" {
		b.stats.discard()
		return "", fmt.Errorf("endpoint: packet is not IPv4 or IPv6")
	}
	return fam, nil
}

// Open constructs a loop, sink, or generator from a config type name.
func Open(name, typ string, opt Options) (Endpoint, error) {
	switch typ {
	case "loop":
		return NewLoop(name, opt)
	case "sink":
		return NewSink(name, opt)
	case "generator":
		return NewGenerator(name, opt)
	case "tun", "tap", "proxy":
		return nil, fmt.Errorf("%w: %s", ErrUnsupported, typ)
	default:
		return nil, fmt.Errorf("endpoint: unknown type %q", typ)
	}
}

// OpenConfig opens every loop, sink, generator, and fauxtun in cfg.
// OS TUN, TAP, and proxy endpoints are left for later milestones.
func OpenConfig(cfg *config.Config, opt Options) ([]Endpoint, error) {
	if cfg == nil {
		return nil, nil
	}
	var out []Endpoint
	open := func(ep config.Endpoint) error {
		switch ep.Type {
		case "loop", "sink", "generator":
			eopt := opt
			if ep.Type == "generator" {
				eopt = generatorOptions(ep, opt)
			}
			e, err := Open(ep.Name, ep.Type, eopt)
			if err != nil {
				return err
			}
			out = append(out, e)
		case "tun":
			if ep.Device.Faux != nil && ep.Device.Faux.Type == "fauxtun" {
				e, err := NewFauxTun(ep.Name, ep.Device.Faux, opt)
				if err != nil {
					return err
				}
				out = append(out, e)
			}
		}
		return nil
	}
	for _, ep := range cfg.Endpoints {
		if err := open(ep); err != nil {
			CloseAll(out)
			return nil, err
		}
	}
	for _, site := range cfg.Sites {
		for _, ep := range site.Endpoints {
			if err := open(ep); err != nil {
				CloseAll(out)
				return nil, err
			}
		}
	}
	return out, nil
}

// CloseAll closes every endpoint and returns the first error.
func CloseAll(eps []Endpoint) error {
	var first error
	for _, ep := range eps {
		if ep == nil {
			continue
		}
		if err := ep.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}
