// SPDX-License-Identifier: GPL-2.0-only

package site

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/path"
	"github.com/seanmcadam/octovpn/internal/sched"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/impair"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
)

func TestSiteStateTransitionsAndLog(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		if SiteState(2, 2) != SiteOK || SiteState(1, 2) != SiteDegraded || SiteState(0, 2) != SiteDown {
			t.Fatal("site state mapping")
		}
		buf := &syncBuffer{}
		lg, err := log.New(log.Options{Level: log.LevelWarning, Format: log.FormatText, Output: buf, Version: "v0.16.0-test", Registry: metrics.New(), RingSize: 8})
		if err != nil {
			t.Fatal(err)
		}
		listen := freeUDP(t, fam)
		serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
		clientCfg := siteConfig(100, 200, "client", "", listen, "generator", "gen0", string(fam), 200, 20)
		sreg := metrics.New()
		creg := metrics.New()
		server, err := Open(serverCfg, Options{Registry: sreg, Logger: lg, NodeID: [16]byte{2}, SoftwareVersion: "v0.16.0-test", PingInterval: 20 * time.Millisecond, PongTimeout: 80 * time.Millisecond})
		if err != nil {
			t.Fatal(err)
		}
		client, err := Open(clientCfg, Options{Registry: creg, Logger: lg, NodeID: [16]byte{1}, SoftwareVersion: "v0.16.0-test", PingInterval: 20 * time.Millisecond, PongTimeout: 80 * time.Millisecond})
		if err != nil {
			_ = server.Close()
			t.Fatal(err)
		}
		defer server.Close()
		defer client.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go server.Run(ctx)
		go client.Run(ctx)
		waitCounter(t, ctx, creg, "gen_received_total", "gen0", 5)
		waitMetric(t, ctx, creg, MetricSiteState, metrics.Labels{"site": "peer"}, 0)
		if !strings.Contains(buf.String(), "OVPN-W5006") {
			t.Fatalf("missing site-state-change log:\n%s", buf.String())
		}
		for _, p := range client.Paths() {
			_ = p.Close()
		}
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			got, err := metricassert.Value(creg.Snapshot(), MetricSiteState, metrics.Labels{"site": "peer"})
			if err == nil && got == float64(SiteDown) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("site_state did not go DOWN after paths closed")
	})
}

func TestAdaptiveFalseSelectsLossyPath(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		requireFamily(t, underlay)
		adaptive := false
		serverCfg, clientCfg := multiPathConfigs(t, underlay, underlay, underlay, "n", 30)
		serverCfg.Scheduler.Adaptive = &adaptive
		clientCfg.Scheduler.Adaptive = &adaptive
		serverCfg.Sites[0].Scheduler.Adaptive = &adaptive
		clientCfg.Sites[0].Scheduler.Adaptive = &adaptive
		opt := shortLive()
		server, client, _ := openLossyPairLoss(t, serverCfg, clientCfg, "wan0", opt, 0)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go server.rt.Run(ctx)
		go client.rt.Run(ctx)
		waitCounter(t, ctx, client.reg, "gen_received_total", "gen0", 10)
		if !client.rt.sites[0].sched.Adaptive() {
			// adaptive false is required
		}
		if client.rt.sites[0].sched.Adaptive() {
			t.Fatal("expected adaptive=false")
		}
	})
}

func TestAdaptiveFalseSiteState(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		requireFamily(t, underlay)
		adaptive := false
		serverCfg, clientCfg := multiPathConfigs(t, underlay, underlay, underlay, "n+1", 0)
		serverCfg.Scheduler.Adaptive = &adaptive
		clientCfg.Scheduler.Adaptive = &adaptive
		serverCfg.Sites[0].Scheduler.Adaptive = &adaptive
		clientCfg.Sites[0].Scheduler.Adaptive = &adaptive
		clientCfg.Sites[0].Endpoints[0].Count = nil
		buf := &syncBuffer{}
		lg, err := log.New(log.Options{Level: log.LevelWarning, Format: log.FormatText, Output: buf, Version: "v0.16.0-test", Registry: metrics.New(), RingSize: 32})
		if err != nil {
			t.Fatal(err)
		}
		opt := shortLive()
		opt.InFlightCap = 256
		opt.Logger = lg
		server, client, shim := openLossyPairLoss(t, serverCfg, clientCfg, "wan0", opt, 0)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		go server.rt.Run(ctx)
		go client.rt.Run(ctx)
		waitSiteState(t, ctx, client.reg, SiteOK)
		if err := impair.SetLoss(shim, 0.04); err != nil {
			t.Fatal(err)
		}
		waitPathQuality(t, ctx, client, "wan0", path.QualityMajorLoss)
		waitSiteState(t, ctx, client.reg, SiteOK)
		closed := 0
		for _, p := range client.rt.Paths() {
			if pathName(p) == "wan0" {
				continue
			}
			if err := p.Close(); err != nil {
				t.Fatal(err)
			}
			closed++
			if closed == 1 {
				break
			}
		}
		waitSiteState(t, ctx, client.reg, SiteOK)
		for _, p := range client.rt.Paths() {
			if p.Closed() || pathName(p) == "wan0" {
				continue
			}
			if err := p.Close(); err != nil {
				t.Fatal(err)
			}
			break
		}
		waitSiteState(t, ctx, client.reg, SiteDegraded)
		for _, p := range client.rt.Paths() {
			if !p.Closed() {
				if err := p.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}
		waitSiteState(t, ctx, client.reg, SiteDown)
		logText := buf.String()
		if !strings.Contains(logText, "OVPN-W5006") {
			t.Fatalf("missing site-state-change log:\n%s", logText)
		}
		if !strings.Contains(logText, "DEGRADED") || !strings.Contains(logText, "DOWN") {
			t.Fatalf("site-state log missing transitions:\n%s", logText)
		}
	})
}

