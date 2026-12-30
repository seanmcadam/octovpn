// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestMain(m *testing.M) { family.Main(m) }

func TestTwoProcessDaemonToDaemon(t *testing.T) {
	bins := buildBins(t)
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		for _, inner := range []string{"ipv4", "ipv6"} {
			inner := inner
			t.Run(inner, func(t *testing.T) {
				requireLoopback(t, underlay)
				runDaemonPair(t, bins, underlay, inner, "loop")
			})
		}
	})
}

func TestTwoProcessDaemonToPeer(t *testing.T) {
	bins := buildBins(t)
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		requireLoopback(t, underlay)
		runDaemonPeer(t, bins, underlay, string(underlay))
	})
}

func TestTwoProcessSinkCount(t *testing.T) {
	bins := buildBins(t)
	requireLoopback(t, family.IPv4)
	runDaemonPair(t, bins, family.IPv4, "ipv4", "sink")
}

type bins struct {
	daemon string
	peer   string
}

func buildBins(t *testing.T) bins {
	t.Helper()
	dir := t.TempDir()
	daemon := filepath.Join(dir, "octovpn")
	peer := filepath.Join(dir, "octovpn-peer")
	build := exec.Command("go", "build", "-o", daemon, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build daemon: %v\n%s", err, out)
	}
	build = exec.Command("go", "build", "-o", peer, "../octovpn-peer")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build peer: %v\n%s", err, out)
	}
	return bins{daemon: daemon, peer: peer}
}

func runDaemonPair(t *testing.T, b bins, underlay family.Family, inner, far string) {
	t.Helper()
	dir := t.TempDir()
	listen := freeListen(t, underlay)
	serverCfg := filepath.Join(dir, "server.json")
	clientCfg := filepath.Join(dir, "client.json")
	serverMetrics := filepath.Join(dir, "server-metrics.json")
	clientMetrics := filepath.Join(dir, "client-metrics.json")
	writeJSON(t, serverCfg, daemonConfig(dir, 200, 100, "server", listen, "", far, far+"0", "", 0, 0))
	writeJSON(t, clientCfg, daemonConfig(dir, 100, 200, "client", "", listen, "generator", "gen0", inner, 2000, 10000))

	server := startProc(t, b.daemon, "run", "-config", serverCfg, "-metrics", serverMetrics, "-log-level", "ERR")
	defer server.stop()
	client := startProc(t, b.daemon, "run", "-config", clientCfg, "-metrics", clientMetrics, "-log-level", "ERR")
	defer client.stop()

	if far == "loop" {
		waitSnap(t, clientMetrics, client, func(snap metrics.Snapshot) bool {
			return sumSeries(snap, "gen_received_total", "endpoint", "gen0") >= 10000
		})
		clientSnap := readSnap(t, clientMetrics, client)
		sent := sumSeries(clientSnap, "gen_sent_total", "endpoint", "gen0")
		recv := sumSeries(clientSnap, "gen_received_total", "endpoint", "gen0")
		if sent != 10000 || recv != 10000 {
			t.Fatalf("generator sent %v received %v", sent, recv)
		}
		rtt := seriesValue(clientSnap, "gen_rtt_seconds", metrics.Labels{"endpoint": "gen0"})
		if rtt <= 0 || rtt >= 0.050 {
			t.Fatalf("rtt %v", rtt)
		}
	} else {
		waitSnap(t, serverMetrics, server, func(snap metrics.Snapshot) bool {
			return seriesValue(snap, "sink_discarded_total", metrics.Labels{"endpoint": "sink0"}) >= 10000
		})
		serverSnap := readSnap(t, serverMetrics, server)
		if got := seriesValue(serverSnap, "sink_discarded_total", metrics.Labels{"endpoint": "sink0"}); got != 10000 {
			t.Fatalf("sink count %v", got)
		}
	}
	client.stop()
	server.stop()
	clientSnap := loadSnapFile(t, clientMetrics)
	if far == "loop" {
		if sumSeries(clientSnap, "gen_received_total", "endpoint", "gen0") != 10000 {
			t.Fatalf("shutdown snapshot received %v", sumSeries(clientSnap, "gen_received_total", "endpoint", "gen0"))
		}
		routed := seriesValue(clientSnap, "site_packets_routed_total", metrics.Labels{"site": "peer"})
		if routed < 10000 {
			t.Fatalf("routed %v", routed)
		}
	}
}

func runDaemonPeer(t *testing.T, b bins, underlay family.Family, inner string) {
	t.Helper()
	dir := t.TempDir()
	listen := freeListen(t, underlay)
	clientCfg := filepath.Join(dir, "client.json")
	clientMetrics := filepath.Join(dir, "client-metrics.json")
	peerMetrics := filepath.Join(dir, "peer-metrics.json")
	writeJSON(t, clientCfg, daemonConfig(dir, 100, 200, "client", "", listen, "generator", "gen0", inner, 2000, 10000))

	peer := startProc(t, b.peer, "--mode", "loop", "--listen", listen, "--site-id", "200", "--peer-site-id", "100", "--state-dir", filepath.Join(dir, "peer-state"), "--metrics", peerMetrics, "--log-level", "ERR")
	defer peer.stop()
	client := startProc(t, b.daemon, "run", "-config", clientCfg, "-metrics", clientMetrics, "-log-level", "ERR")
	defer client.stop()

	waitSnap(t, clientMetrics, client, func(snap metrics.Snapshot) bool {
		return sumSeries(snap, "gen_received_total", "endpoint", "gen0") >= 10000
	})
	snap := readSnap(t, clientMetrics, client)
	if sumSeries(snap, "gen_sent_total", "endpoint", "gen0") != 10000 || sumSeries(snap, "gen_received_total", "endpoint", "gen0") != 10000 {
		t.Fatalf("generator sent/received mismatch")
	}
	rtt := seriesValue(snap, "gen_rtt_seconds", metrics.Labels{"endpoint": "gen0"})
	if rtt <= 0 || rtt >= 0.050 {
		t.Fatalf("rtt %v", rtt)
	}
	client.stop()
	peer.stop()
	final := loadSnapFile(t, clientMetrics)
	if sumSeries(final, "gen_received_total", "endpoint", "gen0") != 10000 {
		t.Fatalf("shutdown received %v", sumSeries(final, "gen_received_total", "endpoint", "gen0"))
	}
}

type proc struct {
	cmd *exec.Cmd
}

func startProc(t *testing.T, bin string, args ...string) *proc {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), "JOURNAL_STREAM=", "INVOCATION_ID=")
	cmd.Dir = t.TempDir()
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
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
	p.cmd = nil
}

func daemonConfig(dir string, local, remote int, role, listen, remoteAddr, typ, name, fam string, rate, count int) map[string]any {
	ep := map[string]any{"name": name, "type": typ}
	if typ == "generator" {
		ep["packet_size"] = 128
		ep["rate_pps"] = rate
		ep["count"] = count
		ep["family"] = fam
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
		"state_dir": filepath.Join(dir, fmt.Sprintf("state-%d", local)),
		"sites": []any{map[string]any{
			"name":      "peer",
			"id":        remote,
			"paths":     []any{path},
			"endpoints": []any{ep},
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

func waitSnap(t *testing.T, metricsPath string, p *proc, ok func(metrics.Snapshot) bool) {
	t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	nextDump := time.Now()
	for time.Now().Before(deadline) {
		if snap, err := trySnap(metricsPath); err == nil && ok(snap) {
			return
		}
		if time.Now().After(nextDump) && p != nil && p.cmd != nil && p.cmd.Process != nil {
			_ = p.cmd.Process.Signal(syscall.SIGUSR1)
			nextDump = time.Now().Add(500 * time.Millisecond)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if snap, err := trySnap(metricsPath); err == nil {
		t.Fatalf("timeout waiting for metrics in %s: sent=%v recv=%v rtt=%v",
			metricsPath,
			sumSeries(snap, "gen_sent_total", "endpoint", "gen0"),
			sumSeries(snap, "gen_received_total", "endpoint", "gen0"),
			seriesValue(snap, "gen_rtt_seconds", metrics.Labels{"endpoint": "gen0"}))
	}
	t.Fatalf("timeout waiting for metrics in %s", metricsPath)
}

func readSnap(t *testing.T, path string, p *proc) metrics.Snapshot {
	t.Helper()
	_ = p.cmd.Process.Signal(syscall.SIGUSR1)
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

func loadSnapFile(t *testing.T, path string) metrics.Snapshot {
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

func sumSeries(snap metrics.Snapshot, name, label, value string) float64 {
	var n float64
	for _, s := range snap.Series {
		if s.Name == name && s.Labels[label] == value {
			n += s.Value
		}
	}
	return n
}

func seriesValue(snap metrics.Snapshot, name string, labels metrics.Labels) float64 {
	for _, s := range snap.Series {
		if s.Name != name {
			continue
		}
		match := true
		for k, v := range labels {
			if s.Labels[k] != v {
				match = false
				break
			}
		}
		if match {
			return s.Value
		}
	}
	return 0
}

func freeListen(t *testing.T, fam family.Family) string {
	t.Helper()
	network := "udp4"
	ip := net.ParseIP("127.0.0.1")
	if fam == family.IPv6 {
		network = "udp6"
		ip = net.ParseIP("::1")
	}
	c, err := net.ListenUDP(network, &net.UDPAddr{IP: ip, Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	addr := c.LocalAddr().String()
	_ = c.Close()
	return addr
}

func requireLoopback(t *testing.T, fam family.Family) {
	t.Helper()
	if _, err := net.ListenUDP(map[family.Family]string{family.IPv4: "udp4", family.IPv6: "udp6"}[fam], &net.UDPAddr{IP: net.ParseIP(map[family.Family]string{family.IPv4: "127.0.0.1", family.IPv6: "::1"}[fam]), Port: 0}); err != nil {
		t.Skipf("runner lacks %s loopback", fam)
	}
}
