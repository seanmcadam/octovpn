// SPDX-License-Identifier: GPL-2.0-only

package priv

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"golang.org/x/sys/unix"
)

type staticReader struct {
	set Set
	err error
}

func (s staticReader) Read() (Set, error) { return s.set, s.err }

func capsOf(caps ...Cap) Set {
	var mask uint64
	for _, c := range caps {
		mask |= 1 << c
	}
	return Set{Effective: mask, Permitted: mask, Ambient: mask}
}

func testOpts(set Set, devices map[string]Device) Options {
	return Options{
		Reader: staticReader{set: set},
		Device: func(name string) Device {
			if d, ok := devices[name]; ok {
				return d
			}
			return Device{Name: name}
		},
		Exe:  "/usr/local/bin/octovpn",
		User: "octovpn",
	}
}

func tunCfg(precreated bool, device string) *config.Config {
	return &config.Config{
		Endpoints: []config.Endpoint{{
			Name:       "octo0",
			Type:       "tun",
			Device:     config.Device{OS: device},
			Precreated: precreated,
		}},
	}
}

func TestRequiredCapsMapping(t *testing.T) {
	cases := []struct {
		name string
		cfg  *config.Config
		want []Cap
	}{
		{name: "empty", cfg: &config.Config{}, want: nil},
		{name: "loop-sink-generator", cfg: &config.Config{Endpoints: []config.Endpoint{
			{Name: "loop0", Type: "loop"},
			{Name: "sink0", Type: "sink"},
			{Name: "gen0", Type: "generator"},
		}}, want: nil},
		{name: "tun", cfg: tunCfg(false, ""), want: []Cap{CapNetAdmin}},
		{name: "tap", cfg: &config.Config{Endpoints: []config.Endpoint{{Name: "tap0", Type: "tap"}}}, want: []Cap{CapNetAdmin}},
		{name: "precreated-tun", cfg: tunCfg(true, "octo0"), want: nil},
		{name: "site-tun", cfg: &config.Config{Sites: []config.Site{{
			Name:      "lab",
			Endpoints: []config.Endpoint{{Name: "octo0", Type: "tun"}},
		}}}, want: []Cap{CapNetAdmin}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RequiredCaps(tc.cfg)
			if !sameCaps(got, tc.want) {
				t.Fatalf("RequiredCaps = %v, want %v", names(got), names(tc.want))
			}
		})
	}
}

func TestRequiredCapsPrivilegedPorts(t *testing.T) {
	families := []struct {
		name string
		api  string
		path string
	}{
		{name: "ipv4", api: "127.0.0.1:80", path: "0.0.0.0:443"},
		{name: "ipv6", api: "[::1]:80", path: "[::]:443"},
	}
	for _, fam := range families {
		t.Run(fam.name, func(t *testing.T) {
			cfg := &config.Config{
				API: &config.API{Listeners: []config.Listener{{Address: fam.api}}},
				Sites: []config.Site{{
					Name: "lab",
					Paths: []config.Path{{
						Name:   "wan",
						Listen: fam.path,
						Remote: fam.path,
					}},
				}},
			}
			got := RequiredCaps(cfg)
			if !sameCaps(got, []Cap{CapNetBindService}) {
				t.Fatalf("RequiredCaps = %v, want cap_net_bind_service", names(got))
			}
		})
	}
}

func TestCheckMissingPartialRoot(t *testing.T) {
	cfg := tunCfg(false, "")
	cfg.API = &config.API{Listeners: []config.Listener{{Address: "127.0.0.1:443"}}}

	t.Run("missing", func(t *testing.T) {
		res, err := Check(cfg, testOpts(Set{}, nil))
		if err == nil {
			t.Fatal("expected missing caps")
		}
		if res.OK || !sameCaps(res.Missing, []Cap{CapNetAdmin, CapNetBindService}) {
			t.Fatalf("missing = %v ok=%v", names(res.Missing), res.OK)
		}
		assertSnapshot(t, res, 0, 2, []string{"cap_net_admin", "cap_net_bind_service"}, nil)
		msg := err.Error()
		for _, want := range []string{
			"OVPN-E6001",
			"cap_net_admin",
			"cap_net_bind_service",
			"sudo setcap 'cap_net_admin,cap_net_bind_service+ep' /usr/local/bin/octovpn",
			"AmbientCapabilities=CAP_NET_ADMIN CAP_NET_BIND_SERVICE",
			"CapabilityBoundingSet=CAP_NET_ADMIN CAP_NET_BIND_SERVICE",
			"NoNewPrivileges=yes",
			"/usr/local/bin/octovpn",
		} {
			if !strings.Contains(msg, want) {
				t.Fatalf("error text missing %q:\n%s", want, msg)
			}
		}
	})

	t.Run("partial", func(t *testing.T) {
		res, err := Check(cfg, testOpts(capsOf(CapNetBindService), nil))
		if err == nil {
			t.Fatal("expected missing cap_net_admin")
		}
		if !sameCaps(res.Missing, []Cap{CapNetAdmin}) {
			t.Fatalf("missing = %v", names(res.Missing))
		}
		if !strings.Contains(err.Error(), "sudo setcap 'cap_net_admin,cap_net_bind_service+ep'") {
			t.Fatalf("setcap should list required caps, got %s", err.Error())
		}
		assertSnapshot(t, res, 0, 1, []string{"cap_net_admin", "cap_net_bind_service"}, []string{"cap_net_bind_service"})
	})

	t.Run("root", func(t *testing.T) {
		res, err := Check(cfg, testOpts(Set{Root: true}, nil))
		if err != nil {
			t.Fatal(err)
		}
		if !res.OK || len(res.Missing) != 0 {
			t.Fatalf("root should pass: %+v", res)
		}
		assertSnapshot(t, res, 1, 0, []string{"cap_net_admin", "cap_net_bind_service"}, []string{"cap_net_admin", "cap_net_bind_service", "cap_net_raw"})
	})
}

