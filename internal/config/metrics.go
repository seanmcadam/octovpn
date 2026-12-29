// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"errors"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// Config metric names from octovpn-protocol registry/metrics.json.
const (
	MetricLoads                 = "config_loads_total"
	MetricValidationErrors      = "config_validation_errors_total"
	MetricReloads               = "config_reloads_total"
	MetricReloadRestartRequired = "config_reload_restart_required_total"
	MetricLastReloadSuccess     = "config_last_reload_success_timestamp_seconds"
)

// RegisterMetrics registers the config series. Load and reload counters
// for result ok and error start at zero. The last-success gauge is zero
// until the first successful SIGHUP reload.
func RegisterMetrics(r *metrics.Registry) error {
	if r == nil {
		return nil
	}
	for _, result := range []string{"ok", "error"} {
		if _, err := r.Counter(MetricLoads, metrics.Labels{"result": result}); err != nil {
			return err
		}
		if _, err := r.Counter(MetricReloads, metrics.Labels{"result": result}); err != nil {
			return err
		}
	}
	if _, err := r.Counter(MetricReloadRestartRequired, nil); err != nil {
		return err
	}
	g, err := r.Gauge(MetricLastReloadSuccess, nil)
	if err != nil {
		return err
	}
	g.Set(0)
	return nil
}

// RecordLoad increments config_loads_total and, on failure, one
// config_validation_errors_total series per validation issue.
func RecordLoad(r *metrics.Registry, err error) error {
	if r == nil {
		return nil
	}
	result := "ok"
	if err != nil {
		result = "error"
	}
	c, recErr := r.Counter(MetricLoads, metrics.Labels{"result": result})
	if recErr != nil {
		return recErr
	}
	c.Inc()
	if err == nil {
		return nil
	}
	for _, code := range issueCodes(err) {
		vc, recErr := r.Counter(MetricValidationErrors, metrics.Labels{"code": string(code)})
		if recErr != nil {
			return recErr
		}
		vc.Inc()
	}
	return nil
}

// RecordReload increments config_reloads_total. A successful reload sets
// config_last_reload_success_timestamp_seconds. restartRequired increments
// config_reload_restart_required_total.
func RecordReload(r *metrics.Registry, err error, restartRequired bool, now time.Time) error {
	if r == nil {
		return nil
	}
	result := "ok"
	if err != nil {
		result = "error"
	}
	c, recErr := r.Counter(MetricReloads, metrics.Labels{"result": result})
	if recErr != nil {
		return recErr
	}
	c.Inc()
	if err != nil {
		return nil
	}
	if restartRequired {
		rc, recErr := r.Counter(MetricReloadRestartRequired, nil)
		if recErr != nil {
			return recErr
		}
		rc.Inc()
	}
	g, recErr := r.Gauge(MetricLastReloadSuccess, nil)
	if recErr != nil {
		return recErr
	}
	if now.IsZero() {
		now = time.Now()
	}
	g.Set(float64(now.Unix()))
	return nil
}

func issueCodes(err error) []msgcode.Code {
	var issues Issues
	if errors.As(err, &issues) {
		out := make([]msgcode.Code, 0, len(issues))
		for _, iss := range issues {
			out = append(out, iss.Code)
		}
		if len(out) > 0 {
			return out
		}
	}
	var issue Issue
	if errors.As(err, &issue) {
		return []msgcode.Code{issue.Code}
	}
	return []msgcode.Code{msgcode.InvalidConfig}
}
