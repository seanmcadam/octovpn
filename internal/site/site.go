// SPDX-License-Identifier: GPL-2.0-only

// Package site is the M10 L3 site loop. It joins local endpoints to
// paths. The scheduler stub picks the first path that is Up.
package site

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/hello"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/path"
	"github.com/seanmcadam/octovpn/internal/wire"
)

const (
	// MetricRouted is site_packets_routed_total{site}.
	MetricRouted = "site_packets_routed_total"
	// MetricDrops is site_drops_total{site,reason}.
	MetricDrops = "site_drops_total"

	reasonNoPath   = "no_path"
	reasonSend     = "send"
	reasonEndpoint = "endpoint"
	reasonNotData  = "not_data"
)

// Options configure the runtime opened from a config document.
type Options struct {
	Registry        *metrics.Registry
	Logger          *log.Logger
	NodeID          [16]byte
	SoftwareVersion string
	Deny            []hello.Deny
}

// Runtime owns every configured path and endpoint.
type Runtime struct {
	cfg    *config.Config
	opt    Options
	sites  []*Site
	loose  []endpoint.Endpoint
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	once   sync.Once
	closed error
}

// Site joins one remote site's paths and endpoints.
type Site struct {
	name     string
	id       uint32
	paths    []*livePath
	eps      []endpoint.Endpoint
	routed   *metrics.Counter
	drops    map[string]*metrics.Counter
	reg      *metrics.Registry
	logger   *log.Logger
	endpoint endpoint.Options
}

type livePath struct {
	p      *path.Path
	nextID atomic.Uint64
}

// Open opens every configured path and endpoint. Handshake uses cfg.SiteID.
func Open(cfg *config.Config, opt Options) (*Runtime, error) {
	if cfg == nil {
		ctx, cancel := context.WithCancel(context.Background())
		return &Runtime{opt: opt, ctx: ctx, cancel: cancel}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	rt := &Runtime{cfg: cfg, opt: opt, ctx: ctx, cancel: cancel}
	deny := opt.Deny
	if len(deny) == 0 && cfg.Compat != nil {
		for _, row := range cfg.Compat.Deny {
			deny = append(deny, hello.Deny{Implementation: row.Implementation, SoftwareVersion: row.SoftwareVersion})
		}
	}
	opt.Deny = deny
	rt.opt = opt

	usedTop := false
	var pathID path.ID = 1
	for _, sc := range cfg.Sites {
		s, err := openSite(cfg, sc, opt, &pathID)
		if err != nil {
			_ = rt.Close()
			return nil, err
		}
		if len(s.eps) == 0 && !usedTop && len(cfg.Endpoints) > 0 && len(s.paths) > 0 {
			eps, err := openEndpoints(cfg.Endpoints, opt)
			if err != nil {
				_ = s.close()
				_ = rt.Close()
				return nil, err
			}
			s.eps = eps
			usedTop = true
		}
		rt.sites = append(rt.sites, s)
	}
	if !usedTop && len(cfg.Endpoints) > 0 {
		eps, err := openEndpoints(cfg.Endpoints, opt)
		if err != nil {
			_ = rt.Close()
			return nil, err
		}
		rt.loose = eps
	}
	return rt, nil
}

func openSite(cfg *config.Config, sc config.Site, opt Options, pathID *path.ID) (*Site, error) {
	s := &Site{
		name:   sc.Name,
		id:     sc.ID,
		reg:    opt.Registry,
		logger: opt.Logger,
		drops:  map[string]*metrics.Counter{},
		endpoint: endpoint.Options{
			Registry: opt.Registry,
			Logger:   opt.Logger,
		},
	}
	if opt.Registry != nil {
		c, err := opt.Registry.Counter(MetricRouted, metrics.Labels{"site": sc.Name})
		if err != nil {
			return nil, err
		}
		s.routed = c
		for _, reason := range []string{reasonNoPath, reasonSend, reasonEndpoint, reasonNotData} {
			d, err := opt.Registry.Counter(MetricDrops, metrics.Labels{"site": sc.Name, "reason": reason})
			if err != nil {
				return nil, err
			}
			s.drops[reason] = d
		}
	}
	for _, pc := range sc.Paths {
		popt := path.Options{
			ID:              *pathID,
			Registry:        opt.Registry,
			Logger:          opt.Logger,
			SiteID:          cfg.SiteID,
			NodeID:          opt.NodeID,
			SoftwareVersion: opt.SoftwareVersion,
			Deny:            opt.Deny,
			Reconnect:       true,
		}
		*pathID++
		p, err := path.OpenConfig(pc, cfg.MTU, popt)
		if err != nil {
			_ = s.close()
			return nil, err
		}
		s.paths = append(s.paths, &livePath{p: p})
	}
	eps, err := openEndpoints(sc.Endpoints, opt)
	if err != nil {
		_ = s.close()
		return nil, err
	}
	s.eps = eps
	return s, nil
}

func openEndpoints(list []config.Endpoint, opt Options) ([]endpoint.Endpoint, error) {
	if len(list) == 0 {
		return nil, nil
	}
	cfg := &config.Config{Endpoints: list}
	return endpoint.OpenConfig(cfg, endpoint.Options{Registry: opt.Registry, Logger: opt.Logger})
}

// Run moves packets until ctx is cancelled.
func (r *Runtime) Run(ctx context.Context) {
	if r == nil {
		return
	}
	go func() {
		select {
		case <-ctx.Done():
			if r.cancel != nil {
				r.cancel()
			}
		case <-r.ctx.Done():
		}
	}()
	for _, s := range r.sites {
		s := s
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			s.run(r.ctx)
		}()
	}
	r.wg.Wait()
}

