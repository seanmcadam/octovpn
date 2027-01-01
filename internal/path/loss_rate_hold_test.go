// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

// TestShortDownWindowKeepsUsableRate checks that 13 losses in 221
// completed pings classify DOWN, while the ping rate stays 10/s and the
// window keeps filling.
func TestShortDownWindowKeepsUsableRate(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, _, clock, drop, reg := openMinSamplePair(t, fam)
		drop.mu.Lock()
		drop.arm = true
		for i := 1; i <= 13; i++ {
			drop.drop[i] = true
		}
		drop.mu.Unlock()
		driveCompleted(t, clock, client, 221)
		st := client.Stats()
		if st.Completed != 221 || st.Quality != QualityDown {
			t.Fatalf("completed %d quality %d loss %v, want 221 completions and DOWN", st.Completed, st.Quality, st.LossRatio)
		}
		if st.LossRatio < 0.05 {
			t.Fatalf("loss %v, want >= 0.05", st.LossRatio)
		}
		sentBefore := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		advanceClock(t, clock, time.Second)
		sentAfter := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		if sentAfter < sentBefore+8 {
			t.Fatalf("pings sent %.0f -> %.0f in 1s, want the usable 10/s rate", sentBefore, sentAfter)
		}
		driveCompleted(t, clock, client, 300)
		if got := client.Stats().Completed; got < 300 {
			t.Fatalf("completed %d, want the short DOWN window to keep filling", got)
		}
	})
}

// TestThreePercentDropFillsWindowAtMajorRate checks that a 3% deterministic
// ping drop fills the 1000-ping window at MAJOR_LOSS, after which the
// ping rate becomes 20/s.
func TestThreePercentDropFillsWindowAtMajorRate(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, _, clock, drop, reg := openMinSamplePair(t, fam)
		drop.mu.Lock()
		drop.arm = true
		drop.every = 33
		drop.mu.Unlock()
		driveCompleted(t, clock, client, 1000)
		st := client.Stats()
		if st.Completed < 1000 || st.Quality != QualityMajorLoss {
			t.Fatalf("completed %d quality %d loss %v, want a full MAJOR_LOSS window", st.Completed, st.Quality, st.LossRatio)
		}
		if st.LossRatio < 0.020 || st.LossRatio >= 0.050 {
			t.Fatalf("loss %v, want MAJOR_LOSS", st.LossRatio)
		}
		sentBefore := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		advanceClock(t, clock, time.Second)
		sentAfter := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		if sentAfter < sentBefore+16 {
			t.Fatalf("pings sent %.0f -> %.0f in 1s, want the MAJOR_LOSS rate of 20/s", sentBefore, sentAfter)
		}
	})
}

// TestFullDownWindowUsesSlowRate checks that a full window at or above
// 5% loss classifies DOWN and pings once every 5 s.
func TestFullDownWindowUsesSlowRate(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, _, clock, drop, reg := openMinSamplePair(t, fam)
		drop.mu.Lock()
		drop.arm = true
		drop.every = 10
		drop.mu.Unlock()
		driveCompleted(t, clock, client, 1000)
		st := client.Stats()
		if st.Completed < 1000 || st.Quality != QualityDown || st.LossRatio < 0.05 {
			t.Fatalf("completed %d quality %d loss %v, want a full DOWN window", st.Completed, st.Quality, st.LossRatio)
		}
		sentBefore := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		advanceClock(t, clock, time.Second)
		sentAfter := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		if sentAfter > sentBefore+1 {
			t.Fatalf("pings sent %.0f -> %.0f in 1s, want the DOWN rate of 1 every 5 s", sentBefore, sentAfter)
		}
	})
}

// TestReconnectResetsFullWindowRate checks that lifecycle Down then Up
// clears the completed count, so a path that was pinging once every 5 s
// returns to the usable 10/s rate.
func TestReconnectResetsFullWindowRate(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, server, clock, drop, reg := openMinSamplePair(t, fam)
		drop.mu.Lock()
		drop.arm = true
		drop.every = 10
		drop.mu.Unlock()
		driveCompleted(t, clock, client, 1000)
		if client.Stats().Quality != QualityDown {
			t.Fatalf("quality %d before reconnect, want DOWN", client.Stats().Quality)
		}

		drop.mu.Lock()
		drop.every = 0
		drop.dropN = 1000
		drop.mu.Unlock()
		down := false
		for i := 0; i < 80; i++ {
			advanceClock(t, clock, 5*time.Second)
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
		drop.every = 0
		drop.drop = map[int]bool{}
		drop.ordinal = 0
		drop.arm = false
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
		if got := client.Stats().Completed; got >= 1000 {
			t.Fatalf("completed %d after reconnect, want the window reset", got)
		}
		driveCompleted(t, clock, client, 20)
		sentBefore := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		advanceClock(t, clock, time.Second)
		sentAfter := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		if sentAfter < sentBefore+8 {
			t.Fatalf("pings sent %.0f -> %.0f in 1s after reconnect, want the usable 10/s rate", sentBefore, sentAfter)
		}
	})
}
