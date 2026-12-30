// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func TestResolveStateDir(t *testing.T) {
	origUID, origEnv := stateGeteuid, stateGetenv
	t.Cleanup(func() {
		stateGeteuid = origUID
		stateGetenv = origEnv
	})

	stateGeteuid = func() int { return 1000 }
	stateGetenv = func(string) string { return "" }
	if _, err := ResolveStateDir(""); err == nil {
		t.Fatal("non-root outside systemd accepted empty state_dir")
	} else if !strings.Contains(err.Error(), string(msgcode.StateDirRequired)) || !strings.Contains(err.Error(), "set state_dir") {
		t.Fatalf("error = %v", err)
	}

	dir, err := ResolveStateDir("/tmp/octovpn-state")
	if err != nil || dir != "/tmp/octovpn-state" {
		t.Fatalf("explicit dir = %q %v", dir, err)
	}

	stateGeteuid = func() int { return 0 }
	dir, err = ResolveStateDir("")
	if err != nil || dir != DefaultStateDir {
		t.Fatalf("root default = %q %v", dir, err)
	}

	stateGeteuid = func() int { return 1000 }
	for _, key := range []string{"INVOCATION_ID", "NOTIFY_SOCKET", "JOURNAL_STREAM"} {
		stateGetenv = func(name string) string {
			if name == key {
				return "set"
			}
			return ""
		}
		dir, err = ResolveStateDir("")
		if err != nil || dir != DefaultStateDir {
			t.Fatalf("%s default = %q %v", key, dir, err)
		}
	}
}

func TestApplyResolvedStateDir(t *testing.T) {
	cfg := ApplyDefaults(&Config{SiteID: 100, StateDir: "/var/lib/octovpn"})
	if cfg.API.TLS.StateDir != "/var/lib/octovpn" {
		t.Fatalf("tls state_dir = %q", cfg.API.TLS.StateDir)
	}
	cfg = ApplyDefaults(&Config{SiteID: 100})
	if cfg.API.TLS.StateDir != "" {
		t.Fatalf("unset tls state_dir = %q", cfg.API.TLS.StateDir)
	}
	ApplyResolvedStateDir(cfg, "/tmp/state")
	if cfg.StateDir != "/tmp/state" || cfg.API.TLS.StateDir != "/tmp/state" {
		t.Fatalf("resolved = %#v %#v", cfg.StateDir, cfg.API.TLS.StateDir)
	}
	cfg.API.TLS.StateDir = "/tmp/tls"
	ApplyResolvedStateDir(cfg, "/tmp/state")
	if cfg.API.TLS.StateDir != "/tmp/tls" {
		t.Fatalf("explicit tls state_dir overwritten: %q", cfg.API.TLS.StateDir)
	}
	ApplyResolvedStateDir(nil, "/tmp/state")
}

func TestRandomSiteIDRetriesZero(t *testing.T) {
	orig := siteIDRand
	t.Cleanup(func() { siteIDRand = orig })
	calls := 0
	siteIDRand = func(b []byte) (int, error) {
		calls++
		if calls == 1 {
			for i := range b {
				b[i] = 0
			}
			return len(b), nil
		}
		b[0], b[1], b[2], b[3] = 0, 0, 0, 7
		return len(b), nil
	}
	id, err := RandomSiteID()
	if err != nil {
		t.Fatal(err)
	}
	if id != 7 || calls != 2 {
		t.Fatalf("id=%d calls=%d", id, calls)
	}

	siteIDRand = func([]byte) (int, error) { return 0, errString("no entropy") }
	if _, err := RandomSiteID(); err == nil {
		t.Fatal("random failure ignored")
	}
	raw := Minimal()
	if !strings.Contains(string(raw), `"site_id": 1`) {
		t.Fatalf("Minimal fallback = %s", raw)
	}
}

type errString string

func (e errString) Error() string { return string(e) }
