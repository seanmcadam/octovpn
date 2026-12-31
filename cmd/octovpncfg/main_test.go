// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitValidateFmtShow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"init"}, &stdout, &stderr); code != 0 {
		t.Fatalf("init exit %d: %s", code, stderr.String())
	}
	if err := os.WriteFile(path, stdout.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("validate exit %d: %s", code, stderr.String())
	}
	stdout.Reset()
	if code := run([]string{"fmt", "--config", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("fmt exit %d: %s", code, stderr.String())
	}
	first := append([]byte(nil), stdout.Bytes()...)
	if err := os.WriteFile(path, first, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if code := run([]string{"fmt", "--config", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("fmt second exit %d: %s", code, stderr.String())
	}
	if !bytes.Equal(first, stdout.Bytes()) {
		t.Fatalf("fmt not idempotent:\n%s\n%s", first, stdout.Bytes())
	}
	stdout.Reset()
	if code := run([]string{"show", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("show exit %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "127.0.0.1:9100") || !strings.Contains(stdout.String(), "[::1]:9100") {
		t.Fatalf("show missing default listeners:\n%s", stdout.String())
	}
}

func TestValidateInvalid(t *testing.T) {
	var stdout, stderr bytes.Buffer
	path := filepath.Join("..", "..", "testdata", "config", "examples", "invalid-unknown-field.json")
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "OVPN-E2002") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestCertWritesPair(t *testing.T) {
	dir := t.TempDir()
	cert := filepath.Join(dir, "api.crt")
	key := filepath.Join(dir, "api.key")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"cert", "-cert", cert, "-key", key, "-hosts", "localhost,127.0.0.1,::1"}, &stdout, &stderr); code != 0 {
		t.Fatalf("cert exit %d: %s", code, stderr.String())
	}
	if _, err := os.Stat(cert); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(key)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("key mode %o", info.Mode().Perm())
	}
}

func TestCheckPrivilegesReportsRequired(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "tun.json")
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "priv", "tun.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	octo := filepath.Join(dir, "octovpn")
	buildOcto := exec.Command("go", "build", "-o", octo, "../octovpn")
	if out, err := buildOcto.CombinedOutput(); err != nil {
		t.Fatalf("build octovpn: %v\n%s", err, out)
	}
	cfgBin := filepath.Join(dir, "octovpncfg")
	buildCfg := exec.Command("go", "build", "-o", cfgBin, ".")
	if out, err := buildCfg.CombinedOutput(); err != nil {
		t.Fatalf("build octovpncfg: %v\n%s", err, out)
	}
	cmd := exec.Command(cfgBin, "check-privileges", cfgPath)
	cmd.Env = append(os.Environ(), "JOURNAL_STREAM=", "INVOCATION_ID=")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	if !strings.Contains(stdout.String(), "required: cap_net_admin") {
		t.Fatalf("stdout = %q stderr = %q", stdout.String(), stderr.String())
	}
	if os.Geteuid() != 0 && err == nil {
		t.Fatal("unprivileged tun config should fail the installed binary check")
	}
}

func TestSetLogLevel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"set", path, "log.level", "DEBUG"}, &stdout, &stderr); code != 0 {
		t.Fatalf("set exit %d: %s", code, stderr.String())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"DEBUG"`) {
		t.Fatalf("set did not write DEBUG:\n%s", raw)
	}
}
