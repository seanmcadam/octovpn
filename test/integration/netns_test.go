// SPDX-License-Identifier: GPL-2.0-only

//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/netns"
)

func TestMain(m *testing.M) { family.Main(m) }

type bins struct {
	daemon string
	peer   string
}

func TestNetnsBaseline(t *testing.T) {
	requireNetns(t)
	b := buildBins(t)
	cases := []struct {
		name string
		mode netns.Mode
		fam  family.Family
	}{
		{"dual", netns.Dual, family.IPv4},
		{"dual", netns.Dual, family.IPv6},
		{"v4only", netns.V4, family.IPv4},
		{"v6only", netns.V6, family.IPv6},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name+"/"+string(tc.fam), func(t *testing.T) {
			runBaseline(t, b, tc.mode, tc.fam, false)
		})
	}
	family.Dual(t, func(t *testing.T, fam family.Family) {
		runBaseline(t, b, netns.Dual, fam, true)
	})
}

func TestNetnsDelay(t *testing.T) {
	requireNetns(t)
	b := buildBins(t)
	family.Dual(t, func(t *testing.T, fam family.Family) {
		pair := mustPair(t, netns.Dual)
		env := startPair(t, b, pair, fam, false, 10, 0)
		defer env.stop()
		waitPathUp(t, env.clientMetrics, env.client)
		if err := pair.Delay(80); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(8 * time.Second)
		var rtt float64
		for time.Now().Before(deadline) {
			snap := readSnap(t, env.clientMetrics, env.client)
			rtt = series(t, snap, "path_rtt_seconds", metrics.Labels{"path": "wan", "family": string(fam)})
			if rtt >= 0.060 && rtt <= 0.150 {
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
		t.Fatalf("path_rtt_seconds = %v, want [0.060, 0.150]", rtt)
	})
}

func TestNetnsLossDown(t *testing.T) {
	requireNetns(t)
	b := buildBins(t)
	family.Dual(t, func(t *testing.T, fam family.Family) {
		runLossBand(t, b, fam, 10, 4, 0.050, 1.01, true)
	})
}

func TestNetnsLossMajor(t *testing.T) {
	requireNetns(t)
	b := buildBins(t)
	family.Dual(t, func(t *testing.T, fam family.Family) {
		runLossBand(t, b, fam, 3, 3, 0.020, 0.050, false)
	})
}

func TestNetnsLossRestore(t *testing.T) {
	requireNetns(t)
	b := buildBins(t)
	family.Dual(t, func(t *testing.T, fam family.Family) {
		pair := mustPair(t, netns.Dual)
		env := startPair(t, b, pair, fam, false, 10, 0)
		defer env.stop()
		waitPathUp(t, env.clientMetrics, env.client)
		if err := pair.Loss(100); err != nil {
			t.Fatal(err)
		}
		waitState(t, env.clientMetrics, env.client, 0, 20*time.Second)
		if err := pair.ClearNetem(); err != nil {
			t.Fatal(err)
		}
		waitState(t, env.clientMetrics, env.client, 3, 40*time.Second)
	})
}

func runLossBand(t *testing.T, b bins, fam family.Family, loss, wantQuality int, minRatio, maxRatio float64, restore bool) {
	t.Helper()
	pair := mustPair(t, netns.Dual)
	env := startPair(t, b, pair, fam, false, 10, 0)
	defer env.stop()
	waitPathUp(t, env.clientMetrics, env.client)
	if err := pair.Loss(float64(loss)); err != nil {
		t.Fatal(err)
	}
	// Quality DOWN drops the ping rate to 1 per 5 s, so the 1000-ping
	// window cannot fill in 100 s. MAJOR_LOSS keeps the path Up. DOWN-band
	// settle may see lifecycle Down and reconnect; quality DOWN is then
	// the pass condition. Wait at least 100 s, then keep sampling until
	// the spec band matches.
	start := time.Now()
	deadline := start.Add(180 * time.Second)
	var quality, ratio, state float64
	requireUp := wantQuality != 4
	sawDown := false
	for time.Now().Before(deadline) {
		snap := readSnap(t, env.clientMetrics, env.client)
		quality = series(t, snap, "path_quality", metrics.Labels{"path": "wan"})
		ratio = series(t, snap, "path_loss_ratio", metrics.Labels{"path": "wan", "family": string(fam)})
		state = series(t, snap, "path_state", metrics.Labels{"path": "wan"})
		if state != 3 {
			sawDown = true
		}
		if requireUp && state != 3 {
			t.Fatalf("path_state=%v during loss settle, want Up; %s", state, lossSnap(t, snap, fam))
		}
		if time.Since(start) >= 100*time.Second && lossBandReady(wantQuality, quality, ratio, state, minRatio, maxRatio) {
			// MAJOR_LOSS keeps the 20/s ping rate, so the window fills.
			// A short sample can enter quality DOWN and ping at 1 per 5 s,
			// then return to MAJOR_LOSS before 1000 pings have been sent.
			// Keep sampling until the window is full or the deadline expires.
			// Quality DOWN drops to 1 ping per 5 s, so that band cannot
			// require 1000 completed pings inside the settle window.
			// A full window reports k/1000. A short window such as 5/91 does not.
			if wantQuality == 3 {
				sent := series(t, snap, "path_pings_sent_total", metrics.Labels{"path": "wan", "family": string(fam)})
				scaled := ratio * 1000
				nearest := float64(int(scaled + 0.5))
				diff := scaled - nearest
				if sent < 1000 || diff > 0.02 || diff < -0.02 {
					time.Sleep(time.Second)
					continue
				}
			}
			if restore {
				restoreLossDown(t, pair, env, fam, sawDown)
			}
			return
		}
		time.Sleep(time.Second)
	}
	snap := readSnap(t, env.clientMetrics, env.client)
	t.Fatalf("path_state=%v path_quality=%v path_loss_ratio=%v, want quality %d ratio [%v, %v]; %s",
		state, quality, ratio, wantQuality, minRatio, maxRatio, lossSnap(t, snap, fam))
}

func restoreLossDown(t *testing.T, pair *netns.Pair, env *session, fam family.Family, sawDown bool) {
	t.Helper()
	if err := pair.ClearNetem(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(40 * time.Second)
	var state, quality float64
	for time.Now().Before(deadline) {
		snap := readSnap(t, env.clientMetrics, env.client)
		state = series(t, snap, "path_state", metrics.Labels{"path": "wan"})
		quality = series(t, snap, "path_quality", metrics.Labels{"path": "wan"})
		if state == 3 && (!sawDown || quality == 0) {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	snap := readSnap(t, env.clientMetrics, env.client)
	t.Fatalf("after restore path_state=%v path_quality=%v saw_down=%v; %s", state, quality, sawDown, lossSnap(t, snap, fam))
}

func lossSnap(t *testing.T, snap metrics.Snapshot, fam family.Family) string {
	t.Helper()
	labels := metrics.Labels{"path": "wan", "family": string(fam)}
	plain := metrics.Labels{"path": "wan"}
	return fmt.Sprintf("pings_sent=%v pings_lost=%v loss_ratio=%v quality=%v state=%v inflight=%v reconnects=%v fallbacks=%v",
		seriesOrNeg(snap, "path_pings_sent_total", labels),
		seriesOrNeg(snap, "path_pings_lost_total", labels),
		seriesOrNeg(snap, "path_loss_ratio", labels),
		seriesOrNeg(snap, "path_quality", plain),
		seriesOrNeg(snap, "path_state", plain),
		seriesOrNeg(snap, "path_inflight", plain),
		seriesOrNeg(snap, "underlay_reconnects_total", labels),
		seriesOrNeg(snap, "path_fallbacks_total", labels),
	)
}

func seriesOrNeg(snap metrics.Snapshot, name string, labels metrics.Labels) float64 {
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

func lossBandReady(wantQuality int, quality, ratio, state, minRatio, maxRatio float64) bool {
	if quality != float64(wantQuality) {
		return false
	}
	if wantQuality == 4 && state != 3 {
		return true
	}
	return ratio >= minRatio && ratio <= maxRatio
}

func runBaseline(t *testing.T, b bins, mode netns.Mode, fam family.Family, peer bool) {
	t.Helper()
	pair := mustPair(t, mode)
	env := startPair(t, b, pair, fam, peer, 2000, 10000)
	defer env.stop()
	waitSnap(t, env.clientMetrics, env.client, 90*time.Second, func(snap metrics.Snapshot) bool {
		got, ok := lookup(snap, "gen_received_total", metrics.Labels{"endpoint": "gen0"})
		return ok && got >= 10000
	})
	snap := readSnap(t, env.clientMetrics, env.client)
	sent := series(t, snap, "gen_sent_total", metrics.Labels{"endpoint": "gen0"})
	recv := series(t, snap, "gen_received_total", metrics.Labels{"endpoint": "gen0"})
	if sent != 10000 || recv != 10000 {
		t.Fatalf("generator sent %v received %v", sent, recv)
	}
	env.stop()
	final := loadSnap(t, env.clientMetrics)
	if series(t, final, "gen_received_total", metrics.Labels{"endpoint": "gen0"}) != 10000 {
		t.Fatal("shutdown snapshot lost generator replies")
	}
	routed := series(t, final, "site_packets_routed_total", metrics.Labels{"site": "peer"})
	if routed < 10000 {
		t.Fatalf("site_packets_routed_total = %v", routed)
	}
	if !peer {
		serverSnap := loadSnap(t, env.serverMetrics)
		if series(t, serverSnap, "site_packets_routed_total", metrics.Labels{"site": "peer"}) < 10000 {
			t.Fatal("server snapshot counters do not match")
		}
	}
}

type session struct {
	client, server *proc
	clientMetrics  string
	serverMetrics  string
	pair           *netns.Pair
}

func startPair(t *testing.T, b bins, pair *netns.Pair, fam family.Family, peer bool, rate, count int) *session {
	t.Helper()
	dir := t.TempDir()
	port := 41000 + int(time.Now().UnixNano()%1000)
	listen := pair.ListenAddr(string(fam), port)
	clientCfg := filepath.Join(dir, "client.json")
	serverCfg := filepath.Join(dir, "server.json")
	clientMetrics := filepath.Join(dir, "client-metrics.json")
	serverMetrics := filepath.Join(dir, "server-metrics.json")
	writeJSON(t, clientCfg, daemonConfig(dir, "client", 100, 200, "client", "", listen, "generator", fam, rate, count))
	env := &session{clientMetrics: clientMetrics, serverMetrics: serverMetrics, pair: pair}
	if peer {
		env.server = startNS(t, pair.ServerNS, b.peer, "--mode", "loop", "--listen", listen, "--site-id", "200", "--peer-site-id", "100", "--state-dir", filepath.Join(dir, "peer-state"), "--metrics", serverMetrics, "--log-level", "ERR")
	} else {
		writeJSON(t, serverCfg, daemonConfig(dir, "server", 200, 100, "server", listen, "", "loop", fam, 0, 0))
		env.server = startNS(t, pair.ServerNS, b.daemon, "run", "-config", serverCfg, "-metrics", serverMetrics, "-log-level", "ERR")
	}
	env.client = startNS(t, pair.ClientNS, b.daemon, "run", "-config", clientCfg, "-metrics", clientMetrics, "-log-level", "ERR")
	return env
}

func (s *session) stop() {
	if s == nil {
		return
	}
	if s.client != nil {
		s.client.stop()
		s.client = nil
	}
	if s.server != nil {
		s.server.stop()
		s.server = nil
	}
}

func requireNetns(t *testing.T) {
	t.Helper()
	if err := netns.Check(); err != nil {
		if netns.Required() {
			t.Fatal(err)
		}
		t.Skip(err)
	}
}

func mustPair(t *testing.T, mode netns.Mode) *netns.Pair {
	t.Helper()
	pair, err := netns.Create(mode)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		client, server := pair.ClientNS, pair.ServerNS
		_ = pair.Close()
		if netns.Exists(client) || netns.Exists(server) {
			t.Errorf("leaked namespaces %s %s", client, server)
		}
	})
	return pair
}

func buildBins(t *testing.T) bins {
	t.Helper()
	dir := t.TempDir()
	daemon := filepath.Join(dir, "octovpn")
	peer := filepath.Join(dir, "octovpn-peer")
	root := moduleRoot(t)
	build := exec.Command("go", "build", "-o", daemon, "./cmd/octovpn")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build daemon: %v\n%s", err, out)
	}
	build = exec.Command("go", "build", "-o", peer, "./cmd/octovpn-peer")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build peer: %v\n%s", err, out)
	}
	return bins{daemon: daemon, peer: peer}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

type proc struct{ cmd *exec.Cmd }

func startNS(t *testing.T, ns, bin string, args ...string) *proc {
	t.Helper()
	argv := netns.Command(ns, bin, args...)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(os.Environ(), "JOURNAL_STREAM=", "INVOCATION_ID=")
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	return &proc{cmd: cmd}
}

func (p *proc) stop() {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return
	}
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		_ = p.cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = p.cmd.Process.Kill()
		<-done
	}
}

func daemonConfig(dir, side string, local, remote int, role, listen, remoteAddr, typ string, fam family.Family, rate, count int) map[string]any {
	ep := map[string]any{"name": typ + "0", "type": typ}
	if typ == "generator" {
		ep["name"] = "gen0"
		ep["packet_size"] = 128
		ep["rate_pps"] = rate
		ep["count"] = count
		ep["family"] = string(fam)
	}
	if typ == "loop" {
		ep["name"] = "loop0"
	}
	path := map[string]any{"name": "wan", "role": role, "underlay": "udp"}
	if listen != "" {
		path["listen"] = listen
	}
	if remoteAddr != "" {
		path["remote"] = remoteAddr
	}
	return map[string]any{
		"site_id":   local,
		"state_dir": filepath.Join(dir, "state-"+side),
		"sites": []any{map[string]any{
			"name": "peer", "id": remote,
			"paths": []any{path}, "endpoints": []any{ep},
		}},
	}
}

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func waitPathUp(t *testing.T, metricsPath string, p *proc) {
	t.Helper()
	waitSnap(t, metricsPath, p, 20*time.Second, func(snap metrics.Snapshot) bool {
		got, ok := lookup(snap, "path_state", metrics.Labels{"path": "wan"})
		return ok && got == 3
	})
}

func waitState(t *testing.T, metricsPath string, p *proc, want float64, timeout time.Duration) {
	t.Helper()
	waitSnap(t, metricsPath, p, timeout, func(snap metrics.Snapshot) bool {
		got, ok := lookup(snap, "path_state", metrics.Labels{"path": "wan"})
		return ok && got == want
	})
}

func waitSnap(t *testing.T, metricsPath string, p *proc, timeout time.Duration, ok func(metrics.Snapshot) bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if snap, err := trySnap(metricsPath); err == nil && ok(snap) {
			return
		}
		if p != nil && p.cmd != nil && p.cmd.Process != nil {
			_ = p.cmd.Process.Signal(syscall.SIGUSR1)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if snap, err := trySnap(metricsPath); err == nil {
		t.Fatalf("timeout waiting for metrics in %s: recv=%v state=%v sent=%v selected=%v",
			metricsPath,
			mustLookup(snap, "gen_received_total", metrics.Labels{"endpoint": "gen0"}),
			mustLookup(snap, "path_state", metrics.Labels{"path": "wan"}),
			mustLookup(snap, "gen_sent_total", metrics.Labels{"endpoint": "gen0"}),
			mustLookup(snap, "sched_selected_paths", metrics.Labels{"site": "peer"}))
	}
	t.Fatalf("timeout waiting for metrics in %s", metricsPath)
}

func mustLookup(snap metrics.Snapshot, name string, labels metrics.Labels) any {
	got, ok := lookup(snap, name, labels)
	if !ok {
		return "missing"
	}
	return got
}

func readSnap(t *testing.T, path string, p *proc) metrics.Snapshot {
	t.Helper()
	if p != nil && p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Signal(syscall.SIGUSR1)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if snap, err := trySnap(path); err == nil {
			return snap
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("no snapshot %s", path)
	return metrics.Snapshot{}
}

func loadSnap(t *testing.T, path string) metrics.Snapshot {
	t.Helper()
	snap, err := trySnap(path)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func trySnap(path string) (metrics.Snapshot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return metrics.Snapshot{}, err
	}
	var payload struct {
		Series []metrics.Sample `json:"series"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return metrics.Snapshot{}, err
	}
	return metrics.Snapshot{Series: payload.Series}, nil
}

func series(t *testing.T, snap metrics.Snapshot, name string, labels metrics.Labels) float64 {
	t.Helper()
	got, ok := lookup(snap, name, labels)
	if !ok {
		t.Fatalf("missing series %s %v", name, labels)
	}
	return got
}

func lookup(snap metrics.Snapshot, name string, labels metrics.Labels) (float64, bool) {
	var sum float64
	found := false
	for _, sample := range snap.Series {
		if sample.Name != name {
			continue
		}
		if labelsMatch(sample.Labels, labels) {
			sum += sample.Value
			found = true
		}
	}
	return sum, found
}

func labelsMatch(got metrics.Labels, want metrics.Labels) bool {
	for k, v := range want {
		if got[k] != v {
			return false
		}
	}
	return true
}
