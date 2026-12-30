// SPDX-License-Identifier: GPL-2.0-only

// Package nodeid persists the 16-byte Hello Node ID in the state directory.
package nodeid

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
)

// randRead is crypto/rand.Read. Tests replace it to force a failed or
// all-zero draw.
var randRead = rand.Read

const (
	// FileName is the Node ID file inside the state directory.
	FileName = "node.id"
	// DefaultStateDir is used when config omits a state directory.
	DefaultStateDir = "/var/lib/octovpn"
	size            = 16
)

// LoadOrCreate returns the persisted Node ID, creating it on first start.
func LoadOrCreate(stateDir string) ([size]byte, error) {
	var zero [size]byte
	if stateDir == "" {
		stateDir = DefaultStateDir
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return zero, fmt.Errorf("nodeid: state dir: %w", err)
	}
	path := filepath.Join(stateDir, FileName)
	raw, err := os.ReadFile(path)
	if err == nil {
		return parse(raw)
	}
	if !os.IsNotExist(err) {
		return zero, fmt.Errorf("nodeid: read: %w", err)
	}
	id, err := generate()
	if err != nil {
		return zero, err
	}
	if err := writeAtomic(path, id[:]); err != nil {
		return zero, err
	}
	return id, nil
}

func parse(raw []byte) ([size]byte, error) {
	var id [size]byte
	if len(raw) != size {
		return id, fmt.Errorf("nodeid: corrupt file length %d", len(raw))
	}
	copy(id[:], raw)
	if id == [size]byte{} {
		return id, fmt.Errorf("nodeid: corrupt all-zero id")
	}
	return id, nil
}

func generate() ([size]byte, error) {
	var id [size]byte
	for {
		if _, err := randRead(id[:]); err != nil {
			return id, fmt.Errorf("nodeid: random: %w", err)
		}
		if id != [size]byte{} {
			return id, nil
		}
	}
}

func writeAtomic(path string, raw []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".node.id.")
	if err != nil {
		return fmt.Errorf("nodeid: temp: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("nodeid: chmod: %w", err)
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return fmt.Errorf("nodeid: write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("nodeid: sync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("nodeid: close: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("nodeid: rename: %w", err)
	}
	return os.Chmod(path, 0o600)
}
