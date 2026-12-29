// SPDX-License-Identifier: GPL-2.0-only

package nodeid

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateReloadAndCorrupt(t *testing.T) {
	dir := t.TempDir()
	first, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if first == [16]byte{} {
		t.Fatal("created all-zero id")
	}
	info, err := os.Stat(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %o", info.Mode().Perm())
	}
	second, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("reload changed node id")
	}
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte{1, 2, 3}, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreate(dir); err == nil {
		t.Fatal("short file accepted")
	}
	if err := os.WriteFile(filepath.Join(dir, FileName), make([]byte, 16), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreate(dir); err == nil {
		t.Fatal("all-zero file accepted")
	}
}
