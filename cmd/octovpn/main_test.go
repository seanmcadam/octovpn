// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
)

func TestVersionPrintsEmbeddedString(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	got := strings.TrimSpace(stdout.String())
	if got != version.String() {
		t.Fatalf("version output %q, want %q", got, version.String())
	}
}

func TestVersionJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"version", "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	var payload map[string]string
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["version"] != version.String() {
		t.Fatalf("json version = %q", payload["version"])
	}
}

func TestUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"nope"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
	if !strings.Contains(stderr.String(), "unknown command") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestHelpExitZero(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(stdout.String(), "octovpn run") {
		t.Fatalf("help = %q", stdout.String())
	}
}

func TestNoArgsExitTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
}

func TestConnectStub(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	var stdout, stderr bytes.Buffer
	code := run([]string{"connect", "--peer", "192.0.2.10:4500"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit %d, want 1; stderr %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "OVPN-E1004") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), version.String()) {
		t.Fatalf("startup log missing version: %q", stderr.String())
	}
}

func TestCheckConfigRequiresFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check-config"}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit %d, want 2", code)
	}
}

func TestCheckConfigMissingFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check-config", "-config", "octovpn.json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "OVPN-E2001") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestCheckConfigValid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check-config", "-config", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
}

func TestCheckConfigInvalidUnknownField(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "config", "examples", "invalid-unknown-field.json")
	var stdout, stderr bytes.Buffer
	code := run([]string{"check-config", "-config", path}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "OVPN-E2002") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunLoadsConfigAndFlagOverridesLevel(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100,\n  \"log\": {\n    \"level\": \"DEBUG\",\n    \"format\": \"json\"\n  }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "octovpn")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "connect", "-config", path, "-log-level", "ERR", "--peer", "192.0.2.10:4500")
	cmd.Env = append(os.Environ(), "JOURNAL_STREAM=", "INVOCATION_ID=")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	_ = cmd.Run()
	out := stderr.String()
	if strings.Contains(out, "starting") {
		t.Fatalf("INFO startup leaked at ERR override:\n%s", out)
	}
	if !strings.Contains(out, "OVPN-E1004") {
		t.Fatalf("stderr = %q", out)
	}
}

func TestDaemonLoadsToolWrittenFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	cfgBin := filepath.Join(dir, "octovpncfg")
	build := exec.Command("go", "build", "-o", cfgBin, "../octovpncfg")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build octovpncfg: %v\n%s", err, out)
	}
	init := exec.Command(cfgBin, "init")
	raw, err := init.Output()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check-config", "-config", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("daemon rejected tool-written file: %s", stderr.String())
	}
}

func TestDebugDumpWritesJSON(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	dir := t.TempDir()
	out := filepath.Join(dir, "dump.json")
	var stdout, stderr bytes.Buffer
	code := run([]string{"debug-dump", "-out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var dump dumpFile
	if err := json.Unmarshal(raw, &dump); err != nil {
		t.Fatal(err)
	}
	if dump.Version != version.String() {
		t.Fatalf("dump version = %q", dump.Version)
	}
	if len(dump.Logs) == 0 {
		t.Fatal("dump has no log records")
	}
}

func TestRunNotifyAndShutdown(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "notify.sock")
	// unixgram listen via the binary so we exercise the real process path
	bin := filepath.Join(dir, "octovpn")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	// Start a helper listener in-process.
	ln := listenNotify(t, sock)
	defer ln.Close()

	cfgPath := filepath.Join(dir, "c.json")
	stateDir := filepath.Join(dir, "state")
	quoted, err := json.Marshal(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("{\n  \"site_id\": 100,\n  \"state_dir\": "+string(quoted)+"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "run", "-config", cfgPath, "-log-level", "INFO")
	cmd.Env = append(os.Environ(), "NOTIFY_SOCKET="+sock, "JOURNAL_STREAM=", "INVOCATION_ID=")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()

	got := readNotify(t, ln, 3*time.Second)
	if got != "READY=1" {
		t.Fatalf("notify = %q, want READY=1; stderr %q", got, stderr.String())
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("wait: %v stderr %q", err, stderr.String())
		}
	case <-time.After(3 * time.Second):
		t.Fatal("run did not exit after SIGTERM")
	}
	if !strings.Contains(stderr.String(), version.String()) {
		t.Fatalf("run log missing version: %q", stderr.String())
	}
}

func TestCheckPrivilegesRequiresFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check-privileges"}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit %d, want 2", code)
	}
}

