// SPDX-License-Identifier: GPL-2.0-only

package nodeid

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrCreateGenerateAndWriteFailures(t *testing.T) {
	orig := randRead
	t.Cleanup(func() { randRead = orig })
	randRead = func([]byte) (int, error) { return 0, errors.New("no entropy") }
	if _, err := LoadOrCreate(t.TempDir()); err == nil {
		t.Fatal("generate failure ignored")
	}
	randRead = orig

	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if _, err := LoadOrCreate(dir); err == nil {
		t.Fatal("unwritable state dir accepted")
	}
}

func TestWriteAtomicChmodOnMissingParent(t *testing.T) {
	if err := writeAtomic(filepath.Join(t.TempDir(), "missing", FileName), bytes16(3)); err == nil {
		t.Fatal("missing parent accepted")
	}
}
