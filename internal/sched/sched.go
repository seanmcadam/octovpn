// SPDX-License-Identifier: GPL-2.0-only

// Package sched is the M12 path scheduler. One Scheduler ranks eligible
// paths by SRTT and selects the 1+m lowest-latency paths. The site loop
// owns the scheduler: Scheduler is not safe for concurrent use. M13 wires
// it into the site loop. This package is not wired in yet.
package sched

import (
	"fmt"
	"sort"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
)

// Path states match path_state. Probing is reported as Up.
const (
	StateDown       = 0
	StateConnecting = 1
	StateHello      = 2
	StateUp         = 3
	StateClosing    = 4
)

const (
	// MetricShortfall counts selections that had fewer eligible paths than 1+m.
	MetricShortfall = "sched_shortfall_total"
	// MetricReselect counts changes to the selected path set.
	MetricReselect = "sched_reselect_total"
	// MetricSelected is the number of paths currently selected.
	MetricSelected = "sched_selected_paths"
)

const (
	hysteresisSamples = 3
	hysteresisFloor   = 2 * time.Millisecond
)

// Sample is one path observation. Family is recorded for the caller and
// does not affect ranking. HaveRTT false means the path has no sample yet.
type Sample struct {
	ID      uint32
	State   int
	SRTT    time.Duration
	HaveRTT bool
	Family  string
}

type pathRec struct {
	sample Sample
}

// Scheduler selects paths for one site. It is not safe for concurrent use.
type Scheduler struct {
	m        int
	paths    map[uint32]pathRec
	selected []uint32
	streak   map[uint32]int
	against  uint32
	haveVs   bool

	shortfall *metrics.Counter
	reselect  *metrics.Counter
	selectedG *metrics.Gauge
}

// New returns a scheduler that selects 1+m paths. m must be >= 0.
// reg may be nil, in which case selection does not count metrics.
func New(m int, reg *metrics.Registry) (*Scheduler, error) {
	if m < 0 {
		return nil, fmt.Errorf("sched: redundancy m %d is negative", m)
	}
	s := &Scheduler{
		m:      m,
		paths:  make(map[uint32]pathRec),
		streak: make(map[uint32]int),
	}
	if reg == nil {
		return s, nil
	}
	var err error
	if s.shortfall, err = reg.Counter(MetricShortfall, nil); err != nil {
		return nil, err
	}
	if s.reselect, err = reg.Counter(MetricReselect, nil); err != nil {
		return nil, err
	}
	if s.selectedG, err = reg.Gauge(MetricSelected, nil); err != nil {
		return nil, err
	}
	return s, nil
}

// Observe records one path sample, re-ranks, and returns the selected
// path IDs in rank order. Observe is not safe for concurrent use.
func (s *Scheduler) Observe(sample Sample) []uint32 {
	s.paths[sample.ID] = pathRec{sample: sample}
	s.recompute()
	return s.Selected()
}

// Selected returns the current selection in rank order.
func (s *Scheduler) Selected() []uint32 {
	out := make([]uint32, len(s.selected))
	copy(out, s.selected)
	return out
}

// Want is the target selection size, 1+m.
func (s *Scheduler) Want() int { return 1 + s.m }

func (s *Scheduler) recompute() {
	eligible := s.eligible()
	sort.Slice(eligible, func(i, j int) bool { return better(eligible[i], eligible[j]) })

	prev := append([]uint32(nil), s.selected...)
	next := s.keepEligible(eligible)
	next = s.fill(next, eligible)
	next = s.challenge(next, eligible)
	s.selected = s.order(next, eligible)

	if !sameSet(prev, s.selected) {
		inc(s.reselect)
	}
	if len(s.selected) < s.Want() {
		inc(s.shortfall)
	}
	if s.selectedG != nil {
		s.selectedG.Set(float64(len(s.selected)))
	}
}

