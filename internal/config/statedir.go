// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"os"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// DefaultStateDir is the system-level state directory.
const DefaultStateDir = "/var/lib/octovpn"

// Process identity hooks. Tests replace them.
var (
	stateGeteuid = os.Geteuid
	stateGetenv  = os.Getenv
)

// SystemLevel reports whether the process runs as root or under systemd.
// systemd is detected from INVOCATION_ID, NOTIFY_SOCKET, or JOURNAL_STREAM.
func SystemLevel() bool {
	if stateGeteuid() == 0 {
		return true
	}
	return stateGetenv("INVOCATION_ID") != "" ||
		stateGetenv("NOTIFY_SOCKET") != "" ||
		stateGetenv("JOURNAL_STREAM") != ""
}

// ResolveStateDir returns the directory used for node.id and other
// persistent state. A missing state_dir is OVPN-E2012 when the process
// is a non-root user outside systemd.
func ResolveStateDir(configured string) (string, error) {
	if configured != "" {
		return configured, nil
	}
	if SystemLevel() {
		return DefaultStateDir, nil
	}
	return "", Issues{issue(msgcode.StateDirRequired, "state_dir", "state_dir is required for a non-root process outside systemd; set state_dir in the config")}
}

// ApplyResolvedStateDir writes the resolved directory onto cfg and fills
// api.tls.state_dir when that key is unset.
func ApplyResolvedStateDir(cfg *Config, dir string) {
	if cfg == nil {
		return
	}
	cfg.StateDir = dir
	if cfg.API == nil {
		cfg.API = &API{}
	}
	if cfg.API.TLS == nil {
		cfg.API.TLS = &TLS{}
	}
	if cfg.API.TLS.StateDir == "" {
		cfg.API.TLS.StateDir = dir
	}
}
