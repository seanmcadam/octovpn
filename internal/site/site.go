// SPDX-License-Identifier: GPL-2.0-only

// Package site is the L3 site loop. It joins local endpoints to the
// paths of one remote site, sends copies on the scheduler selection,
// and dedups received Data frames.
package site

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/dedup"
	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/hello"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/path"
	"github.com/seanmcadam/octovpn/internal/sched"
	"github.com/seanmcadam/octovpn/internal/wire"
)

const (
	// MetricRouted is site_packets_routed_total{site}.
	MetricRouted = "site_packets_routed_total"
	// MetricDrops is site_drops_total{site,reason}.
	MetricDrops = "site_drops_total"
	// MetricSiteState is site_state{site}.
	MetricSiteState = "site_state"

	// SiteOK, SiteDegraded, and SiteDown are site_state values.
	SiteOK       = 0
	SiteDegraded = 1
	SiteDown     = 2

	reasonNoPath    = "no_path"
	reasonSend      = "send"
	reasonEndpoint  = "endpoint"
	reasonNotData   = "not_data"
	reasonSaturated = "saturated"
	reasonNotReady  = "not_ready"
)

// Options configure the runtime opened from a config document.
type Options struct {
	Registry        *metrics.Registry
	Logger          *log.Logger
	NodeID          [16]byte
	SoftwareVersion string
	Deny            []hello.Deny

	PingInterval time.Duration
	PongTimeout  time.Duration
	LostLimit    int
	InFlightCap  int

	// WrapTransport, when set, wraps each path underlay after Open.
	WrapTransport func(pathName string, tr path.Transport) (path.Transport, error)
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
	name      string
	id        uint32
	session   uint32
	nextID    atomic.Uint64
	paths     []*livePath
	byID      map[uint32]*livePath
	eps       []endpoint.Endpoint
	sched     *sched.Scheduler
	window    *dedup.Window
	routed    *metrics.Counter
	wasted    *metrics.Counter
	drops     map[string]*metrics.Counter
	reg       *metrics.Registry
	logger    *log.Logger
	endpoint  endpoint.Options
	siteState *metrics.Gauge
	state     int
	haveState bool
	adaptive  bool
}

type livePath struct {
	p *path.Path
}

type inbound struct {
	lp    *livePath
	frame *wire.Frame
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
	session, err := randomSession()
	if err != nil {
		return nil, err
	}
	mExtra, err := siteScheduler(cfg, sc).MExtra()
	if err != nil {
		return nil, err
	}
	labels := metrics.Labels{"site": sc.Name}
	s := &Site{
		name:    sc.Name,
		id:      sc.ID,
		session: session,
		byID:    map[uint32]*livePath{},
		reg:     opt.Registry,
		logger:  opt.Logger,
		drops:   map[string]*metrics.Counter{},
		endpoint: endpoint.Options{
			Registry: opt.Registry,
			Logger:   opt.Logger,
		},
	}
	s.sched, err = sched.NewLabels(mExtra, opt.Registry, labels)
	if err != nil {
		return nil, err
	}
	s.adaptive = true
	if block := siteScheduler(cfg, sc); block != nil && block.Adaptive != nil {
		s.adaptive = *block.Adaptive
	}
	s.sched.SetAdaptive(s.adaptive)
	s.window, err = dedup.NewWindowLabels(opt.Registry, labels)
	if err != nil {
		return nil, err
	}
	if opt.Registry != nil {
		c, err := opt.Registry.Counter(MetricRouted, labels)
		if err != nil {
			return nil, err
		}
		s.routed = c
		w, err := opt.Registry.Counter(sched.MetricWasted, labels)
		if err != nil {
			return nil, err
		}
		s.wasted = w
		g, err := opt.Registry.Gauge(MetricSiteState, labels)
		if err != nil {
			return nil, err
		}
		s.siteState = g
		s.state = SiteDown
		s.haveState = true
		g.Set(float64(SiteDown))
		for _, reason := range []string{reasonNoPath, reasonSend, reasonEndpoint, reasonNotData, reasonSaturated, reasonNotReady} {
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
			Session:         session,
			PingInterval:    opt.PingInterval,
			PongTimeout:     opt.PongTimeout,
			LostLimit:       opt.LostLimit,
			InFlightCap:     opt.InFlightCap,
		}
		if opt.WrapTransport != nil {
			name := pc.Name
			popt.WrapTransport = func(tr path.Transport) (path.Transport, error) {
				return opt.WrapTransport(name, tr)
			}
		}
		*pathID++
		p, err := path.OpenConfig(pc, cfg.MTU, popt)
		if err != nil {
			_ = s.close()
			return nil, err
		}
		lp := &livePath{p: p}
		s.paths = append(s.paths, lp)
		s.byID[uint32(p.ID())] = lp
	}
	eps, err := openEndpoints(sc.Endpoints, opt)
	if err != nil {
		_ = s.close()
		return nil, err
	}
	s.eps = eps
	return s, nil
}