func TestCheckPrivilegesMissingCaps(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root passes preflight")
	}
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	path := filepath.Join("..", "..", "testdata", "priv", "tun.json")
	var stdout, stderr bytes.Buffer
	code := run([]string{"check-privileges", "-config", path}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("expected non-zero exit, stderr %q", stderr.String())
	}
	out := stderr.String()
	if !strings.Contains(out, "OVPN-E6001") || !strings.Contains(out, "setcap") {
		t.Fatalf("stderr = %q", out)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if resolved, err := os.Readlink("/proc/self/exe"); err == nil && resolved != "" {
		exe = resolved
	}
	if !strings.Contains(out, exe) {
		t.Fatalf("stderr missing executable path %q:\n%s", exe, out)
	}
}

func TestCheckPrivilegesLoopbackConfig(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check-privileges", "-config", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "preflight ok") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestCheckPrivilegesJournal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root passes preflight")
	}
	t.Setenv("JOURNAL_STREAM", "8:1")
	t.Setenv("INVOCATION_ID", "test")
	path := filepath.Join("..", "..", "testdata", "priv", "tun.json")
	var stdout, stderr bytes.Buffer
	code := run([]string{"check-privileges", "-config", path, "-log-level", "ERR"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
	out := stderr.String()
	if !strings.Contains(out, "<3>") || !strings.Contains(out, "code=OVPN-E6001") {
		t.Fatalf("journal stderr = %q", out)
	}
	if !strings.Contains(out, "AmbientCapabilities=CAP_NET_ADMIN") || !strings.Contains(out, "NoNewPrivileges=yes") {
		t.Fatalf("journal missing systemd fix: %q", out)
	}
	if !strings.Contains(out, "code=OVPN-E6002") {
		t.Fatalf("missing abort code: %q", out)
	}
}

func TestVersionLdflags(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "octovpn")
	build := exec.Command("go", "build", "-ldflags",
		"-X github.com/seanmcadam/octovpn/internal/version.Version=v1.2.3",
		"-o", bin, ".")
	build.Dir = "."
	build.Env = os.Environ()
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	cmd := exec.Command(bin, "version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("octovpn version: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "v1.2.3" {
		t.Fatalf("version = %q, want v1.2.3", got)
	}
}

func TestReloadRecordsConfigMetrics(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100,\n  \"log\": {\n    \"level\": \"INFO\"\n  }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	c := &cli{stdout: &stdout, stderr: &stderr, reg: metrics.New(), level: 0}
	if err := metrics.RegisterProcess(c.reg, version.String(), version.Commit, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := config.RegisterMetrics(c.reg); err != nil {
		t.Fatal(err)
	}
	if err := c.loadConfig(path); err != nil {
		t.Fatal(err)
	}
	if err := c.setupLog(""); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100,\n  \"log\": {\n    \"level\": \"DEBUG\"\n  }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c.reload()
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100,\n  \"endpoints\": [\n    {\n      \"name\": \"loop0\",\n      \"type\": \"loop\"\n    }\n  ]\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c.reload()
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100,\n  \"not_a_config_key\": true\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c.reload()

	snap := c.reg.Snapshot()
	if got := sample(t, snap, config.MetricLoads, metrics.Labels{"result": "ok"}); got != 3 {
		t.Fatalf("loads ok = %v, want 3 (startup + two successful reloads)", got)
	}
	if got := sample(t, snap, config.MetricLoads, metrics.Labels{"result": "error"}); got != 1 {
		t.Fatalf("loads error = %v", got)
	}
	if got := sample(t, snap, config.MetricReloads, metrics.Labels{"result": "ok"}); got != 2 {
		t.Fatalf("reloads ok = %v", got)
	}
	if got := sample(t, snap, config.MetricReloads, metrics.Labels{"result": "error"}); got != 1 {
		t.Fatalf("reloads error = %v", got)
	}
	if got := sample(t, snap, config.MetricReloadRestartRequired, nil); got != 1 {
		t.Fatalf("restart required = %v", got)
	}
	if got := sample(t, snap, config.MetricLastReloadSuccess, nil); got == 0 {
		t.Fatal("last reload timestamp is still zero")
	}
	if got := sample(t, snap, config.MetricValidationErrors, metrics.Labels{"code": "OVPN-E2002"}); got != 1 {
		t.Fatalf("validation errors = %v", got)
	}
}

func sample(t *testing.T, snap metrics.Snapshot, name string, labels metrics.Labels) float64 {
	t.Helper()
	for _, s := range snap.Series {
		if s.Name != name {
			continue
		}
		if len(s.Labels) != len(labels) {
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
	t.Fatalf("missing %s %#v", name, labels)
	return 0
}
