// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
)

// TestMinSampleFiveOfNinetyOne checks that 5 losses in 91 completed pings
// stay usable. The ratio is above 5%, but fewer than 100 pings have
// completed since Up, so quality is capped at DEGRADED and the ping
// rate stays 10/s.
func TestMinSampleFiveOfNinetyOne(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, _, clock, drop, reg := openMinSamplePair(t, fam)
		drop.mu.Lock()
		drop.arm = true
		// Drop the first five Pings so those losses time out before the
		// sample reaches 91. A late drop can still be in flight when the
		// completed count first hits 91.
		drop.drop = map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true}
		drop.mu.Unlock()
		driveCompleted(t, clock, client, 91)
		st := client.Stats()
		if st.Completed != 91 || st.LossRatio < 0.05 {
			t.Fatalf("completed %d loss %v, want 91 completions and loss >= 0.05", st.Completed, st.LossRatio)
		}
		if st.Quality == QualityDown || st.Quality == QualityMajorLoss {
			t.Fatalf("quality %d after 5/91, want usable (capped at DEGRADED)", st.Quality)
		}
		if st.Quality != QualityDegraded {
			t.Fatalf("quality %d after 5/91, want DEGRADED", st.Quality)
		}
		sentBefore := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		advanceClock(t, clock, time.Second)
		sentAfter := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		if sentAfter < sentBefore+8 {
			t.Fatalf("pings sent %.0f -> %.0f in 1s, want the usable 10/s rate", sentBefore, sentAfter)
		}
	})
}

// TestMinSampleHundredthDown checks that the 100th completion applies the
// normal bands. Five losses in 100 is 5%, so quality becomes DOWN.
// The ping rate stays at the usable 10/s until 1000 pings have completed.
func TestMinSampleHundredthDown(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, _, clock, drop, reg := openMinSamplePair(t, fam)
		drop.mu.Lock()
		drop.arm = true
		drop.drop = map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true}
		drop.mu.Unlock()
		driveCompleted(t, clock, client, 99)
		if q := client.Stats().Quality; q == QualityDown || q == QualityMajorLoss {
			t.Fatalf("quality %d at 99 completions, want the min-sample cap", q)
		}
		driveCompleted(t, clock, client, 100)
		st := client.Stats()
		if st.Completed != 100 || st.Quality != QualityDown {
			t.Fatalf("completed %d quality %d loss %v, want 100 completions and DOWN", st.Completed, st.Quality, st.LossRatio)
		}
		sentBefore := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		advanceClock(t, clock, time.Second)
		sentAfter := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		if sentAfter < sentBefore+8 {
			t.Fatalf("pings sent %.0f -> %.0f in 1s, want the usable 10/s rate until the window is full", sentBefore, sentAfter)
		}
	})
}

// TestReconnectResetsWindowAndMinSample checks that lifecycle Down then
// Up clears the loss window and the 100-ping minimum. Abandoned in-flight
// pings must also release their limiter slots.
func TestReconnectResetsWindowAndMinSample(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, server, clock, drop, reg := openMinSamplePair(t, fam)
		driveCompleted(t, clock, client, 40)
		before := client.Stats().Completed
		if before < 40 {
			t.Fatalf("completed %d before reconnect, want at least 40", before)
		}

		drop.mu.Lock()
		drop.arm = true
		drop.dropN = 1000
		drop.mu.Unlock()
		down := false
		for i := 0; i < 400; i++ {
			advanceClock(t, clock, 50*time.Millisecond)
			if client.State() != StateUp {
				down = true
				break
			}
		}
		if !down {
			t.Fatalf("path stayed state %d under full loss", client.State())
		}

		drop.mu.Lock()
		drop.dropN = 0
		drop.drop = map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true}
		drop.ordinal = 0
		drop.arm = true
		drop.mu.Unlock()

		up := false
		for i := 0; i < 800; i++ {
			advanceClock(t, clock, 50*time.Millisecond)
			if client.State() == StateUp && server.State() == StateUp {
				up = true
				break
			}
		}
		if !up {
			t.Fatalf("path did not return Up, client %d server %d", client.State(), server.State())
		}
		if got := client.Stats().Completed; got >= before {
			t.Fatalf("loss window did not reset on reconnect: completed %d -> %d", before, got)
		}
		driveCompleted(t, clock, client, 91)
		st := client.Stats()
		if st.Completed != 91 {
			t.Fatalf("completed %d after reconnect, want 91 in the new sample", st.Completed)
		}
		if st.Quality == QualityDown || st.Quality == QualityMajorLoss {
			t.Fatalf("quality %d after reconnect 5/91, want min-sample cap", st.Quality)
		}
		if client.Stats().InFlight > client.Stats().InFlightCap {
			t.Fatalf("in flight %d exceeds cap %d", client.Stats().InFlight, client.Stats().InFlightCap)
		}
		sentBefore := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		advanceClock(t, clock, time.Second)
		sentAfter := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		if sentAfter < sentBefore+8 {
			t.Fatalf("pings stopped or slowed after reconnect: sent %.0f -> %.0f in_flight=%d",
				sentBefore, sentAfter, client.Stats().InFlight)
		}
	})
}

func openMinSamplePair(t *testing.T, fam family.Family) (*Path, *Path, *fakeclock.Fake, *dropSeq, *metrics.Registry) {
	t.Helper()
	requireFamily(t, fam)
	pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pair.Close() })
	clock := fakeclock.New(time.Unix(0, 0).UTC())
	drop := &dropSeq{Transport: pair.A, drop: map[int]bool{}}
	reg := metrics.New()
	client, err := Open(Options{
		Name: "client", ID: 1, Family: string(fam), Registry: reg, Transport: drop, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.20.1-test",
		Clock: clock, HelloTimeout: time.Second, Reconnect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	server, err := Open(Options{
		Name: "server", ID: 1, Family: string(fam), Registry: metrics.New(), Transport: pair.B, Session: 2,
		SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.20.1-test",
		Clock: clock, HelloTimeout: time.Second, Reconnect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	waitState(t, client, StateUp)
	waitState(t, server, StateUp)
	return client, server, clock, drop, reg
}

func driveCompleted(t *testing.T, clock *fakeclock.Fake, p *Path, want int) {
	t.Helper()
	for i := 0; i < 8000; i++ {
		if p.Stats().Completed >= want {
			return
		}
		advanceClock(t, clock, 50*time.Millisecond)
	}
	t.Fatalf("completed %d, want %d", p.Stats().Completed, want)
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
