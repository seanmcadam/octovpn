// SPDX-License-Identifier: GPL-2.0-only

// Package sched is the path scheduler. One Scheduler ranks eligible
// paths by SRTT and selects the 1+m lowest-latency paths. The site loop
// owns the scheduler: Scheduler is not safe for concurrent use.
package sched

import (
	"fmt"
	"sort"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
)

// Path states. Up and Probing are eligible. Probing is not a path_state
// number; the scheduler accepts it as its own state.
const (
	StateDown       = 0
	StateConnecting = 1
	StateHello      = 2
	StateUp         = 3
	StateClosing    = 4
	StateProbing    = 5
)

const (
	// MetricShortfall counts selections that had fewer eligible paths than 1+m.
	MetricShortfall = "sched_shortfall_total"
	// MetricReselect counts selected-set changes after the first selection.
	MetricReselect = "sched_reselect_total"
	// MetricSelected is the number of paths currently selected.
	MetricSelected = "sched_selected_paths"
	// MetricFailovers counts rank-0 path changes after the first selection.
	MetricFailovers = "sched_failovers_total"
	// MetricWasted counts redundant copies that arrived after the first
	// complete copy. The site receive path increments this series.
	MetricWasted = "sched_wasted_copies_total"
)

const (
	hysteresisSamples = 3
	hysteresisFloor   = 2 * time.Millisecond
)

// Quality bands. Values match path.Quality* and path_quality.
const (
	QualityUP        = 0
	QualityMinorLoss = 1
	QualityDegraded  = 2
	QualityMajorLoss = 3
	QualityDown      = 4
)

// Sample is one path observation. Family is recorded for the caller and
// does not affect ranking. HaveRTT false means the path has no sample yet.
// Quality is the path quality band. Completed is the sliding-window count.
type Sample struct {
	ID        uint32
	State     int
	SRTT      time.Duration
	HaveRTT   bool
	Family    string
	Quality   int
	Completed int
}

type pathRec struct {
	sample Sample
}

// Scheduler selects paths for one site. It is not safe for concurrent use.
type Scheduler struct {
	m        int
	paths    map[uint32]pathRec
	selected []uint32

	shortfall  *metrics.Counter
	reselect   *metrics.Counter
	failovers  *metrics.Counter
	selectedG  *metrics.Gauge
	started    bool
	streak     int
	challenger uint32
	incumbent  uint32
	havePair   bool
	adaptive   bool
}

// New returns a scheduler that selects 1+m paths. m must be >= 0.
// reg may be nil, in which case selection does not count metrics.
// Series are unlabeled.
func New(m int, reg *metrics.Registry) (*Scheduler, error) {
	return NewLabels(m, reg, nil)
}

