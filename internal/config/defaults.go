// SPDX-License-Identifier: GPL-2.0-only

package config

func boolPtr(v bool) *bool    { return &v }
func intPtr(v int) *int       { return &v }
func int64Ptr(v int64) *int64 { return &v }

// Reserved adaptive keys. Thresholds in protocol section 8.8 are fixed
// spec constants. These names stay rejected (OVPN-E2007). The values
// below are unused leftovers kept for the reserved-key tests.
const (
	DefaultDemoteLossRatio  = 0.05
	DefaultRecoverLossRatio = 0.02
	DefaultAdaptHold        = "30s"
	DefaultRankHysteresis   = "max(10% of incumbent SRTT, 2 ms) for 3 consecutive samples"
	DefaultTargetLossRatio  = 0.01
	DefaultRouteTable       = "main"
)

// ApplyDefaults returns a copy of cfg with schema defaults filled in.
// A per-site scheduler replaces the global block as a whole; omitted
// fields in that block take schema defaults, not the global values.
func ApplyDefaults(cfg *Config) *Config {
	if cfg == nil {
		cfg = &Config{}
	}
	out := cloneConfig(cfg)
	if out.Sites == nil {
		out.Sites = []Site{}
	}
	if out.Endpoints == nil {
		out.Endpoints = []Endpoint{}
	}
	global := defaultScheduler(out.Scheduler)
	out.Scheduler = global
	for i := range out.Sites {
		site := &out.Sites[i]
		if site.Prefixes == nil {
			site.Prefixes = []string{}
		}
		if site.Paths == nil {
			site.Paths = []Path{}
		}
		if site.Endpoints == nil {
			site.Endpoints = []Endpoint{}
		}
		for j := range site.Paths {
			defaultPath(&site.Paths[j])
		}
		for j := range site.Endpoints {
			defaultEndpoint(&site.Endpoints[j])
		}
		if site.Scheduler != nil {
			site.Scheduler = defaultScheduler(site.Scheduler)
		} else {
			site.Scheduler = cloneScheduler(global)
		}
	}
	for i := range out.Endpoints {
		defaultEndpoint(&out.Endpoints[i])
	}
	out.MTU = defaultMTU(out.MTU)
	out.Frag = defaultFrag(out.Frag)
	out.Log = defaultLog(out.Log)
	out.API = defaultAPI(out.API)
	if out.API.TLS.StateDir == "" && out.StateDir != "" {
		out.API.TLS.StateDir = out.StateDir
	}
	out.Protect = defaultProtect(out.Protect)
	out.Compat = defaultCompat(out.Compat)
	return out
}

func defaultCompat(in *Compat) *Compat {
	out := &Compat{Deny: []CompatDeny{}}
	if in == nil {
		return out
	}
	*out = *in
	if out.Deny == nil {
		out.Deny = []CompatDeny{}
	}
	return out
}

func defaultPath(p *Path) {
	if p.Underlay == "" {
		p.Underlay = "udp"
	}
}

func defaultEndpoint(ep *Endpoint) {
	if ep.Addresses == nil {
		ep.Addresses = []string{}
	}
	if ep.Type == "tun" && ep.RouteTable == nil {
		rt := RouteTable{name: DefaultRouteTable, set: true}
		ep.RouteTable = &rt
	}
	if ep.Device.Faux != nil {
		if ep.Device.Faux.MTU == nil {
			ep.Device.Faux.MTU = intPtr(1500)
		}
		if ep.Device.Faux.Match == "" {
			ep.Device.Faux.Match = "ordered"
		}
	}
	if ep.Type == "generator" {
		if ep.PacketSize == nil {
			ep.PacketSize = intPtr(128)
		}
		if ep.RatePPS == nil {
			ep.RatePPS = intPtr(100)
		}
		if ep.Family == "" {
			ep.Family = "both"
		}
		if ep.Count == nil {
			ep.Count = intPtr(0)
		}
	}
}

