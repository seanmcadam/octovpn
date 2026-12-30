// SPDX-License-Identifier: GPL-2.0-only

package atomicfile

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestWriteCreatesAndReplaces(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")
	if err := Write(path, []byte("{\"n\":1}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "{\"n\":1}\n" {
		t.Fatalf("first write = %q", raw)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("mode = %o", info.Mode().Perm())
	}
	if err := Write(path, []byte("{\"n\":2}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "{\"n\":2}\n" {
		t.Fatalf("replace = %q", raw)
	}
	info, err = os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("replaced mode = %o", info.Mode().Perm())
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "out.json" {
		t.Fatalf("leftover files: %v", entries)
	}
}

func TestWriteRejectsEmptyPathAndMissingDir(t *testing.T) {
	if err := Write("", []byte("x"), 0o644); err == nil {
		t.Fatal("empty path accepted")
	}
	missing := filepath.Join(t.TempDir(), "missing", "out.json")
	if err := Write(missing, []byte("x"), 0o644); err == nil {
		t.Fatal("missing directory accepted")
	}
}

func TestWriteRenameFailureCleansTemp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "blocked")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, []byte("x"), 0o644); err == nil {
		t.Fatal("rename onto a directory succeeded")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "blocked" {
		t.Fatalf("temp left behind: %v", entries)
	}
}

func TestWriteStepFailuresCleanTemp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")
	if err := Write(path, []byte("{\"n\":1}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	cases := []struct {
		name string
		set  func()
	}{
		{"chmod", func() { chmodTemp = func(*os.File, os.FileMode) error { return boom } }},
		{"write", func() { writeTemp = func(*os.File, []byte) (int, error) { return 0, boom } }},
		{"sync", func() { syncTemp = func(*os.File) error { return boom } }},
		{"close", func() { closeTemp = func(f *os.File) error { _ = f.Close(); return boom } }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			origChmod, origWrite, origSync, origClose := chmodTemp, writeTemp, syncTemp, closeTemp
			t.Cleanup(func() {
				chmodTemp, writeTemp, syncTemp, closeTemp = origChmod, origWrite, origSync, origClose
			})
			tc.set()
			if err := Write(path, []byte("{\"n\":2}\n"), 0o644); err == nil {
				t.Fatal("step failure accepted")
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(raw) != "{\"n\":1}\n" {
				t.Fatalf("destination changed: %q", raw)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || entries[0].Name() != "out.json" {
				t.Fatalf("temp left behind: %v", entries)
			}
		})
	}
}

func TestConcurrentReadersNeverSeeInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metrics.json")
	first := []byte("{\n  \"n\": 0,\n  \"pad\": \"" + strings.Repeat("a", 2048) + "\"\n}\n")
	if err := Write(path, first, 0o644); err != nil {
		t.Fatal(err)
	}

	const writes = 200
	errCh := make(chan error, 4)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= writes; i++ {
			body := []byte("{\n  \"n\": " + itoa(i) + ",\n  \"pad\": \"" + strings.Repeat("b", 2048) + "\"\n}\n")
			if err := Write(path, body, 0o644); err != nil {
				errCh <- err
				return
			}
		}
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	for {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) == 0 {
			t.Fatal("reader saw an empty snapshot")
		}
		var snap map[string]any
		if err := json.Unmarshal(raw, &snap); err != nil {
			t.Fatalf("reader saw invalid JSON %q: %v", raw, err)
		}
		select {
		case err := <-errCh:
			t.Fatal(err)
		case <-done:
			select {
			case err := <-errCh:
				t.Fatal(err)
			default:
			}
			return
		default:
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
