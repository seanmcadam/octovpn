// SPDX-License-Identifier: GPL-2.0-only

// Package hello is the M8 version handshake decision procedure.
// Shapes are Identity, Verdict, Table, and Deny. The path state machine
// lives in internal/path.
package hello

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/wire"
)

// LocalRelease is the protocol release this implementation declares.
var LocalRelease = Release{Major: 1, Minor: 0, Patch: 0}

// Release is a protocol MAJOR.MINOR.PATCH triple.
type Release struct {
	Major, Minor, Patch uint16
}

func (r Release) String() string {
	return fmt.Sprintf("%d.%d.%d", r.Major, r.Minor, r.Patch)
}

func (r Release) less(o Release) bool {
	if r.Major != o.Major {
		return r.Major < o.Major
	}
	if r.Minor != o.Minor {
		return r.Minor < o.Minor
	}
	return r.Patch < o.Patch
}

// Cmp compares two protocol releases.
func (r Release) Cmp(o Release) int {
	if r.less(o) {
		return -1
	}
	if o.less(r) {
		return 1
	}
	return 0
}

// Identity is one side of a Hello exchange.
type Identity struct {
	WireVersion    uint8
	MinWireVersion uint8
	Release        Release
	SiteID         uint32
	Features       uint64
	NodeID         [16]byte
	Nonce          uint64
	Implementation string
	Software       string
}

// Verdict is the handshake result.
type Verdict struct {
	Accept         bool
	Defer          bool
	Code           msgcode.Code
	Number         uint16
	Reason         string
	Agreed         Release
	AgreedFeatures uint64
}

// FromHello copies Hello fields into an Identity.
func FromHello(h wire.Hello) Identity {
	return Identity{
		WireVersion:    h.WireVersion,
		MinWireVersion: h.MinWireVersion,
		Release:        Release{h.ProtocolMajor, h.ProtocolMinor, h.ProtocolPatch},
		SiteID:         h.SiteID,
		Features:       h.Features,
		NodeID:         h.NodeID,
		Nonce:          h.Nonce,
		Implementation: h.ImplementationID,
		Software:       h.SoftwareVersion,
	}
}

// LocalDecides reports whether local is the decision maker against peer.
func LocalDecides(local, peer Identity) bool {
	switch local.Release.Cmp(peer.Release) {
	case 1:
		return true
	case -1:
		return false
	}
	if local.Nonce != peer.Nonce {
		return local.Nonce > peer.Nonce
	}
	if c := bytes.Compare(local.NodeID[:], peer.NodeID[:]); c != 0 {
		return c > 0
	}
	return true
}

// Decide runs the section 7.3 checks in order.
func Decide(local, peer Identity, table Table, deny []Deny) Verdict {
	if v, ok := checkWire(local, peer); !ok {
		return v
	}
	if peer.SiteID == local.SiteID {
		return reject(msgcode.SiteIdLoop, "site id loop")
	}
	if table.denied(peer, deny) || table.denied(local, deny) {
		return reject(msgcode.KnownBadBuild, "deny list")
	}
	if v, ok := checkImplementation(peer, table); !ok {
		return v
	}
	if v, ok := checkImplementation(local, table); !ok {
		return v
	}
	if v, ok := checkReleases(local, peer, table); !ok {
		return v
	}
	if unknownRequired(peer.Features, local.Features) {
		return reject(msgcode.UnknownRequiredFeatureBit, "unknown required feature")
	}
	agreed := local.Release
	if peer.Release.less(local.Release) {
		agreed = peer.Release
	}
	return Verdict{
		Accept:         true,
		Agreed:         agreed,
		AgreedFeatures: local.Features & peer.Features & knownFeatures(agreed),
	}
}

// Adopt applies a decision-maker HelloAck on the lower end.
func Adopt(local Identity, ack wire.HelloAck) Verdict {
	if ack.Defer() {
		return Verdict{Defer: true}
	}
	if ack.Reject() {
		return Verdict{
			Code:   codeFromNumber(ack.RejectCode),
			Number: ack.RejectCode,
			Reason: ack.Reason,
		}
	}
	if ack.AgreedFeatures&^local.Features != 0 {
		return reject(msgcode.VerdictUnadvertisedFeature, "verdict selected unadvertised feature")
	}
	return Verdict{
		Accept:         true,
		Agreed:         Release{ack.AgreedMajor, ack.AgreedMinor, ack.AgreedPatch},
		AgreedFeatures: ack.AgreedFeatures,
	}
}

// Number is the four-digit catalog number carried in HelloAck.
func Number(code msgcode.Code) uint16 {
	s := string(code)
	if len(s) < 4 {
		return 0
	}
	n, err := strconv.Atoi(s[len(s)-4:])
	if err != nil {
		return 0
	}
	return uint16(n)
}

func checkWire(local, peer Identity) (Verdict, bool) {
	if !implementedWire(peer.WireVersion) || !implementedWire(local.WireVersion) {
		return reject(msgcode.WireVersionUnsupported, "wire version unsupported"), false
	}
	if local.WireVersion < peer.MinWireVersion || peer.WireVersion < local.MinWireVersion {
		return reject(msgcode.IncompatiblePeerVersion, "wire version below peer minimum"), false
	}
	return Verdict{}, true
}

func implementedWire(v uint8) bool { return v == wire.Version1 }

func checkImplementation(id Identity, table Table) (Verdict, bool) {
	row, ok := table.implementation(id)
	if !ok {
		return Verdict{}, true
	}
	want, ok := parseRelease(row.ImplementsProtocol)
	if !ok || want != id.Release {
		return reject(msgcode.IncompatiblePeerVersion, "implementation row protocol mismatch"), false
	}
	return Verdict{}, true
}

func checkReleases(local, peer Identity, table Table) (Verdict, bool) {
	localRow, localOK := table.release(local.Release)
	peerRow, peerOK := table.release(peer.Release)
	if !localOK || !peerOK {
		return reject(msgcode.IncompatibleProtocolRelease, "protocol release absent from table"), false
	}
	localMin, ok1 := parseRelease(localRow.MinCompatibleProtocol)
	peerMin, ok2 := parseRelease(peerRow.MinCompatibleProtocol)
	if !ok1 || !ok2 || local.Release.less(peerMin) || peer.Release.less(localMin) {
		return reject(msgcode.IncompatibleProtocolRelease, "protocol release below minimum"), false
	}
	if localRow.WireVersion != 0 && peer.WireVersion < localRow.WireVersion && !implementedWire(peer.WireVersion) {
		return reject(msgcode.IncompatiblePeerVersion, "wire minima fail"), false
	}
	return Verdict{}, true
}

func unknownRequired(peer, local uint64) bool {
	required := peer & 0xff
	return required&^local != 0
}

func knownFeatures(Release) uint64 {
	// draft.15 defines no feature bits.
	return 0
}

func reject(code msgcode.Code, reason string) Verdict {
	return Verdict{Code: code, Number: Number(code), Reason: reason}
}

func codeFromNumber(n uint16) msgcode.Code {
	for _, e := range msgcode.All() {
		if Number(e.Code) == n {
			return e.Code
		}
	}
	return msgcode.IncompatiblePeerVersion
}
