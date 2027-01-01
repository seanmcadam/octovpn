// SPDX-License-Identifier: GPL-2.0-only

package site

import (
	"context"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
)

func TestSiteHelperBranches(t *testing.T) {
	if siteScheduler(nil, config.Site{}) != nil {
		t.Fatal("nil config should have no scheduler")
	}
	block := &config.Scheduler{}
	if siteScheduler(&config.Config{Scheduler: block}, config.Site{}) != block {
		t.Fatal("top-level scheduler")
	}
	own := &config.Scheduler{}
	if siteScheduler(&config.Config{Scheduler: block}, config.Site{Scheduler: own}) != own {
		t.Fatal("site scheduler wins")
	}

	s := &Site{}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	s.run(ctx)
	if err := s.close(); err != nil {
		t.Fatal(err)
	}
}

func TestSendPacketMissingSelectedPath(t *testing.T) {
	s, peers := mustRawSite(t, 1, 0)
	defer closeRaw(s, peers)
	id := uint32(s.paths[0].p.ID())
	delete(s.byID, id)
	s.sendPacket(context.Background(), []byte{0x45, 0x00, 0x00, 0x14})
}
