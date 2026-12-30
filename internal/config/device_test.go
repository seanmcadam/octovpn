// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFauxDeviceFixtures(t *testing.T) {
	for _, name := range []string{"valid-fauxtun.json", "valid-fauxtap.json"} {
		cfg, err := LoadWithBase(filepath.Join(examplesDir(t), name), filepath.Join("..", ".."))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if cfg.Endpoints[0].Device.Faux == nil {
			t.Fatalf("%s: device is not a faux object", name)
		}
	}
	_, err := Load(filepath.Join(examplesDir(t), "invalid-fauxtun-on-tap.json"))
	if err == nil || !strings.Contains(err.Error(), "OVPN-E2001") {
		t.Fatalf("fauxtun on tap: %v", err)
	}
}

func TestFauxPathResolutionAndHex(t *testing.T) {
	resolveFauxPaths(nil, "")
	dir := t.TempDir()
	inject := filepath.Join(dir, "in.jsonl")
	if err := os.WriteFile(inject, []byte("{\"t_us\":0,\"hex\":\"00\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &Config{Endpoints: []Endpoint{{
		Name: "ft0", Type: "tun",
		Device: Device{Faux: &FauxDevice{Type: "fauxtun", Inject: "in.jsonl", Capture: "out.jsonl"}},
	}}}
	resolveFauxPaths(cfg, dir)
	if cfg.Endpoints[0].Device.Faux.Inject != inject {
		t.Fatalf("inject = %q", cfg.Endpoints[0].Device.Faux.Inject)
	}

	cwdOnly := t.TempDir()
	if err := os.WriteFile(filepath.Join(cwdOnly, "cwd-only.jsonl"), []byte("{\"t_us\":0,\"hex\":\"00\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(cwdOnly); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	missingBase := t.TempDir()
	cfgPath := filepath.Join(missingBase, "octovpn.json")
	doc := `{
  "site_id": 100,
  "endpoints": [{
    "name": "ft0",
    "type": "tun",
    "device": {"type": "fauxtun", "inject": "cwd-only.jsonl", "capture": "capture.jsonl"}
  }]
}`
	if err := os.WriteFile(cfgPath, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(cfgPath); err == nil || !strings.Contains(err.Error(), "OVPN-E2001") {
		t.Fatalf("cwd-only inject accepted: %v", err)
	}
	if err := os.Chdir(wd); err != nil {
		t.Fatal(err)
	}
	upper := filepath.Join(dir, "upper.jsonl")
	if err := os.WriteFile(upper, []byte("{\"t_us\":0,\"hex\":\"0A\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	raw := `{
  "site_id": 100,
  "endpoints": [{
    "name": "ft0",
    "type": "tun",
    "device": {"type": "fauxtun", "inject": ` + jsonString(upper) + `, "capture": "capture.jsonl"}
  }]
}`
	if _, err := Parse([]byte(raw)); err == nil || !strings.Contains(err.Error(), "OVPN-E2001") {
		t.Fatalf("uppercase hex: %v", err)
	}
}

func TestFauxDefaults(t *testing.T) {
	cfg := ApplyDefaults(&Config{
		SiteID: 100,
		Endpoints: []Endpoint{{
			Name: "ft0", Type: "tun",
			Device: Device{Faux: &FauxDevice{Type: "fauxtun", Inject: "in.jsonl", Capture: "out.jsonl"}},
		}},
	})
	faux := cfg.Endpoints[0].Device.Faux
	if faux.MTU == nil || *faux.MTU != 1500 {
		t.Fatalf("faux mtu = %v, want 1500", faux.MTU)
	}
	if faux.Match != "ordered" {
		t.Fatalf("faux match = %q", faux.Match)
	}
}

func TestFauxScriptOrder(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "inject.jsonl")
	if err := os.WriteFile(script, []byte("{\"t_us\":2,\"hex\":\"00\"}\n{\"t_us\":1,\"hex\":\"00\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := `{
  "site_id": 100,
  "endpoints": [{
    "name": "ft0",
    "type": "tun",
    "device": {"type": "fauxtun", "inject": ` + jsonString(script) + `, "capture": "capture.jsonl"}
  }]
}`
	_, err := Parse([]byte(cfg))
	if err == nil || !strings.Contains(err.Error(), "OVPN-E2013") {
		t.Fatalf("decreasing t_us: %v", err)
	}
}

func TestDeviceJSONRoundTrip(t *testing.T) {
	var named Device
	if err := json.Unmarshal([]byte(`"octo0"`), &named); err != nil {
		t.Fatal(err)
	}
	if named.OSName() != "octo0" || named.Faux != nil {
		t.Fatalf("named = %#v", named)
	}
	raw, err := json.Marshal(named)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `"octo0"` {
		t.Fatalf("marshal named = %s", raw)
	}
	var faux Device
	if err := json.Unmarshal([]byte(`{"type":"fauxtap","inject":"in.jsonl","capture":"out.jsonl","mac":"02:00:00:00:00:01"}`), &faux); err != nil {
		t.Fatal(err)
	}
	if faux.Faux == nil || faux.Faux.Type != "fauxtap" || faux.OSName() != "" {
		t.Fatalf("faux = %#v", faux)
	}
	if _, err := json.Marshal(faux); err != nil {
		t.Fatal(err)
	}
	var bad Device
	if err := json.Unmarshal([]byte(`1`), &bad); err == nil {
		t.Fatal("numeric device accepted")
	}
	var empty Device
	if err := json.Unmarshal([]byte(`null`), &empty); err != nil || !empty.Empty() {
		t.Fatalf("null device: %#v %v", empty, err)
	}
	if err := json.Unmarshal([]byte(`""`), &empty); err != nil || !empty.Empty() {
		t.Fatalf("empty name: %#v %v", empty, err)
	}
	if err := bad.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("invalid device string accepted")
	}
	if err := bad.UnmarshalJSON(nil); err != nil || !bad.Empty() {
		t.Fatalf("empty device: %#v %v", bad, err)
	}
	if err := json.Unmarshal([]byte(`{"type":"fauxtun","inject":"a","capture":"b","extra":1}`), &bad); err == nil {
		t.Fatal("unknown faux field accepted")
	}
	if !(Device{}).Empty() || (Device{OS: "octo0"}).Empty() {
		t.Fatal("Empty mismatch")
	}
}

func TestFauxDeviceValidation(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "inject.jsonl")
	body := "\n{\"t_us\":1,\"hex\":\"00\"}\n{\"t_us\":1,\"hex\":\"00\"}\n"
	if err := os.WriteFile(script, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	ok := `{
  "site_id": 100,
  "endpoints": [{
    "name": "ft0",
    "type": "tun",
    "device": {"type": "fauxtun", "inject": ` + jsonString(script) + `, "capture": "capture.jsonl", "mtu": 1400}
  }]
}`
	cfg, err := Parse([]byte(ok))
	if err != nil {
		t.Fatal(err)
	}
	cloned := ApplyDefaults(cfg)
	if cloned.Endpoints[0].Device.Faux == nil || cloned.Endpoints[0].Device.Faux.MTU == nil || *cloned.Endpoints[0].Device.Faux.MTU != 1400 {
		t.Fatalf("cloned faux = %#v", cloned.Endpoints[0].Device.Faux)
	}
	*cloned.Endpoints[0].Device.Faux.MTU = 1300
	if *cfg.Endpoints[0].Device.Faux.MTU != 1400 {
		t.Fatal("ApplyDefaults shared the faux MTU pointer")
	}

	precreated := `{
  "site_id": 100,
  "endpoints": [{
    "name": "ft0",
    "type": "tun",
    "precreated": true,
    "device": {"type": "fauxtun", "inject": ` + jsonString(script) + `, "capture": "capture.jsonl"}
  }]
}`
	if _, err := Parse([]byte(precreated)); err == nil || !strings.Contains(err.Error(), "OVPN-E2001") {
		t.Fatalf("precreated faux: %v", err)
	}

	mac := `{
  "site_id": 100,
  "endpoints": [{
    "name": "ft0",
    "type": "tun",
    "device": {"type": "fauxtun", "inject": ` + jsonString(script) + `, "capture": "capture.jsonl", "mac": "02:00:00:00:00:01"}
  }]
}`
	if _, err := Parse([]byte(mac)); err == nil || !strings.Contains(err.Error(), "OVPN-E2001") {
		t.Fatalf("fauxtun mac: %v", err)
	}

	badJSON := filepath.Join(dir, "bad.jsonl")
	if err := os.WriteFile(badJSON, []byte("{not-json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := `{
  "site_id": 100,
  "endpoints": [{
    "name": "ft0",
    "type": "tun",
    "device": {"type": "fauxtun", "inject": ` + jsonString(badJSON) + `, "capture": "capture.jsonl"}
  }]
}`
	if _, err := Parse([]byte(bad)); err == nil || !strings.Contains(err.Error(), "OVPN-E2001") {
		t.Fatalf("bad inject json: %v", err)
	}

	long := filepath.Join(dir, "long.jsonl")
	if err := os.WriteFile(long, []byte(`{"t_us":1,"hex":"`+strings.Repeat("a", 70*1024)+`"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tooLong := `{
  "site_id": 100,
  "endpoints": [{
    "name": "ft0",
    "type": "tun",
    "device": {"type": "fauxtun", "inject": ` + jsonString(long) + `, "capture": "capture.jsonl"}
  }]
}`
	if _, err := Parse([]byte(tooLong)); err == nil || !strings.Contains(err.Error(), "OVPN-E2001") {
		t.Fatalf("long inject line: %v", err)
	}

	missing := `{
  "site_id": 100,
  "endpoints": [{
    "name": "ft0",
    "type": "tun",
    "device": {"type": "fauxtun", "inject": ` + jsonString(filepath.Join(dir, "missing.jsonl")) + `, "capture": "capture.jsonl"}
  }]
}`
	if _, err := Parse([]byte(missing)); err == nil || !strings.Contains(err.Error(), "OVPN-E2001") {
		t.Fatalf("missing inject script: %v", err)
	}
}

func jsonString(s string) string {
	raw, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(raw)
}
