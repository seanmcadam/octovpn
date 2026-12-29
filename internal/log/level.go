// SPDX-License-Identifier: GPL-2.0-only

// Package log is the process logger: log/slog with syslog levels, catalog
// codes, source location, and CLI or journal output.
package log

import (
	"fmt"
	"log/slog"
	"strings"
)

// Level is a syslog severity. Higher values are more severe. A configured
// level emits that level and every more severe level. DEBUG is the most
// verbose.
type Level int

const (
	LevelDebug   Level = iota // 0, most verbose
	LevelInfo                 // 1, default
	LevelNotice               // 2
	LevelWarning              // 3
	LevelErr                  // 4
	LevelCrit                 // 5
	LevelAlert                // 6
	LevelEmerg                // 7, least verbose
)

const DefaultLevel = LevelInfo

// syslog names, most severe first.
var levelNames = [...]string{
	LevelDebug:   "DEBUG",
	LevelInfo:    "INFO",
	LevelNotice:  "NOTICE",
	LevelWarning: "WARNING",
	LevelErr:     "ERR",
	LevelCrit:    "CRIT",
	LevelAlert:   "ALERT",
	LevelEmerg:   "EMERG",
}

func (l Level) String() string {
	if l < LevelDebug || l > LevelEmerg {
		return fmt.Sprintf("LEVEL(%d)", int(l))
	}
	return levelNames[l]
}

// SyslogPriority is the RFC 5424 severity number (0 emerg through 7 debug).
func (l Level) SyslogPriority() int {
	switch l {
	case LevelEmerg:
		return 0
	case LevelAlert:
		return 1
	case LevelCrit:
		return 2
	case LevelErr:
		return 3
	case LevelWarning:
		return 4
	case LevelNotice:
		return 5
	case LevelInfo:
		return 6
	default:
		return 7
	}
}

func (l Level) slog() slog.Level {
	// slog: higher number = more severe. DEBUG=-4, INFO=0, then +1 per step.
	switch l {
	case LevelDebug:
		return slog.LevelDebug
	case LevelInfo:
		return slog.LevelInfo
	case LevelNotice:
		return slog.LevelInfo + 1
	case LevelWarning:
		return slog.LevelWarn
	case LevelErr:
		return slog.LevelError
	case LevelCrit:
		return slog.LevelError + 1
	case LevelAlert:
		return slog.LevelError + 2
	case LevelEmerg:
		return slog.LevelError + 3
	default:
		return slog.LevelInfo
	}
}

func levelFromSlog(l slog.Level) Level {
	switch {
	case l >= slog.LevelError+3:
		return LevelEmerg
	case l >= slog.LevelError+2:
		return LevelAlert
	case l >= slog.LevelError+1:
		return LevelCrit
	case l >= slog.LevelError:
		return LevelErr
	case l >= slog.LevelWarn:
		return LevelWarning
	case l >= slog.LevelInfo+1:
		return LevelNotice
	case l >= slog.LevelInfo:
		return LevelInfo
	default:
		return LevelDebug
	}
}

// LevelFromSeverity maps a catalog severity to the syslog level
// implementations MUST use when they emit the record. Catalog vocabulary
// is error, warning, notice, and crit.
func LevelFromSeverity(severity string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "crit":
		return LevelCrit, nil
	case "error":
		return LevelErr, nil
	case "warning":
		return LevelWarning, nil
	case "notice":
		return LevelNotice, nil
	default:
		return 0, fmt.Errorf("unknown catalog severity %q", severity)
	}
}

// ParseLevel parses a syslog level name.
func ParseLevel(s string) (Level, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "EMERG":
		return LevelEmerg, nil
	case "ALERT":
		return LevelAlert, nil
	case "CRIT":
		return LevelCrit, nil
	case "ERR", "ERROR":
		return LevelErr, nil
	case "WARNING", "WARN":
		return LevelWarning, nil
	case "NOTICE":
		return LevelNotice, nil
	case "INFO":
		return LevelInfo, nil
	case "DEBUG":
		return LevelDebug, nil
	default:
		return 0, fmt.Errorf("unknown log level %q", s)
	}
}

// Enabled reports whether a record at rec is emitted when the configured
// minimum is min. More verbose records have a lower Level value.
func Enabled(rec, min Level) bool {
	return rec >= min
}
