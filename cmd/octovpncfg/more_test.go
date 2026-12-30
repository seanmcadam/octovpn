// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanmcadam/octovpn/internal/priv"
)

func TestSetWriteFailureAndShowInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	var stdout, stderr bytes.Buffer
	if code := run([]string{"set", path, "log.level", "DEBUG"}, &stdout, &stderr); code != 1 {
		t.Fatalf("set write failure exit %d stderr %q", code, stderr.String())
	}

	stderr.Reset()
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"show", bad}, &stdout, &stderr); code != 1 {
		t.Fatalf("show invalid exit %d", code)
	}
}

func TestFindOctovpnLookPath(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "octovpn")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	got, err := findOctovpn()
	if err != nil {
		t.Fatal(err)
	}
	if got != bin && filepath.Base(got) != "octovpn" {
		t.Fatalf("findOctovpn = %q", got)
	}
	if formatCaps([]priv.Cap{priv.CapNetAdmin}) != "cap_net_admin" {
		t.Fatalf("formatCaps = %q", formatCaps([]priv.Cap{priv.CapNetAdmin}))
	}
	root := map[string]any{}
	if err := setPath(root, "log.level", "INFO"); err != nil {
		t.Fatal(err)
	}
	if err := setPath(root, "log.format", "json"); err != nil {
		t.Fatal(err)
	}
}
