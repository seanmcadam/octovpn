// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestFlagErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--nope"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("bad flag exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"--mode", "loop", "--family", "ipx"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("bad family exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"--mode", "loop", "--rate-pps", "0"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("bad rate exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"--mode", "loop", "--log-level", "VERBOSE"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("bad log level exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"--mode", "generator", "--packet-size", "8", "--count", "1"}, bytes.NewReader(nil), &stdout, &stderr); code != 1 {
		t.Fatalf("short generator packet exit %d stderr %q", code, stderr.String())
	}
}

func TestSinkStdioAndMetricsDash(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		pkt, err := endpoint.BuildPacket(fam, 1, 1000, endpoint.DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		var in bytes.Buffer
		if err := writeStdio(&in, pkt); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := run([]string{"--mode", "sink", "--stdio", "--metrics", "-", "--log-level", "ERR"}, &in, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit %d stderr %q", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), `"sink_discarded_total"`) {
			t.Fatalf("metrics missing sink counter:\n%s", stdout.String())
		}
	})
}

func TestGeneratorStdioAndDrain(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		var stdout, stderr bytes.Buffer
		code := run([]string{
			"--mode", "generator", "--family", string(fam), "--count", "1",
			"--interval", "1ns", "--stdio", "--log-level", "ERR",
		}, bytes.NewReader(nil), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("generator stdio eof exit %d stderr %q", code, stderr.String())
		}
		pkt, err := readStdio(&stdout)
		if err != nil {
			t.Fatal(err)
		}
		gotFam, seq, _, ok := endpoint.ParsePacket(pkt)
		if !ok || seq != 1 || gotFam != string(fam) {
			t.Fatalf("generated fam=%s seq=%d ok=%v", gotFam, seq, ok)
		}

		stdout.Reset()
		stderr.Reset()
		code = run([]string{
			"--mode", "generator", "--family", string(fam), "--count", "2",
			"--interval", "1ns", "--log-level", "ERR",
		}, bytes.NewReader(nil), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("generator drain exit %d stderr %q", code, stderr.String())
		}
	})
}

func TestGeneratorStdioReply(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		pkt, err := endpoint.BuildPacket(fam, 1, 1000, endpoint.DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		reply, err := endpoint.Bounce(pkt)
		if err != nil {
			t.Fatal(err)
		}
		var in bytes.Buffer
		if err := writeStdio(&in, reply); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := run([]string{
			"--mode", "generator", "--family", string(fam), "--count", "1",
			"--interval", "1ns", "--stdio", "--log-level", "ERR",
		}, &in, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit %d stderr %q", code, stderr.String())
		}
		got, err := readStdio(&stdout)
		if err != nil {
			t.Fatal(err)
		}
		_, seq, _, ok := endpoint.ParsePacket(got)
		if !ok || seq != 1 {
			t.Fatalf("seq=%d ok=%v", seq, ok)
		}
	})
}

func TestMetricsFileErrorAndStdioFraming(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "sink", "--metrics", filepath.Join(t.TempDir(), "missing", "m.json"), "--log-level", "ERR"}, bytes.NewReader(nil), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("metrics path exit %d, want 1", code)
	}

	if _, err := readStdio(bytes.NewReader([]byte{0, 0})); err == nil {
		t.Fatal("empty stdio packet accepted")
	}
	if _, err := readStdio(bytes.NewReader([]byte{0, 4, 1, 2})); err == nil {
		t.Fatal("truncated stdio packet accepted")
	}
	if err := writeStdio(&bytes.Buffer{}, make([]byte, 65536)); err == nil {
		t.Fatal("oversize stdio packet accepted")
	}

	var hdr [2]byte
	binary.BigEndian.PutUint16(hdr[:], 1)
	if err := writeStdio(errWriter{}, []byte{1}); err == nil {
		t.Fatal("write error ignored")
	}
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }
