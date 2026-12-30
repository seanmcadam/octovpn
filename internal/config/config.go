// SPDX-License-Identifier: GPL-2.0-only

// Package config loads, validates, and formats the shared pretty-printed
// JSON configuration. Types mirror schema/config.schema.json from the
// pinned octovpn-protocol tag.
package config

import (
	"fmt"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// ProtocolTag is the octovpn-protocol tag this package is pinned to.
const ProtocolTag = msgcode.ProtocolTag

// Config is the root document. site_id is required. Other omitted keys
// take the defaults in ApplyDefaults.
type Config struct {
	SiteID    uint32     `json:"site_id"`
	StateDir  string     `json:"state_dir,omitempty"`
	Sites     []Site     `json:"sites"`
	Endpoints []Endpoint `json:"endpoints"`
	Scheduler *Scheduler `json:"scheduler"`
	MTU       *MTU       `json:"mtu"`
	Frag      *Frag      `json:"frag"`
	Log       *Log       `json:"log"`
	API       *API       `json:"api"`
	Protect   *Protect   `json:"protect"`
	Compat    *Compat    `json:"compat"`
}

// Compat is local compatibility overrides.
type Compat struct {
	Deny []CompatDeny `json:"deny"`
}

// CompatDeny is one local deny-list row.
type CompatDeny struct {
	Implementation  string `json:"implementation"`
	SoftwareVersion string `json:"software_version"`
}

// Site is a remote peer group.
type Site struct {
	Name      string     `json:"name"`
	ID        uint32     `json:"id"`
	Prefixes  []string   `json:"prefixes"`
	Paths     []Path     `json:"paths"`
	Endpoints []Endpoint `json:"endpoints"`
	Scheduler *Scheduler `json:"scheduler"`
}

// Path is one underlay connection to a site.
// Role server binds Listen and accepts only. Role client dials Remote only.
type Path struct {
	Name     string `json:"name"`
	Role     string `json:"role"`
	Underlay string `json:"underlay"`
	Fallback string `json:"fallback"`
	Listen   string `json:"listen,omitempty"`
	Remote   string `json:"remote,omitempty"`
}

// Endpoint is a local packet source or sink.
type Endpoint struct {
	Name       string      `json:"name"`
	Type       string      `json:"type"`
	Addresses  []string    `json:"addresses"`
	Device     Device      `json:"device"`
	Precreated bool        `json:"precreated"`
	Listen     string      `json:"listen,omitempty"`
	RouteTable *RouteTable `json:"route_table,omitempty"`
	PacketSize *int        `json:"packet_size,omitempty"`
	RatePPS    *int        `json:"rate_pps,omitempty"`
	Family     string      `json:"family,omitempty"`
	Count      *int        `json:"count,omitempty"`
}

// Scheduler is the N+m redundancy block. A per-site block replaces the
// global block as a whole.
type Scheduler struct {
	Redundancy string `json:"redundancy"`
	M          *int   `json:"m"`
	Adaptive   *bool  `json:"adaptive"`
}

// MExtra maps scheduler.redundancy to the extra-copy count. n is 0,
// n+1 is 1, and n+m is m. An omitted redundancy is n. The scheduler
// selects 1+MExtra paths.
func (s *Scheduler) MExtra() (int, error) {
	if s == nil {
		return 0, nil
	}
	switch s.Redundancy {
	case "", "n":
		return 0, nil
	case "n+1":
		return 1, nil
	case "n+m":
		if s.M == nil {
			return 0, fmt.Errorf("config: redundancy n+m requires m")
		}
		if *s.M < 2 {
			return 0, fmt.Errorf("config: redundancy n+m requires m >= 2")
		}
		return *s.M, nil
	default:
		return 0, fmt.Errorf("config: unknown redundancy %q", s.Redundancy)
	}
}

// MTU holds path and interface MTU limits.
type MTU struct {
	Max               *int   `json:"max"`
	ProbeInterval     string `json:"probe_interval"`
	ChangeMinInterval string `json:"change_min_interval"`
	IncreaseHold      string `json:"increase_hold"`
	FloorIPv6         *int   `json:"floor_ipv6"`
	FloorIPv4         *int   `json:"floor_ipv4"`
}

// Frag holds fragmentation and reassembly limits.
type Frag struct {
	ReassemblyTimeout  string `json:"reassembly_timeout"`
	ReassemblyMaxBytes *int64 `json:"reassembly_max_bytes"`
}

// Log holds process logging settings. SIGHUP reloads this block.
type Log struct {
	Level      string            `json:"level"`
	Format     string            `json:"format"`
	RingSize   *int              `json:"ring_size"`
	Subsystems map[string]string `json:"subsystems"`
}

// API holds metrics API listeners, allowlist, TLS, and history.
type API struct {
	Listeners []Listener `json:"listeners"`
	Allow     []string   `json:"allow"`
	TLS       *TLS       `json:"tls"`
	History   *History   `json:"history"`
}

// Listener is one API bind address.
type Listener struct {
	Address string `json:"address"`
	TLS     bool   `json:"tls"`
}

// TLS is API certificate material or self-signed generation settings.
type TLS struct {
	CertFile        string   `json:"cert_file"`
	KeyFile         string   `json:"key_file"`
	StateDir        string   `json:"state_dir"`
	SelfSignedHosts []string `json:"self_signed_hosts"`
}

// History is metrics history depth and optional disk persistence.
// Exactly one of Window or MaxBytes may be set. If neither is set, the
// default is Window "1h".
type History struct {
	Interval     string `json:"interval"`
	Window       string `json:"window,omitempty"`
	MaxBytes     *int64 `json:"max_bytes,omitempty"`
	Persist      *bool  `json:"persist"`
	DiskDir      string `json:"disk_dir"`
	DiskMaxBytes *int64 `json:"disk_max_bytes"`
}

// Protect holds auth and crypto plug-in placeholders.
type Protect struct {
	Auth   *Plugin `json:"auth"`
	Crypto *Plugin `json:"crypto"`
}

// Plugin is an auth or crypto placeholder.
type Plugin struct {
	Enabled bool   `json:"enabled"`
	Scheme  string `json:"scheme"`
}

// Default API listeners when api.listeners is omitted.
const (
	DefaultListenIPv4 = "127.0.0.1:9100"
	DefaultListenIPv6 = "[::1]:9100"
)
