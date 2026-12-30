// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
)

func TestCmdRunRequiresStateDir(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	t.Setenv("NOTIFY_SOCKET", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	c := &cli{stdout: &stdout, stderr: &stderr, reg: metrics.New(), sigCh: make(chan os.Signal, 4), ready: make(chan struct{})}
	if err := metrics.RegisterProcess(c.reg, version.String(), version.Commit, time.Now()); err != nil {
		t.Fatal(err)
	}
	if code := c.cmdRun([]string{"-config", path, "-log-level", "ERR"}); code != 1 {
		t.Fatalf("exit %d stderr %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "OVPN-E2012") || !strings.Contains(stderr.String(), "set state_dir") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestCmdRunUnwritableStateDir(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	t.Setenv("NOTIFY_SOCKET", "")
	dir := t.TempDir()
	blocked := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "c.json")
	quotedBytes, err := json.Marshal(blocked)
	if err != nil {
		t.Fatal(err)
	}
	quoted := string(quotedBytes)
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100,\n  \"state_dir\": "+quoted+"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	c := &cli{stdout: &stdout, stderr: &stderr, reg: metrics.New(), sigCh: make(chan os.Signal, 4), ready: make(chan struct{})}
	if err := metrics.RegisterProcess(c.reg, version.String(), version.Commit, time.Now()); err != nil {
		t.Fatal(err)
	}
	if code := c.cmdRun([]string{"-config", path, "-log-level", "ERR"}); code != 1 {
		t.Fatalf("exit %d stderr %q", code, stderr.String())
	}
}
