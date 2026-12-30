// SPDX-License-Identifier: GPL-2.0-only

package log

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func TestResolveFormatAutoAndEmptyFields(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	got := ResolveFormat("auto")
	if got != FormatJSON && got != FormatText {
		t.Fatalf("auto format = %v", got)
	}
	if DetectFormat() != got && DetectFormat() != FormatJournal {
		t.Fatalf("DetectFormat = %v", DetectFormat())
	}

	var buf bytes.Buffer
	lg, err := New(Options{Level: LevelDebug, Format: FormatText, Output: &buf, Version: "v"})
	if err != nil {
		t.Fatal(err)
	}
	lg.Slog().Info("bare")
	if !strings.Contains(buf.String(), "subsystem=core") {
		t.Fatalf("default subsystem missing:\n%s", buf.String())
	}
	lg.Info(msgcode.DaemonReady, "core", "", "ready", "empty", "")
}

func TestSourceOfStdlibPath(t *testing.T) {
	pc, _, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	file, _, _ := sourceOf(pc)
	if file == "" {
		t.Fatal("empty source")
	}
	pcs := make([]uintptr, 8)
	n := runtime.Callers(0, pcs)
	found := false
	for i := 0; i < n; i++ {
		file, _, _ := sourceOf(pcs[i])
		if file != "" && !strings.Contains(file, "internal/") && !strings.Contains(file, "cmd/") {
			found = true
			break
		}
	}
	if !found {
		t.Log("no stdlib frame found; base-name branch may stay uncovered")
	}
}
