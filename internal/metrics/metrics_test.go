// SPDX-License-Identifier: GPL-2.0-only

package metrics

import (
	"bytes"
	"encoding/json"
	"sync"
	"testing"
	"time"
)

func decodeSnapshot(t *testing.T, r *Registry) snapshotJSON {
	t.Helper()
	snap := r.Snapshot()
	snap.Version = "v0.0.1-dev"
	var buf bytes.Buffer
	if err := snap.WriteJSON(&buf); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("\n  ")) {
		t.Fatalf("snapshot JSON is not pretty-printed:\n%s", buf.Bytes())
	}
	var decoded snapshotJSON
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal snapshot: %v\n%s", err, buf.Bytes())
	}
	if decoded.Version != "v0.0.1-dev" {
		t.Fatalf("version = %q", decoded.Version)
	}
	if decoded.GeneratedAt == "" {
		t.Fatal("generated_at is empty")
	}
	return decoded
}

func findSample(t *testing.T, snap snapshotJSON, name string, labels Labels) Sample {
	t.Helper()
	want := labelsKey(labels)
	for _, s := range snap.Series {
		if s.Name == name && labelsKey(s.Labels) == want {
			return s
		}
	}
	t.Fatalf("series %s%v not found in snapshot %+v", name, labels, snap.Series)
	return Sample{}
}

func TestCounterSnapshot(t *testing.T) {
	r := New()
	c, err := r.Counter("test_events_total", nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Inc()
	c.Add(4)

	got := findSample(t, decodeSnapshot(t, r), "test_events_total", nil)
	if got.Type != typeCounter {
		t.Fatalf("type = %q, want counter", got.Type)
	}
	if got.Value != 5 {
		t.Fatalf("value = %v, want 5", got.Value)
	}
}

func TestGaugeSnapshot(t *testing.T) {
	r := New()
	g, err := r.Gauge("test_level", nil)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(3)
	g.Add(1.5)
	g.Add(-0.5)

	got := findSample(t, decodeSnapshot(t, r), "test_level", nil)
	if got.Type != typeGauge {
		t.Fatalf("type = %q, want gauge", got.Type)
	}
	if got.Value != 4 {
		t.Fatalf("value = %v, want 4", got.Value)
	}
}

func TestLabelsDistinguishSeries(t *testing.T) {
	r := New()
	a, err := r.Counter("path_tx_frames_total", Labels{"path": "wan", "family": "ipv4"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.Counter("path_tx_frames_total", Labels{"family": "ipv6", "path": "wan"})
	if err != nil {
		t.Fatal(err)
	}
	same, err := r.Counter("path_tx_frames_total", Labels{"path": "wan", "family": "ipv4"})
	if err != nil {
		t.Fatal(err)
	}
	a.Add(2)
	same.Add(3)
	b.Add(7)

	snap := decodeSnapshot(t, r)
	gotA := findSample(t, snap, "path_tx_frames_total", Labels{"path": "wan", "family": "ipv4"})
	gotB := findSample(t, snap, "path_tx_frames_total", Labels{"path": "wan", "family": "ipv6"})
	if gotA.Value != 5 {
		t.Fatalf("ipv4 value = %v, want 5", gotA.Value)
	}
	if gotB.Value != 7 {
		t.Fatalf("ipv6 value = %v, want 7", gotB.Value)
	}
}

func TestConcurrentCounterUpdates(t *testing.T) {
	r := New()
	c, err := r.Counter("test_concurrent_total", nil)
	if err != nil {
		t.Fatal(err)
	}

	const goroutines = 8
	const incs = 1000
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < incs; j++ {
				c.Inc()
			}
		}()
	}
	wg.Wait()

	got := findSample(t, decodeSnapshot(t, r), "test_concurrent_total", nil)
	want := float64(goroutines * incs)
	if got.Value != want {
		t.Fatalf("value = %v, want %v", got.Value, want)
	}
}

func TestTypeConflict(t *testing.T) {
	r := New()
	if _, err := r.Counter("conflict", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Gauge("conflict", nil); err == nil {
		t.Fatal("expected type conflict error")
	}
}

func TestEmptyNameRejected(t *testing.T) {
	r := New()
	if _, err := r.Counter("", nil); err == nil {
		t.Fatal("expected empty name error")
	}
}

func TestRegisterProcessMetrics(t *testing.T) {
	r := New()
	start := time.Unix(1_700_000_000, 0)
	if err := RegisterProcess(r, "v0.0.1-dev", "abc123", start); err != nil {
		t.Fatal(err)
	}

	snap := decodeSnapshot(t, r)
	build := findSample(t, snap, NameBuildInfo, Labels{"version": "v0.0.1-dev", "commit": "abc123"})
	if build.Type != typeGauge || build.Value != 1 {
		t.Fatalf("build_info = %+v", build)
	}
	st := findSample(t, snap, NameStartTime, nil)
	if st.Type != typeGauge || st.Value != float64(start.Unix()) {
		t.Fatalf("start_time = %+v", st)
	}
	series := findSample(t, snap, NameSeries, nil)
	if series.Type != typeGauge || series.Value != 3 {
		t.Fatalf("metrics_series = %+v, want 3", series)
	}

	if _, err := r.Counter("later_total", nil); err != nil {
		t.Fatal(err)
	}
	series = findSample(t, decodeSnapshot(t, r), NameSeries, nil)
	if series.Value != 4 {
		t.Fatalf("metrics_series after extra register = %v, want 4", series.Value)
	}
}

func TestWriteJSONRequiresVersion(t *testing.T) {
	r := New()
	var buf bytes.Buffer
	if err := r.Snapshot().WriteJSON(&buf); err == nil {
		t.Fatal("expected error for empty version")
	}
}