func defaultScheduler(in *Scheduler) *Scheduler {
	out := &Scheduler{}
	if in != nil {
		*out = *in
		if in.M != nil {
			m := *in.M
			out.M = &m
		}
		if in.Adaptive != nil {
			a := *in.Adaptive
			out.Adaptive = &a
		}
	}
	if out.Redundancy == "" {
		out.Redundancy = "n"
	}
	if out.Adaptive == nil {
		out.Adaptive = boolPtr(true)
	}
	switch out.Redundancy {
	case "n":
		out.M = intPtr(0)
	case "n+1":
		out.M = intPtr(1)
	}
	return out
}

func defaultMTU(in *MTU) *MTU {
	out := &MTU{}
	if in != nil {
		*out = *in
		if in.Max != nil {
			v := *in.Max
			out.Max = &v
		}
		if in.FloorIPv6 != nil {
			v := *in.FloorIPv6
			out.FloorIPv6 = &v
		}
		if in.FloorIPv4 != nil {
			v := *in.FloorIPv4
			out.FloorIPv4 = &v
		}
	}
	if out.Max == nil {
		out.Max = intPtr(1500)
	}
	if out.ProbeInterval == "" {
		out.ProbeInterval = "10m"
	}
	if out.ChangeMinInterval == "" {
		out.ChangeMinInterval = "10s"
	}
	if out.IncreaseHold == "" {
		out.IncreaseHold = "60s"
	}
	if out.FloorIPv6 == nil {
		out.FloorIPv6 = intPtr(1280)
	}
	if out.FloorIPv4 == nil {
		out.FloorIPv4 = intPtr(576)
	}
	return out
}

func defaultFrag(in *Frag) *Frag {
	out := &Frag{}
	if in != nil {
		*out = *in
		if in.ReassemblyMaxBytes != nil {
			v := *in.ReassemblyMaxBytes
			out.ReassemblyMaxBytes = &v
		}
	}
	if out.ReassemblyTimeout == "" {
		out.ReassemblyTimeout = "5s"
	}
	if out.ReassemblyMaxBytes == nil {
		out.ReassemblyMaxBytes = int64Ptr(8388608)
	}
	return out
}

func defaultLog(in *Log) *Log {
	out := &Log{}
	if in != nil {
		*out = *in
		if in.RingSize != nil {
			v := *in.RingSize
			out.RingSize = &v
		}
		if in.Subsystems != nil {
			out.Subsystems = make(map[string]string, len(in.Subsystems))
			for k, v := range in.Subsystems {
				out.Subsystems[k] = v
			}
		}
	}
	if out.Level == "" {
		out.Level = "INFO"
	}
	if out.Format == "" {
		out.Format = "auto"
	}
	if out.RingSize == nil {
		out.RingSize = intPtr(10000)
	}
	if out.Subsystems == nil {
		out.Subsystems = map[string]string{}
	}
	return out
}

func defaultAPI(in *API) *API {
	out := &API{}
	if in != nil {
		*out = *in
		if in.Listeners != nil {
			out.Listeners = append([]Listener(nil), in.Listeners...)
		}
		if in.Allow != nil {
			out.Allow = append([]string(nil), in.Allow...)
		}
		if in.TLS != nil {
			tls := *in.TLS
			if in.TLS.SelfSignedHosts != nil {
				tls.SelfSignedHosts = append([]string(nil), in.TLS.SelfSignedHosts...)
			}
			out.TLS = &tls
		}
		if in.History != nil {
			h := *in.History
			if in.History.MaxBytes != nil {
				v := *in.History.MaxBytes
				h.MaxBytes = &v
			}
			if in.History.Persist != nil {
				v := *in.History.Persist
				h.Persist = &v
			}
			if in.History.DiskMaxBytes != nil {
				v := *in.History.DiskMaxBytes
				h.DiskMaxBytes = &v
			}
			out.History = &h
		}
	}
	if out.Listeners == nil {
		out.Listeners = []Listener{
			{Address: DefaultListenIPv4, TLS: false},
			{Address: DefaultListenIPv6, TLS: false},
		}
	}
	if out.Allow == nil {
		out.Allow = []string{}
	}
	if out.TLS == nil {
		out.TLS = &TLS{}
	}
	if out.TLS.SelfSignedHosts == nil {
		out.TLS.SelfSignedHosts = []string{}
	}
	if out.History == nil {
		out.History = &History{}
	}
	if out.History.Interval == "" {
		out.History.Interval = "1s"
	}
	if out.History.Window == "" && out.History.MaxBytes == nil {
		out.History.Window = "1h"
	}
	if out.History.Persist == nil {
		out.History.Persist = boolPtr(false)
	}
	if out.History.DiskDir == "" {
		out.History.DiskDir = "/var/lib/octovpn/metrics"
	}
	if out.History.DiskMaxBytes == nil {
		out.History.DiskMaxBytes = int64Ptr(268435456)
	}
	return out
}

