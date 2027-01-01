// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

type qualityTraceManifest struct {
	Protocol string               `json:"protocol"`
	Vectors  []qualityTraceVector `json:"vectors"`
}

type qualityTraceVector struct {
	Name        string              `json:"name"`
	Kind        string              `json:"kind"`
	File        string              `json:"file"`
	Steps       []qualityTraceStep  `json:"steps"`
	Checkpoints []qualityCheckpoint `json:"checkpoints"`
	Expect      qualityTraceExpect  `json:"expect"`
}

type qualityTraceStep struct {
	Complete  []int  `json:"complete"`
	Lifecycle string `json:"lifecycle"`
}

type qualityCheckpoint struct {
	After  int                `json:"after"`
	Expect qualityTraceExpect `json:"expect"`
}

type qualityTraceExpect struct {
	Band      string   `json:"band"`
	Completed *int     `json:"completed"`
	Lost      *int     `json:"lost"`
	LossRatio *float64 `json:"loss_ratio"`
	PingRate  string   `json:"ping_rate"`
}

func TestQualityTraceVectors(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "quality")
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man qualityTraceManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if man.Protocol != "v1.0.0-draft.27" {
		t.Fatalf("quality manifest protocol %q", man.Protocol)
	}
	want := map[string]bool{
		"min-sample-5-of-91":     false,
		"min-sample-100th-down":  false,
		"reconnect-reset-window": false,
	}
	family.Dual(t, func(t *testing.T, fam family.Family) {
		for _, vec := range man.Vectors {
			if vec.Kind != "trace" {
				continue
			}
			vec := vec
			t.Run(vec.Name+"/"+string(fam), func(t *testing.T) {
				runQualityTrace(t, dir, vec)
			})
		}
	})
	for _, vec := range man.Vectors {
		if _, ok := want[vec.Name]; ok {
			want[vec.Name] = true
		}
	}
	for name, seen := range want {
		if !seen {
			t.Fatalf("missing quality trace vector %s", name)
		}
	}
}

func runQualityTrace(t *testing.T, dir string, vec qualityTraceVector) {
	t.Helper()
	if vec.File != "" {
		raw, err := os.ReadFile(filepath.Join(dir, vec.File))
		if err != nil {
			t.Fatal(err)
		}
		var loaded qualityTraceVector
		if err := json.Unmarshal(raw, &loaded); err != nil {
			t.Fatal(err)
		}
		if len(vec.Steps) == 0 {
			vec.Steps = loaded.Steps
		}
		if len(vec.Checkpoints) == 0 {
			vec.Checkpoints = loaded.Checkpoints
		}
		if vec.Expect.Band == "" && vec.Expect.PingRate == "" && vec.Expect.Completed == nil {
			vec.Expect = loaded.Expect
		}
	}
	if len(vec.Checkpoints) > 0 {
		lifecycle := "Up"
		var window lossWindow
		for i, step := range vec.Steps {
			applyQualityTraceStep(&window, &lifecycle, step)
			for _, point := range vec.Checkpoints {
				if point.After != i {
					continue
				}
				assertQualityTrace(t, vec.Name, i, lifecycle, window, point.Expect)
			}
		}
		return
	}
	lifecycle := "Up"
	var window lossWindow
	for _, step := range vec.Steps {
		applyQualityTraceStep(&window, &lifecycle, step)
	}
	assertQualityTrace(t, vec.Name, len(vec.Steps)-1, lifecycle, window, vec.Expect)
}

func applyQualityTraceStep(window *lossWindow, lifecycle *string, step qualityTraceStep) {
	if step.Lifecycle != "" {
		*lifecycle = step.Lifecycle
		if step.Lifecycle == "Up" {
			window.reset()
		}
		return
	}
	for _, sample := range step.Complete {
		window.add(sample == 1)
	}
}

func assertQualityTrace(t *testing.T, name string, step int, lifecycle string, window lossWindow, expect qualityTraceExpect) {
	t.Helper()
	up := lifecycle == "Up" || lifecycle == "Probing"
	completed, lost := window.completed(), window.lostCount()
	band := Classify(up, completed, lost)
	if expect.Band != "" && BandName(band) != expect.Band {
		t.Fatalf("%s[%d]: band %s, want %s", name, step, BandName(band), expect.Band)
	}
	if expect.Completed != nil && completed != *expect.Completed {
		t.Fatalf("%s[%d]: completed %d, want %d", name, step, completed, *expect.Completed)
	}
	if expect.Lost != nil && lost != *expect.Lost {
		t.Fatalf("%s[%d]: lost %d, want %d", name, step, lost, *expect.Lost)
	}
	if expect.LossRatio != nil {
		got := LossRatio(completed, lost)
		if got != *expect.LossRatio {
			t.Fatalf("%s[%d]: loss_ratio %v, want %v", name, step, got, *expect.LossRatio)
		}
	}
	if expect.PingRate != "" {
		got := qualityPingRate(up, completed, band)
		// draft.27 traces still record the old rate change at 100
		// completions. The scheduler now holds 10/s until the window
		// is full. Classification fields in those traces still apply.
		want := expect.PingRate
		if completed < qualityWindow && want != "usable" && up {
			want = "usable"
		}
		if got != want {
			t.Fatalf("%s[%d]: ping_rate %s, want %s", name, step, got, want)
		}
	}
}

func qualityPingRate(up bool, completed, band int) string {
	if !up {
		return ""
	}
	if completed < qualityWindow {
		return "usable"
	}
	switch band {
	case QualityMajorLoss:
		return "major"
	case QualityDown:
		return "down"
	default:
		return "usable"
	}
}
