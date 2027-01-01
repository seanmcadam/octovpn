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
