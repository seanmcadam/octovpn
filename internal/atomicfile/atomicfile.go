// SPDX-License-Identifier: GPL-2.0-only

// Package atomicfile replaces a file by writing a sibling temp file,
// syncing it, and renaming it over the destination. A reader never sees
// a truncated or empty destination from an in-progress write.
package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"
)

var (
	chmodTemp = func(f *os.File, perm os.FileMode) error { return f.Chmod(perm) }
	writeTemp = func(f *os.File, data []byte) (int, error) { return f.Write(data) }
	syncTemp  = func(f *os.File) error { return f.Sync() }
	closeTemp = func(f *os.File) error { return f.Close() }
)

// Write writes data to path with perm. The destination is replaced only
// after the temp file is synced and closed.
func Write(path string, data []byte, perm os.FileMode) error {
	if path == "" {
		return fmt.Errorf("atomicfile: path is empty")
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".")
	if err != nil {
		return fmt.Errorf("atomicfile: temp: %w", err)
	}
	tmpName := tmp.Name()
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(tmpName)
		}
	}()
	if err := chmodTemp(tmp, perm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("atomicfile: chmod: %w", err)
	}
	if _, err := writeTemp(tmp, data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("atomicfile: write: %w", err)
	}
	if err := syncTemp(tmp); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("atomicfile: sync: %w", err)
	}
	if err := closeTemp(tmp); err != nil {
		return fmt.Errorf("atomicfile: close: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("atomicfile: rename: %w", err)
	}
	keep = true
	return nil
}
