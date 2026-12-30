// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func semantic(cfg *Config) Issues {
	var out Issues
	seenSite := map[string]int{}
	seenID := map[uint32]int{}
	for i, site := range cfg.Sites {
		if cfg.SiteID != 0 && site.ID == cfg.SiteID {
			out = append(out, issue(msgcode.LocalSiteIdConflict, fmt.Sprintf("sites[%d].id", i), fmt.Sprintf("site id %d equals local site_id", site.ID)))
		}
		base := fmt.Sprintf("sites[%d]", i)
		if prev, ok := seenSite[site.Name]; ok {
			out = append(out, issue(msgcode.InvalidConfig, base+".name", fmt.Sprintf("duplicate site name %q (also sites[%d])", site.Name, prev)))
		} else {
			seenSite[site.Name] = i
		}
		if site.ID == 0 {
			out = append(out, issue(msgcode.InvalidSiteId, base+".id", "site id is missing, 0, or reserved"))
		} else if prev, ok := seenID[site.ID]; ok {
			out = append(out, issue(msgcode.InvalidSiteId, base+".id", fmt.Sprintf("duplicate site id %d (also sites[%d])", site.ID, prev)))
		} else {
			seenID[site.ID] = i
		}
		for j, p := range site.Prefixes {
			if iss := checkPrefix(fmt.Sprintf("%s.prefixes[%d]", base, j), p); iss != nil {
				out = append(out, *iss)
			}
		}
		seenPath := map[string]int{}
		for j, path := range site.Paths {
			pbase := fmt.Sprintf("%s.paths[%d]", base, j)
			if prev, ok := seenPath[path.Name]; ok {
				out = append(out, issue(msgcode.InvalidConfig, pbase+".name", fmt.Sprintf("duplicate path name %q (also %s.paths[%d])", path.Name, base, prev)))
			} else {
				seenPath[path.Name] = j
			}
			out = append(out, checkPathRole(pbase, path)...)
			underlay := path.Underlay
			if underlay == "" {
				underlay = "udp"
			}
			if underlay == "tcp" && path.Fallback == "tcp" {
				out = append(out, issue(msgcode.InvalidConfig, pbase+".fallback", "fallback tcp is invalid when underlay is tcp"))
			}
			if path.Listen != "" {
				if iss := checkSocket(pbase+".listen", path.Listen); iss != nil {
					out = append(out, *iss)
				}
			}
			if path.Remote != "" {
				if iss := checkSocket(pbase+".remote", path.Remote); iss != nil {
					out = append(out, *iss)
				}
			}
		}
		out = append(out, checkEndpoints(base+".endpoints", site.Endpoints)...)
		if site.Scheduler != nil {
			out = append(out, checkScheduler(base+".scheduler", site.Scheduler)...)
		}
	}
	out = append(out, checkEndpoints("endpoints", cfg.Endpoints)...)
	if cfg.Scheduler != nil {
		out = append(out, checkScheduler("scheduler", cfg.Scheduler)...)
	}
	if cfg.API != nil {
		out = append(out, checkAPI(cfg.API)...)
	}
	if cfg.Compat != nil {
		out = append(out, checkCompat(cfg.Compat)...)
	}
	return out
}

func checkCompat(c *Compat) Issues {
	var out Issues
	for i, row := range c.Deny {
		base := fmt.Sprintf("compat.deny[%d]", i)
		if row.Implementation == "" {
			out = append(out, issue(msgcode.InvalidConfig, base+".implementation", "implementation is required"))
		}
		if row.SoftwareVersion == "" {
			out = append(out, issue(msgcode.InvalidConfig, base+".software_version", "software_version is required"))
		}
	}
	return out
}

