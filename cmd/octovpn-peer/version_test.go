// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func TestPeerVersionHelpAndAlias(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, bytes.NewReader(nil), &stdout, &stderr); code != 0 {
		t.Fatalf("help exit %d", code)
	}
	stdout.Reset()
	if code := run([]string{"version"}, bytes.NewReader(nil), &stdout, &stderr); code != 0 || stdout.Len() == 0 {
		t.Fatalf("version exit %d", code)
	}
	stdout.Reset()
	if code := run([]string{"version", "--json"}, bytes.NewReader(nil), &stdout, &stderr); code != 0 {
		t.Fatalf("version json exit %d", code)
	}
	var rec map[string]string
	if err := json.Unmarshal(stdout.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if rec["implementation"] != "octovpn" || rec["protocol"] != msgcode.ProtocolTag || rec["commit"] == "" {
		t.Fatalf("version json %v", rec)
	}
	stderr.Reset()
	if code := run([]string{"version", "--nope"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("version usage exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"-mode", "nope"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("alias mode exit %d", code)
	}
	if !strings.Contains(stderr.String(), "deprecated flag -mode") {
		t.Fatalf("alias warning %q", stderr.String())
	}
	got := rewriteAliases([]string{"-h", "-", "--mode", "loop", "-mode=sink"}, &stderr)
	if got[0] != "-h" || got[1] != "-" || got[2] != "--mode" || got[4] != "--mode=sink" {
		t.Fatalf("rewrite %v", got)
	}
}
