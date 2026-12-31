// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func TestCLIContract(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "octovpn run") {
		t.Fatalf("help -h exit %d stdout %q", code, stdout.String())
	}
	stdout.Reset()
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("help --help exit %d", code)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"version", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("version exit %d", code)
	}
	var rec map[string]string
	if err := json.Unmarshal(stdout.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if rec["implementation"] != "octovpn" || rec["protocol"] != msgcode.ProtocolTag || rec["version"] == "" || rec["commit"] == "" {
		t.Fatalf("version json %v", rec)
	}

	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.json")
	if err := os.WriteFile(cfg, []byte("{\n  \"site_id\": 100,\n  \"state_dir\": "+jsonString(filepath.Join(dir, "state"))+"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"check-config", "--config", cfg}, &stdout, &stderr); code != 0 {
		t.Fatalf("check-config exit %d: %s", code, stderr.String())
	}
	stderr.Reset()
	if code := run([]string{"check-config", "--config=" + cfg}, &stdout, &stderr); code != 0 {
		t.Fatalf("check-config equals exit %d: %s", code, stderr.String())
	}
	stderr.Reset()
	if code := run([]string{"check-config", "-config", cfg}, &stdout, &stderr); code != 0 {
		t.Fatalf("alias exit %d: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "deprecated flag -config") {
		t.Fatalf("missing alias warning: %s", stderr.String())
	}

	for _, args := range [][]string{
		{"check-config", "--config"},
		{"check-config", "--config="},
		{"check-config", "--unknown", "x"},
		{"check-config", cfg},
		{"run", "--config"},
		{"version", "--json=maybe"},
	} {
		stderr.Reset()
		if code := run(args, &stdout, &stderr); code != 2 {
			t.Fatalf("%v exit %d, want 2: %s", args, code, stderr.String())
		}
	}

	missing := filepath.Join(dir, "missing.json")
	stderr.Reset()
	if code := run([]string{"check-config", "--config", missing}, &stdout, &stderr); code != 1 {
		t.Fatalf("missing file exit %d", code)
	}
	if !strings.Contains(stderr.String(), missing) || !strings.Contains(stderr.String(), "OVPN-E2001") {
		t.Fatalf("missing file error %q", stderr.String())
	}

	stderr.Reset()
	if code := run([]string{"check-config"}, &stdout, &stderr); code != 1 {
		t.Fatalf("default path exit %d: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "/etc/octovpn/config.json") {
		t.Fatalf("default path error %q", stderr.String())
	}

	blocked := filepath.Join(dir, "secret.json")
	if err := os.WriteFile(blocked, []byte("{}\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"check-config", "--config", blocked}, &stdout, &stderr); code != 1 {
		t.Fatalf("unreadable exit %d: %s", code, stderr.String())
	}
}

func TestSnapshotLabelsObject(t *testing.T) {
	reg := metrics.New()
	if _, err := reg.Counter("cli_labels_total", nil); err != nil {
		t.Fatal(err)
	}
	snap := reg.Snapshot()
	snap.Version = "test"
	var buf bytes.Buffer
	if err := snap.WriteJSON(&buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"labels": {}`) {
		t.Fatalf("snapshot omitted empty labels:\n%s", buf.String())
	}
}
