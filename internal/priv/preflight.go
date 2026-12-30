// SPDX-License-Identifier: GPL-2.0-only

package priv

import (
	"fmt"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"golang.org/x/sys/unix"
)

// Metric names from octovpn-protocol registry/metrics.json.
const (
	NameOK        = "preflight_ok"
	NameRequired  = "preflight_required_caps"
	NameEffective = "preflight_effective_caps"
	NameMissing   = "preflight_missing_caps"
)

// Need is one capability and the config item that requires or wants it.
type Need struct {
	Cap    Cap
	Reason string
}

// Device is the preflight view of a pre-created TUN or TAP.
type Device struct {
	Name       string
	Exists     bool
	Accessible bool
}

// DeviceChecker reports whether a named device exists and is usable.
type DeviceChecker func(name string) Device

// Options injects the capability reader and device checker so tests can
// cover missing, partial, root, degraded, and privileged-port cases
// without holding real capabilities.
type Options struct {
	Reader Reader
	Device DeviceChecker
	Exe    string
	User   string
}

// Result is one preflight run.
type Result struct {
	Required        []Cap
	Optional        []Cap
	Reasons         []Need
	OptionalReasons []Need
	Caps            Set
	Missing         []Cap
	OptionalMissing []Cap
	Degraded        []string
	CreateHints     []string
	OK              bool
	Exe             string
	User            string
}

// MissingCapsError is returned when required capabilities are absent.
type MissingCapsError struct {
	Missing     []Cap
	Required    []Cap
	Reasons     []Need
	CreateHints []string
	Exe         string
}

func (e *MissingCapsError) Error() string {
	return e.CLI()
}

// CLI is the plain-text error printed outside systemd.
func (e *MissingCapsError) CLI() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s missing capabilities: %s\n", msgcode.MissingCapabilities, joinCapNames(e.Missing))
	for _, r := range e.Reasons {
		if containsCap(e.Missing, r.Cap) {
			fmt.Fprintf(&b, "  required by: %s\n", r.Reason)
		}
	}
	needed := e.Required
	if len(needed) == 0 {
		needed = e.Missing
	}
	fmt.Fprintf(&b, "  fix: sudo setcap '%s+ep' %s\n", joinCapNames(needed), e.Exe)
	fmt.Fprintf(&b, "  then check: getcap %s\n", e.Exe)
	sys := joinSystemdNames(needed)
	fmt.Fprintf(&b, "  or in systemd: AmbientCapabilities=%s CapabilityBoundingSet=%s NoNewPrivileges=yes\n", sys, sys)
	for _, hint := range e.CreateHints {
		fmt.Fprintf(&b, "  or use a pre-created TUN: %s\n", hint)
	}
	return strings.TrimRight(b.String(), "\n")
}

// RequiredCaps returns the capabilities cfg needs. Optional caps are omitted.
func RequiredCaps(cfg *config.Config) []Cap {
	req, _, _, _ := needs(config.ApplyDefaults(cfg))
	return req
}

// Preflight runs Check with the live capability reader.
func Preflight(cfg *config.Config) error {
	_, err := Check(cfg, Options{})
	return err
}