// NewLabels returns a scheduler whose metrics carry labels. Site wiring
// passes {"site": name}.
func NewLabels(m int, reg *metrics.Registry, labels metrics.Labels) (*Scheduler, error) {
	if m < 0 {
		return nil, fmt.Errorf("sched: redundancy m %d is negative", m)
	}
	s := &Scheduler{
		m:        m,
		paths:    make(map[uint32]pathRec),
		adaptive: true,
	}
	if reg == nil {
		return s, nil
	}
	var err error
	if s.shortfall, err = reg.Counter(MetricShortfall, labels); err != nil {
		return nil, err
	}
	if s.reselect, err = reg.Counter(MetricReselect, labels); err != nil {
		return nil, err
	}
	if s.failovers, err = reg.Counter(MetricFailovers, labels); err != nil {
		return nil, err
	}
	if s.selectedG, err = reg.Gauge(MetricSelected, labels); err != nil {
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

// ObserveAll records a path set and performs the first selection once.
// Later calls re-rank the replacement set. ObserveAll is not safe for
// concurrent use.
func (s *Scheduler) ObserveAll(samples []Sample) []uint32 {
	s.paths = make(map[uint32]pathRec, len(samples))
	for _, sample := range samples {
		s.paths[sample.ID] = pathRec{sample: sample}
	}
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

// SetAdaptive selects quality-aware ranking when true and draft.18
// SRTT ranking when false. The default is true.
func (s *Scheduler) SetAdaptive(v bool) { s.adaptive = v }

// Adaptive reports whether quality bands affect selection.
func (s *Scheduler) Adaptive() bool { return s.adaptive }

func (s *Scheduler) recompute() {
	eligible := s.eligible()
	sort.Slice(eligible, func(i, j int) bool { return s.better(eligible[i], eligible[j]) })

	prev := append([]uint32(nil), s.selected...)
	next := s.keepEligible(eligible)
	next = s.fill(next, eligible)
	next = s.challenge(next, eligible)
	s.selected = s.order(next, eligible)

	if s.started && !sameSet(prev, s.selected) {
		inc(s.reselect)
	}
	if s.started && rank0Changed(prev, s.selected) {
		inc(s.failovers)
	}
	s.started = true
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
		if s.eligibleSample(rec.sample) {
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
		s.resetStreak()
		return selected
	}
	have := idSet(selected)
	var remaining []Sample
	for _, p := range eligible {
		if !have[p.ID] {
			remaining = append(remaining, p)
		}
	}
	if len(remaining) == 0 {
		s.resetStreak()
		return selected
	}
	sort.Slice(remaining, func(i, j int) bool { return s.better(remaining[i], remaining[j]) })
	challenger := remaining[0]
	incumbent := s.paths[s.worst(selected)].sample
	if s.adaptive && challenger.Quality < incumbent.Quality {
		return s.replace(selected, incumbent.ID, challenger.ID)
	}
	if s.adaptive && challenger.Quality > incumbent.Quality {
		s.resetStreak()
		return selected
	}
	if sampled(challenger) && !sampled(incumbent) {
		return s.replace(selected, incumbent.ID, challenger.ID)
	}
	if !sampled(challenger) || !sampled(incumbent) {
		s.resetStreak()
		return selected
	}
	if !fasterByMargin(challenger, incumbent) {
		s.resetStreak()
		return selected
	}
	if !s.havePair || s.challenger != challenger.ID || s.incumbent != incumbent.ID {
		s.streak = 0
		s.challenger = challenger.ID
		s.incumbent = incumbent.ID
		s.havePair = true
	}
	s.streak++
	if s.streak >= hysteresisSamples {
		return s.replace(selected, incumbent.ID, challenger.ID)
	}
	return selected
}

func (s *Scheduler) replace(selected []uint32, incumbent, challenger uint32) []uint32 {
	for i, id := range selected {
		if id == incumbent {
			selected[i] = challenger
			break
		}
	}
	s.resetStreak()
	return selected
}

func (s *Scheduler) worst(selected []uint32) uint32 {
	worst := s.paths[selected[0]].sample
	for _, id := range selected[1:] {
		cand := s.paths[id].sample
		if s.better(worst, cand) {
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

func (s *Scheduler) resetStreak() {
	s.streak = 0
	s.havePair = false
}

func eligibleState(state int) bool {
	return state == StateUp || state == StateProbing
}

func usableQuality(band int) bool {
	return band == QualityUP || band == QualityMinorLoss || band == QualityDegraded
}

func (s *Scheduler) eligibleSample(sample Sample) bool {
	if !eligibleState(sample.State) {
		return false
	}
	if s.adaptive && !usableQuality(sample.Quality) {
		return false
	}
	return true
}

func sampled(s Sample) bool {
	return s.HaveRTT || s.Completed > 0
}

func (s *Scheduler) better(a, b Sample) bool {
	if s.adaptive && a.Quality != b.Quality {
		return a.Quality < b.Quality
	}
	if sampled(a) != sampled(b) {
		return sampled(a)
	}
	if sampled(a) && a.SRTT != b.SRTT {
		return a.SRTT < b.SRTT
	}
	return a.ID < b.ID
}

func margin(incumbent time.Duration) time.Duration {
	// Compare in microseconds so a vector SRTT such as 18.1 ms matches
	// the protocol checker, which rounds milliseconds to microseconds.
	us := incumbent.Microseconds()
	pct := time.Duration(us/10) * time.Microsecond
	if pct < hysteresisFloor {
		return hysteresisFloor
	}
	return pct
}

func fasterByMargin(challenger, incumbent Sample) bool {
	delta := incumbent.SRTT.Microseconds() - challenger.SRTT.Microseconds()
	return delta >= margin(incumbent.SRTT).Microseconds()
}

func idSet(ids []uint32) map[uint32]bool {
	out := make(map[uint32]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func rank0Changed(prev, next []uint32) bool {
	if len(prev) == 0 || len(next) == 0 {
		return false
	}
	return prev[0] != next[0]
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
