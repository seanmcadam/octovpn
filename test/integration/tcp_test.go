// SPDX-License-Identifier: GPL-2.0-only

//go:build integration

package integration

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/netns"
)

func TestNetnsTCPPath(t *testing.T) {
	requireNetns(t)
	b := buildBins(t)
	family.Dual(t, func(t *testing.T, fam family.Family) {
		pair := mustPair(t, netns.Dual)
		env := startTCPPair(t, b, pair, fam, "tcp", "")
		defer env.stop()
		waitPathUp(t, env.clientMetrics, env.client)
		waitSnap(t, env.clientMetrics, env.client, 10*time.Second, func(snap metrics.Snapshot) bool {
			got, ok := lookup(snap, "path_underlay_info", metrics.Labels{"path": "wan", "kind": "tcp"})
			return ok && got == 1
		})
	})
}

func TestNetnsUDPBlockedFallback(t *testing.T) {
	requireNetns(t)
	if _, err := exec.LookPath("nft"); err != nil {
		t.Fatal("nft is required for the UDP block test")
	}
	b := buildBins(t)
	family.Dual(t, func(t *testing.T, fam family.Family) {
		pair := mustPair(t, netns.Dual)
		env := startTCPPair(t, b, pair, fam, "udp", "tcp")
		defer env.stop()
		waitPathUp(t, env.clientMetrics, env.client)
		dropUDP(t, pair.ClientNS)
		dropUDP(t, pair.ServerNS)
		waitSnap(t, env.clientMetrics, env.client, 40*time.Second, func(snap metrics.Snapshot) bool {
			kind, ok := lookup(snap, "path_underlay_info", metrics.Labels{"path": "wan", "kind": "tcp"})
			state, sok := lookup(snap, "path_state", metrics.Labels{"path": "wan"})
			return ok && sok && kind == 1 && state == 3
		})
		allowUDP(t, pair.ClientNS)
		allowUDP(t, pair.ServerNS)
		waitSnap(t, env.clientMetrics, env.client, 150*time.Second, func(snap metrics.Snapshot) bool {
			kind, ok := lookup(snap, "path_underlay_info", metrics.Labels{"path": "wan", "kind": "udp"})
			state, sok := lookup(snap, "path_state", metrics.Labels{"path": "wan"})
			quality, qok := lookup(snap, "path_quality", metrics.Labels{"path": "wan"})
			return ok && sok && qok && kind == 1 && state == 3 && quality == 0
		})
	})
}

func startTCPPair(t *testing.T, b bins, pair *netns.Pair, fam family.Family, underlay, fallback string) *session {
	t.Helper()
	dir := t.TempDir()
	port := 42000 + int(time.Now().UnixNano()%1000)
	listen := pair.ListenAddr(string(fam), port)
	clientCfg := filepath.Join(dir, "client.json")
	serverCfg := filepath.Join(dir, "server.json")
	clientMetrics := filepath.Join(dir, "client-metrics.json")
	serverMetrics := filepath.Join(dir, "server-metrics.json")
	writeJSON(t, clientCfg, underlayConfig(dir, "client", 100, 200, "client", "", listen, fam, underlay, fallback))
	writeJSON(t, serverCfg, underlayConfig(dir, "server", 200, 100, "server", listen, "", fam, underlay, fallback))
	return &session{
		clientMetrics: clientMetrics,
		serverMetrics: serverMetrics,
		pair:          pair,
		server:        startNS(t, pair.ServerNS, b.daemon, "run", "-config", serverCfg, "-metrics", serverMetrics, "-log-level", "ERR"),
		client:        startNS(t, pair.ClientNS, b.daemon, "run", "-config", clientCfg, "-metrics", clientMetrics, "-log-level", "ERR"),
	}
}

func underlayConfig(dir, side string, local, remote int, role, listen, remoteAddr string, fam family.Family, underlay, fallback string) map[string]any {
	cfg := daemonConfig(dir, side, local, remote, role, listen, remoteAddr, "loop", fam, 0, 0)
	if role == "client" {
		cfg = daemonConfig(dir, side, local, remote, role, listen, remoteAddr, "generator", fam, 20, 0)
	}
	sites := cfg["sites"].([]any)
	site := sites[0].(map[string]any)
	path := site["paths"].([]any)[0].(map[string]any)
	path["underlay"] = underlay
	if fallback != "" {
		path["fallback"] = fallback
	}
	return cfg
}

func dropUDP(t *testing.T, ns string) {
	t.Helper()
	runNFT(t, ns, "add", "table", "inet", "ovpn")
	runNFT(t, ns, "add", "chain", "inet", "ovpn", "input", "{", "type", "filter", "hook", "input", "priority", "0", ";", "}")
	runNFT(t, ns, "add", "chain", "inet", "ovpn", "output", "{", "type", "filter", "hook", "output", "priority", "0", ";", "}")
	runNFT(t, ns, "add", "rule", "inet", "ovpn", "input", "meta", "l4proto", "udp", "drop")
	runNFT(t, ns, "add", "rule", "inet", "ovpn", "output", "meta", "l4proto", "udp", "drop")
}

func allowUDP(t *testing.T, ns string) {
	t.Helper()
	cmd := exec.Command("ip", "netns", "exec", ns, "nft", "delete", "table", "inet", "ovpn")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("allow udp: %v\n%s", err, out)
	}
}

func runNFT(t *testing.T, ns string, args ...string) {
	t.Helper()
	cmd := exec.Command("ip", append([]string{"netns", "exec", ns, "nft"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("nft %v: %v\n%s", args, err, out)
	}
}
