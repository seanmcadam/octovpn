// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/impair"
	"github.com/seanmcadam/octovpn/internal/underlay"
)

// TestLossWindowSurvivesReconnect checks that a reconnect does not throw
// away the 1000-ping loss window. The ping counter is cumulative, so a
// reset window would report loss over only the pings completed after Up.
func TestLossWindowSurvivesReconnect(t *testing.T) {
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
		serverShim, err := impair.Wrap(serverUDP, impair.Config{Seed: 11, Family: string(fam), Dir: "server"})
		if err != nil {
			t.Fatal(err)
		}
		clientShim, err := impair.Wrap(clientUDP, impair.Config{Seed: 12, Family: string(fam), Dir: "client"})
		if err != nil {
			t.Fatal(err)
		}
		server, err := Open(Options{
			Name: "server", ID: 1, Family: string(fam), Registry: reg, Transport: serverShim, Session: 1,
			SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.20.1-test",
			PingInterval: 5 * time.Millisecond, PongTimeout: 40 * time.Millisecond, LostLimit: 3,
			HelloTimeout: 200 * time.Millisecond, Reconnect: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		client, err := Open(Options{
			Name: "client", ID: 1, Family: string(fam), Registry: reg, Transport: clientShim, Session: 2,
			SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.20.1-test",
			PingInterval: 5 * time.Millisecond, PongTimeout: 40 * time.Millisecond, LostLimit: 3,
			HelloTimeout: 200 * time.Millisecond, Reconnect: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		waitState(t, server, StateUp)
		waitState(t, client, StateUp)

		deadline := time.Now().Add(8 * time.Second)
		for time.Now().Before(deadline) && client.Stats().Completed < 200 {
			time.Sleep(10 * time.Millisecond)
		}
		before := client.Stats()
		if before.Completed < 200 {
			t.Fatalf("completed %d before reconnect, want at least 200", before.Completed)
		}
		sentBefore := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})

		if err := impair.SetLoss(serverShim, 1); err != nil {
			t.Fatal(err)
		}
		if err := impair.SetLoss(clientShim, 1); err != nil {
			t.Fatal(err)
		}
		waitState(t, client, StateDown)
		if err := impair.SetLoss(serverShim, 0); err != nil {
			t.Fatal(err)
		}
		if err := impair.SetLoss(clientShim, 0); err != nil {
			t.Fatal(err)
		}
		waitState(t, client, StateUp)
		waitState(t, server, StateUp)

		deadline = time.Now().Add(3 * time.Second)
		var after PathStats
		for time.Now().Before(deadline) {
			after = client.Stats()
			if after.Completed >= before.Completed {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		sentAfter := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		if after.Completed < before.Completed {
			t.Fatalf("loss window shrank across reconnect: completed %d -> %d, sent %.0f -> %.0f, loss %v",
				before.Completed, after.Completed, sentBefore, sentAfter, after.LossRatio)
		}
		if sentAfter <= sentBefore {
			t.Fatalf("ping counter did not advance across reconnect: %.0f -> %.0f", sentBefore, sentAfter)
		}
		if client.Stats().InFlight > client.Stats().InFlightCap {
			t.Fatalf("in flight %d exceeds cap %d", client.Stats().InFlight, client.Stats().InFlightCap)
		}
		// A leaked limiter slot would stop new pings once the cap filled.
		deadline = time.Now().Add(2 * time.Second)
		grew := false
		for time.Now().Before(deadline) {
			if client.Stats().Completed > after.Completed || metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)}) > sentAfter+5 {
				grew = true
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !grew {
			t.Fatalf("pings stopped after reconnect; completed=%d sent=%v in_flight=%d",
				client.Stats().Completed, metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)}), client.Stats().InFlight)
		}
	})
}

// TestReconnectSlidesPreservedDownWindow checks that a reconnect which
// keeps a quality-DOWN window still pings at the usable rate. The 5 s
// DOWN rate cannot replace those samples before UDP fallback is expected
// to return.
func TestReconnectSlidesPreservedDownWindow(t *testing.T) {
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
		serverShim, err := impair.Wrap(serverUDP, impair.Config{Seed: 21, Family: string(fam), Dir: "server"})
		if err != nil {
			t.Fatal(err)
		}
		clientShim, err := impair.Wrap(clientUDP, impair.Config{Seed: 22, Family: string(fam), Dir: "client"})
		if err != nil {
			t.Fatal(err)
		}
		server, err := Open(Options{
			Name: "server", ID: 1, Family: string(fam), Registry: reg, Transport: serverShim, Session: 1,
			SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.20.1-test",
			PongTimeout: 200 * time.Millisecond, LostLimit: 3,
			HelloTimeout: 200 * time.Millisecond, Reconnect: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		client, err := Open(Options{
			Name: "client", ID: 1, Family: string(fam), Registry: reg, Transport: clientShim, Session: 2,
			SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.20.1-test",
			PongTimeout: 200 * time.Millisecond, LostLimit: 3,
			HelloTimeout: 200 * time.Millisecond, Reconnect: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		waitState(t, server, StateUp)
		waitState(t, client, StateUp)

		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) && client.Stats().Completed < 8 {
			time.Sleep(20 * time.Millisecond)
		}
		if client.Stats().Completed < 8 {
			t.Fatalf("completed %d before outage, want at least 8", client.Stats().Completed)
		}

		if err := impair.SetLoss(serverShim, 1); err != nil {
			t.Fatal(err)
		}
		if err := impair.SetLoss(clientShim, 1); err != nil {
			t.Fatal(err)
		}
		waitState(t, client, StateDown)
		down := client.Stats()
		if down.Completed < 8 {
			t.Fatalf("preserved window completed %d after Down, want the pre-outage samples", down.Completed)
		}
		if err := impair.SetLoss(serverShim, 0); err != nil {
			t.Fatal(err)
		}
		if err := impair.SetLoss(clientShim, 0); err != nil {
			t.Fatal(err)
		}
		waitState(t, client, StateUp)
		waitState(t, server, StateUp)

		// session() starts in UP, then the preserved window reclassifies.
		deadline = time.Now().Add(time.Second)
		for time.Now().Before(deadline) && client.Stats().Quality != QualityDown {
			time.Sleep(10 * time.Millisecond)
		}
		if client.Stats().Quality != QualityDown {
			t.Fatalf("quality %d after reconnect, want DOWN from the preserved outage window; loss=%v completed=%d",
				client.Stats().Quality, client.Stats().LossRatio, client.Stats().Completed)
		}

		sentAtDown := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		time.Sleep(1500 * time.Millisecond)
		sentLater := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		if sentLater < sentAtDown+5 {
			t.Fatalf("after reconnect sent %.0f -> %.0f in 1.5s, want usable-rate pings so the preserved DOWN window can slide; quality=%d loss=%v completed=%d",
				sentAtDown, sentLater, client.Stats().Quality, client.Stats().LossRatio, client.Stats().Completed)
		}
		if client.Stats().Completed < down.Completed {
			t.Fatalf("loss window shrank across reconnect: completed %d -> %d", down.Completed, client.Stats().Completed)
		}
	})
}

func metricValue(reg *metrics.Registry, name string, labels metrics.Labels) float64 {
	snap := reg.Snapshot()
	for _, s := range snap.Series {
		if s.Name != name {
			continue
		}
		ok := true
		for k, v := range labels {
			if s.Labels[k] != v {
				ok = false
				break
			}
		}
		if ok {
			return s.Value
		}
	}
	return -1
}