func siteScheduler(cfg *config.Config, sc config.Site) *config.Scheduler {
	if sc.Scheduler != nil {
		return sc.Scheduler
	}
	if cfg != nil {
		return cfg.Scheduler
	}
	return nil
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

// Session is the per-site sender Session chosen at Open.
func (s *Site) Session() uint32 {
	if s == nil {
		return 0
	}
	return s.session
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
	if !s.waitSelected(ctx) {
		return
	}

	frames := make(chan inbound, 256)
	pkts := make(chan []byte, 64)
	events := make(chan path.PathEvent, 64)
	var helpers sync.WaitGroup
	for _, lp := range s.paths {
		lp := lp
		helpers.Add(2)
		go func() {
			defer helpers.Done()
			s.pumpRecv(ctx, lp, frames)
		}()
		go func() {
			defer helpers.Done()
			s.pumpEvents(ctx, lp, events)
		}()
	}
	for _, ep := range s.eps {
		ep := ep
		helpers.Add(1)
		go func() {
			defer helpers.Done()
			s.pumpEndpoint(ctx, ep, pkts)
		}()
	}

	defer helpers.Wait()
	for {
		select {
		case <-ctx.Done():
			return
		case <-events:
			s.observeAll()
		case in, ok := <-frames:
			if !ok {
				return
			}
			if in.frame == nil {
				s.observeAll()
				continue
			}
			if err := s.handleFrame(ctx, in.frame); err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, endpoint.ErrClosed) {
					return
				}
				s.drop(reasonEndpoint)
			}
		case pkt, ok := <-pkts:
			if !ok {
				return
			}
			s.sendPacket(ctx, pkt)
		}
	}
}

func (s *Site) waitSelected(ctx context.Context) bool {
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		s.observeAll()
		if len(s.sched.Selected()) > 0 {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-tick.C:
		}
	}
}

func (s *Site) pumpRecv(ctx context.Context, lp *livePath, out chan<- inbound) {
	for {
		select {
		case <-ctx.Done():
			return
		case frame, ok := <-lp.p.Recv():
			if !ok {
				select {
				case <-ctx.Done():
				case out <- inbound{lp: lp}:
				}
				return
			}
			select {
			case <-ctx.Done():
				return
			case out <- inbound{lp: lp, frame: frame}:
			}
		}
	}
}

func (s *Site) pumpEvents(ctx context.Context, lp *livePath, out chan<- path.PathEvent) {
	ch := lp.p.Events()
	if ch == nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			select {
			case <-ctx.Done():
				return
			case out <- ev:
			}
		}
	}
}

func (s *Site) pumpEndpoint(ctx context.Context, ep endpoint.Endpoint, out chan<- []byte) {
	for {
		pkt, err := ep.ReadPacket(ctx)
		if err != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case out <- pkt:
		}
	}
}

func (s *Site) observeAll() {
	samples := make([]sched.Sample, 0, len(s.paths))
	for _, lp := range s.paths {
		samples = append(samples, sampleOf(lp))
	}
	s.sched.ObserveAll(samples)
	s.noteSiteState()
}

