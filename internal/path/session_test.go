// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
)

func TestOpenGeneratesNonzeroSession(t *testing.T) {
	pair, err := mempath.New(mempath.Options{Family: family.IPv4, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	p, err := Open(Options{Name: "raw", Transport: pair.A, Raw: true, Family: "ipv4"})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if p.Session() == 0 {
		t.Fatal("generated Session is 0")
	}
	if p.Closed() {
		t.Fatal("open path reported closed")
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if !p.Closed() {
		t.Fatal("closed path reported open")
	}
}

func TestStatsHaveRTTAfterPong(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: 1500})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		reg := metrics.New()
		left, err := Open(Options{
			Name: "left", ID: 1, Family: string(fam), Registry: reg, Transport: pair.A, Session: 1,
			SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.15.0-test",
			PingInterval: 20 * time.Millisecond, PongTimeout: 200 * time.Millisecond,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer left.Close()
		right, err := Open(Options{
			Name: "right", ID: 1, Family: string(fam), Registry: metrics.New(), Transport: pair.B, Session: 2,
			SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.15.0-test",
			PingInterval: 20 * time.Millisecond, PongTimeout: 200 * time.Millisecond,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer right.Close()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			st := left.Stats()
			if st.HaveRTT && st.SRTT > 0 {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("HaveRTT=%v SRTT=%v", left.Stats().HaveRTT, left.Stats().SRTT)
	})
}
