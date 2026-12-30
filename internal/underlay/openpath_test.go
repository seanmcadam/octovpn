// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"testing"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestOpenPathRejectsMixedRoleFields(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		if _, err := OpenPath(config.Path{Name: "wan", Role: "server", Listen: listenAddr(fam), Remote: remoteAddr(fam)}, Options{}); err == nil {
			t.Fatal("server with remote accepted")
		}
		if _, err := OpenPath(config.Path{Name: "wan", Role: "client", Listen: listenAddr(fam), Remote: remoteAddr(fam)}, Options{}); err == nil {
			t.Fatal("client with listen accepted")
		}
	})
}

func TestListenUDPMetricConflict(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		if _, err := reg.Gauge(MetricTxBytes, metrics.Labels{"path": "wan", "family": string(fam)}); err != nil {
			t.Fatal(err)
		}
		if _, err := ListenUDP(listenAddr(fam), Options{Path: "wan", Registry: reg}); err == nil {
			t.Fatal("listen with metric conflict accepted")
		}
	})
}
