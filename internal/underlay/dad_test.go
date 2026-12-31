// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIPv6Tentative(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "if_inet6")
	if err := os.WriteFile(path, []byte("20010db8000000000000000000000001 1a9 40 00 c0 veth-a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !ipv6Tentative(path) {
		t.Fatal("tentative address missed")
	}
	if err := os.WriteFile(path, []byte("20010db8000000000000000000000001 1ab 40 00 80 veth-a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if ipv6Tentative(path) {
		t.Fatal("ready address reported tentative")
	}
	if ipv6Tentative(filepath.Join(dir, "missing")) {
		t.Fatal("missing file reported tentative")
	}
}
