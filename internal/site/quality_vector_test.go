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
	Name      string        `json:"name"`
	Kind      string        `json:"kind"`
	Lifecycle string        `json:"lifecycle"`
	Completed int           `json:"completed"`
	Lost      int           `json:"lost"`
	Samples   []int         `json:"samples"`
	Adaptive  *bool         `json:"adaptive"`
	Want      int           `json:"want"`
	Rate      string        `json:"rate"`
	NowMs     int           `json:"now_ms"`
	Paths     []qualityPath `json:"paths"`
	Pings     []qualityPing `json:"pings"`
	Expect    qualityExpect `json:"expect"`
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
	LossRatio *float64 `json:"loss_ratio"`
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
	if man.Protocol != "v1.0.0-draft.20" {
		t.Fatalf("quality manifest protocol %q", man.Protocol)
	}
	if len(man.Vectors) == 0 {
		t.Fatal("no quality vectors")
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
			up := p.Lifecycle == "" || p.Lifecycle == "Up" || p.Lifecycle == "Probing"
			band := path.Classify(up, p.Completed, p.Lost)
			if adaptive {
				if path.UsableBand(band) {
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
