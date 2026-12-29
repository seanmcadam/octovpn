// SPDX-License-Identifier: GPL-2.0-only

package log

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

// InSystemd reports whether the process is running under systemd, using
// the same environment variables PLAN.md names: JOURNAL_STREAM or
// INVOCATION_ID.
func InSystemd() bool {
	return os.Getenv("JOURNAL_STREAM") != "" || os.Getenv("INVOCATION_ID") != ""
}

// Format is the log output encoding.
type Format int

const (
	FormatText Format = iota
	FormatJSON
	FormatJournal
)

// ParseFormat parses a config log.format value.
func ParseFormat(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto":
		return "auto", nil
	case "text":
		return "text", nil
	case "json":
		return "json", nil
	case "journal":
		return "journal", nil
	default:
		return "", fmt.Errorf("unknown log format %q", s)
	}
}

// ResolveFormat maps log.format to an output encoding. auto is journal
// under systemd, text on a terminal, and JSON otherwise.
func ResolveFormat(name string) Format {
	switch name {
	case "text":
		return FormatText
	case "json":
		return FormatJSON
	case "journal":
		return FormatJournal
	default:
		return DetectFormat()
	}
}

// DetectFormat chooses journal output under systemd, text on a terminal,
// and JSON otherwise.
func DetectFormat() Format {
	if InSystemd() {
		return FormatJournal
	}
	if isTerminal(os.Stderr) {
		return FormatText
	}
	return FormatJSON
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	_, err := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS)
	return err == nil
}
