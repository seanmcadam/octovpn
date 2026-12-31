// SPDX-License-Identifier: GPL-2.0-only

package site

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

type metricsRegistry struct {
	Protocol string         `json:"protocol"`
	Entries  []metricsEntry `json:"entries"`
}

type metricsEntry struct {
	Name   string   `json:"name"`
	Type   string   `json:"type"`
	Labels []string `json:"labels"`
}

func TestEmittedMetricLabelsMatchRegistry(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "registry", "metrics.json"))
	if err != nil {
		t.Fatal(err)
	}
	var regDoc metricsRegistry
	if err := json.Unmarshal(raw, &regDoc); err != nil {
		t.Fatal(err)
	}
	if regDoc.Protocol != msgcode.ProtocolTag {
		t.Fatalf("metrics registry protocol %q, pin %q", regDoc.Protocol, msgcode.ProtocolTag)
	}
	want := map[string]metricsEntry{}
	for _, entry := range regDoc.Entries {
		want[entry.Name] = entry
	}

	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		listen := freeUDP(t, fam)
		serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
		clientCfg := siteConfig(100, 200, "client", "", listen, "generator", "gen0", string(fam), 200, 5)
		server, client := openPair(t, serverCfg, clientCfg)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go server.rt.Run(ctx)
		go client.rt.Run(ctx)
		waitCounter(t, ctx, client.reg, "gen_received_total", "gen0", 5)
		checkSnapshotLabels(t, client.reg.Snapshot(), want)
		checkSnapshotLabels(t, server.reg.Snapshot(), want)
	})
}

func checkSnapshotLabels(t *testing.T, snap metrics.Snapshot, want map[string]metricsEntry) {
	t.Helper()
	seen := map[string]bool{}
	for _, sample := range snap.Series {
		entry, ok := want[sample.Name]
		if !ok {
			continue
		}
		seen[sample.Name] = true
		if sample.Type != entry.Type {
			t.Errorf("%s type %q, registry %q", sample.Name, sample.Type, entry.Type)
		}
		got := labelKeys(sample.Labels)
		exp := append([]string(nil), entry.Labels...)
		sort.Strings(exp)
		if !sameStrings(got, exp) {
			t.Errorf("%s labels %v, registry %v", sample.Name, got, exp)
		}
	}
	for _, name := range []string{
		"dedup_accepted_total",
		"dedup_duplicates_total",
		"sched_wasted_copies_total",
		"sched_failovers_total",
		"sched_shortfall_total",
		"sched_reselect_total",
		"sched_selected_paths",
		"site_packets_routed_total",
		"path_quality",
		"path_quality_changes_total",
		"site_state",
		"path_loss_ratio",
		"path_tx_mtu_bytes",
		"path_rx_mtu_bytes",
		"path_tx_payload_mtu_bytes",
		"path_rx_payload_mtu_bytes",
		"path_mtu_state",
		"path_mtu_probes_sent_total",
		"path_mtu_probes_acked_total",
		"path_mtu_changes_total",
	} {
		if !seen[name] {
			t.Errorf("missing emitted series %s", name)
		}
	}
}

func labelKeys(labels metrics.Labels) []string {
	out := make([]string, 0, len(labels))
	for key := range labels {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