func checkPathRole(path string, p Path) Issues {
	var out Issues
	switch p.Role {
	case "server":
		if p.Listen == "" {
			out = append(out, issue(msgcode.InvalidPathRole, path+".listen", "server path requires listen"))
		}
		if p.Remote != "" {
			out = append(out, issue(msgcode.InvalidPathRole, path+".remote", "server path must not set remote"))
		}
	case "client":
		if p.Remote == "" {
			out = append(out, issue(msgcode.InvalidPathRole, path+".remote", "client path requires remote"))
		}
		if p.Listen != "" {
			out = append(out, issue(msgcode.InvalidPathRole, path+".listen", "client path must not set listen"))
		}
	default:
		out = append(out, issue(msgcode.InvalidPathRole, path+".role", "path role is required and must be server or client"))
	}
	return out
}

func checkEndpoints(base string, endpoints []Endpoint) Issues {
	var out Issues
	seen := map[string]int{}
	for i, ep := range endpoints {
		path := fmt.Sprintf("%s[%d]", base, i)
		if prev, ok := seen[ep.Name]; ok {
			out = append(out, issue(msgcode.InvalidConfig, path+".name", fmt.Sprintf("duplicate endpoint name %q (also %s[%d])", ep.Name, base, prev)))
		} else {
			seen[ep.Name] = i
		}
		for j, addr := range ep.Addresses {
			if iss := checkPrefix(fmt.Sprintf("%s.addresses[%d]", path, j), addr); iss != nil {
				out = append(out, *iss)
			}
		}
		if (ep.Type == "tun" || ep.Type == "tap") && ep.Precreated && ep.Device.Empty() {
			out = append(out, issue(msgcode.InvalidConfig, path+".device", "pre-created "+ep.Type+" requires a device name"))
		}
		out = append(out, checkFauxDevice(path, ep)...)
		if ep.Listen != "" {
			if iss := checkSocket(path+".listen", ep.Listen); iss != nil {
				out = append(out, *iss)
			}
		}
		if ep.RouteTable != nil && ep.RouteTable.IsSet() {
			if ep.Type != "tun" {
				out = append(out, issue(msgcode.InvalidRouteTable, path+".route_table", "route_table is allowed only on tun endpoints"))
			} else if !validRouteTable(*ep.RouteTable) {
				out = append(out, issue(msgcode.InvalidRouteTable, path+".route_table", "invalid route table "+ep.RouteTable.String()))
			}
		}
		out = append(out, checkGenerator(path, ep)...)
	}
	return out
}

func checkFauxDevice(path string, ep Endpoint) Issues {
	if ep.Device.Faux == nil {
		return nil
	}
	faux := ep.Device.Faux
	var out Issues
	want := ""
	switch faux.Type {
	case "fauxtun":
		want = "tun"
	case "fauxtap":
		want = "tap"
	}
	if want != "" && ep.Type != want {
		out = append(out, issue(msgcode.InvalidConfig, path+".device.type", faux.Type+" is allowed only on a "+want+" endpoint"))
	}
	if ep.Precreated {
		out = append(out, issue(msgcode.InvalidConfig, path+".precreated", "a faux device must not set precreated"))
	}
	if faux.Type == "fauxtun" && faux.MAC != "" {
		out = append(out, issue(msgcode.InvalidConfig, path+".device.mac", "mac is allowed only on fauxtap"))
	}
	if faux.Inject != "" {
		out = append(out, checkFauxInjectOrder(path+".device.inject", faux.Inject)...)
	}
	if faux.Expect != "" {
		if _, err := os.Stat(faux.Expect); err != nil {
			out = append(out, issue(msgcode.InvalidConfig, path+".device.expect", err.Error()))
		}
	}
	return out
}

func checkFauxInjectOrder(path, file string) Issues {
	f, err := os.Open(file)
	if err != nil {
		return Issues{issue(msgcode.InvalidConfig, path, err.Error())}
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var prev uint64
	var have bool
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var rec struct {
			TUs uint64 `json:"t_us"`
			Hex string `json:"hex"`
		}
		if err := json.Unmarshal(line, &rec); err != nil {
			return Issues{issue(msgcode.InvalidConfig, path, err.Error())}
		}
		if !lowercaseHex(rec.Hex) {
			return Issues{issue(msgcode.InvalidConfig, path, fmt.Sprintf("hex must be lowercase hexadecimal at line %d", lineNo))}
		}
		if have && rec.TUs < prev {
			return Issues{issue(msgcode.FauxScriptOrder, path, fmt.Sprintf("t_us decreases at line %d", lineNo))}
		}
		prev = rec.TUs
		have = true
	}
	if err := sc.Err(); err != nil {
		return Issues{issue(msgcode.InvalidConfig, path, err.Error())}
	}
	return nil
}

