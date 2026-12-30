// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Device is an OS tun/tap name or a faux device object.
type Device struct {
	OS   string
	Faux *FauxDevice
}

// FauxDevice is an unprivileged in-process TUN or TAP stand-in.
// The devices themselves are later milestones; config accepts and
// validates the object.
type FauxDevice struct {
	Type    string `json:"type"`
	Inject  string `json:"inject"`
	Capture string `json:"capture"`
	Expect  string `json:"expect,omitempty"`
	Match   string `json:"match,omitempty"`
	MTU     *int   `json:"mtu,omitempty"`
	MAC     string `json:"mac,omitempty"`
}

// OSName is the OS device name. It is empty for a faux device.
func (d Device) OSName() string {
	if d.Faux != nil {
		return ""
	}
	return d.OS
}

// Empty reports whether neither an OS name nor a faux object is set.
func (d Device) Empty() bool {
	return d.Faux == nil && d.OS == ""
}

// UnmarshalJSON accepts a device name string or a faux device object.
func (d *Device) UnmarshalJSON(raw []byte) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		*d = Device{}
		return nil
	}
	if raw[0] == '"' {
		var name string
		if err := json.Unmarshal(raw, &name); err != nil {
			return err
		}
		*d = Device{OS: name}
		return nil
	}
	if raw[0] == '{' {
		var faux FauxDevice
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&faux); err != nil {
			return err
		}
		*d = Device{Faux: &faux}
		return nil
	}
	return fmt.Errorf("device must be a string or a faux device object")
}

// MarshalJSON writes a device name string or a faux device object.
func (d Device) MarshalJSON() ([]byte, error) {
	if d.Faux != nil {
		return json.Marshal(d.Faux)
	}
	return json.Marshal(d.OS)
}
