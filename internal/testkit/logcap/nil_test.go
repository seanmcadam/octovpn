// SPDX-License-Identifier: GPL-2.0-only

package logcap

import (
	"testing"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func TestNilCaptureIsEmpty(t *testing.T) {
	var c *Capture
	if c.Output() != "" {
		t.Fatalf("nil output = %q", c.Output())
	}
	if c.Records() != nil {
		t.Fatalf("nil records = %+v", c.Records())
	}
	if c.HasCode(msgcode.DaemonReady) {
		t.Fatal("nil capture reported a code")
	}

	empty := &Capture{}
	if empty.Output() != "" {
		t.Fatalf("empty output = %q", empty.Output())
	}
	if empty.Records() != nil {
		t.Fatalf("empty records = %+v", empty.Records())
	}
	if empty.HasCode(msgcode.DaemonReady) {
		t.Fatal("empty capture reported a code")
	}
}

func TestHasCodeMiss(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	c.Logger.Info(msgcode.DaemonReady, "core", "", "ready")
	if c.HasCode(msgcode.StartupFailed) {
		t.Fatal("unexpected code match")
	}
}
