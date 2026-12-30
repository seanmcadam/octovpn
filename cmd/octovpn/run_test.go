// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
)

func TestCmdRunSnapshotReloadAndWatchdog(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "c.json")
	metricsPath := filepath.Join(dir, "metrics.json")
	if err := os.WriteFile(cfgPath, []byte("{\n  \"site_id\": 100,\n  \"log\": {\n    \"level\": \"INFO\"\n  }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	sock := filepath.Join(dir, "notify.sock")
	ln := listenNotify(t, sock)
	defer ln.Close()
	t.Setenv("NOTIFY_SOCKET", sock)
	t.Setenv("WATCHDOG_USEC", "200000")

	var stdout, stderr bytes.Buffer
	c := &cli{
		stdout: &stdout,
		stderr: &stderr,
		reg:    metrics.New(),
		level:  0,
		sigCh:  make(chan os.Signal, 4),
		ready:  make(chan struct{}),
	}
	if err := metrics.RegisterProcess(c.reg, version.String(), version.Commit, time.Now()); err != nil {
		t.Fatal(err)
	}
	done := make(chan int, 1)
	go func() {
		done <- c.cmdRun([]string{"-config", cfgPath, "-metrics", metricsPath, "-log-level", "ERR"})
	}()
	select {
	case <-c.ready:
	case code := <-done:
		t.Fatalf("run exited early: %d stderr %q", code, stderr.String())
	case <-time.After(5 * time.Second):
		t.Fatal("run did not become ready")
	}

	got := readNotify(t, ln, 2*time.Second)
	if got != "READY=1" && got != "WATCHDOG=1" {
		t.Fatalf("notify = %q", got)
	}
	deadline := time.Now().Add(2 * time.Second)
	sawWatchdog := got == "WATCHDOG=1"
	for !sawWatchdog && time.Now().Before(deadline) {
		msg := readNotify(t, ln, time.Second)
		if msg == "WATCHDOG=1" {
			sawWatchdog = true
		}
	}
	if !sawWatchdog {
		t.Fatal("watchdog ping missing")
	}

	c.sigCh <- syscall.SIGUSR1
	waitFile(t, metricsPath)
	assertSnapshot(t, metricsPath)

	if err := os.WriteFile(cfgPath, []byte("{\n  \"site_id\": 100,\n  \"log\": {\n    \"level\": \"DEBUG\"\n  }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c.sigCh <- syscall.SIGHUP
	time.Sleep(50 * time.Millisecond)

	c.sigCh <- syscall.SIGTERM
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit %d stderr %q", code, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not exit")
	}
	assertSnapshot(t, metricsPath)
}

func waitFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("missing %s", path)
}

func assertSnapshot(t *testing.T, path string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var snap struct {
		Version string `json:"version"`
		Series  []any  `json:"series"`
	}
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Version == "" || len(snap.Series) == 0 {
		t.Fatalf("snapshot = %#v", snap)
	}
}
