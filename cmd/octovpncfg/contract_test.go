// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigToolContract(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "init.json")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"init", "--site-id", "7", "--out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("init out exit %d: %s", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatal("init --out wrote stdout")
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"validate", "--config=" + out}, &stdout, &stderr); code != 0 {
		t.Fatalf("validate equals exit %d: %s", code, stderr.String())
	}
	stdout.Reset()
	if code := run([]string{"fmt", "--config", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("fmt exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"validate", out}, &stdout, &stderr); code != 2 {
		t.Fatalf("positional validate exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"validate", "--config="}, &stdout, &stderr); code != 2 {
		t.Fatalf("empty config exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"init", "--site-id"}, &stdout, &stderr); code != 2 {
		t.Fatalf("missing site-id exit %d", code)
	}
	cert := filepath.Join(dir, "api.crt")
	key := filepath.Join(dir, "api.key")
	stderr.Reset()
	if code := run([]string{"cert", "--cert", cert, "--key", key, "--host", "localhost", "--host", "127.0.0.1"}, &stdout, &stderr); code != 0 {
		t.Fatalf("cert host exit %d: %s", code, stderr.String())
	}
	stdout.Reset()
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "validate --config") {
		t.Fatalf("help exit %d", code)
	}
	stdout.Reset()
	if code := run([]string{"init", "--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("init help exit %d", code)
	}
	stdout.Reset()
	if code := run([]string{"validate", "--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("validate help exit %d", code)
	}
	stdout.Reset()
	if code := run([]string{"fmt", "--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("fmt help exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"cert", "--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("cert help exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"init", "--site-id", "nope"}, &stdout, &stderr); code != 2 {
		t.Fatalf("bad site-id exit %d", code)
	}
	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"init", "--site-id", "8", "--out", filepath.Join(blocker, "c.json")}, &stdout, &stderr); code != 1 {
		t.Fatalf("init out failure exit %d: %s", code, stderr.String())
	}
}