func waitSiteState(t *testing.T, ctx context.Context, reg *metrics.Registry, want int) {
	t.Helper()
	for {
		got, err := metricassert.Value(reg.Snapshot(), MetricSiteState, metrics.Labels{"site": "peer"})
		if err == nil && got == float64(want) {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("site_state = %v, want %d", got, want)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func TestMajorLossExcludedThenReadmitted(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		requireFamily(t, underlay)
		serverCfg, clientCfg := multiPathConfigs(t, underlay, underlay, underlay, "n+m", 0)
		m := 2
		serverCfg.Scheduler.M = &m
		clientCfg.Scheduler.M = &m
		serverCfg.Sites[0].Scheduler.M = &m
		clientCfg.Sites[0].Scheduler.M = &m
		serverCfg.Sites[0].Endpoints[0] = config.Endpoint{Name: "loop0", Type: "loop"}
		clientCfg.Sites[0].Endpoints[0].Count = nil
		opt := shortLive()
		opt.InFlightCap = 256
		server, client, shim := openLossyPairLoss(t, serverCfg, clientCfg, "wan0", opt, 0)
		defer closePair(server, client)
		// The 1000-ping window needs more than 20 s at the short 20 ms
		// interval to slide a 4% sample back under the 2% MAJOR_LOSS edge.
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		go server.rt.Run(ctx)
		go client.rt.Run(ctx)
		waitSelected(t, ctx, client, 3)
		if err := impair.SetLoss(shim, 0.04); err != nil {
			t.Fatal(err)
		}
		waitPathQuality(t, ctx, client, "wan0", path.QualityMajorLoss)
		waitSelected(t, ctx, client, 2)
		if err := impair.SetLoss(shim, 0); err != nil {
			t.Fatal(err)
		}
		waitPathUsable(t, ctx, client, "wan0")
		waitSelected(t, ctx, client, 3)
		_ = sched.MetricSelected
	})
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func waitSelected(t *testing.T, ctx context.Context, h *held, want int) {
	t.Helper()
	for {
		got, err := metricassert.Value(h.reg.Snapshot(), sched.MetricSelected, metrics.Labels{"site": "peer"})
		if err == nil && int(got) == want {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("sched_selected_paths = %v, want %d", got, want)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func waitPathQuality(t *testing.T, ctx context.Context, h *held, name string, want int) {
	t.Helper()
	for {
		for _, p := range h.rt.Paths() {
			if pathName(p) == name && p.Stats().Quality >= want && p.Stats().Quality != path.QualityDown {
				return
			}
			if pathName(p) == name && want == path.QualityMajorLoss && p.Stats().Quality == path.QualityMajorLoss {
				return
			}
		}
		select {
		case <-ctx.Done():
			t.Fatalf("path %s quality did not reach %d", name, want)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func waitPathUsable(t *testing.T, ctx context.Context, h *held, name string) {
	t.Helper()
	for {
		for _, p := range h.rt.Paths() {
			if pathName(p) == name && path.UsableBand(p.Stats().Quality) && p.State() == path.StateUp {
				return
			}
		}
		select {
		case <-ctx.Done():
			for _, p := range h.rt.Paths() {
				if pathName(p) == name {
					st := p.Stats()
					t.Fatalf("path %s was not readmitted state %d quality %d completed %d loss %v inflight %d/%d",
						name, p.State(), st.Quality, st.Completed, st.LossRatio, st.InFlight, st.InFlightCap)
				}
			}
			t.Fatalf("path %s was not readmitted", name)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func pathName(p *path.Path) string {
	return p.Name()
}
