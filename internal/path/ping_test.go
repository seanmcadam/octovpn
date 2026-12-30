// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/impair"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/underlay"
	"github.com/seanmcadam/octovpn/internal/version"
)

func TestPingRTTAndLossFakeClock(t *testing.T) {
	reg := metrics.New()
	pair, err := mempath.New(mempath.Options{Family: "ipv4", Registry: reg, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	clock := fakeclock.New(time.Unix(0, 0).UTC())
	a, b := openMemHandshake(t, pair, reg, clock)
	defer a.Close()
	defer b.Close()
	waitState(t, a, StateUp)
	waitState(t, b, StateUp)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if metricAtLeast(reg, MetricPingsSent, metrics.Labels{"path": "a", "family": "ipv4"}, 1) &&
			metricAtLeast(reg, MetricPingsSent, metrics.Labels{"path": "b", "family": "ipv4"}, 1) &&
			pathHasRTT(a) && pathHasRTT(b) {
			break
		}
		_ = clock.BlockUntil(1)
		clock.Advance(10 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	if !pathHasRTT(a) {
		t.Fatal("expected RTT sample after pong")
	}
	waitMetricAtLeast(t, reg, MetricPingsSent, metrics.Labels{"path": "a", "family": "ipv4"}, 1)
	if metricAtLeast(reg, MetricPingsLost, metrics.Labels{"path": "a", "family": "ipv4"}, 1) {
		t.Fatal("unexpected ping loss on a healthy fake-clock path")
	}
}

func TestPingLossDownAndRecover(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		serverUDP, err := underlay.OpenPath(config.Path{Name: "server", Role: "server", Underlay: "udp", Listen: listenAddr(fam)}, underlay.Options{Path: "server", Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		clientUDP, err := underlay.OpenPath(config.Path{Name: "client", Role: "client", Underlay: "udp", Remote: serverUDP.LocalAddr().String()}, underlay.Options{Path: "client", Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		serverShim, err := impair.Wrap(serverUDP, impair.Config{Seed: 1, Family: string(fam), Dir: "server"})
		if err != nil {
			t.Fatal(err)
		}
		clientShim, err := impair.Wrap(clientUDP, impair.Config{Seed: 2, Family: string(fam), Dir: "client"})
		if err != nil {
			t.Fatal(err)
		}
		server, err := Open(Options{
			Name: "server", ID: 1, Family: string(fam), Registry: reg, Transport: serverShim, Session: 1,
			SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
			PingInterval: 20 * time.Millisecond, PongTimeout: 40 * time.Millisecond, LostLimit: 3,
			HelloTimeout: 200 * time.Millisecond,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		client, err := Open(Options{
			Name: "client", ID: 1, Family: string(fam), Registry: reg, Transport: clientShim, Session: 2,
			SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.9.0-test",
			PingInterval: 20 * time.Millisecond, PongTimeout: 40 * time.Millisecond, LostLimit: 3,
			HelloTimeout: 200 * time.Millisecond,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		waitState(t, server, StateUp)
		waitState(t, client, StateUp)

		if err := impair.SetLoss(serverShim, 1); err != nil {
			t.Fatal(err)
		}
		if err := impair.SetLoss(clientShim, 1); err != nil {
			t.Fatal(err)
		}
		waitState(t, client, StateDown)
		waitEvent(t, client, EventLoss)
		waitEvent(t, client, EventDown)
		waitMetricAtLeast(t, reg, MetricPingsLost, metrics.Labels{"path": "client", "family": string(fam)}, 1)
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		metricassert.AtLeast(t, snap, MetricEvents, metrics.Labels{"path": "client", "kind": "loss"}, 1)

		if err := impair.SetLoss(serverShim, 0); err != nil {
			t.Fatal(err)
		}
		if err := impair.SetLoss(clientShim, 0); err != nil {
			t.Fatal(err)
		}
		waitState(t, client, StateUp)
		waitState(t, server, StateUp)
	})
}

func TestLimiterSaturated(t *testing.T) {
	reg := metrics.New()
	pair, err := mempath.New(mempath.Options{Family: "ipv4", Registry: reg, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	leftShim, err := impair.Wrap(pair.A, impair.Config{Seed: 3, Family: "ipv4", Dir: "left"})
	if err != nil {
		t.Fatal(err)
	}
	rightShim, err := impair.Wrap(pair.B, impair.Config{Seed: 4, Family: "ipv4", Dir: "right"})
	if err != nil {
		t.Fatal(err)
	}
	left, err := Open(Options{
		Name: "left", ID: 1, Family: "ipv4", Registry: reg, Transport: leftShim, Session: 3,
		SiteID: 3, NodeID: [16]byte{3}, SoftwareVersion: "v0.9.0-test",
		InFlightCap: 3, PingInterval: 5 * time.Millisecond, PongTimeout: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer left.Close()
	right, err := Open(Options{
		Name: "right", ID: 1, Family: "ipv4", Registry: reg, Transport: rightShim, Session: 4,
		SiteID: 4, NodeID: [16]byte{4}, SoftwareVersion: "v0.9.0-test",
		InFlightCap: 32, PingInterval: time.Hour, PongTimeout: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer right.Close()
	waitState(t, left, StateUp)
	waitState(t, right, StateUp)
	if err := impair.SetLoss(rightShim, 1); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && left.Stats().InFlight < 3 {
		time.Sleep(5 * time.Millisecond)
	}
	if left.Stats().InFlight < 3 {
		t.Fatalf("in flight %d, want 3", left.Stats().InFlight)
	}
	pkt, err := endpoint.BuildPacket(family.IPv4, 1, 1, endpoint.DefaultPacketSize)
	if err != nil {
		t.Fatal(err)
	}
	if err := left.Send(context.Background(), dataFrame(1, pkt)); !errors.Is(err, ErrSaturated) {
		t.Fatalf("err = %v, want ErrSaturated", err)
	}
	waitMetricAtLeast(t, reg, MetricLimiterRej, metrics.Labels{"path": "left"}, 1)
	if left.Stats().InFlight > left.Stats().InFlightCap {
		t.Fatalf("in flight %d exceeds cap %d", left.Stats().InFlight, left.Stats().InFlightCap)
	}
}

func TestInFlightCapMinimum(t *testing.T) {
	pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	_, err = Open(Options{
		Name: "a", Family: "ipv4", Transport: pair.A, SiteID: 1, InFlightCap: 2,
	})
	if err == nil {
		t.Fatal("cap 2 accepted")
	}
}

func openMemHandshake(t *testing.T, pair *mempath.Pair, reg *metrics.Registry, clock *fakeclock.Fake) (*Path, *Path) {
	t.Helper()
	a, err := Open(Options{
		Name: "a", ID: 1, Family: "ipv4", Registry: reg, Transport: pair.A, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
		Clock: clock, HelloTimeout: time.Second, PingInterval: 20 * time.Millisecond, PongTimeout: 60 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(Options{
		Name: "b", ID: 1, Family: "ipv4", Registry: reg, Transport: pair.B, Session: 2,
		SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.9.0-test",
		Clock: clock, HelloTimeout: time.Second, PingInterval: 20 * time.Millisecond, PongTimeout: 60 * time.Millisecond,
	})
	if err != nil {
		_ = a.Close()
		t.Fatal(err)
	}
	return a, b
}

func pathHasRTT(p *Path) bool {
	p.live.mu.Lock()
	defer p.live.mu.Unlock()
	return p.live.haveRTT
}

func metricAtLeast(reg *metrics.Registry, name string, labels metrics.Labels, want float64) bool {
	snap, _, err := metricassert.SnapshotJSON(reg, version.String())
	if err != nil {
		return false
	}
	got, err := metricassert.Value(snap, name, labels)
	return err == nil && got >= want
}

func waitEvent(t *testing.T, p *Path, kind PathEventKind) {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case ev, ok := <-p.Events():
			if !ok {
				t.Fatal("events closed")
			}
			if ev.Kind == kind {
				return
			}
		case <-deadline:
			t.Fatalf("missing event %s", kind)
		}
	}
}
