// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

// TestThreePercentLossKeepsSending checks that 3% deterministic ping loss
// for 180 s keeps the sender at the usable or major rate. The path must
// stay Up, send at least 1500 pings, and fill the 1000-ping window.
func TestThreePercentLossKeepsSending(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, server, clock, drop, reg := openMinSamplePair(t, fam)
		drop.mu.Lock()
		drop.arm = true
		drop.every = 33
		drop.mu.Unlock()

		down := false
		deadline := clock.Now().Add(180 * time.Second)
		for clock.Now().Before(deadline) {
			advanceClock(t, clock, 50*time.Millisecond)
			if client.State() != StateUp || server.State() != StateUp {
				down = true
				break
			}
		}
		st := client.Stats()
		sent := metricValue(reg, MetricPingsSent, metrics.Labels{"path": "client", "family": string(fam)})
		lost := metricValue(reg, MetricPingsLost, metrics.Labels{"path": "client", "family": string(fam)})
		rej := metricValue(reg, MetricLimiterRej, metrics.Labels{"path": "client"})
		if down || client.State() != StateUp {
			t.Fatalf("lifecycle left Up: client %d server %d sent %.0f completed %d lost %.0f inflight %d quality %d rejects %.0f",
				client.State(), server.State(), sent, st.Completed, lost, st.InFlight, st.Quality, rej)
		}
		if sent < 1500 || st.Completed < 1000 {
			t.Fatalf("ping sender stalled: sent %.0f completed %d lost %.0f inflight %d/%d quality %d loss %v rejects %.0f state %d",
				sent, st.Completed, lost, st.InFlight, st.InFlightCap, st.Quality, st.LossRatio, rej, client.State())
		}
	})
}