// Check maps cfg to capabilities, reads the process sets, and decides
// whether startup may continue.
func Check(cfg *config.Config, opt Options) (Result, error) {
	cfg = config.ApplyDefaults(cfg)
	if opt.Reader == nil {
		opt.Reader = LiveReader{}
	}
	if opt.Device == nil {
		opt.Device = liveDevice
	}
	if opt.Exe == "" {
		opt.Exe = executablePath()
	}
	if opt.User == "" {
		opt.User = currentUser()
	}

	required, optional, reasons, optReasons := needs(cfg)
	caps, err := opt.Reader.Read()
	if err != nil {
		return Result{}, err
	}

	res := Result{
		Required:        required,
		Optional:        optional,
		Reasons:         reasons,
		OptionalReasons: optReasons,
		Caps:            caps,
		Exe:             opt.Exe,
		User:            opt.User,
	}

	degraded, hints, blocked := degradedState(cfg, caps, opt.Device, opt.User)
	res.Degraded = degraded
	res.CreateHints = hints
	if blocked {
		// Pre-created devices that are missing or inaccessible cannot
		// enter degraded mode. CAP_NET_ADMIN stays required.
		if !containsCap(res.Required, CapNetAdmin) {
			res.Required = append([]Cap{CapNetAdmin}, res.Required...)
		}
		for _, ep := range blockedEndpoints(cfg, opt.Device) {
			res.Reasons = append(res.Reasons, Need{Cap: CapNetAdmin, Reason: ep})
		}
	} else if len(degraded) > 0 && !caps.Has(CapNetAdmin) {
		res.Required = withoutCap(res.Required, CapNetAdmin)
		res.Reasons = withoutNeed(res.Reasons, CapNetAdmin)
	}

	for _, c := range res.Required {
		if !caps.Has(c) {
			res.Missing = append(res.Missing, c)
		}
	}
	for _, c := range res.Optional {
		if !caps.Has(c) {
			res.OptionalMissing = append(res.OptionalMissing, c)
		}
	}
	res.OK = len(res.Missing) == 0
	if res.OK {
		return res, nil
	}
	return res, &MissingCapsError{
		Missing:     res.Missing,
		Required:    res.Required,
		Reasons:     res.Reasons,
		CreateHints: res.CreateHints,
		Exe:         res.Exe,
	}
}

// Record writes the protocol preflight series into r.
func Record(r *metrics.Registry, res Result) error {
	ok, err := r.Gauge(NameOK, nil)
	if err != nil {
		return err
	}
	if res.OK {
		ok.Set(1)
	} else {
		ok.Set(0)
	}
	missing, err := r.Gauge(NameMissing, nil)
	if err != nil {
		return err
	}
	missing.Set(float64(len(res.Missing)))
	for _, c := range res.Required {
		g, err := r.Gauge(NameRequired, metrics.Labels{"cap": c.Name()})
		if err != nil {
			return err
		}
		g.Set(1)
	}
	effective := capsIn(res.Caps.Effective, res.Caps.Root)
	for _, c := range effective {
		g, err := r.Gauge(NameEffective, metrics.Labels{"cap": c.Name()})
		if err != nil {
			return err
		}
		g.Set(1)
	}
	return nil
}

// NeedsAdminWarning reports whether an MTU or address change should warn
// instead of failing. Degraded pre-created devices run without
// CAP_NET_ADMIN; those operations cannot succeed.
func (r Result) NeedsAdminWarning() bool {
	return len(r.Degraded) > 0 && !r.Caps.Has(CapNetAdmin)
}

func needs(cfg *config.Config) (required, optional []Cap, reasons, optReasons []Need) {
	seenReq := map[Cap]bool{}
	addReq := func(c Cap, reason string) {
		reasons = append(reasons, Need{Cap: c, Reason: reason})
		if !seenReq[c] {
			required = append(required, c)
			seenReq[c] = true
		}
	}

	walkEndpoints(cfg, func(ep config.Endpoint) {
		if ep.Type != "tun" && ep.Type != "tap" {
			return
		}
		if ep.Device.Faux != nil {
			return
		}
		if ep.Precreated && ep.Device.OSName() != "" {
			return
		}
		addReq(CapNetAdmin, fmt.Sprintf("endpoint %s (%s)", ep.Name, ep.Type))
	})

	walkListeners(cfg, func(addr, reason string) {
		port, ok := listenPort(addr)
		if ok && port < 1024 {
			addReq(CapNetBindService, reason+" "+addr)
		}
	})

	// CAP_NET_RAW is optional. No current config key needs it; keep the
	// hook so a later bind-to-device feature can warn without failing.
	return required, optional, reasons, optReasons
}

