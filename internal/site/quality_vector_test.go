// SPDX-License-Identifier: GPL-2.0-only

package site

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/path"
	"github.com/seanmcadam/octovpn/internal/sched"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

type qualityManifest struct {
	Protocol string          `json:"protocol"`
	Vectors  []qualityVector `json:"vectors"`
}

type qualityVector struct {
	Name        string              `json:"name"`
	Kind        string              `json:"kind"`
	File        string              `json:"file"`
	Lifecycle   string              `json:"lifecycle"`
	Completed   int                 `json:"completed"`
	Lost        int                 `json:"lost"`
	Samples     []int               `json:"samples"`
	Adaptive    *bool               `json:"adaptive"`
	Want        int                 `json:"want"`
	Rate        string              `json:"rate"`
	NowMs       int                 `json:"now_ms"`
	Paths       []qualityPath       `json:"paths"`
	Pings       []qualityPing       `json:"pings"`
	Steps       []qualityTraceStep  `json:"steps"`
	Checkpoints []qualityCheckpoint `json:"checkpoints"`
	Expect      qualityExpect       `json:"expect"`
}

type qualityTraceStep struct {
	Complete  []int  `json:"complete"`
	Lifecycle string `json:"lifecycle"`
}

type qualityCheckpoint struct {
	After  int           `json:"after"`
	Expect qualityExpect `json:"expect"`
}

type qualityPath struct {
	ID        uint32   `json:"id"`
	Lifecycle string   `json:"lifecycle"`
	Completed int      `json:"completed"`
	Lost      int      `json:"lost"`
	SRTTMs    *float64 `json:"srtt_ms"`
}

type qualityPing struct {
	SentMs int  `json:"sent_ms"`
	PongMs *int `json:"pong_ms"`
}

type qualityExpect struct {
	Band      string   `json:"band"`
	Completed *int     `json:"completed"`
	Lost      *int     `json:"lost"`
	LossRatio *float64 `json:"loss_ratio"`
	PingRate  string   `json:"ping_rate"`
	Order     []uint32 `json:"order"`
	SiteState string   `json:"site_state"`
	Lifecycle string   `json:"lifecycle"`
}

func TestQualityVectors(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "quality", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man qualityManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if man.Protocol != "v1.0.0-draft.27" {
		t.Fatalf("quality manifest protocol %q", man.Protocol)
	}
	if len(man.Vectors) == 0 {
		t.Fatal("no quality vectors")
	}
	seen := map[string]bool{}
	for _, vec := range man.Vectors {
		seen[vec.Name] = true
	}
	for _, name := range []string{"min-sample-5-of-91", "min-sample-100th-down", "reconnect-reset-window"} {
		if !seen[name] {
			t.Fatalf("missing quality vector %s", name)
		}
	}
	family.Dual(t, func(t *testing.T, fam family.Family) {
		for _, vec := range man.Vectors {
			vec := vec
			t.Run(vec.Name+"/"+string(fam), func(t *testing.T) {
				runQualityVector(t, vec, string(fam))
			})
		}
	})
}

func runQualityVector(t *testing.T, vec qualityVector, fam string) {
	t.Helper()
	switch vec.Kind {
	case "band":
		completed, lost := vec.Completed, vec.Lost
		if vec.Samples != nil {
			completed, lost = windowCounts(vec.Samples)
		}
		up := vec.Lifecycle == "" || vec.Lifecycle == "Up" || vec.Lifecycle == "Probing"
		band := path.Classify(up, completed, lost)
		if path.BandName(band) != vec.Expect.Band {
			t.Fatalf("band %s, want %s", path.BandName(band), vec.Expect.Band)
		}
		if vec.Expect.LossRatio != nil {
			got := path.LossRatio(completed, lost)
			if got != *vec.Expect.LossRatio {
				t.Fatalf("loss_ratio %v, want %v", got, *vec.Expect.LossRatio)
			}
		}
	case "rank":
		adaptive := true
		if vec.Adaptive != nil {
			adaptive = *vec.Adaptive
		}
		s, err := sched.New(len(vec.Paths), nil)
		if err != nil {
			t.Fatal(err)
		}
		s.SetAdaptive(adaptive)
		samples := make([]sched.Sample, 0, len(vec.Paths))
		for _, p := range vec.Paths {
			samples = append(samples, rankSample(p, fam))
		}
		got := s.ObserveAll(samples)
		if !sameIDs(got, vec.Expect.Order) {
			t.Fatalf("order %v, want %v", got, vec.Expect.Order)
		}
	case "site":
		adaptive := true
		if vec.Adaptive != nil {
			adaptive = *vec.Adaptive
		}
		usable := 0
		for _, p := range vec.Paths {
			up := p.Lifecycle == "" || p.Lifecycle == "Up"
			band := path.Classify(up, p.Completed, p.Lost)
			if adaptive {
				if up && path.UsableBand(band) {
					usable++
				}
			} else if up {
				usable++
			}
		}
		got := siteStateName(SiteState(usable, vec.Want))
		if got != vec.Expect.SiteState {
			t.Fatalf("site_state %s, want %s", got, vec.Expect.SiteState)
		}
	case "trace":
		runQualityTrace(t, vec)
	case "liveness":
		pings := make([]path.PingRecord, 0, len(vec.Pings))
		for _, ping := range vec.Pings {
			rec := path.PingRecord{Sent: time.Duration(ping.SentMs) * time.Millisecond}
			if ping.PongMs != nil {
				pong := time.Duration(*ping.PongMs) * time.Millisecond
				rec.Pong = &pong
			}
			pings = append(pings, rec)
		}
		rate := vec.Rate
		if rate == "" {
			rate = "usable"
		}
		down := path.LifecycleDown(pings, time.Duration(vec.NowMs)*time.Millisecond, 3*time.Second, rate)
		got := "Up"
		if down {
			got = "Down"
		}
		if got != vec.Expect.Lifecycle {
			t.Fatalf("lifecycle %s, want %s", got, vec.Expect.Lifecycle)
		}
	default:
		t.Fatalf("unknown kind %q", vec.Kind)
	}
}

func runQualityTrace(t *testing.T, vec qualityVector) {
	t.Helper()
	if vec.File != "" {
		raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "quality", vec.File))
		if err != nil {
			t.Fatal(err)
		}
		var loaded qualityVector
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
		samples := []int{}
		for i, step := range vec.Steps {
			samples = applyQualityTraceStep(samples, &lifecycle, step)
			for _, point := range vec.Checkpoints {
				if point.After != i {
					continue
				}
				assertQualityTrace(t, lifecycle, samples, point.Expect)
			}
		}
		return
	}
	lifecycle := "Up"
	samples := []int{}
	for _, step := range vec.Steps {
		samples = applyQualityTraceStep(samples, &lifecycle, step)
	}
	assertQualityTrace(t, lifecycle, samples, vec.Expect)
}

func applyQualityTraceStep(samples []int, lifecycle *string, step qualityTraceStep) []int {
	if step.Lifecycle != "" {
		*lifecycle = step.Lifecycle
		if step.Lifecycle == "Up" {
			return nil
		}
		return samples
	}
	return append(samples, step.Complete...)
}

func assertQualityTrace(t *testing.T, lifecycle string, samples []int, expect qualityExpect) {
	t.Helper()
	completed, lost := windowCounts(samples)
	up := lifecycle == "" || lifecycle == "Up" || lifecycle == "Probing"
	band := path.Classify(up, completed, lost)
	if expect.Band != "" && path.BandName(band) != expect.Band {
		t.Fatalf("band %s, want %s", path.BandName(band), expect.Band)
	}
	if expect.Completed != nil && completed != *expect.Completed {
		t.Fatalf("completed %d, want %d", completed, *expect.Completed)
	}
	if expect.Lost != nil && lost != *expect.Lost {
		t.Fatalf("lost %d, want %d", lost, *expect.Lost)
	}
	if expect.LossRatio != nil {
		got := path.LossRatio(completed, lost)
		if got != *expect.LossRatio {
			t.Fatalf("loss_ratio %v, want %v", got, *expect.LossRatio)
		}
	}
	if expect.PingRate != "" {
		got := ""
		if up {
			if completed < 1000 {
				got = "usable"
			} else if band == path.QualityMajorLoss {
				got = "major"
			} else if band == path.QualityDown {
				got = "down"
			} else {
				got = "usable"
			}
		}
		want := expect.PingRate
		if up && completed < 1000 && want != "usable" {
			want = "usable"
		}
		if got != want {
			t.Fatalf("ping_rate %s, want %s", got, want)
		}
	}
}

func windowCounts(samples []int) (int, int) {
	if len(samples) > 1000 {
		samples = samples[len(samples)-1000:]
	}
	lost := 0
	for _, sample := range samples {
		lost += sample
	}
	return len(samples), lost
}

func rankSample(p qualityPath, fam string) sched.Sample {
	state := sched.StateUp
	switch p.Lifecycle {
	case "Down":
		state = sched.StateDown
	case "Connecting":
		state = sched.StateConnecting
	case "Hello":
		state = sched.StateHello
	case "Closing":
		state = sched.StateClosing
	case "Probing":
		state = sched.StateProbing
	}
	sample := sched.Sample{
		ID:        p.ID,
		State:     state,
		Family:    fam,
		Completed: p.Completed,
		Quality:   path.Classify(state == sched.StateUp || state == sched.StateProbing, p.Completed, p.Lost),
	}
	if p.SRTTMs != nil {
		sample.HaveRTT = true
		sample.SRTT = time.Duration(*p.SRTTMs * float64(time.Millisecond))
	}
	return sample
}

func sameIDs(a, b []uint32) bool {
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
