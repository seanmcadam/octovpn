// SPDX-License-Identifier: GPL-2.0-only

package msgcode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratedTableMatchesVendoredFile(t *testing.T) {
	load()
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	vendored, err := ParseVendored()
	if err != nil {
		t.Fatal(err)
	}
	got := All()
	if len(got) != len(vendored) {
		t.Fatalf("generated %d entries, vendored %d", len(got), len(vendored))
	}
	for i := range vendored {
		if got[i].Code != vendored[i].Code || got[i].Name != vendored[i].Name {
			t.Fatalf("entry %d: generated %s %s, vendored %s %s", i, got[i].Code, got[i].Name, vendored[i].Code, vendored[i].Name)
		}
		if got[i].Message != vendored[i].Message || got[i].Severity != vendored[i].Severity {
			t.Fatalf("%s: generated message/severity drifted from vendored file", got[i].Code)
		}
	}
}

func TestCatalogUniquenessAndFormat(t *testing.T) {
	seenCode := map[Code]string{}
	seenName := map[string]Code{}
	for _, e := range All() {
		if !ValidCode(e.Code) {
			t.Errorf("invalid code %q", e.Code)
		}
		if prev, ok := seenCode[e.Code]; ok {
			t.Errorf("duplicate code %s (%s and %s)", e.Code, prev, e.Name)
		}
		seenCode[e.Code] = e.Name
		if prev, ok := seenName[e.Name]; ok {
			t.Errorf("duplicate name %s (%s and %s)", e.Name, prev, e.Code)
		}
		seenName[e.Name] = e.Code
		if e.Message == "" || e.Subsystem == "" {
			t.Errorf("%s missing message or subsystem", e.Code)
		}
	}
	if _, ok := Lookup("OVPN-E6001"); !ok {
		t.Fatal("OVPN-E6001 missing")
	}
}

func TestVendoredCodesNotRemovedOrRenumbered(t *testing.T) {
	vendored, err := ParseVendored()
	if err != nil {
		t.Fatal(err)
	}
	current := map[Code]Entry{}
	byName := map[string]Entry{}
	for _, e := range All() {
		current[e.Code] = e
		byName[e.Name] = e
	}
	for _, want := range vendored {
		got, ok := current[want.Code]
		if !ok {
			t.Errorf("code %s removed relative to vendored messages.json", want.Code)
			continue
		}
		if got.Name != want.Name {
			t.Errorf("code %s renumbered or renamed: name %q, vendored %q", want.Code, got.Name, want.Name)
		}
		if named, ok := byName[want.Name]; ok && named.Code != want.Code {
			t.Errorf("name %s moved from %s to %s", want.Name, want.Code, named.Code)
		}
	}
}

func TestAppendOnlyAgainstReleasedSnapshot(t *testing.T) {
	path := filepath.Join("released", "v0.1.0.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	released, err := parseRegistry(raw)
	if err != nil {
		// empty M0 snapshot uses entries: []
		var probe struct {
			Entries []json.RawMessage `json:"entries"`
		}
		if err2 := json.Unmarshal(raw, &probe); err2 != nil {
			t.Fatal(err)
		}
		released = nil
	}
	current := map[Code]Entry{}
	byName := map[string]Entry{}
	for _, e := range All() {
		current[e.Code] = e
		byName[e.Name] = e
	}
	for _, old := range released {
		got, ok := current[old.Code]
		if !ok {
			t.Errorf("released code %s was removed", old.Code)
			continue
		}
		if got.Name != old.Name {
			t.Errorf("released code %s changed name from %q to %q", old.Code, old.Name, got.Name)
		}
		if named, ok := byName[old.Name]; ok && named.Code != old.Code {
			t.Errorf("released name %s moved from %s to %s", old.Name, old.Code, named.Code)
		}
	}
}

func TestFormatIncludesContext(t *testing.T) {
	got := Format(MissingCapabilities, map[string]string{
		"missing":  "cap_net_admin",
		"endpoint": "tun0",
	})
	if !strings.Contains(got, "missing capabilities") {
		t.Fatalf("message = %q", got)
	}
	if !strings.Contains(got, "missing=cap_net_admin") || !strings.Contains(got, "endpoint=tun0") {
		t.Fatalf("context missing: %q", got)
	}
}

func TestProtocolTagPin(t *testing.T) {
	if ProtocolTag != "v1.0.0-draft.23" {
		t.Fatalf("ProtocolTag = %q", ProtocolTag)
	}
	raw, err := os.ReadFile("messages.json")
	if err != nil {
		t.Fatal(err)
	}
	var reg struct {
		Protocol string `json:"protocol"`
	}
	if err := json.Unmarshal(raw, &reg); err != nil {
		t.Fatal(err)
	}
	if reg.Protocol != ProtocolTag {
		t.Fatalf("vendored protocol %q, pin %q", reg.Protocol, ProtocolTag)
	}
}
