// SPDX-License-Identifier: GPL-2.0-only

package sched

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
)

type schedManifest struct {
	Protocol string        `json:"protocol"`
	Vectors  []schedVector `json:"vectors"`
}

type schedVector struct {
	Name       string      `json:"name"`
	Redundancy string      `json:"redundancy"`
	M          *int        `json:"m"`
	Paths      []schedPath `json:"paths"`
	Steps      []schedStep `json:"steps"`
	Expect     schedExpect `json:"expect"`
}

type schedPath struct {
	ID     uint32   `json:"id"`
	State  string   `json:"state"`
	SRTTMs *float64 `json:"srtt_ms"`
}

type schedStep struct {
	Sample *schedSample `json:"sample"`
	State  *schedState  `json:"state"`
	Expect schedExpect  `json:"expect"`
}

type schedSample struct {
	ID     uint32  `json:"id"`
	SRTTMs float64 `json:"srtt_ms"`
}

type schedState struct {
	ID    uint32 `json:"id"`
	State string `json:"state"`
}

type schedExpect struct {
	MExtra        *int     `json:"m_extra"`
	Selected      []uint32 `json:"selected"`
	SelectedPaths *int     `json:"selected_paths"`
	Shortfall     *float64 `json:"shortfall"`
	Reselect      *float64 `json:"reselect"`
}

func TestSchedVectors(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "sched", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man schedManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if man.Protocol != "v1.0.0-draft.21" {
		t.Fatalf("sched manifest protocol %q", man.Protocol)
	}
	if len(man.Vectors) == 0 {
		t.Fatal("no sched vectors")
	}
	for _, vec := range man.Vectors {
		vec := vec
		for _, family := range []string{"ipv4", "ipv6"} {
			t.Run(vec.Name+"/"+family, func(t *testing.T) {
				runSchedVector(t, vec, family)
			})
		}
	}
}

func runSchedVector(t *testing.T, vec schedVector, family string) {
	t.Helper()
	block := &config.Scheduler{Redundancy: vec.Redundancy, M: vec.M}
	mExtra, err := block.MExtra()
	if err != nil {
		t.Fatal(err)
	}
	reg := metrics.New()
	s, err := New(mExtra, reg)
	if err != nil {
		t.Fatal(err)
	}
	s.SetAdaptive(false)
	paths := make(map[uint32]Sample, len(vec.Paths))
	initial := make([]Sample, 0, len(vec.Paths))
	for _, p := range vec.Paths {
		sample := sampleFromPath(p, family)
		paths[p.ID] = sample
		initial = append(initial, sample)
	}
	s.ObserveAll(initial)
	checkSchedExpect(t, s, reg, mExtra, vec.Expect)
	for i, step := range vec.Steps {
		switch {
		case step.Sample != nil:
			cur := paths[step.Sample.ID]
			cur.SRTT = msDuration(step.Sample.SRTTMs)
			cur.HaveRTT = true
			paths[step.Sample.ID] = cur
			s.Observe(cur)
		case step.State != nil:
			cur := paths[step.State.ID]
			cur.State = parseState(t, step.State.State)
			paths[step.State.ID] = cur
			s.Observe(cur)
		default:
			t.Fatalf("step %d: need sample or state", i)
		}
		checkSchedExpect(t, s, reg, mExtra, step.Expect)
	}
}

func checkSchedExpect(t *testing.T, s *Scheduler, reg *metrics.Registry, mExtra int, expect schedExpect) {
	t.Helper()
	if expect.MExtra != nil && *expect.MExtra != mExtra {
		t.Fatalf("m_extra = %d, want %d", mExtra, *expect.MExtra)
	}
	got := s.Selected()
	if len(got) != len(expect.Selected) {
		t.Fatalf("selected %v, want %v", got, expect.Selected)
	}
	for i := range got {
		if got[i] != expect.Selected[i] {
			t.Fatalf("selected %v, want %v", got, expect.Selected)
		}
	}
	if expect.SelectedPaths != nil && len(got) != *expect.SelectedPaths {
		t.Fatalf("selected_paths = %d, want %d", len(got), *expect.SelectedPaths)
	}
	if expect.Shortfall != nil {
		assertCounter(t, reg, MetricShortfall, *expect.Shortfall)
	}
	if expect.Reselect != nil {
		assertCounter(t, reg, MetricReselect, *expect.Reselect)
	}
	assertGauge(t, reg, MetricSelected, float64(len(got)))
}

func sampleFromPath(p schedPath, family string) Sample {
	sample := Sample{ID: p.ID, State: parseState(nil, p.State), Family: family}
	if p.SRTTMs != nil {
		sample.SRTT = msDuration(*p.SRTTMs)
		sample.HaveRTT = true
	}
	return sample
}

func msDuration(ms float64) time.Duration {
	return time.Duration(math.Round(ms*1000)) * time.Microsecond
}

func parseState(t *testing.T, state string) int {
	switch state {
	case "Down":
		return StateDown
	case "Connecting":
		return StateConnecting
	case "Hello":
		return StateHello
	case "Up":
		return StateUp
	case "Closing":
		return StateClosing
	case "Probing":
		return StateProbing
	default:
		if t != nil {
			t.Fatalf("unknown state %q", state)
		}
		return -1
	}
}
