// SPDX-License-Identifier: GPL-2.0-only

package hello

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

//go:embed compatibility.json
var compatibilityJSON []byte

// Table is the embedded compatibility snapshot from the pinned tag.
type Table struct {
	ProtocolReleases []ProtocolRelease `json:"protocol_releases"`
	Implementations  []Implementation  `json:"implementations"`
	DenyList         []Deny            `json:"deny_list"`
}

// ProtocolRelease is one row of protocol_releases.
type ProtocolRelease struct {
	Protocol              string `json:"protocol"`
	WireVersion           uint8  `json:"wire_version"`
	MinCompatibleProtocol string `json:"min_compatible_protocol"`
	Status                string `json:"status"`
}

// Implementation is one listed build.
type Implementation struct {
	Implementation     string `json:"implementation"`
	SoftwareVersion    string `json:"software_version"`
	ImplementsProtocol string `json:"implements_protocol"`
}

// Deny is one deny-list row. Matching is exact string equality.
type Deny struct {
	Implementation  string `json:"implementation"`
	SoftwareVersion string `json:"software_version"`
}

type registryFile struct {
	Current Table `json:"current"`
}

// Embedded returns the current snapshot from the pinned tag.
func Embedded() (Table, error) {
	var file registryFile
	if err := json.Unmarshal(compatibilityJSON, &file); err != nil {
		return Table{}, fmt.Errorf("hello: compatibility table: %w", err)
	}
	return file.Current, nil
}

func parseRelease(s string) (Release, bool) {
	s = strings.TrimPrefix(s, "v")
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Release{}, false
	}
	var out Release
	vals := []*uint16{&out.Major, &out.Minor, &out.Patch}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > 65535 {
			return Release{}, false
		}
		*vals[i] = uint16(n)
	}
	return out, true
}

func (t Table) release(r Release) (ProtocolRelease, bool) {
	for _, row := range t.ProtocolReleases {
		got, ok := parseRelease(row.Protocol)
		if ok && got == r {
			return row, true
		}
	}
	return ProtocolRelease{}, false
}

func (t Table) denied(id Identity, extra []Deny) bool {
	for _, row := range t.DenyList {
		if row.Implementation == id.Implementation && row.SoftwareVersion == id.Software {
			return true
		}
	}
	for _, row := range extra {
		if row.Implementation == id.Implementation && row.SoftwareVersion == id.Software {
			return true
		}
	}
	return false
}

func (t Table) implementation(id Identity) (Implementation, bool) {
	for _, row := range t.Implementations {
		if row.Implementation == id.Implementation && row.SoftwareVersion == id.Software {
			return row, true
		}
	}
	return Implementation{}, false
}
