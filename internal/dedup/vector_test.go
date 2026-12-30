// SPDX-License-Identifier: GPL-2.0-only

package dedup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type dedupManifest struct {
	Protocol string        `json:"protocol"`
	Vectors  []dedupVector `json:"vectors"`
}

type dedupVector struct {
	Name  string      `json:"name"`
	Steps []dedupStep `json:"steps"`
}

type dedupStep struct {
	Path     string `json:"path"`
	Session  uint32 `json:"session"`
	PacketID uint64 `json:"packet_id"`
	Expect   string `json:"expect"`
}

func TestDedupVectors(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dedup", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man dedupManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if man.Protocol != "v1.0.0-draft.18" {
		t.Fatalf("dedup manifest protocol %q", man.Protocol)
	}
	if len(man.Vectors) == 0 {
		t.Fatal("no dedup vectors")
	}
	for _, vec := range man.Vectors {
		vec := vec
		for _, family := range []string{"ipv4", "ipv6"} {
			t.Run(vec.Name+"/"+family, func(t *testing.T) {
				w := mustWindow(t, nil)
				for i, step := range vec.Steps {
					got := verdictName(w.Check(step.Session, step.PacketID))
					if got != step.Expect {
						t.Fatalf("step %d path %s: %s, want %s", i, step.Path, got, step.Expect)
					}
				}
			})
		}
	}
}

func verdictName(v Verdict) string {
	switch v {
	case New:
		return "New"
	case VerdictDuplicate:
		return "Duplicate"
	case VerdictTooOld:
		return "TooOld"
	case VerdictInvalid:
		return "Invalid"
	case VerdictSessionReset:
		return "SessionReset"
	default:
		return v.String()
	}
}