func sampleOf(lp *livePath) sched.Sample {
	st := lp.p.Stats()
	state := int(st.State)
	if lp.p.Closed() {
		state = sched.StateDown
	} else if state == path.StateUp && !lp.p.Selectable() {
		state = sched.StateProbing
	}
	quality := st.Quality
	if state != path.StateUp {
		quality = path.QualityDown
	}
	return sched.Sample{
		ID:        uint32(lp.p.ID()),
		State:     state,
		SRTT:      st.SRTT,
		HaveRTT:   st.HaveRTT,
		Family:    lp.p.Family(),
		Quality:   quality,
		Completed: st.Completed,
	}
}

// SiteState maps usable path count and 1+m_extra to site_state.
func SiteState(usable, want int) int {
	if usable <= 0 {
		return SiteDown
	}
	if usable < want {
		return SiteDegraded
	}
	return SiteOK
}

func siteStateName(state int) string {
	switch state {
	case SiteOK:
		return "OK"
	case SiteDegraded:
		return "DEGRADED"
	default:
		return "DOWN"
	}
}

func (s *Site) noteSiteState() {
	usable := 0
	for _, lp := range s.paths {
		st := lp.p.Stats()
		if lp.p.Closed() || st.State != path.StateUp || !lp.p.Selectable() {
			continue
		}
		if s.adaptive {
			if path.UsableBand(st.Quality) {
				usable++
			}
			continue
		}
		usable++
	}
	next := SiteState(usable, s.sched.Want())
	if s.siteState != nil {
		s.siteState.Set(float64(next))
	}
	if !s.haveState {
		s.state = next
		s.haveState = true
		return
	}
	if next == s.state {
		return
	}
	from := s.state
	s.state = next
	if s.logger != nil {
		s.logger.Warning(msgcode.SiteStateChange, "sched", "", "", "site", s.name, "from", siteStateName(from), "to", siteStateName(next))
	}
}

func (s *Site) sendPacket(ctx context.Context, pkt []byte) {
	s.observeAll()
	selected := s.sched.Selected()
	if len(selected) == 0 {
		s.drop(reasonNoPath)
		return
	}
	id := s.nextID.Add(1)
	var flags wire.Flags
	if len(selected) > 1 {
		flags = wire.FlagRedundantCopy
	}
	sent := 0
	for _, pathID := range selected {
		lp := s.byID[pathID]
		if lp == nil || lp.p.Closed() {
			s.drop(reasonSend)
			continue
		}
		err := lp.p.Send(ctx, dataCopy(s.session, id, lp.p.ID(), flags, pkt))
		if err == nil {
			sent++
			continue
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		switch {
		case errors.Is(err, path.ErrSaturated):
			s.drop(reasonSaturated)
		case errors.Is(err, path.ErrNotReady):
			s.drop(reasonNotReady)
		default:
			s.drop(reasonSend)
		}
	}
	if sent > 0 && s.routed != nil {
		s.routed.Inc()
	}
}

func dataCopy(session uint32, id uint64, pathID path.ID, flags wire.Flags, pkt []byte) *wire.Frame {
	return &wire.Frame{
		Header: wire.Header{
			Version:  wire.Version1,
			Type:     wire.TypeData,
			Flags:    flags,
			PathID:   uint16(pathID),
			PacketID: id,
			Session:  session,
		},
		Data:    pkt,
		Payload: pkt,
	}
}

func (s *Site) handleFrame(ctx context.Context, frame *wire.Frame) error {
	if frame.Type != wire.TypeData {
		s.drop(reasonNotData)
		return nil
	}
	verdict := s.window.Check(frame.Session, frame.PacketID)
	switch verdict {
	case dedup.New, dedup.VerdictSessionReset:
		pkt := frame.Data
		if len(pkt) == 0 {
			pkt = frame.Payload
		}
		return s.deliver(ctx, pkt)
	case dedup.VerdictDuplicate:
		if s.wasted != nil {
			s.wasted.Inc()
		}
		return nil
	default:
		return nil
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

func randomSession() (uint32, error) {
	var b [4]byte
	for {
		if _, err := rand.Read(b[:]); err != nil {
			return 0, fmt.Errorf("site: session: %w", err)
		}
		session := binary.BigEndian.Uint32(b[:])
		if session != 0 {
			return session, nil
		}
	}
}
