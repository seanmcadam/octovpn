// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitSiteID(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"init", "--site-id", "42"}, &stdout, &stderr); code != 0 {
		t.Fatalf("init exit %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"site_id": 42`) {
		t.Fatalf("init output = %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"init"}, &stdout, &stderr); code != 0 {
		t.Fatalf("random init exit %d: %s", code, stderr.String())
	}
	var doc struct {
		SiteID uint32 `json:"site_id"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.SiteID == 0 {
		t.Fatal("random site_id is 0")
	}
	path := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(path, stdout.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("validate random init: %s", stderr.String())
	}

	for _, arg := range []string{"0", "4294967296"} {
		stdout.Reset()
		stderr.Reset()
		if code := run([]string{"init", "--site-id", arg}, &stdout, &stderr); code != 2 {
			t.Fatalf("site-id %s exit %d", arg, code)
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"init", "extra"}, &stdout, &stderr); code != 2 {
		t.Fatalf("extra arg exit %d", code)
	}
}
