// SPDX-License-Identifier: GPL-2.0-only

package nodeid

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrCreateErrorPaths(t *testing.T) {
	if _, err := LoadOrCreate(""); err == nil {
		t.Fatal("empty state dir wrote the default system path")
	}

	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreate(file); err == nil {
		t.Fatal("file as state dir accepted")
	}

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, FileName), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreate(dir); err == nil {
		t.Fatal("directory as node.id accepted")
	}

	nested := filepath.Join(t.TempDir(), "a", "b")
	id, err := LoadOrCreate(nested)
	if err != nil {
		t.Fatal(err)
	}
	if id == [16]byte{} {
		t.Fatal("nested create returned zero id")
	}
}

func TestWriteAtomicErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing", FileName)
	if err := writeAtomic(missing, bytes16(1)); err == nil {
		t.Fatal("write into missing dir succeeded")
	}

	dir := t.TempDir()
	dest := filepath.Join(dir, FileName)
	if err := os.Mkdir(dest, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writeAtomic(dest, bytes16(2)); err == nil {
		t.Fatal("rename onto directory succeeded")
	}
}

func TestGenerateRejectsRandomFailure(t *testing.T) {
	orig := randRead
	t.Cleanup(func() { randRead = orig })
	randRead = func([]byte) (int, error) {
		return 0, errors.New("no entropy")
	}
	if _, err := generate(); err == nil {
		t.Fatal("random failure ignored")
	}

	calls := 0
	randRead = func(b []byte) (int, error) {
		calls++
		if calls == 1 {
			for i := range b {
				b[i] = 0
			}
			return len(b), nil
		}
		b[0] = 1
		return len(b), nil
	}
	id, err := generate()
	if err != nil {
		t.Fatal(err)
	}
	if id[0] != 1 || calls != 2 {
		t.Fatalf("id[0]=%d calls=%d", id[0], calls)
	}
}

func bytes16(v byte) []byte {
	b := make([]byte, 16)
	b[0] = v
	return b
}
