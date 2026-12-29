// SPDX-License-Identifier: GPL-2.0-only

package metrics

import (
	"testing"

	prod "github.com/seanmcadam/octovpn/internal/metrics"
)

func TestEqualSnapshotAndJSON(t *testing.T) {
	r := prod.New()
	c, err := r.Counter("path_tx_frames_total", prod.Labels{"path": "wan", "family": "ipv4"})
	if err != nil {
		t.Fatal(err)
	}
	c.Add(3)
	labels := prod.Labels{"family": "ipv4", "path": "wan"}
	Equal(t, r.Snapshot(), "path_tx_frames_total", labels, 3)
	EqualJSON(t, r, "v0.0.1-dev", "path_tx_frames_total", labels, 3)
}

func TestMissingSeries(t *testing.T) {
	r := prod.New()
	if _, err := Value(r.Snapshot(), "missing_total", nil); err == nil {
		t.Fatal("expected missing series error")
	}
}

func TestAtLeast(t *testing.T) {
	r := prod.New()
	c, err := r.Counter("events_total", nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Add(4)
	AtLeast(t, r.Snapshot(), "events_total", nil, 4)
	AtLeast(t, r.Snapshot(), "events_total", nil, 1)
}
