// SPDX-License-Identifier: GPL-2.0-only

// Package version holds the software version string embedded at link time.
package version

const fallback = "v0.0.1-dev"

// Version is the software version. Override at link time with:
//
//	-ldflags "-X github.com/seanmcadam/octovpn/internal/version.Version=$(git describe --tags --dirty)"
//
// When the linker does not set it, Version is v0.0.1-dev.
var Version = fallback

// Commit is the VCS revision. Override at link time with:
//
//	-ldflags "-X github.com/seanmcadam/octovpn/internal/version.Commit=$(git rev-parse HEAD)"
var Commit = "unknown"

// String returns the embedded version, or the fallback when Version is empty.
func String() string {
	if Version == "" {
		return fallback
	}
	return Version
}

// CommitID returns the build commit, or "unknown" when the build has no git info.
func CommitID() string {
	if Commit == "" {
		return "unknown"
	}
	return Commit
}
