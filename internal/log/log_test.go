// SPDX-License-Identifier: GPL-2.0-only

package log

import (
	"bytes"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func testLogger(t *testing.T, level Level, format Format) (*Logger, *bytes.Buffer, *metrics.Registry) {
	t.Helper()
	var buf bytes.Buffer
	reg := metrics.New()
	lg, err := New(Options{
		Level:    level,
		Format:   format,
		Output:   &buf,
		Version:  "v0.0.1-dev",
		Registry: reg,
		RingSize: 8,
	})
	if err != nil {
		t.Fatal(err)
	}
	return lg, &buf, reg
}

func TestLevelFiltering(t *testing.T) {
	lg, buf, _ := testLogger(t, LevelInfo, FormatText)
	lg.Debug(msgcode.DaemonReady, "core", "", "debug line")
	lg.Info(msgcode.DaemonReady, "core", "", "info line")
	lg.Error(msgcode.StartupFailed, "core", "boom", "startup failed")
	out := buf.String()
	if strings.Contains(out, "debug line") {
		t.Fatalf("DEBUG emitted at INFO:\n%s", out)
	}
	if !strings.Contains(out, "info line") || !strings.Contains(out, "startup failed") {
		t.Fatalf("missing INFO/ERR:\n%s", out)
	}
}

func TestEachLevelIncludesMoreSevere(t *testing.T) {
	levels := []Level{LevelEmerg, LevelAlert, LevelCrit, LevelErr, LevelWarning, LevelNotice, LevelInfo, LevelDebug}
	for i, min := range levels {
		for j, rec := range levels {
			want := rec >= min
			if Enabled(rec, min) != want {
				t.Errorf("Enabled(%s, min %s) = %v, want %v (i=%d j=%d)", rec, min, Enabled(rec, min), want, i, j)
			}
		}
	}
}

func TestSubsystemOverride(t *testing.T) {
	lg, buf, _ := testLogger(t, LevelInfo, FormatText)
	lg.SetSubsystems(map[string]Level{"path": LevelDebug})
	lg.Debug(msgcode.PathUp, "path", "", "path debug")
	lg.Debug(msgcode.DaemonReady, "core", "", "core debug")
	out := buf.String()
	if !strings.Contains(out, "path debug") {
		t.Fatalf("path DEBUG override missed:\n%s", out)
	}
	if strings.Contains(out, "core debug") {
		t.Fatalf("core DEBUG leaked at INFO:\n%s", out)
	}
}

func TestRequiredFieldsAndSource(t *testing.T) {
	lg, buf, _ := testLogger(t, LevelDebug, FormatText)
	lg.Info(msgcode.DaemonReady, "core", "started", "daemon ready")
	out := buf.String()
	for _, want := range []string{"level=INFO", "code=OVPN-N1001", "msg=", "subsystem=core", "reason=started", "version=v0.0.1-dev", "src=internal/log/log_test.go:", "func="} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
	if !strings.Contains(out, "TestRequiredFieldsAndSource") {
		t.Errorf("function name missing: %q", out)
	}
}

func TestStackOnError(t *testing.T) {
	lg, buf, _ := testLogger(t, LevelDebug, FormatText)
	lg.Info(msgcode.DaemonReady, "core", "", "no stack")
	if strings.Contains(buf.String(), "stack=") {
		t.Fatalf("INFO should not carry a stack:\n%s", buf.String())
	}
	buf.Reset()
	lg.Error(msgcode.StartupFailed, "core", "boom", "startup failed")
	if !strings.Contains(buf.String(), "stack=") {
		t.Fatalf("ERR missing stack:\n%s", buf.String())
	}
}

func TestCatalogSeverityMapsToSyslog(t *testing.T) {
	cases := []struct {
		severity string
		want     Level
	}{
		{"error", LevelErr},
		{"warning", LevelWarning},
		{"notice", LevelNotice},
		{"crit", LevelCrit},
	}
	for _, tc := range cases {
		got, err := LevelFromSeverity(tc.severity)
		if err != nil {
			t.Errorf("LevelFromSeverity(%q): %v", tc.severity, err)
			continue
		}
		if got != tc.want {
			t.Errorf("LevelFromSeverity(%q) = %s, want %s", tc.severity, got, tc.want)
		}
	}
	if _, err := LevelFromSeverity("fatal"); err == nil {
		t.Fatal("expected error for unknown catalog severity")
	}

	e, ok := msgcode.Lookup(msgcode.PanicRecovered)
	if !ok {
		t.Fatal("OVPN-E1003 missing from catalog")
	}
	if e.Severity != "crit" {
		t.Fatalf("OVPN-E1003 severity = %q, want crit", e.Severity)
	}
	got, err := LevelFromSeverity(e.Severity)
	if err != nil {
		t.Fatal(err)
	}
	if got != LevelCrit {
		t.Fatalf("OVPN-E1003 maps to %s, want CRIT", got)
	}
}

func TestPanicRecoveredAndLogged(t *testing.T) {
	lg, buf, reg := testLogger(t, LevelDebug, FormatText)
	func() {
		defer lg.Recover()
		panic("worker died")
	}()
	out := buf.String()
	if !strings.Contains(out, "code=OVPN-E1003") || !strings.Contains(out, "level=CRIT") {
		t.Fatalf("panic log = %q", out)
	}
	if !strings.Contains(out, "stack=") {
		t.Fatalf("panic missing stack: %q", out)
	}

	snap := reg.Snapshot()
	var crit, errLevel float64
	for _, s := range snap.Series {
		if s.Name != metrics.NameLogMessages {
			continue
		}
		if s.Labels["code"] != "OVPN-E1003" {
			continue
		}
		switch s.Labels["level"] {
		case "CRIT":
			crit = s.Value
		case "ERR":
			errLevel = s.Value
		}
	}
	if crit != 1 {
		t.Fatalf("log_messages_total{level=CRIT,code=OVPN-E1003} = %v, want 1", crit)
	}
	if errLevel != 0 {
		t.Fatalf("log_messages_total{level=ERR,code=OVPN-E1003} = %v, want 0", errLevel)
	}
}

func TestJournalFormatPriority(t *testing.T) {
	lg, buf, _ := testLogger(t, LevelDebug, FormatJournal)
	lg.Error(msgcode.MissingCapabilities, "priv", "", "missing capabilities", "missing", "cap_net_admin")
	out := buf.String()
	if !strings.HasPrefix(out, "<3>") {
		t.Fatalf("journal line = %q, want <3> prefix", out)
	}
	if !strings.Contains(out, "code=OVPN-E6001") {
		t.Fatalf("journal line = %q", out)
	}
}

func TestJournalDetection(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	if InSystemd() {
		t.Fatal("expected CLI mode")
	}
	if DetectFormat() != FormatJSON && DetectFormat() != FormatText {
		t.Fatal("CLI format should be text on a terminal or JSON otherwise")
	}
	t.Setenv("JOURNAL_STREAM", "8:1234")
	if !InSystemd() || DetectFormat() != FormatJournal {
		t.Fatal("JOURNAL_STREAM should select journal format")
	}
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "abc")
	if !InSystemd() || DetectFormat() != FormatJournal {
		t.Fatal("INVOCATION_ID should select journal format")
	}
}

