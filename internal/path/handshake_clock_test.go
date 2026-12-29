// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
)

func TestHelloRetryOnFakeClock(t *testing.T) {
	reg := metrics.New()
	pair, err := mempath.New(mempath.Options{Family: "ipv4", Registry: reg, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	clock := fakeclock.New(time.Unix(0, 0).UTC())
	p, err := Open(Options{
		Name: "a", ID: 1, Family: "ipv4", Registry: reg, Transport: pair.A, Session: 1,
		Handshake: true, SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
		Clock: clock, HelloTimeout: time.Second, HelloRetries: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := clock.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Second)
	if err := clock.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Second)
	if err := clock.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Second)
	waitState(t, p, StateDown)
	waitMetric(t, reg, MetricHelloRetries, metrics.Labels{"path": "a"}, 2)
}
