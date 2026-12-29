// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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
