// SPDX-License-Identifier: GPL-2.0-only

// Package metrics is an in-process registry of counters and gauges.
// Series names for process metrics match octovpn-protocol registry/metrics.json.
package metrics

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Process metric names from registry/metrics.json.
const (
	NameBuildInfo   = "octovpn_build_info"
	NameStartTime   = "octovpn_start_time_seconds"
	NameSeries      = "octovpn_metrics_series"
	NameLogMessages = "log_messages_total"
)

const (
	typeCounter = "counter"
	typeGauge   = "gauge"
)

// Labels are the label set for one series. A nil map is treated as empty.
type Labels map[string]string

// Registry holds named counter and gauge series. Create one with New.
// There is no package-level registry.
type Registry struct {
	mu     sync.RWMutex
	series map[string]*series
}

type series struct {
	name   string
	kind   string
	labels Labels
	bits   atomic.Uint64 // counter: integer bits; gauge: float64 bits
}

// Counter is a monotonically increasing series.
type Counter struct {
	s *series
}

// Gauge is a series that can go up or down.
type Gauge struct {
	s *series
}

// Sample is one series in a snapshot.
type Sample struct {
	Name   string  `json:"name"`
	Type   string  `json:"type"`
	Labels Labels  `json:"labels"`
	Value  float64 `json:"value"`
}

// Snapshot is a point-in-time copy of every registered series.
type Snapshot struct {
	GeneratedAt time.Time
	Version     string
	Series      []Sample
}

type snapshotJSON struct {
	GeneratedAt string   `json:"generated_at"`
	Version     string   `json:"version"`
	Series      []Sample `json:"series"`
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{series: make(map[string]*series)}
}

// Counter returns the counter for name and labels, registering it on first use.
func (r *Registry) Counter(name string, labels Labels) (*Counter, error) {
	s, err := r.register(name, typeCounter, labels)
	if err != nil {
		return nil, err
	}
	return &Counter{s: s}, nil
}

// Gauge returns the gauge for name and labels, registering it on first use.
func (r *Registry) Gauge(name string, labels Labels) (*Gauge, error) {
	s, err := r.register(name, typeGauge, labels)
	if err != nil {
		return nil, err
	}
	return &Gauge{s: s}, nil
}

func (r *Registry) register(name, kind string, labels Labels) (*series, error) {
	if name == "" {
		return nil, fmt.Errorf("metrics: empty series name")
	}
	copied := copyLabels(labels)
	key := seriesKey(name, copied)

	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.series[key]; ok {
		if existing.kind != kind {
			return nil, fmt.Errorf("metrics: %s already registered as %s", name, existing.kind)
		}
		return existing, nil
	}

	s := &series{name: name, kind: kind, labels: copied}
	r.series[key] = s
	r.refreshSeriesCountLocked()
	return s, nil
}

func (r *Registry) refreshSeriesCountLocked() {
	key := seriesKey(NameSeries, nil)
	s, ok := r.series[key]
	if !ok || s.kind != typeGauge {
		return
	}
	s.bits.Store(math.Float64bits(float64(len(r.series))))
}

// Inc adds 1 to the counter.
func (c *Counter) Inc() {
	c.Add(1)
}

// Add increases the counter by n.
func (c *Counter) Add(n uint64) {
	c.s.bits.Add(n)
}

// Set stores v on the gauge.
func (g *Gauge) Set(v float64) {
	g.s.bits.Store(math.Float64bits(v))
}

// Add increases the gauge by v.
func (g *Gauge) Add(v float64) {
	for {
		old := g.s.bits.Load()
		next := math.Float64bits(math.Float64frombits(old) + v)
		if g.s.bits.CompareAndSwap(old, next) {
			return
		}
	}
}

// Snapshot returns every registered series, sorted by name then labels.
func (r *Registry) Snapshot() Snapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]Sample, 0, len(r.series))
	for _, s := range r.series {
		out = append(out, Sample{
			Name:   s.name,
			Type:   s.kind,
			Labels: copyLabels(s.labels),
			Value:  s.value(),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return labelsKey(out[i].Labels) < labelsKey(out[j].Labels)
	})
	return Snapshot{
		GeneratedAt: time.Now().UTC(),
		Series:      out,
	}
}

func (s *series) value() float64 {
	bits := s.bits.Load()
	if s.kind == typeCounter {
		return float64(bits)
	}
	return math.Float64frombits(bits)
}

// WriteJSON writes the snapshot as pretty-printed JSON matching the
// protocol metrics snapshot shape: generated_at, version, and series.
func (s Snapshot) WriteJSON(w io.Writer) error {
	if s.Version == "" {
		return fmt.Errorf("metrics: snapshot version is empty")
	}
	generated := s.GeneratedAt
	if generated.IsZero() {
		generated = time.Now().UTC()
	}
	payload := snapshotJSON{
		GeneratedAt: generated.UTC().Format(time.RFC3339),
		Version:     s.Version,
		Series:      s.Series,
	}
	if payload.Series == nil {
		payload.Series = []Sample{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

// RegisterProcess registers the M0 process gauges and sets their values.
func RegisterProcess(r *Registry, version, commit string, start time.Time) error {
	build, err := r.Gauge(NameBuildInfo, Labels{"version": version, "commit": commit})
	if err != nil {
		return err
	}
	build.Set(1)

	startGauge, err := r.Gauge(NameStartTime, nil)
	if err != nil {
		return err
	}
	startGauge.Set(float64(start.Unix()))

	if _, err := r.Gauge(NameSeries, nil); err != nil {
		return err
	}
	return nil
}

func copyLabels(in Labels) Labels {
	out := make(Labels, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func seriesKey(name string, labels Labels) string {
	return name + "\xff" + labelsKey(labels)
}

func labelsKey(labels Labels) string {
	if len(labels) == 0 {
		return ""
	}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(labels[k])
	}
	return b.String()
}
