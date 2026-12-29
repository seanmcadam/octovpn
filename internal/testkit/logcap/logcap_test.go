// SPDX-License-Identifier: GPL-2.0-only

package logcap

import (
	"strings"
	"testing"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
)

func TestCaptureRecordsCatalogCode(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	c.Logger.Info(msgcode.DaemonReady, "core", "", "ready")
	if !c.HasCode(msgcode.DaemonReady) {
		t.Fatalf("missing code in %+v", c.Records())
	}
	if !strings.Contains(c.Output(), string(msgcode.DaemonReady)) {
		t.Fatalf("output missing code:\n%s", c.Output())
	}
	metricassert.Equal(t, c.Registry.Snapshot(), metrics.NameLogMessages, metrics.Labels{
		"level": "INFO",
		"code":  string(msgcode.DaemonReady),
	}, 1)
}
