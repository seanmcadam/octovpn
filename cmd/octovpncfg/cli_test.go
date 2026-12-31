// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpAndUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("empty args exit %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "octovpncfg maintains") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("help exit %d", code)
	}
	if !strings.Contains(stdout.String(), "octovpncfg validate --config FILE") {
		t.Fatalf("help stdout = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"nope"}, &stdout, &stderr); code != 2 {
		t.Fatalf("unknown exit %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), `unknown command "nope"`) {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestValidateShowFmtErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate"}, &stdout, &stderr); code != 2 {
		t.Fatalf("validate missing file exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"validate", "--config", filepath.Join(t.TempDir(), "missing.json")}, &stdout, &stderr); code != 1 {
		t.Fatalf("validate missing path exit %d", code)
	}

	stderr.Reset()
	if code := run([]string{"show"}, &stdout, &stderr); code != 2 {
		t.Fatalf("show missing file exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"show", filepath.Join(t.TempDir(), "missing.json")}, &stdout, &stderr); code != 1 {
		t.Fatalf("show missing path exit %d", code)
	}

	stderr.Reset()
	if code := run([]string{"fmt"}, &stdout, &stderr); code != 2 {
		t.Fatalf("fmt missing file exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"fmt", "--config", filepath.Join(t.TempDir(), "missing.json")}, &stdout, &stderr); code != 1 {
		t.Fatalf("fmt missing path exit %d", code)
	}

	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"fmt", "--config", bad}, &stdout, &stderr); code != 1 {
		t.Fatalf("fmt invalid json exit %d", code)
	}
}

func TestSetParsesValuesAndRejectsBadInput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"set", path, "log.level"}, &stdout, &stderr); code != 2 {
		t.Fatalf("set missing value exit %d", code)
	}

	stderr.Reset()
	if code := run([]string{"set", filepath.Join(dir, "missing.json"), "log.level", "INFO"}, &stdout, &stderr); code != 1 {
		t.Fatalf("set missing file exit %d", code)
	}

	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"set", bad, "log.level", "INFO"}, &stdout, &stderr); code != 1 {
		t.Fatalf("set invalid json exit %d", code)
	}

	arr := filepath.Join(dir, "arr.json")
	if err := os.WriteFile(arr, []byte("[]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"set", arr, "log.level", "INFO"}, &stdout, &stderr); code != 1 {
		t.Fatalf("set non-object exit %d", code)
	}
	if !strings.Contains(stderr.String(), "root must be an object") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	stderr.Reset()
	if code := run([]string{"set", path, "log..level", "INFO"}, &stdout, &stderr); code != 1 {
		t.Fatalf("set empty segment exit %d", code)
	}

	nested := filepath.Join(dir, "nested.json")
	if err := os.WriteFile(nested, []byte(`{"log":"INFO"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"set", nested, "log.level", "DEBUG"}, &stdout, &stderr); code != 1 {
		t.Fatalf("set through non-object exit %d", code)
	}

	cases := []struct {
		key, value, want string
	}{
		{"log.level", "DEBUG", `"DEBUG"`},
		{"protect.auth.enabled", "true", "true"},
		{"protect.auth.enabled", "false", "false"},
		{"log.ring_size", "16", "16"},
		{"api.allow", `["127.0.0.1/32","::1/128"]`, `"::1/128"`},
		{"log.format", "json", `"json"`},
		{"api.allow", "[not-json", `"[not-json"`},
	}
	for _, tc := range cases {
		if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		stderr.Reset()
		code := run([]string{"set", path, tc.key, tc.value}, &stdout, &stderr)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if tc.key == "api.allow" && tc.value == "[not-json" {
			if code != 1 {
				t.Fatalf("invalid allow should fail validation, exit %d file %s", code, raw)
			}
			continue
		}
		if code != 0 {
			t.Fatalf("set %s=%s exit %d: %s", tc.key, tc.value, code, stderr.String())
		}
		if !strings.Contains(string(raw), tc.want) {
			t.Fatalf("set %s=%s wrote %s, want %s", tc.key, tc.value, raw, tc.want)
		}
	}

	if err := os.WriteFile(path, []byte("{\n  \"site_id\": 100\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"set", path, "log.level", "VERBOSE"}, &stdout, &stderr); code != 1 {
		t.Fatalf("set invalid level exit %d", code)
	}
}

func TestCertFlagErrors(t *testing.T) {
	dir := t.TempDir()
	cert := filepath.Join(dir, "api.crt")
	key := filepath.Join(dir, "api.key")
	var stdout, stderr bytes.Buffer

	if code := run([]string{"cert"}, &stdout, &stderr); code != 2 {
		t.Fatalf("cert missing flags exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"cert", "-cert"}, &stdout, &stderr); code != 2 {
		t.Fatalf("cert missing -cert value exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"cert", "-cert", cert, "-key"}, &stdout, &stderr); code != 2 {
		t.Fatalf("cert missing -key value exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"cert", "-cert", cert, "-key", key, "-hosts"}, &stdout, &stderr); code != 2 {
		t.Fatalf("cert missing -hosts value exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"cert", "-nope", "x"}, &stdout, &stderr); code != 2 {
		t.Fatalf("cert unknown flag exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"cert", "-cert", cert}, &stdout, &stderr); code != 2 {
		t.Fatalf("cert missing key exit %d", code)
	}

	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"cert", "-cert", filepath.Join(blocker, "api.crt"), "-key", key}, &stdout, &stderr); code != 1 {
		t.Fatalf("cert write failure exit %d: %s", code, stderr.String())
	}
}

func TestCheckPrivilegesCLI(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "tun.json")
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "priv", "tun.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"check-privileges"}, &stdout, &stderr); code != 2 {
		t.Fatalf("missing file exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"check-privileges", filepath.Join(dir, "missing.json")}, &stdout, &stderr); code != 1 {
		t.Fatalf("missing config exit %d", code)
	}

	t.Setenv("PATH", dir)
	stdout.Reset()
	stderr.Reset()
	code := run([]string{"check-privileges", cfgPath}, &stdout, &stderr)
	if !strings.Contains(stdout.String(), "required: cap_net_admin") {
		t.Fatalf("stdout = %q stderr = %q", stdout.String(), stderr.String())
	}
	if code != 1 {
		t.Fatalf("missing octovpn binary exit %d, want 1; stderr %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "octovpn binary not found") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	fake := filepath.Join(dir, "octovpn")
	script := "#!/bin/sh\necho fake-check \"$@\"\nexit 0\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"check-privileges", cfgPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("fake octovpn exit %d stderr %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "binary: ") || !strings.Contains(stdout.String(), "fake-check check-privileges") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	fail := "#!/bin/sh\nexit 3\n"
	if err := os.WriteFile(fake, []byte(fail), 0o755); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"check-privileges", cfgPath}, &stdout, &stderr); code != 1 {
		t.Fatalf("failing octovpn exit %d, want 1", code)
	}

	if formatCaps(nil) != "(none)" {
		t.Fatalf("empty caps = %q", formatCaps(nil))
	}
	if isExec(dir) {
		t.Fatal("directory reported executable")
	}
	if isExec(filepath.Join(dir, "missing")) {
		t.Fatal("missing path reported executable")
	}
}
