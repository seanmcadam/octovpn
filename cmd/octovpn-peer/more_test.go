// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestStdioErrorPaths(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		var stdout, stderr bytes.Buffer
		if code := run([]string{"--mode", "loop", "--stdio", "--log-level", "ERR"}, bytes.NewReader([]byte{0, 0}), &stdout, &stderr); code != 1 {
			t.Fatalf("empty loop packet exit %d", code)
		}

		pkt, err := endpoint.BuildPacket(fam, 1, 1, endpoint.DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		var in bytes.Buffer
		if err := writeStdio(&in, pkt); err != nil {
			t.Fatal(err)
		}
		stdout.Reset()
		stderr.Reset()
		if code := run([]string{"--mode", "loop", "--stdio", "--log-level", "ERR"}, &in, failWriter{}, &stderr); code != 1 {
			t.Fatalf("loop write fail exit %d stderr %q", code, stderr.String())
		}

		in.Reset()
		if err := writeStdio(&in, []byte{1, 2, 3}); err != nil {
			t.Fatal(err)
		}
		stdout.Reset()
		stderr.Reset()
		if code := run([]string{"--mode", "sink", "--stdio", "--log-level", "ERR"}, &in, &stdout, &stderr); code != 1 {
			t.Fatalf("sink bad packet exit %d", code)
		}

		stdout.Reset()
		stderr.Reset()
		if code := run([]string{"--mode", "generator", "--family", string(fam), "--count", "1", "--interval", "1ns", "--stdio", "--log-level", "ERR"}, bytes.NewReader([]byte{0, 4, 1}), &stdout, &stderr); code != 1 {
			t.Fatalf("generator truncated reply exit %d stderr %q", code, stderr.String())
		}
	})
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }
