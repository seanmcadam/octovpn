// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func examplesDir(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "testdata", "config", "examples")
}

func TestProtocolFixtures(t *testing.T) {
	dir := examplesDir(t)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var sawValid, sawInvalid bool
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name)
			_, err := Load(path)
			switch {
			case strings.HasPrefix(name, "valid-"):
				sawValid = true
				if err != nil {
					t.Fatalf("expected valid: %v", err)
				}
			case strings.HasPrefix(name, "invalid-"):
				sawInvalid = true
				if err == nil {
					t.Fatal("expected invalid")
				}
				if !strings.Contains(err.Error(), "OVPN-") {
					t.Fatalf("error missing catalog code: %v", err)
				}
			default:
				t.Fatalf("fixture name must start with valid- or invalid-")
			}
		})
	}
	if !sawValid || !sawInvalid {
		t.Fatal("need valid and invalid fixtures")
	}
}

func TestUnknownFieldCode(t *testing.T) {
	_, err := Load(filepath.Join(examplesDir(t), "invalid-unknown-field.json"))
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), string(msgcode.UnknownConfigField)) {
		t.Fatalf("want OVPN-E2002, got %v", err)
	}
}

func TestHistoryWindowAndCapCode(t *testing.T) {
	_, err := Load(filepath.Join(examplesDir(t), "invalid-history-window-and-cap.json"))
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), string(msgcode.HistoryWindowAndMemoryCap)) {
		t.Fatalf("want OVPN-E2003, got %v", err)
	}
}

func TestBadCIDRCode(t *testing.T) {
	_, err := Load(filepath.Join(examplesDir(t), "invalid-bad-cidr.json"))
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), string(msgcode.InvalidAddress)) && !strings.Contains(err.Error(), string(msgcode.InvalidConfig)) {
		t.Fatalf("want address or config code, got %v", err)
	}
}

func TestTLSMismatchCode(t *testing.T) {
	_, err := Load(filepath.Join(examplesDir(t), "invalid-tls-cert-without-key.json"))
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), string(msgcode.TlsCertKeyMismatch)) {
		t.Fatalf("want OVPN-E2005, got %v", err)
	}
}

func TestDefaultsMinimal(t *testing.T) {
	cfg, err := Parse(Minimal())
	if err != nil {
		t.Fatal(err)
	}
	eff := ApplyDefaults(cfg)
	if len(eff.API.Listeners) != 2 {
		t.Fatalf("listeners = %#v", eff.API.Listeners)
	}
	if eff.API.Listeners[0].Address != DefaultListenIPv4 || eff.API.Listeners[1].Address != DefaultListenIPv6 {
		t.Fatalf("default listeners = %#v", eff.API.Listeners)
	}
	if eff.API.History.Window != "1h" {
		t.Fatalf("history window = %q", eff.API.History.Window)
	}
	if eff.API.History.MaxBytes != nil {
		t.Fatalf("history max_bytes should stay unset, got %v", *eff.API.History.MaxBytes)
	}
	if eff.Log.Level != "INFO" || eff.Log.Format != "auto" {
		t.Fatalf("log defaults = %#v", eff.Log)
	}
	if *eff.Scheduler.M != 0 || eff.Scheduler.Redundancy != "n" {
		t.Fatalf("scheduler = %#v", eff.Scheduler)
	}
}

func TestPerSiteSchedulerReplace(t *testing.T) {
	cfg, err := Load(filepath.Join(examplesDir(t), "valid-per-site-scheduler-replace.json"))
	if err != nil {
		t.Fatal(err)
	}
	eff := ApplyDefaults(cfg)
	if eff.Scheduler.Redundancy != "n+m" || *eff.Scheduler.M != 2 {
		t.Fatalf("global scheduler = %#v", eff.Scheduler)
	}
	site := eff.Sites[0].Scheduler
	if site.Redundancy != "n+1" {
		t.Fatalf("site scheduler redundancy = %q", site.Redundancy)
	}
	if *site.M != 1 {
		t.Fatalf("site scheduler m = %d, want 1 (schema default, not global 2)", *site.M)
	}
	if site.Adaptive == nil || !*site.Adaptive {
		t.Fatal("site scheduler adaptive should default true, not inherit global false")
	}
}

func TestFormatIdempotent(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(examplesDir(t), "valid-dual-stack.json"))
	if err != nil {
		t.Fatal(err)
	}
	once, err := FormatJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	twice, err := FormatJSON(once)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(once, twice) {
		t.Fatalf("fmt not idempotent\n%s\n%s", once, twice)
	}
}

func TestDualStackAddresses(t *testing.T) {
	cases := []struct {
		family  string
		listen  string
		remote  string
		prefix  string
		allow   string
		badPref string
		badSock string
	}{
		{
			family:  "ipv4",
			listen:  "0.0.0.0:4500",
			remote:  "192.0.2.10:4500",
			prefix:  "10.77.0.0/24",
			allow:   "192.0.2.0/24",
			badPref: "10.77.0.0/33",
			badSock: "192.0.2.10:0",
		},
		{
			family:  "ipv6",
			listen:  "[::]:4500",
			remote:  "[2001:db8::10]:4500",
			prefix:  "fd77::/64",
			allow:   "2001:db8::/32",
			badPref: "fd77::/129",
			badSock: "::1:9100",
		},
	}
	for _, tc := range cases {
		t.Run(tc.family, func(t *testing.T) {
			valid := []byte(`{
  "sites": [{"name": "lab", "prefixes": ["` + tc.prefix + `"], "paths": [{"name": "wan", "listen": "` + tc.listen + `", "remote": "` + tc.remote + `"}]}],
  "api": {"listeners": [{"address": "` + tc.remote + `"}], "allow": ["` + tc.allow + `"]}
}`)
			if _, err := Parse(valid); err != nil {
				t.Fatalf("valid %s: %v", tc.family, err)
			}
			badPrefix := []byte(`{"sites":[{"name":"lab","prefixes":["` + tc.badPref + `"]}]}`)
			if _, err := Parse(badPrefix); err == nil {
				t.Fatalf("expected invalid prefix %s", tc.badPref)
			}
			badSock := []byte(`{"api":{"listeners":[{"address":"` + tc.badSock + `"}]}}`)
			if _, err := Parse(badSock); err == nil {
				t.Fatalf("expected invalid socket %s", tc.badSock)
			}
		})
	}
}

func TestLooseIPv6Rejected(t *testing.T) {
	// Schema regex accepts these; the address parser must not.
	cases := []string{
		`{"sites":[{"name":"lab","prefixes":[":/64"]}]}`,
		`{"sites":[{"name":"lab","prefixes":["gggg::1/64"]}]}`,
		`{"sites":[{"name":"lab","prefixes":[":::1/64"]}]}`,
	}
	for _, raw := range cases {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Fatalf("expected reject: %s", raw)
		}
	}
}

func TestReloadClassification(t *testing.T) {
	oldCfg, err := Parse([]byte(`{"log":{"level":"INFO"},"api":{"allow":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	logOnly, err := Parse([]byte(`{"log":{"level":"DEBUG"},"api":{"allow":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	d := DiffReload(oldCfg, logOnly)
	if !d.LogChanged || d.RestartNeeded {
		t.Fatalf("log-only reload = %#v", d)
	}
	allow, err := Parse([]byte(`{"log":{"level":"INFO"},"api":{"allow":["192.0.2.0/24"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	d = DiffReload(oldCfg, allow)
	if !d.AllowChanged || d.RestartNeeded {
		t.Fatalf("allow reload = %#v", d)
	}
	restart, err := Parse([]byte(`{"log":{"level":"INFO"},"endpoints":[{"name":"loop0","type":"loop"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	d = DiffReload(oldCfg, restart)
	if !d.RestartNeeded {
		t.Fatalf("endpoint change should need restart: %#v", d)
	}
}

func TestWriteSelfSigned(t *testing.T) {
	dir := t.TempDir()
	cert := filepath.Join(dir, "api.crt")
	key := filepath.Join(dir, "api.key")
	if err := WriteSelfSigned(cert, key, []string{"localhost", "127.0.0.1", "::1"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(key)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("key mode = %o", info.Mode().Perm())
	}
	raw, err := os.ReadFile(cert)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		t.Fatal("no PEM cert")
	}
	parsed, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := parsed.CheckSignature(parsed.SignatureAlgorithm, parsed.RawTBSCertificate, parsed.Signature); err != nil {
		t.Fatal(err)
	}
}

func TestSchemaPinMatchesVendoredFile(t *testing.T) {
	if ProtocolTag != "v1.0.0-draft.4" {
		t.Fatalf("ProtocolTag = %q", ProtocolTag)
	}
	if !bytes.Contains(schemaJSON, []byte(`"$schema"`)) {
		t.Fatal("embedded schema missing $schema")
	}
}

func TestShowEffectiveJSON(t *testing.T) {
	cfg, err := Parse(Minimal())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := MarshalPretty(ApplyDefaults(cfg))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"127.0.0.1:9100"`)) || !bytes.Contains(raw, []byte(`"[::1]:9100"`)) {
		t.Fatalf("effective config missing default listeners:\n%s", raw)
	}
}