func TestLogMetricsSnapshot(t *testing.T) {
	lg, _, reg := testLogger(t, LevelInfo, FormatText)
	lg.Info(msgcode.DaemonReady, "core", "", "daemon ready")
	lg.Info(msgcode.DaemonReady, "core", "", "daemon ready")
	lg.Error(msgcode.StartupFailed, "core", "x", "startup failed")

	snap := reg.Snapshot()
	var ready, failed float64
	for _, s := range snap.Series {
		if s.Name != metrics.NameLogMessages {
			continue
		}
		if s.Labels["level"] == "INFO" && s.Labels["code"] == "OVPN-N1001" {
			ready = s.Value
		}
		if s.Labels["level"] == "ERR" && s.Labels["code"] == "OVPN-E1001" {
			failed = s.Value
		}
	}
	if ready != 2 {
		t.Fatalf("ready count = %v, want 2", ready)
	}
	if failed != 1 {
		t.Fatalf("failed count = %v, want 1", failed)
	}
}

func TestRingKeepsRecent(t *testing.T) {
	lg, _, _ := testLogger(t, LevelDebug, FormatText)
	for i := 0; i < 10; i++ {
		lg.Info(msgcode.DaemonReady, "core", "", "n")
	}
	got := lg.Ring().Snapshot()
	if len(got) != 8 {
		t.Fatalf("ring len = %d, want 8", len(got))
	}
}

func TestParseLevel(t *testing.T) {
	got, err := ParseLevel("warning")
	if err != nil || got != LevelWarning {
		t.Fatalf("ParseLevel = %v %v", got, err)
	}
	if _, err := ParseLevel("verbose"); err == nil {
		t.Fatal("expected error")
	}
}
