// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

type innerManifest struct {
	Protocol string        `json:"protocol"`
	Vectors  []innerVector `json:"vectors"`
}

type innerVector struct {
	Name   string          `json:"name"`
	File   string          `json:"file"`
	Hex    string          `json:"hex"`
	Expect json.RawMessage `json:"expect"`
}

func TestInnerConformance(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "inner")
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man innerManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if man.Protocol != "v1.0.0-draft.19" {
		t.Fatalf("inner protocol %q", man.Protocol)
	}
	for _, vec := range man.Vectors {
		vec := vec
		t.Run(vec.Name, func(t *testing.T) {
			pkt := loadInner(t, dir, vec)
			var expect struct {
				Decode map[string]any `json:"decode"`
				Bounce *struct {
					File string `json:"file"`
					Hex  string `json:"hex"`
				} `json:"bounce"`
			}
			if err := json.Unmarshal(vec.Expect, &expect); err != nil {
				t.Fatal(err)
			}
			switch {
			case expect.Decode != nil:
				checkGeneratorVector(t, pkt, expect.Decode)
			case expect.Bounce != nil:
				got, err := Bounce(pkt)
				if err != nil {
					t.Fatal(err)
				}
				want := loadHex(t, dir, expect.Bounce.File, expect.Bounce.Hex)
				if !bytes.Equal(got, want) {
					t.Fatalf("bounce mismatch\n got %x\nwant %x", got, want)
				}
			default:
				t.Fatal("vector has neither decode nor bounce")
			}
		})
	}
}

func checkGeneratorVector(t *testing.T, pkt []byte, expect map[string]any) {
	t.Helper()
	fam, seq, ts, ok := ParsePacket(pkt)
	if !ok {
		t.Fatal("not a generator packet")
	}
	if fam != expect["family"] {
		t.Fatalf("family %s", fam)
	}
	if float64(len(pkt)) != expect["packet_size"].(float64) {
		t.Fatalf("size %d", len(pkt))
	}
	if float64(seq) != expect["sequence"].(float64) {
		t.Fatalf("seq %d", seq)
	}
	if float64(ts) != expect["timestamp_us"].(float64) {
		t.Fatalf("ts %d", ts)
	}
	built, err := BuildPacket(family.Family(fam), seq, ts, len(pkt))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(built, pkt) {
		t.Fatalf("rebuild mismatch\n got %x\nwant %x", built, pkt)
	}
}

func loadInner(t *testing.T, dir string, vec innerVector) []byte {
	t.Helper()
	return loadHex(t, dir, vec.File, vec.Hex)
}

func loadHex(t *testing.T, dir, file, hexstr string) []byte {
	t.Helper()
	if file != "" {
		raw, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		fileHex := strings.Join(strings.Fields(string(raw)), "")
		if hexstr != "" && !strings.EqualFold(hexstr, fileHex) {
			t.Fatalf("hex field does not match file %s", file)
		}
		hexstr = fileHex
	}
	b, err := hex.DecodeString(strings.Join(strings.Fields(hexstr), ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