func TestCheckDegradedPrecreated(t *testing.T) {
	cfg := tunCfg(true, "octo0")
	devices := map[string]Device{
		"octo0": {Name: "octo0", Exists: true, Accessible: true},
	}
	res, err := Check(cfg, testOpts(Set{}, devices))
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || len(res.Degraded) != 1 || res.Degraded[0] != "octo0" {
		t.Fatalf("degraded result = %+v", res)
	}
	if !res.NeedsAdminWarning() {
		t.Fatal("degraded mode should warn on later NET_ADMIN operations")
	}
	assertSnapshot(t, res, 1, 0, nil, nil)

	missingDev := map[string]Device{
		"octo0": {Name: "octo0", Exists: false, Accessible: false},
	}
	res, err = Check(cfg, testOpts(Set{}, missingDev))
	if err == nil {
		t.Fatal("missing pre-created device should fail without CAP_NET_ADMIN")
	}
	if !strings.Contains(err.Error(), "sudo ip tuntap add dev octo0 mode tun user octovpn") {
		t.Fatalf("create hint missing:\n%s", err.Error())
	}
	assertSnapshot(t, res, 0, 1, []string{"cap_net_admin"}, nil)
}

func TestCheckFauxEndpointSkipsDevice(t *testing.T) {
	cfg := &config.Config{
		Endpoints: []config.Endpoint{{
			Name: "ft0",
			Type: "tun",
			Device: config.Device{Faux: &config.FauxDevice{
				Type: "fauxtun", Inject: "in.jsonl", Capture: "out.jsonl",
			}},
		}},
	}
	res, err := Check(cfg, testOpts(Set{}, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || len(res.Missing) != 0 {
		t.Fatalf("faux endpoint required caps: %+v", res)
	}
}

func TestCheckPortBelow1024Only(t *testing.T) {
	cfg := &config.Config{API: &config.API{Listeners: []config.Listener{{Address: "[::1]:443"}}}}
	res, err := Check(cfg, testOpts(Set{}, nil))
	if err == nil {
		t.Fatal("expected missing cap_net_bind_service")
	}
	if !sameCaps(res.Missing, []Cap{CapNetBindService}) {
		t.Fatalf("missing = %v", names(res.Missing))
	}
	if strings.Contains(err.Error(), "cap_net_admin") {
		t.Fatalf("admin should not be required:\n%s", err.Error())
	}
	if !strings.Contains(err.Error(), "sudo setcap 'cap_net_bind_service+ep' /usr/local/bin/octovpn") {
		t.Fatalf("setcap example = %s", err.Error())
	}

	okCfg := &config.Config{API: &config.API{Listeners: []config.Listener{{Address: "127.0.0.1:9100"}}}}
	res, err = Check(okCfg, testOpts(Set{}, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK {
		t.Fatalf("unprivileged port should pass: %+v", res)
	}
}

func TestLiveReader(t *testing.T) {
	set, err := LiveReader{}.Read()
	if err != nil {
		t.Fatal(err)
	}
	if set.Root != (unix.Geteuid() == 0) {
		t.Fatalf("Root = %v", set.Root)
	}
}

func assertSnapshot(t *testing.T, res Result, ok, missing float64, required, effective []string) {
	t.Helper()
	reg := metrics.New()
	if err := Record(reg, res); err != nil {
		t.Fatal(err)
	}
	snap := decode(t, reg)
	if got := sample(t, snap, NameOK, nil).Value; got != ok {
		t.Fatalf("preflight_ok = %v, want %v", got, ok)
	}
	if got := sample(t, snap, NameMissing, nil).Value; got != missing {
		t.Fatalf("preflight_missing_caps = %v, want %v", got, missing)
	}
	for _, capName := range required {
		if got := sample(t, snap, NameRequired, metrics.Labels{"cap": capName}).Value; got != 1 {
			t.Fatalf("preflight_required_caps{cap=%s} = %v", capName, got)
		}
	}
	for _, capName := range effective {
		if got := sample(t, snap, NameEffective, metrics.Labels{"cap": capName}).Value; got != 1 {
			t.Fatalf("preflight_effective_caps{cap=%s} = %v", capName, got)
		}
	}
}

type snapshotJSON struct {
	Series []metrics.Sample `json:"series"`
}

func decode(t *testing.T, r *metrics.Registry) snapshotJSON {
	t.Helper()
	snap := r.Snapshot()
	snap.Version = "v0.0.1-dev"
	var buf bytes.Buffer
	if err := snap.WriteJSON(&buf); err != nil {
		t.Fatal(err)
	}
	var decoded snapshotJSON
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func sample(t *testing.T, snap snapshotJSON, name string, labels metrics.Labels) metrics.Sample {
	t.Helper()
	for _, s := range snap.Series {
		if s.Name != name {
			continue
		}
		if labelsMatch(s.Labels, labels) {
			return s
		}
	}
	t.Fatalf("series %s%v not found in %+v", name, labels, snap.Series)
	return metrics.Sample{}
}

func labelsMatch(got, want metrics.Labels) bool {
	if len(want) == 0 {
		return len(got) == 0
	}
	if len(got) != len(want) {
		return false
	}
	for k, v := range want {
		if got[k] != v {
			return false
		}
	}
	return true
}

func sameCaps(got, want []Cap) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func names(caps []Cap) []string {
	out := make([]string, len(caps))
	for i, c := range caps {
		out[i] = c.Name()
	}
	return out
}
