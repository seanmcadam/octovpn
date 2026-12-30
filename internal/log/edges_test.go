// SPDX-License-Identifier: GPL-2.0-only

package log

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func TestNewAndLevelHelpers(t *testing.T) {
	if _, err := New(Options{Version: "v"}); err == nil {
		t.Fatal("nil output accepted")
	}
	if _, err := New(Options{Output: io.Discard}); err == nil {
		t.Fatal("empty version accepted")
	}
	lg, err := New(Options{Level: 99, Output: io.Discard, Version: "v0.0.1-dev"})
	if err != nil {
		t.Fatal(err)
	}
	if lg.opts.Level != DefaultLevel {
		t.Fatalf("invalid level stored as %s", lg.opts.Level)
	}
	if lg.Slog() == nil || lg.Ring() == nil {
		t.Fatal("logger accessors")
	}

	if Level(-1).String() != "LEVEL(-1)" {
		t.Fatalf("unknown level string %q", Level(-1).String())
	}
	priorities := map[Level]int{
		LevelEmerg: 0, LevelAlert: 1, LevelCrit: 2, LevelErr: 3,
		LevelWarning: 4, LevelNotice: 5, LevelInfo: 6, LevelDebug: 7,
	}
	for level, want := range priorities {
		if got := level.SyslogPriority(); got != want {
			t.Errorf("%s priority %d, want %d", level, got, want)
		}
	}
	if Level(99).SyslogPriority() != 7 {
		t.Fatal("unknown priority")
	}
	if Level(99).slog() != slog.LevelInfo {
		t.Fatal("unknown slog mapping")
	}

	names := []string{"EMERG", "ALERT", "CRIT", "ERR", "ERROR", "WARNING", "WARN", "NOTICE", "INFO", "DEBUG"}
	for _, name := range names {
		if _, err := ParseLevel(name); err != nil {
			t.Errorf("ParseLevel(%s): %v", name, err)
		}
	}

	for _, tc := range []struct {
		in, want string
	}{
		{"", "auto"}, {"AUTO", "auto"}, {"text", "text"}, {"JSON", "json"}, {"journal", "journal"},
	} {
		got, err := ParseFormat(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("ParseFormat(%q) = %q %v, want %q", tc.in, got, err, tc.want)
		}
	}
	if _, err := ParseFormat("xml"); err == nil {
		t.Fatal("unknown format accepted")
	}
	if ResolveFormat("text") != FormatText || ResolveFormat("json") != FormatJSON || ResolveFormat("journal") != FormatJournal {
		t.Fatal("ResolveFormat named values")
	}
	if isTerminal(nil) {
		t.Fatal("nil file reported as terminal")
	}
}

func TestFormatsLevelsAndReload(t *testing.T) {
	var buf bytes.Buffer
	lg, err := New(Options{
		Level: LevelDebug, Format: FormatJSON, Output: &buf, Version: "v0.0.1-dev", RingSize: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	lg.Emerg(msgcode.StartupFailed, "core", "", "")
	lg.Alert(msgcode.StartupFailed, "core", "", "alert")
	lg.Crit(msgcode.StartupFailed, "core", "", "crit")
	lg.Warning(msgcode.StartupFailed, "core", "", "warn")
	lg.Notice(msgcode.DaemonReady, "core", "", "notice")
	lg.Debug(msgcode.DaemonReady, "core", "", "debug")
	lg.Emit(LevelInfo, "OVPN-E9999", "core", "", "")
	lg.Info(msgcode.DaemonReady, "core", "", "quoted value", "peer", "a b")
	if !strings.Contains(buf.String(), `"level":"EMERG"`) && !strings.Contains(buf.String(), `"level": "EMERG"`) {
		// json.Marshal uses no space after colon
		if !strings.Contains(buf.String(), `"level":"EMERG"`) {
			t.Fatalf("json output:\n%s", buf.String())
		}
	}
	if !strings.Contains(buf.String(), `peer="a b"`) && !strings.Contains(buf.String(), `"peer":"a b"`) {
		t.Fatalf("quoted field missing:\n%s", buf.String())
	}

	lg.SetFormat(FormatText)
	lg.SetLevel(LevelErr)
	lg.SetSubsystems(nil)
	lg.SetRingSize(2)
	buf.Reset()
	lg.Info(msgcode.DaemonReady, "core", "", "hidden")
	lg.Error(msgcode.StartupFailed, "core", "x", "shown")
	if strings.Contains(buf.String(), "hidden") || !strings.Contains(buf.String(), "shown") {
		t.Fatalf("reload filtering failed:\n%s", buf.String())
	}

	func() {
		defer lg.Recover()
	}()

	lg.Slog().Error("plain slog", "subsystem", "core")
	lg.Slog().Info("no attrs")
	_ = lg.Slog().With("k", "v")
	_ = lg.Slog().WithGroup("g")
}

func TestHandleWriteErrorAndDisabledSlog(t *testing.T) {
	lg, err := New(Options{Level: LevelErr, Format: FormatText, Output: failWriter{}, Version: "v"})
	if err != nil {
		t.Fatal(err)
	}
	lg.Error(msgcode.StartupFailed, "core", "x", "fail")

	quiet, err := New(Options{Level: LevelErr, Format: FormatText, Output: io.Discard, Version: "v"})
	if err != nil {
		t.Fatal(err)
	}
	if quiet.Slog().Enabled(context.TODO(), slog.LevelInfo) {
		t.Fatal("INFO enabled at ERR")
	}
	quiet.SetSubsystems(map[string]Level{"path": LevelDebug})
	if !quiet.Slog().Enabled(context.TODO(), slog.LevelDebug) {
		t.Fatal("subsystem override should enable debug in Enabled()")
	}
}

func TestSourceOfUnknownPC(t *testing.T) {
	file, line, fn := sourceOf(0)
	if file != "unknown" || line != 0 || fn != "unknown" {
		t.Fatalf("sourceOf(0) = %s:%d %s", file, line, fn)
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestJournalDetectionStillCLIWithoutEnv(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	if InSystemd() {
		t.Fatal("unexpected systemd env")
	}
	_ = os.Stderr
}
