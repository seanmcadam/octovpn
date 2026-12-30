// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// Load reads path, validates it against the embedded schema and CONFIG.md
// semantic checks, and returns the decoded document without defaults.
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, Issues{issue(msgcode.InvalidConfig, path, err.Error())}
	}
	base, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return nil, Issues{issue(msgcode.InvalidConfig, path, err.Error())}
	}
	return parse(raw, base)
}

// LoadWithBase reads path and resolves relative faux paths against base.
// Production Load uses the config file directory. Tests use this to
// validate pinned fixtures whose inject paths are relative to the
// protocol repository root.
func LoadWithBase(path, base string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, Issues{issue(msgcode.InvalidConfig, path, err.Error())}
	}
	abs, err := filepath.Abs(base)
	if err != nil {
		return nil, Issues{issue(msgcode.InvalidConfig, base, err.Error())}
	}
	return parse(raw, abs)
}

// Parse validates raw JSON and returns the decoded document without defaults.
// Relative faux paths stay relative; callers that load a file should use Load.
func Parse(raw []byte) (*Config, error) {
	return parse(raw, "")
}

func parse(raw []byte, base string) (*Config, error) {
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, Issues{issue(msgcode.InvalidConfig, "$", "invalid JSON: "+err.Error())}
	}
	if issues := reservedKeys(inst); len(issues) > 0 {
		return nil, issues
	}
	if issues := validateSchema(inst); len(issues) > 0 {
		return nil, issues
	}
	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return nil, Issues{issue(msgcode.InvalidConfig, "$", err.Error())}
	}
	resolveFauxPaths(&cfg, base)
	if issues := semantic(&cfg); len(issues) > 0 {
		return nil, issues
	}
	return &cfg, nil
}

// LoadEffective loads path, validates it, and applies defaults.
func LoadEffective(path string) (*Config, error) {
	cfg, err := Load(path)
	if err != nil {
		return nil, err
	}
	return ApplyDefaults(cfg), nil
}

// FormatJSON pretty-prints raw JSON with a 2-space indent and a trailing newline.
func FormatJSON(raw []byte) ([]byte, error) {
	var v any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("invalid JSON: trailing data")
	}
	return MarshalPretty(v)
}

// MarshalPretty encodes v as pretty-printed JSON with a 2-space indent.
func MarshalPretty(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// siteIDRand is crypto/rand.Read. Tests replace it to force a failed or
// zero draw.
var siteIDRand = rand.Read

// RandomSiteID returns a random non-zero u32 site id.
func RandomSiteID() (uint32, error) {
	var b [4]byte
	for {
		if _, err := siteIDRand(b[:]); err != nil {
			return 0, fmt.Errorf("site_id random: %w", err)
		}
		id := binary.BigEndian.Uint32(b[:])
		if id != 0 {
			return id, nil
		}
	}
}

// MinimalSiteID is a minimal valid config document with the given site id.
func MinimalSiteID(siteID uint32) []byte {
	return []byte(fmt.Sprintf("{\n  \"site_id\": %d\n}\n", siteID))
}

// Minimal is a minimal valid config document with a random non-zero site id.
func Minimal() []byte {
	id, err := RandomSiteID()
	if err != nil {
		id = 1
	}
	return MinimalSiteID(id)
}
