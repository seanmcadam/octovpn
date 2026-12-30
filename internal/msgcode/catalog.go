// SPDX-License-Identifier: GPL-2.0-only

// Package msgcode is the append-only warning, error, and notice catalog.
// The table is generated from the vendored octovpn-protocol messages.json.
package msgcode

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

//go:generate go run generate.go

//go:embed messages.json
var messagesJSON []byte

//go:embed PROTOCOL_TAG
var protocolTagFile string

// ProtocolTag is the octovpn-protocol tag this catalog is pinned to.
const ProtocolTag = "v1.0.0-draft.15"

// Code is a catalog identifier such as OVPN-E6001.
type Code string

// Entry is one catalog row.
type Entry struct {
	Code         Code
	Name         string
	Severity     string
	Subsystem    string
	Message      string
	Context      []string
	IntroducedIn string
	DeprecatedIn string
	Description  string
}

type registryFile struct {
	Registry string `json:"registry"`
	Protocol string `json:"protocol"`
	Entries  []struct {
		Code         string   `json:"code"`
		Name         string   `json:"name"`
		Severity     string   `json:"severity"`
		Subsystem    string   `json:"subsystem"`
		Message      string   `json:"message"`
		Context      []string `json:"context"`
		IntroducedIn string   `json:"introduced_in"`
		DeprecatedIn string   `json:"deprecated_in"`
		Description  string   `json:"description"`
	} `json:"entries"`
}

var (
	codeRE = regexp.MustCompile(`^OVPN-[EWN][0-9]{4}$`)

	loadOnce sync.Once
	byCode   map[Code]Entry
	byName   map[string]Entry
	all      []Entry
	loadErr  error
)

func load() {
	loadOnce.Do(func() {
		if strings.TrimSpace(protocolTagFile) != ProtocolTag {
			loadErr = fmt.Errorf("msgcode: PROTOCOL_TAG %q does not match ProtocolTag %q", strings.TrimSpace(protocolTagFile), ProtocolTag)
			return
		}
		byCode = make(map[Code]Entry, len(generated))
		byName = make(map[string]Entry, len(generated))
		all = append([]Entry(nil), generated...)
		for _, e := range generated {
			if _, ok := byCode[e.Code]; ok {
				loadErr = fmt.Errorf("msgcode: duplicate code %s", e.Code)
				return
			}
			if _, ok := byName[e.Name]; ok {
				loadErr = fmt.Errorf("msgcode: duplicate name %s", e.Name)
				return
			}
			byCode[e.Code] = e
			byName[e.Name] = e
		}
	})
}

// All returns every catalog entry in registry order.
func All() []Entry {
	load()
	out := make([]Entry, len(all))
	copy(out, all)
	return out
}

// Lookup returns the entry for code.
func Lookup(code Code) (Entry, bool) {
	load()
	e, ok := byCode[code]
	return e, ok
}

// LookupName returns the entry for a catalog name such as daemon-ready.
func LookupName(name string) (Entry, bool) {
	load()
	e, ok := byName[name]
	return e, ok
}

// Format expands the catalog message with context attributes.
// Missing context keys stay in the text as key=<missing> so generic
// messages still carry the names of the fields they need.
func Format(code Code, ctx map[string]string) string {
	e, ok := Lookup(code)
	if !ok {
		if ctx == nil {
			return string(code)
		}
		return string(code) + " " + joinCtx(ctx)
	}
	msg := e.Message
	if len(e.Context) == 0 {
		return msg
	}
	parts := make([]string, 0, len(e.Context))
	for _, key := range e.Context {
		val, ok := ctx[key]
		if !ok || val == "" {
			val = "<missing>"
		}
		parts = append(parts, key+"="+val)
	}
	return msg + " " + strings.Join(parts, " ")
}

func joinCtx(ctx map[string]string) string {
	parts := make([]string, 0, len(ctx))
	for k, v := range ctx {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, " ")
}

// ParseVendored decodes the embedded messages.json.
func ParseVendored() ([]Entry, error) {
	return parseRegistry(messagesJSON)
}

func parseRegistry(raw []byte) ([]Entry, error) {
	var reg registryFile
	if err := json.Unmarshal(raw, &reg); err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(reg.Entries))
	for _, e := range reg.Entries {
		out = append(out, Entry{
			Code:         Code(e.Code),
			Name:         e.Name,
			Severity:     e.Severity,
			Subsystem:    e.Subsystem,
			Message:      e.Message,
			Context:      append([]string(nil), e.Context...),
			IntroducedIn: e.IntroducedIn,
			DeprecatedIn: e.DeprecatedIn,
			Description:  e.Description,
		})
	}
	return out, nil
}

// ValidCode reports whether code matches OVPN- plus severity letter and four digits.
func ValidCode(code Code) bool {
	return codeRE.MatchString(string(code))
}