func degradedState(cfg *config.Config, caps Set, device DeviceChecker, username string) (degraded, hints []string, blocked bool) {
	var tuns []config.Endpoint
	walkEndpoints(cfg, func(ep config.Endpoint) {
		if ep.Type == "tun" || ep.Type == "tap" {
			tuns = append(tuns, ep)
		}
	})
	if len(tuns) == 0 {
		return nil, nil, false
	}
	allPrecreated := true
	for _, ep := range tuns {
		if ep.Device.Faux != nil {
			continue
		}
		if !ep.Precreated || ep.Device.OSName() == "" {
			allPrecreated = false
			name := ep.Device.OSName()
			if name == "" {
				name = "octo0"
			}
			mode := ep.Type
			hints = append(hints, fmt.Sprintf("sudo ip tuntap add dev %s mode %s user %s", name, mode, username))
		}
	}
	if caps.Has(CapNetAdmin) {
		return nil, hints, false
	}
	if !allPrecreated {
		return nil, hints, false
	}
	for _, ep := range tuns {
		if ep.Device.Faux != nil {
			continue
		}
		hints = append(hints, fmt.Sprintf("sudo ip tuntap add dev %s mode %s user %s", ep.Device.OSName(), ep.Type, username))
		st := device(ep.Device.OSName())
		if !st.Exists || !st.Accessible {
			blocked = true
			continue
		}
		degraded = append(degraded, ep.Name)
	}
	if blocked {
		return nil, hints, true
	}
	return degraded, hints, false
}

func blockedEndpoints(cfg *config.Config, device DeviceChecker) []string {
	var out []string
	walkEndpoints(cfg, func(ep config.Endpoint) {
		if (ep.Type != "tun" && ep.Type != "tap") || !ep.Precreated {
			return
		}
		if ep.Device.Faux != nil {
			return
		}
		st := device(ep.Device.OSName())
		if !st.Exists || !st.Accessible {
			out = append(out, fmt.Sprintf("endpoint %s (%s) device %s is missing or not accessible", ep.Name, ep.Type, ep.Device.OSName()))
		}
	})
	return out
}

func walkEndpoints(cfg *config.Config, fn func(config.Endpoint)) {
	for _, ep := range cfg.Endpoints {
		fn(ep)
	}
	for _, site := range cfg.Sites {
		for _, ep := range site.Endpoints {
			fn(ep)
		}
	}
}

func walkListeners(cfg *config.Config, fn func(addr, reason string)) {
	if cfg.API != nil {
		for _, ln := range cfg.API.Listeners {
			fn(ln.Address, "api listener")
		}
	}
	for _, site := range cfg.Sites {
		for _, p := range site.Paths {
			if p.Listen != "" {
				fn(p.Listen, "path listen")
			}
		}
	}
	walkEndpoints(cfg, func(ep config.Endpoint) {
		if ep.Listen != "" {
			fn(ep.Listen, "endpoint "+ep.Name+" listen")
		}
	})
}

func listenPort(addr string) (int, bool) {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		return 0, false
	}
	return n, true
}

func liveDevice(name string) Device {
	st := Device{Name: name}
	if name == "" {
		return st
	}
	if _, err := os.Stat(filepath.Join("/sys/class/net", name)); err == nil {
		st.Exists = true
	}
	if unix.Geteuid() == 0 {
		st.Accessible = st.Exists
		return st
	}
	if err := unix.Access("/dev/net/tun", unix.R_OK|unix.W_OK); err == nil && st.Exists {
		st.Accessible = true
	}
	return st
}

func currentUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	if name := os.Getenv("USER"); name != "" {
		return name
	}
	return strconv.Itoa(os.Geteuid())
}

func containsCap(caps []Cap, want Cap) bool {
	for _, c := range caps {
		if c == want {
			return true
		}
	}
	return false
}

func withoutCap(caps []Cap, drop Cap) []Cap {
	var out []Cap
	for _, c := range caps {
		if c != drop {
			out = append(out, c)
		}
	}
	return out
}

func withoutNeed(needs []Need, drop Cap) []Need {
	var out []Need
	for _, n := range needs {
		if n.Cap != drop {
			out = append(out, n)
		}
	}
	return out
}
