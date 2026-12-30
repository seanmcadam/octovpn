// SPDX-License-Identifier: GPL-2.0-only

package msgcode

import (
	"strings"
	"testing"
)

func TestLookupNameAndFormatFallbacks(t *testing.T) {
	e, ok := LookupName("daemon-ready")
	if !ok || e.Code != DaemonReady {
		t.Fatalf("LookupName daemon-ready = %+v ok=%v", e, ok)
	}
	if _, ok := LookupName("no-such-name"); ok {
		t.Fatal("unknown name found")
	}
	if _, ok := Lookup("OVPN-E9999"); ok {
		t.Fatal("unknown code found")
	}

	if got := Format("OVPN-E9999", nil); got != "OVPN-E9999" {
		t.Fatalf("unknown nil ctx = %q", got)
	}
	got := Format("OVPN-E9999", map[string]string{"path": "wan"})
	if !strings.Contains(got, "OVPN-E9999") || !strings.Contains(got, "path=wan") {
		t.Fatalf("unknown with ctx = %q", got)
	}

	ready, ok := Lookup(DaemonReady)
	if !ok {
		t.Fatal("daemon-ready missing")
	}
	if len(ready.Context) == 0 {
		got = Format(DaemonReady, map[string]string{"x": "y"})
		if got != ready.Message {
			t.Fatalf("no-context format = %q, want %q", got, ready.Message)
		}
	} else {
		got = Format(DaemonReady, map[string]string{"version": "v0.0.1-dev"})
		if !strings.Contains(got, "version=v0.0.1-dev") {
			t.Fatalf("daemon-ready format = %q", got)
		}
	}

	load()
	byCode["OVPN-N0000"] = Entry{Code: "OVPN-N0000", Message: "plain"}
	if got := Format("OVPN-N0000", map[string]string{"x": "y"}); got != "plain" {
		t.Fatalf("no-context format = %q", got)
	}
	delete(byCode, "OVPN-N0000")

	missing := Format(MissingCapabilities, map[string]string{"missing": "cap_net_admin"})
	if !strings.Contains(missing, "endpoint=<missing>") {
		t.Fatalf("missing context = %q", missing)
	}
	empty := Format(MissingCapabilities, map[string]string{"missing": "", "endpoint": "tun0"})
	if !strings.Contains(empty, "missing=<missing>") {
		t.Fatalf("empty context = %q", empty)
	}
}

func TestParseRegistryRejectsInvalidJSON(t *testing.T) {
	if _, err := parseRegistry([]byte("{")); err == nil {
		t.Fatal("invalid JSON accepted")
	}
	if ValidCode("OVPN-E6001") != true {
		t.Fatal("valid code rejected")
	}
	if ValidCode("E6001") || ValidCode("OVPN-X6001") || ValidCode("OVPN-E60") {
		t.Fatal("invalid code accepted")
	}
}
