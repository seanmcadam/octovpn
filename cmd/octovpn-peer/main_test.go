// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestMain(m *testing.M) { family.Main(m) }

func TestLoopModeWritesSnapshot(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		dir := t.TempDir()
		metricsPath := filepath.Join(dir, "metrics.json")
		pkt, err := endpoint.BuildPacket(fam, 1, 1000, endpoint.DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		var in bytes.Buffer
		if err := writeStdio(&in, pkt); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := run([]string{"--mode", "loop", "--stdio", "--metrics", metricsPath, "--log-level", "ERR"}, &in, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit %d stderr %q", code, stderr.String())
		}
		bounced, err := readStdio(&stdout)
		if err != nil {
			t.Fatal(err)
		}
		_, seq, _, ok := endpoint.ParsePacket(bounced)
		if !ok || seq != 1 || !endpoint.IsLoopReply(bounced, endpoint.DefaultAddrs()) {
			t.Fatalf("bounce seq=%d ok=%v", seq, ok)
		}

		raw, err := os.ReadFile(metricsPath)
		if err != nil {
			t.Fatal(err)
		}
		var snap struct {
			Series []metrics.Sample `json:"series"`
		}
		if err := json.Unmarshal(raw, &snap); err != nil {
			t.Fatal(err)
		}
		var bouncedCount, written float64
		for _, s := range snap.Series {
			if s.Name == "loop_bounced_total" && s.Labels["endpoint"] == "loop" {
				bouncedCount = s.Value
			}
			if s.Name == "endpoint_packets_written_total" && s.Labels["family"] == string(fam) {
				written = s.Value
			}
		}
		if bouncedCount != 1 {
			t.Fatalf("loop_bounced_total = %v, want 1; snapshot %s", bouncedCount, raw)
		}
		if written != 1 {
			t.Fatalf("endpoint_packets_written_total{family=%s} = %v, want 1", fam, written)
		}
	})
}

func TestModeRequired(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
}
