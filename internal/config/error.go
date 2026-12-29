// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"fmt"
	"strings"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// Issue is one validation failure: a catalog code, the JSON path, and the reason.
type Issue struct {
	Code   msgcode.Code
	Path   string
	Reason string
}

func (i Issue) Error() string {
	path := i.Path
	if path == "" {
		path = "$"
	}
	return fmt.Sprintf("%s %s: %s", i.Code, path, i.Reason)
}

// Issues is a list of validation failures.
type Issues []Issue

// Unwrap lets errors.As walk each issue.
func (is Issues) Unwrap() []error {
	out := make([]error, len(is))
	for i, iss := range is {
		out[i] = iss
	}
	return out
}

func (is Issues) Error() string {
	if len(is) == 0 {
		return "invalid config"
	}
	parts := make([]string, len(is))
	for i, issue := range is {
		parts[i] = issue.Error()
	}
	return strings.Join(parts, "\n")
}

func issue(code msgcode.Code, path, reason string) Issue {
	if path == "" {
		path = "$"
	}
	return Issue{Code: code, Path: path, Reason: reason}
}
