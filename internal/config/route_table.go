// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
)

var routeTableNameRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)

// RouteTable is a Linux routing table name or number.
type RouteTable struct {
	set    bool
	name   string
	number *uint32
}

// IsSet reports whether the document named a route table.
func (r RouteTable) IsSet() bool { return r.set }

// String returns the table name or decimal number.
func (r RouteTable) String() string {
	if r.number != nil {
		return strconv.FormatUint(uint64(*r.number), 10)
	}
	return r.name
}

// MarshalJSON encodes a table number as a JSON number and a name as a string.
func (r RouteTable) MarshalJSON() ([]byte, error) {
	if !r.set {
		return []byte("null"), nil
	}
	if r.number != nil {
		return []byte(strconv.FormatUint(uint64(*r.number), 10)), nil
	}
	return json.Marshal(r.name)
}

// UnmarshalJSON accepts a Linux table name or an unsigned 32-bit number.
func (r *RouteTable) UnmarshalJSON(raw []byte) error {
	raw = bytes.TrimSpace(raw)
	if bytes.Equal(raw, []byte("null")) {
		*r = RouteTable{}
		return nil
	}
	if len(raw) > 0 && raw[0] == '"' {
		var name string
		if err := json.Unmarshal(raw, &name); err != nil {
			return err
		}
		*r = RouteTable{set: true, name: name}
		return nil
	}
	n, err := strconv.ParseUint(string(raw), 10, 32)
	if err != nil {
		return fmt.Errorf("invalid route table %s", raw)
	}
	v := uint32(n)
	*r = RouteTable{set: true, number: &v}
	return nil
}

func validRouteTable(r RouteTable) bool {
	if !r.set {
		return true
	}
	if r.number != nil {
		return true
	}
	return routeTableNameRE.MatchString(r.name)
}
