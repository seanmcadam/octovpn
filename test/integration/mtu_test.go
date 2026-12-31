// SPDX-License-Identifier: GPL-2.0-only

//go:build integration

package integration

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/netns"
)

func TestMTUDiscover1280(t *testing.T) {
	requireNetns(t)
	b := buildBins(t)
	cases := []struct {
		name string
		mode netns.Mode
		fam  family.Family
		want float64
	}{
		{"dual", netns.Dual, family.IPv4, 1252},
		{"dual", netns.Dual, family.IPv6, 1232},
		{"v4only", netns.V4, family.IPv4, 1252},
		{"v6only", netns.V6, family.IPv6, 1232},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name+"/"+string(tc.fam), func(t *testing.T) {
			pair := mustPair(t, tc.mode)
			if err := pair.SetMTU(1280); err != nil {
				t.Fatal(err)
			}
			env := startPair(t, b, pair, tc.fam, false, 10, 0)
			defer env.stop()
			waitMTU(t, env, tc.fam, tc.want)
		})
	}
}

func TestMTUPayloadFamilyGap(t *testing.T) {
	requireNetns(t)
	b := buildBins(t)
	pair := mustPair(t, netns.Dual)
	if err := pair.SetMTU(1280); err != nil {
		t.Fatal(err)
	}
	v4 := startPair(t, b, pair, family.IPv4, false, 10, 0)
	defer v4.stop()
	waitMTU(t, v4, family.IPv4, 1252)
	v4snap := readSnap(t, v4.clientMetrics, v4.client)
	v4pay := series(t, v4snap, "path_tx_payload_mtu_bytes", metrics.Labels{"path": "wan", "family": "ipv4"})
	v4.stop()

	pair6 := mustPair(t, netns.Dual)
	if err := pair6.SetMTU(1280); err != nil {
		t.Fatal(err)
	}
	v6 := startPair(t, b, pair6, family.IPv6, false, 10, 0)
	defer v6.stop()
	waitMTU(t, v6, family.IPv6, 1232)
	v6snap := readSnap(t, v6.clientMetrics, v6.client)
	v6pay := series(t, v6snap, "path_tx_payload_mtu_bytes", metrics.Labels{"path": "wan", "family": "ipv6"})
	if v4pay-v6pay != 20 {
		t.Fatalf("payload mtu ipv4 %v ipv6 %v, want gap 20", v4pay, v6pay)
	}
}

func TestMTULowerMidRun(t *testing.T) {
	requireNetns(t)
	b := buildBins(t)
	cases := []struct {
		name string
		mode netns.Mode
		fam  family.Family
		want float64
	}{
		{"dual", netns.Dual, family.IPv4, 1252},
		{"dual", netns.Dual, family.IPv6, 1232},
		{"v4only", netns.V4, family.IPv4, 1252},
		{"v6only", netns.V6, family.IPv6, 1232},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name+"/"+string(tc.fam), func(t *testing.T) {
			pair := mustPair(t, tc.mode)
			env := startPair(t, b, pair, tc.fam, false, 20, 0)
			defer env.stop()
			waitPathUp(t, env.clientMetrics, env.client)
			waitSnap(t, env.clientMetrics, env.client, 20*time.Second, func(snap metrics.Snapshot) bool {
				got, ok := lookup(snap, "path_tx_mtu_bytes", metrics.Labels{"path": "wan", "family": string(tc.fam)})
				return ok && got > tc.want
			})
			if err := pair.SetMTU(1280); err != nil {
				t.Fatal(err)
			}
			// Heartbeat is 30 s and three misses re-probe. Allow one full
			// heartbeat cycle plus the search.
			waitSnap(t, env.clientMetrics, env.client, 120*time.Second, func(snap metrics.Snapshot) bool {
				got, ok := lookup(snap, "path_tx_mtu_bytes", metrics.Labels{"path": "wan", "family": string(tc.fam)})
				return ok && got == tc.want
			})
		})
	}
}

func waitMTU(t *testing.T, env *session, fam family.Family, want float64) {
	t.Helper()
	waitSnap(t, env.clientMetrics, env.client, 30*time.Second, func(snap metrics.Snapshot) bool {
		got, ok := lookup(snap, "path_tx_mtu_bytes", metrics.Labels{"path": "wan", "family": string(fam)})
		state, sok := lookup(snap, "path_state", metrics.Labels{"path": "wan"})
		return ok && sok && got == want && state == 3
	})
}
