// SPDX-License-Identifier: GPL-2.0-only

package hello

import (
	"testing"

	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func base(nonce uint64, node byte) Identity {
	return Identity{
		WireVersion:    1,
		MinWireVersion: 1,
		Release:        LocalRelease,
		SiteID:         1,
		NodeID:         [16]byte{node},
		Nonce:          nonce,
		Implementation: "octovpn",
		Software:       "v0.9.0",
	}
}

func TestDecisionMatrix(t *testing.T) {
	table, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	local := base(2, 2)
	peer := base(1, 1)
	peer.SiteID = 2

	t.Run("accept", func(t *testing.T) {
		v := Decide(local, peer, table, nil)
		if !v.Accept || v.Agreed != LocalRelease {
			t.Fatalf("verdict %+v", v)
		}
	})
	t.Run("wire-unsupported", func(t *testing.T) {
		p := peer
		p.WireVersion = 2
		v := Decide(local, p, table, nil)
		if v.Code != msgcode.WireVersionUnsupported {
			t.Fatalf("code %s", v.Code)
		}
	})
	t.Run("wire-min", func(t *testing.T) {
		p := peer
		p.MinWireVersion = 2
		v := Decide(local, p, table, nil)
		if v.Code != msgcode.IncompatiblePeerVersion {
			t.Fatalf("code %s", v.Code)
		}
	})
	t.Run("site-loop", func(t *testing.T) {
		p := peer
		p.SiteID = local.SiteID
		v := Decide(local, p, table, nil)
		if v.Code != msgcode.SiteIdLoop {
			t.Fatalf("code %s", v.Code)
		}
	})
	t.Run("deny-list", func(t *testing.T) {
		v := Decide(local, peer, table, []Deny{{Implementation: peer.Implementation, SoftwareVersion: peer.Software}})
		if v.Code != msgcode.KnownBadBuild {
			t.Fatalf("code %s", v.Code)
		}
	})
	t.Run("unknown-release", func(t *testing.T) {
		p := peer
		p.Release = Release{Major: 2}
		v := Decide(local, p, table, nil)
		if v.Code != msgcode.IncompatibleProtocolRelease {
			t.Fatalf("code %s", v.Code)
		}
	})
	t.Run("required-feature", func(t *testing.T) {
		p := peer
		p.Features = 1
		v := Decide(local, p, table, nil)
		if v.Code != msgcode.UnknownRequiredFeatureBit {
			t.Fatalf("code %s", v.Code)
		}
	})
	t.Run("optional-feature-ignored", func(t *testing.T) {
		p := peer
		p.Features = 1 << 8
		v := Decide(local, p, table, nil)
		if !v.Accept || v.AgreedFeatures != 0 {
			t.Fatalf("verdict %+v", v)
		}
	})
	t.Run("defer-adopt-unadvertised", func(t *testing.T) {
		ack := wire.HelloAck{Flags: wire.HelloAckFlagVerdict, AgreedMajor: 1, AgreedFeatures: 1}
		v := Adopt(local, ack)
		if v.Code != msgcode.VerdictUnadvertisedFeature {
			t.Fatalf("code %s", v.Code)
		}
	})
}

func TestDecisionMakerTieBreaks(t *testing.T) {
	a := base(9, 1)
	b := base(8, 9)
	if !LocalDecides(a, b) {
		t.Fatal("larger nonce should decide")
	}
	a.Nonce, b.Nonce = 5, 5
	a.NodeID = [16]byte{2}
	b.NodeID = [16]byte{1}
	if !LocalDecides(a, b) {
		t.Fatal("larger node id should decide")
	}
	a.Release = Release{Major: 1, Minor: 1}
	b.Release = LocalRelease
	if !LocalDecides(a, b) {
		t.Fatal("higher protocol release should decide")
	}
	if LocalDecides(b, a) {
		t.Fatal("lower protocol release should defer")
	}
}

func TestEqualReleaseEitherRejectStands(t *testing.T) {
	table, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	local := base(1, 1)
	peer := base(2, 2)
	peer.SiteID = 2
	peer.Software = "v0.0.1"
	v := Decide(local, peer, table, []Deny{{Implementation: "octovpn", SoftwareVersion: "v0.0.1"}})
	if v.Accept || v.Code != msgcode.KnownBadBuild {
		t.Fatalf("local reject %+v", v)
	}
}
