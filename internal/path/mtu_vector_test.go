// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type mtuManifest struct {
	Protocol string      `json:"protocol"`
	Vectors  []mtuVector `json:"vectors"`
}

type mtuVector struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Family  string `json:"family"`
	MTUMax  int    `json:"mtu_max"`
	LinkMTU int    `json:"link_mtu"`
	MaxOK   int    `json:"max_ok"`
	Expect  struct {
		UpperBound int    `json:"upper_bound"`
		Probes     []int  `json:"probes"`
		SendMTU    *int   `json:"send_mtu"`
		State      string `json:"state"`
		Selectable bool   `json:"selectable"`
		RxMTU      int    `json:"rx_mtu"`
	} `json:"expect"`
	Received []struct {
		Size      int  `json:"size"`
		Direction int  `json:"direction"`
		Acked     bool `json:"acked"`
	} `json:"received"`
}

func TestMTUVectors(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "mtu", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man mtuManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if man.Protocol != "v1.0.0-draft.27" {
		t.Fatalf("mtu manifest protocol %q", man.Protocol)
	}
	for _, vec := range man.Vectors {
		vec := vec
		t.Run(vec.Name, func(t *testing.T) {
			switch vec.Kind {
			case "search", "base-failure":
				upper := pathMTU(vec.MTUMax, vec.LinkMTU, vec.Family)
				if upper != vec.Expect.UpperBound {
					t.Fatalf("upper %d, want %d", upper, vec.Expect.UpperBound)
				}
				got, probes := searchMTU(upper, vec.MaxOK)
				if vec.Kind == "base-failure" {
					if got != 0 || vec.Expect.Selectable {
						t.Fatalf("base failure confirmed %d", got)
					}
				} else if vec.Expect.SendMTU == nil || got != *vec.Expect.SendMTU {
					t.Fatalf("send mtu %d, want %v", got, vec.Expect.SendMTU)
				}
				if !sameInts(probes, vec.Expect.Probes) {
					t.Fatalf("probes %v, want %v", probes, vec.Expect.Probes)
				}
			case "rx":
				rx := 0
				for _, rec := range vec.Received {
					if rec.Direction != 0 || !rec.Acked {
						continue
					}
					if rec.Size > rx {
						rx = rec.Size
					}
				}
				if rx != vec.Expect.RxMTU {
					t.Fatalf("rx mtu %d, want %d", rx, vec.Expect.RxMTU)
				}
			case "heartbeat", "quality":
				// Exercised by the fake-clock path tests.
			default:
				t.Fatalf("unknown kind %q", vec.Kind)
			}
		})
	}
}

func searchMTU(upper, maxOK int) (int, []int) {
	if upper < mtuBase {
		return 0, nil
	}
	probes := []int{mtuBase}
	if maxOK < mtuBase {
		return 0, probes
	}
	low, high := mtuBase, upper
	for low < high {
		mid := (low + high + 1) / 2
		probes = append(probes, mid)
		if mid <= maxOK {
			low = mid
		} else {
			high = mid - 1
		}
	}
	return low, probes
}

func sameInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
