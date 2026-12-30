// SPDX-License-Identifier: GPL-2.0-only

package config

import "reflect"

// Reload describes what a SIGHUP may apply from a newly loaded config.
// draft.5 reloads log settings, API TLS cert and key, and the API allowlist.
// Every other change needs a restart.
type Reload struct {
	LogChanged     bool
	TLSChanged     bool
	AllowChanged   bool
	RestartNeeded  bool
	RestartReasons []string
}

// DiffReload compares two validated configs (defaults optional) and
// classifies the change.
func DiffReload(oldCfg, newCfg *Config) Reload {
	oldEff := ApplyDefaults(oldCfg)
	newEff := ApplyDefaults(newCfg)
	var r Reload
	if !reflect.DeepEqual(oldEff.Log, newEff.Log) {
		r.LogChanged = true
	}
	if oldEff.API.TLS.CertFile != newEff.API.TLS.CertFile || oldEff.API.TLS.KeyFile != newEff.API.TLS.KeyFile {
		r.TLSChanged = true
	}
	if !reflect.DeepEqual(oldEff.API.Allow, newEff.API.Allow) {
		r.AllowChanged = true
	}

	oldRest := restartView(oldEff)
	newRest := restartView(newEff)
	if !reflect.DeepEqual(oldRest, newRest) {
		r.RestartNeeded = true
		r.RestartReasons = restartReasons(oldEff, newEff)
	}
	return r
}

type restartSnapshot struct {
	SiteID    uint32
	StateDir  string
	Sites     []Site
	Endpoints []Endpoint
	Scheduler *Scheduler
	MTU       *MTU
	Frag      *Frag
	Protect   *Protect
	Listeners []Listener
	TLSRest   tlsRestart
	History   *History
}

type tlsRestart struct {
	StateDir        string
	SelfSignedHosts []string
}

func restartView(cfg *Config) restartSnapshot {
	return restartSnapshot{
		SiteID:    cfg.SiteID,
		StateDir:  cfg.StateDir,
		Sites:     cfg.Sites,
		Endpoints: cfg.Endpoints,
		Scheduler: cfg.Scheduler,
		MTU:       cfg.MTU,
		Frag:      cfg.Frag,
		Protect:   cfg.Protect,
		Listeners: cfg.API.Listeners,
		TLSRest: tlsRestart{
			StateDir:        cfg.API.TLS.StateDir,
			SelfSignedHosts: cfg.API.TLS.SelfSignedHosts,
		},
		History: cfg.HistoryOrAPI(),
	}
}

// HistoryOrAPI returns the effective history block.
func (c *Config) HistoryOrAPI() *History {
	if c.API == nil {
		return nil
	}
	return c.API.History
}

func restartReasons(oldCfg, newCfg *Config) []string {
	var reasons []string
	add := func(name string, a, b any) {
		if !reflect.DeepEqual(a, b) {
			reasons = append(reasons, name)
		}
	}
	add("site_id", oldCfg.SiteID, newCfg.SiteID)
	add("state_dir", oldCfg.StateDir, newCfg.StateDir)
	add("sites", oldCfg.Sites, newCfg.Sites)
	add("endpoints", oldCfg.Endpoints, newCfg.Endpoints)
	add("scheduler", oldCfg.Scheduler, newCfg.Scheduler)
	add("mtu", oldCfg.MTU, newCfg.MTU)
	add("frag", oldCfg.Frag, newCfg.Frag)
	add("protect", oldCfg.Protect, newCfg.Protect)
	add("api.listeners", oldCfg.API.Listeners, newCfg.API.Listeners)
	add("api.tls.state_dir", oldCfg.API.TLS.StateDir, newCfg.API.TLS.StateDir)
	add("api.tls.self_signed_hosts", oldCfg.API.TLS.SelfSignedHosts, newCfg.API.TLS.SelfSignedHosts)
	add("api.history", oldCfg.API.History, newCfg.API.History)
	return reasons
}

// Hooks are optional callbacks for reloadable fields whose runtime lands later.
type Hooks struct {
	ReloadTLS   func(certFile, keyFile string) error
	ReloadAllow func(allow []string) error
}
