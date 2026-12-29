// SPDX-License-Identifier: GPL-2.0-only

// Package metrics asserts series from a Registry snapshot or its JSON.
// It uses the process metrics registry; it does not keep a second one.
package metrics

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"testing"

	prod "github.com/seanmcadam/octovpn/internal/metrics"
)

type snapshotJSON struct {
	GeneratedAt string        `json:"generated_at"`
	Version     string        `json:"version"`
	Series      []prod.Sample `json:"series"`
}

// Find returns the sample for name and labels.
func Find(snap prod.Snapshot, name string, labels prod.Labels) (prod.Sample, bool) {
	want := labelsKey(labels)
	for _, s := range snap.Series {
		if s.Name == name && labelsKey(s.Labels) == want {
			return s, true
		}
	}
	return prod.Sample{}, false
}

// Value returns the sample value, or an error when the series is missing.
func Value(snap prod.Snapshot, name string, labels prod.Labels) (float64, error) {
	s, ok := Find(snap, name, labels)
	if !ok {
		return 0, fmt.Errorf("metrics: series %s%v not found", name, labels)
	}
	return s.Value, nil
}

// Equal fails t unless the snapshot series equals want.
func Equal(t testing.TB, snap prod.Snapshot, name string, labels prod.Labels, want float64) {
	t.Helper()
	got, err := Value(snap, name, labels)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%s%v = %v, want %v", name, labels, got, want)
	}
}

// AtLeast fails t unless the snapshot series is >= want.
func AtLeast(t testing.TB, snap prod.Snapshot, name string, labels prod.Labels, want float64) {
	t.Helper()
	got, err := Value(snap, name, labels)
	if err != nil {
		t.Fatal(err)
	}
	if got < want {
		t.Fatalf("%s%v = %v, want >= %v", name, labels, got, want)
	}
}

// SnapshotJSON encodes r as pretty JSON with version and decodes it.
func SnapshotJSON(r *prod.Registry, version string) (prod.Snapshot, []byte, error) {
	if r == nil {
		return prod.Snapshot{}, nil, fmt.Errorf("metrics: nil registry")
	}
	snap := r.Snapshot()
	snap.Version = version
	var buf bytes.Buffer
	if err := snap.WriteJSON(&buf); err != nil {
		return prod.Snapshot{}, nil, err
	}
	raw := buf.Bytes()
	if !bytes.Contains(raw, []byte("\n  ")) {
		return prod.Snapshot{}, raw, fmt.Errorf("metrics: snapshot JSON is not pretty-printed")
	}
	var decoded snapshotJSON
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return prod.Snapshot{}, raw, err
	}
	return prod.Snapshot{Series: decoded.Series, Version: decoded.Version}, raw, nil
}

// EqualJSON fails t unless the pretty JSON snapshot series equals want.
func EqualJSON(t testing.TB, r *prod.Registry, version, name string, labels prod.Labels, want float64) {
	t.Helper()
	snap, _, err := SnapshotJSON(r, version)
	if err != nil {
		t.Fatal(err)
	}
	Equal(t, snap, name, labels, want)
}

func labelsKey(labels prod.Labels) string {
	if len(labels) == 0 {
		return ""
	}
	// Match registry ordering: sorted keys, key=value joined by comma.
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b bytes.Buffer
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
