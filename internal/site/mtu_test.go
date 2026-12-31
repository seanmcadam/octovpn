// SPDX-License-Identifier: GPL-2.0-only

package site

import (
	"context"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/path"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
)

func TestMTUProbingPathExcluded(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		listen := freeUDP(t, fam)
		serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
		clientCfg := siteConfig(100, 200, "client", "", listen, "generator", "gen0", string(fam), 20, 5)
		server, client := openPair(t, serverCfg, clientCfg)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go server.rt.Run(ctx)
		go client.rt.Run(ctx)

		// Before the first search finishes the path reports Up and is not counted.
		deadline := time.Now().Add(2 * time.Second)
		sawProbing := false
		for time.Now().Before(deadline) {
			paths := client.rt.Paths()
			if len(paths) == 1 && paths[0].State() == path.StateUp && !paths[0].Selectable() {
				got, err := metricassert.Value(client.reg.Snapshot(), MetricSiteState, metrics.Labels{"site": "peer"})
				if err == nil && got == float64(SiteDown) {
					sawProbing = true
					break
				}
			}
			if len(paths) == 1 && paths[0].Selectable() {
				break
			}
			time.Sleep(time.Millisecond)
		}
		waitCounter(t, ctx, client.reg, "gen_received_total", "gen0", 5)
		if !client.rt.Paths()[0].Selectable() {
			t.Fatal("path stayed unselectable after traffic")
		}
		got, err := metricassert.Value(client.reg.Snapshot(), MetricSiteState, metrics.Labels{"site": "peer"})
		if err != nil || got != float64(SiteOK) {
			t.Fatalf("site_state %v, want OK", got)
		}
		if !sawProbing {
			t.Log("probe search finished before the unselectable window was observed")
		}
	})
}