func lowercaseHex(s string) bool {
	if len(s)%2 != 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'f' {
			continue
		}
		return false
	}
	return true
}

func checkGenerator(path string, ep Endpoint) Issues {
	var out Issues
	hasKeys := ep.PacketSize != nil || ep.RatePPS != nil || ep.Family != "" || ep.Count != nil
	if ep.Type != "generator" {
		if hasKeys {
			out = append(out, issue(msgcode.InvalidGeneratorConfig, path, "generator keys are allowed only on generator endpoints"))
		}
		return out
	}
	family := ep.Family
	if family == "" {
		family = "both"
	}
	if family != "ipv4" && family != "ipv6" && family != "both" {
		out = append(out, issue(msgcode.InvalidGeneratorConfig, path+".family", "family must be ipv4, ipv6, or both"))
	}
	if ep.RatePPS != nil && *ep.RatePPS < 1 {
		out = append(out, issue(msgcode.InvalidGeneratorConfig, path+".rate_pps", "rate_pps must be at least 1"))
	}
	if ep.Count != nil && *ep.Count < 0 {
		out = append(out, issue(msgcode.InvalidGeneratorConfig, path+".count", "count must be at least 0"))
	}
	if ep.PacketSize != nil {
		min := 60
		if family == "ipv4" {
			min = 40
		}
		if *ep.PacketSize < min || *ep.PacketSize > 1500 {
			out = append(out, issue(msgcode.InvalidGeneratorConfig, path+".packet_size", fmt.Sprintf("packet_size %d is outside %d..1500", *ep.PacketSize, min)))
		}
	}
	return out
}

func checkScheduler(path string, s *Scheduler) Issues {
	var out Issues
	redundancy := s.Redundancy
	if redundancy == "" {
		redundancy = "n"
	}
	if s.M != nil && redundancy != "n+m" {
		out = append(out, issue(msgcode.InvalidConfig, path+".m", "m is allowed only with redundancy n+m"))
	}
	if redundancy == "n+m" && s.M == nil {
		out = append(out, issue(msgcode.InvalidConfig, path+".m", "redundancy n+m requires m"))
	}
	if redundancy == "n+m" && s.M != nil && *s.M < 2 {
		out = append(out, issue(msgcode.InvalidConfig, path+".m", "redundancy n+m requires m >= 2"))
	}
	return out
}

func checkAPI(api *API) Issues {
	var out Issues
	for i, ln := range api.Listeners {
		if iss := checkSocket(fmt.Sprintf("api.listeners[%d].address", i), ln.Address); iss != nil {
			out = append(out, *iss)
		}
	}
	for i, cidr := range api.Allow {
		if iss := checkPrefix(fmt.Sprintf("api.allow[%d]", i), cidr); iss != nil {
			out = append(out, *iss)
		}
	}
	if api.TLS != nil {
		cert, key := api.TLS.CertFile, api.TLS.KeyFile
		if (cert == "") != (key == "") {
			out = append(out, issue(msgcode.TlsCertKeyMismatch, "api.tls", "TLS cert and key must both be set or both empty"))
		}
		for i, host := range api.TLS.SelfSignedHosts {
			if host == "" {
				out = append(out, issue(msgcode.InvalidConfig, fmt.Sprintf("api.tls.self_signed_hosts[%d]", i), "empty host"))
			}
		}
	}
	if api.History != nil && api.History.Window != "" && api.History.MaxBytes != nil {
		out = append(out, issue(msgcode.HistoryWindowAndMemoryCap, "api.history", "history window and memory cap both set"))
	}
	return out
}