func (s *Scheduler) eligible() []Sample {
	out := make([]Sample, 0, len(s.paths))
	for _, rec := range s.paths {
		if rec.sample.State == StateUp {
			out = append(out, rec.sample)
		}
	}
	return out
}

func (s *Scheduler) keepEligible(eligible []Sample) []uint32 {
	live := make(map[uint32]bool, len(eligible))
	for _, p := range eligible {
		live[p.ID] = true
	}
	next := s.selected[:0]
	for _, id := range s.selected {
		if live[id] {
			next = append(next, id)
		}
	}
	return next
}

func (s *Scheduler) fill(selected []uint32, eligible []Sample) []uint32 {
	have := idSet(selected)
	for _, p := range eligible {
		if len(selected) >= s.Want() {
			break
		}
		if have[p.ID] {
			continue
		}
		selected = append(selected, p.ID)
		have[p.ID] = true
	}
	return selected
}

func (s *Scheduler) challenge(selected []uint32, eligible []Sample) []uint32 {
	if len(selected) < s.Want() || len(selected) == 0 {
		s.resetStreaks()
		return selected
	}
	worst := s.worst(selected)
	if !s.haveVs || s.against != worst {
		s.resetStreaks()
		s.against = worst
		s.haveVs = true
	}
	incumbent := s.paths[worst].sample
	have := idSet(selected)
	var ready []Sample
	for _, p := range eligible {
		if have[p.ID] {
			continue
		}
		if !p.HaveRTT || !incumbent.HaveRTT {
			// Hysteresis compares SRTT. A missing sample ranks by the
			// sampled-before-unsampled rule and then by path ID, and
			// that order applies on this sample.
			if better(p, incumbent) {
				ready = append(ready, p)
			}
			continue
		}
		if fasterByMargin(p, incumbent) {
			s.streak[p.ID]++
			if s.streak[p.ID] >= hysteresisSamples {
				ready = append(ready, p)
			}
		} else {
			s.streak[p.ID] = 0
		}
	}
	if len(ready) == 0 {
		return selected
	}
	sort.Slice(ready, func(i, j int) bool { return better(ready[i], ready[j]) })
	winner := ready[0].ID
	for i, id := range selected {
		if id == worst {
			selected[i] = winner
			break
		}
	}
	s.resetStreaks()
	s.against = s.worst(selected)
	return selected
}

func (s *Scheduler) worst(selected []uint32) uint32 {
	worst := s.paths[selected[0]].sample
	for _, id := range selected[1:] {
		cand := s.paths[id].sample
		if better(worst, cand) {
			worst = cand
		}
	}
	return worst.ID
}

func (s *Scheduler) order(selected []uint32, eligible []Sample) []uint32 {
	rank := make(map[uint32]int, len(eligible))
	for i, p := range eligible {
		rank[p.ID] = i
	}
	sort.Slice(selected, func(i, j int) bool { return rank[selected[i]] < rank[selected[j]] })
	return selected
}

func (s *Scheduler) resetStreaks() {
	s.streak = make(map[uint32]int)
}

func better(a, b Sample) bool {
	if a.HaveRTT != b.HaveRTT {
		return a.HaveRTT
	}
	if a.HaveRTT && a.SRTT != b.SRTT {
		return a.SRTT < b.SRTT
	}
	return a.ID < b.ID
}

func margin(incumbent time.Duration) time.Duration {
	pct := incumbent / 10
	if pct < hysteresisFloor {
		return hysteresisFloor
	}
	return pct
}

func fasterByMargin(challenger, incumbent Sample) bool {
	return incumbent.SRTT-challenger.SRTT >= margin(incumbent.SRTT)
}

func idSet(ids []uint32) map[uint32]bool {
	out := make(map[uint32]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func sameSet(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}
	seen := idSet(a)
	for _, id := range b {
		if !seen[id] {
			return false
		}
	}
	return true
}

func inc(c *metrics.Counter) {
	if c != nil {
		c.Inc()
	}
}
