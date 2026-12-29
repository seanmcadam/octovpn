// SPDX-License-Identifier: GPL-2.0-only

package wire

import "testing"

func TestStripSoftwareVersion(t *testing.T) {
	if got := StripSoftwareVersion("v0.9.0+meta"); got != "v0.9.0" {
		t.Fatalf("got %q", got)
	}
	if got := StripSoftwareVersion("v0.9.0-dev"); got != "v0.9.0-dev" {
		t.Fatalf("got %q", got)
	}
}

func TestHelloRejectsBuildMetadata(t *testing.T) {
	h := Hello{
		WireVersion: 1, MinWireVersion: 1, SiteID: 1, NodeID: [16]byte{1},
		ImplementationID: "octovpn", SoftwareVersion: "v0.1.0+git",
	}
	if _, err := EncodeHello(make([]byte, 64), h); err == nil {
		t.Fatal("expected malformed software version")
	}
}