// Close stops paths and endpoints.
func (r *Runtime) Close() error {
	if r == nil {
		return nil
	}
	r.once.Do(func() {
		if r.cancel != nil {
			r.cancel()
		}
		var first error
		for _, s := range r.sites {
			if err := s.close(); err != nil && first == nil {
				first = err
			}
		}
		if err := endpoint.CloseAll(r.loose); err != nil && first == nil {
			first = err
		}
		r.wg.Wait()
		r.closed = first
	})
	return r.closed
}

// Sites returns the opened site loops.
func (r *Runtime) Sites() []*Site {
	if r == nil {
		return nil
	}
	return r.sites
}

// Paths returns every opened path.
func (r *Runtime) Paths() []*path.Path {
	if r == nil {
		return nil
	}
	var out []*path.Path
	for _, s := range r.sites {
		for _, lp := range s.paths {
			out = append(out, lp.p)
		}
	}
	return out
}

func (s *Site) close() error {
	var first error
	for _, lp := range s.paths {
		if err := lp.p.Close(); err != nil && first == nil {
			first = err
		}
	}
	if err := endpoint.CloseAll(s.eps); err != nil && first == nil {
		first = err
	}
	return first
}

func (s *Site) run(ctx context.Context) {
	if len(s.paths) == 0 || len(s.eps) == 0 {
		<-ctx.Done()
		return
	}
	if !s.waitUp(ctx) {
		return
	}
	var wg sync.WaitGroup
	for _, lp := range s.paths {
		lp := lp
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.recvLoop(ctx, lp)
		}()
	}
	for _, ep := range s.eps {
		ep := ep
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.sendLoop(ctx, ep)
		}()
	}
	wg.Wait()
}

func (s *Site) waitUp(ctx context.Context) bool {
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		if s.pick() != nil {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-tick.C:
		}
	}
}

// pick is the M10 scheduler stub: the first path that is Up.
func (s *Site) pick() *livePath {
	for _, lp := range s.paths {
		if lp.p.State() == path.StateUp {
			return lp
		}
	}
	return nil
}

func (s *Site) sendLoop(ctx context.Context, ep endpoint.Endpoint) {
	for {
		pkt, err := ep.ReadPacket(ctx)
		if err != nil {
			return
		}
		lp := s.pick()
		if lp == nil {
			s.drop(reasonNoPath)
			continue
		}
		if err := s.sendPacket(ctx, lp, pkt); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, path.ErrClosed) {
				return
			}
			s.drop(reasonSend)
		}
	}
}

func (s *Site) sendPacket(ctx context.Context, lp *livePath, pkt []byte) error {
	id := lp.nextID.Add(1)
	frame := &wire.Frame{
		Header: wire.Header{
			Version:  wire.Version1,
			Type:     wire.TypeData,
			PacketID: id,
		},
		Data:    pkt,
		Payload: pkt,
	}
	for {
		err := lp.p.Send(ctx, frame)
		if err == nil {
			if s.routed != nil {
				s.routed.Inc()
			}
			return nil
		}
		if errors.Is(err, path.ErrSaturated) || errors.Is(err, path.ErrNotReady) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Millisecond):
				continue
			}
		}
		return err
	}
}

func (s *Site) recvLoop(ctx context.Context, lp *livePath) {
	for {
		select {
		case <-ctx.Done():
			return
		case frame, ok := <-lp.p.Recv():
			if !ok {
				return
			}
			if frame == nil {
				continue
			}
			if frame.Type != wire.TypeData {
				s.drop(reasonNotData)
				continue
			}
			pkt := frame.Data
			if len(pkt) == 0 {
				pkt = frame.Payload
			}
			if err := s.deliver(ctx, pkt); err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, endpoint.ErrClosed) {
					return
				}
				s.drop(reasonEndpoint)
			}
		}
	}
}

func (s *Site) deliver(ctx context.Context, pkt []byte) error {
	if len(s.eps) == 0 {
		return fmt.Errorf("site: no endpoint")
	}
	var first error
	for _, ep := range s.eps {
		if err := ep.WritePacket(ctx, pkt); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		return nil
	}
	return first
}

func (s *Site) drop(reason string) {
	if c := s.drops[reason]; c != nil {
		c.Inc()
	}
}
