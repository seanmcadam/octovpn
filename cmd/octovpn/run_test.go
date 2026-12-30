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

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
)

func jsonString(s string) string {
	raw, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func TestCmdRunSnapshotReloadAndWatchdog(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "c.json")
	metricsPath := filepath.Join(dir, "metrics.json")
	stateDir := filepath.Join(dir, "state")
	if err := os.WriteFile(cfgPath, []byte("{\n  \"site_id\": 100,\n  \"state_dir\": "+jsonString(stateDir)+",\n  \"log\": {\n    \"level\": \"INFO\"\n  }\n}\n"), 0o644); err != nil {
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

	if err := os.WriteFile(cfgPath, []byte("{\n  \"site_id\": 100,\n  \"state_dir\": "+jsonString(stateDir)+",\n  \"log\": {\n    \"level\": \"DEBUG\"\n  }\n}\n"), 0o644); err != nil {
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

func TestCmdRunRejectsBadInput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	c := &cli{stdout: &stdout, stderr: &stderr, reg: metrics.New(), sigCh: make(chan os.Signal, 16), ready: make(chan struct{})}
	if err := metrics.RegisterProcess(c.reg, version.String(), version.Commit, time.Now()); err != nil {
		t.Fatal(err)
	}
	if code := c.cmdRun([]string{"-nope"}); code != 2 {
		t.Fatalf("flag exit %d", code)
	}
	if code := c.cmdRun([]string{"-config", filepath.Join(t.TempDir(), "missing.json")}); code != 1 {
		t.Fatalf("missing config exit %d", code)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := c.cmdRun([]string{"-config", path, "-log-level", "NOPE"}); code != 2 {
		t.Fatalf("level exit %d", code)
	}
}

func TestReloadWithoutConfigAndHooks(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	var stdout, stderr bytes.Buffer
	c := &cli{stdout: &stdout, stderr: &stderr, reg: metrics.New(), level: 0}
	if err := metrics.RegisterProcess(c.reg, version.String(), version.Commit, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := c.loadConfig(""); err != nil {
		t.Fatal(err)
	}
	if err := c.setupLog(""); err != nil {
		t.Fatal(err)
	}
	c.reload()

	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100,\n  \"api\": {\n    \"allow\": [],\n    \"tls\": {\n      \"cert_file\": \"cert.pem\",\n      \"key_file\": \"key.pem\"\n    }\n  }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := c.loadConfig(path); err != nil {
		t.Fatal(err)
	}
	c.hooks = configHooks(t)
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100,\n  \"api\": {\n    \"allow\": [\"192.0.2.0/24\"],\n    \"tls\": {\n      \"cert_file\": \"cert2.pem\",\n      \"key_file\": \"key2.pem\"\n    }\n  }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c.reload()
}

func configHooks(t *testing.T) config.Hooks {
	t.Helper()
	return config.Hooks{
		ReloadTLS: func(cert, key string) error {
			if cert == "" || key == "" {
				t.Fatalf("tls reload cert=%q key=%q", cert, key)
			}
			return nil
		},
		ReloadAllow: func(allow []string) error {
			if len(allow) != 1 {
				t.Fatalf("allow = %#v", allow)
			}
			return nil
		},
	}
}

func TestDebugDumpRedactsKey(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100,\n  \"api\": {\n    \"tls\": {\n      \"cert_file\": \"cert.pem\",\n      \"key_file\": \"secret.pem\"\n    }\n  }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"debug-dump", "-config", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d stderr %q", code, stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("redacted")) {
		t.Fatalf("dump missing redaction:\n%s", stdout.String())
	}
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
