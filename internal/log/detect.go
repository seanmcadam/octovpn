// SPDX-License-Identifier: GPL-2.0-only

package log

import "os"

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

// DetectFormat chooses journal output under systemd and readable text
// otherwise. M2 config can override this through Options.Format.
func DetectFormat() Format {
	if InSystemd() {
		return FormatJournal
	}
	return FormatText
}