func defaultProtect(in *Protect) *Protect {
	out := &Protect{}
	if in != nil {
		*out = *in
		if in.Auth != nil {
			a := *in.Auth
			out.Auth = &a
		}
		if in.Crypto != nil {
			c := *in.Crypto
			out.Crypto = &c
		}
	}
	if out.Auth == nil {
		out.Auth = &Plugin{}
	}
	if out.Crypto == nil {
		out.Crypto = &Plugin{}
	}
	return out
}

func cloneConfig(in *Config) *Config {
	out := *in
	if in.Sites != nil {
		out.Sites = make([]Site, len(in.Sites))
		for i, s := range in.Sites {
			out.Sites[i] = s
			out.Sites[i].Prefixes = append([]string(nil), s.Prefixes...)
			out.Sites[i].Paths = append([]Path(nil), s.Paths...)
			out.Sites[i].Endpoints = cloneEndpoints(s.Endpoints)
			if s.Scheduler != nil {
				out.Sites[i].Scheduler = cloneScheduler(s.Scheduler)
			}
		}
	}
	out.Endpoints = cloneEndpoints(in.Endpoints)
	if in.Scheduler != nil {
		out.Scheduler = cloneScheduler(in.Scheduler)
	}
	if in.MTU != nil {
		m := *in.MTU
		out.MTU = &m
	}
	if in.Frag != nil {
		f := *in.Frag
		out.Frag = &f
	}
	if in.Log != nil {
		lg := *in.Log
		out.Log = &lg
	}
	if in.API != nil {
		a := *in.API
		out.API = &a
	}
	if in.Protect != nil {
		p := *in.Protect
		out.Protect = &p
	}
	if in.Compat != nil {
		c := *in.Compat
		c.Deny = append([]CompatDeny(nil), in.Compat.Deny...)
		out.Compat = &c
	}
	return &out
}

func cloneEndpoints(in []Endpoint) []Endpoint {
	if in == nil {
		return nil
	}
	out := make([]Endpoint, len(in))
	for i, ep := range in {
		out[i] = ep
		out[i].Addresses = append([]string(nil), ep.Addresses...)
		if ep.Device.Faux != nil {
			faux := *ep.Device.Faux
			if ep.Device.Faux.MTU != nil {
				mtu := *ep.Device.Faux.MTU
				faux.MTU = &mtu
			}
			out[i].Device.Faux = &faux
		}
		if ep.RouteTable != nil {
			rt := *ep.RouteTable
			if ep.RouteTable.number != nil {
				n := *ep.RouteTable.number
				rt.number = &n
			}
			out[i].RouteTable = &rt
		}
		if ep.PacketSize != nil {
			v := *ep.PacketSize
			out[i].PacketSize = &v
		}
		if ep.RatePPS != nil {
			v := *ep.RatePPS
			out[i].RatePPS = &v
		}
		if ep.Count != nil {
			v := *ep.Count
			out[i].Count = &v
		}
	}
	return out
}

func cloneScheduler(in *Scheduler) *Scheduler {
	if in == nil {
		return nil
	}
	out := *in
	if in.M != nil {
		m := *in.M
		out.M = &m
	}
	if in.Adaptive != nil {
		a := *in.Adaptive
		out.Adaptive = &a
	}
	return &out
}
