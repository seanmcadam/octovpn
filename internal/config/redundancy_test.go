// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/sched"
)

func TestRedundancyMapsToMExtra(t *testing.T) {
	n1, err := Load(filepath.Join(examplesDir(t), "valid-scheduler-n1.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertMExtra(t, n1.Scheduler, 1)

	nm, err := Load(filepath.Join(examplesDir(t), "valid-endpoints.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertMExtra(t, nm.Scheduler, 2)

	def := ApplyDefaults(&Config{SiteID: 1})
	assertMExtra(t, def.Scheduler, 0)

	site, err := Load(filepath.Join(examplesDir(t), "valid-per-site-scheduler-replace.json"))
	if err != nil {
		t.Fatal(err)
	}
	eff := ApplyDefaults(site)
	assertMExtra(t, eff.Scheduler, 2)
	assertMExtra(t, eff.Sites[0].Scheduler, 1)
}

func TestMExtraRejectsInvalidBlocks(t *testing.T) {
	var none *Scheduler
	if got, err := none.MExtra(); err != nil || got != 0 {
		t.Fatalf("nil scheduler = %d %v", got, err)
	}
	if _, err := (&Scheduler{Redundancy: "n+m"}).MExtra(); err == nil {
		t.Fatal("n+m without m accepted")
	}
	one := 1
	if _, err := (&Scheduler{Redundancy: "n+m", M: &one}).MExtra(); err == nil {
		t.Fatal("m<2 accepted")
	}
	if _, err := (&Scheduler{Redundancy: "many"}).MExtra(); err == nil {
		t.Fatal("unknown redundancy accepted")
	}
	empty := &Scheduler{}
	if got, err := empty.MExtra(); err != nil || got != 0 {
		t.Fatalf("empty redundancy = %d %v", got, err)
	}
}

func TestRedundancyInvalidCombos(t *testing.T) {
	for _, name := range []string{
		"invalid-redundancy-n-with-m.json",
		"invalid-redundancy-n1-with-m.json",
		"invalid-redundancy-nm-without-m.json",
	} {
		_, err := Load(filepath.Join(examplesDir(t), name))
		if err == nil || !strings.Contains(err.Error(), string(msgcode.InvalidConfig)) {
			t.Fatalf("%s: err = %v, want %s", name, err, msgcode.InvalidConfig)
		}
	}
	_, err := Parse([]byte(`{"site_id":100,"scheduler":{"redundancy":"n+m","m":1}}`))
	if err == nil || !strings.Contains(err.Error(), string(msgcode.InvalidConfig)) {
		t.Fatalf("m<2: err = %v, want %s", err, msgcode.InvalidConfig)
	}
}

func assertMExtra(t *testing.T, s *Scheduler, want int) {
	t.Helper()
	got, err := s.MExtra()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("m_extra = %d, want %d", got, want)
	}
	sel, err := sched.New(got, nil)
	if err != nil {
		t.Fatal(err)
	}
	if sel.Want() != 1+want {
		t.Fatalf("want %d paths, scheduler wants %d", 1+want, sel.Want())
	}
}
