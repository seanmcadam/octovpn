// SPDX-License-Identifier: GPL-2.0-only

package wire

import (
	"encoding/binary"
	"strings"
	"unicode/utf8"
)

// DecodePing parses an 8-byte Ping or Pong payload.
func DecodePing(dst *Ping, payload []byte) error {
	if dst == nil {
		return malformed("nil ping")
	}
	if len(payload) != 8 {
		return malformed("ping payload length is not 8")
	}
	dst.Sequence = binary.BigEndian.Uint32(payload[0:4])
	dst.Reserved = binary.BigEndian.Uint32(payload[4:8])
	return nil
}

// EncodePing writes p into dst. dst must be at least 8 bytes.
func EncodePing(dst []byte, p Ping) error {
	if len(dst) < 8 {
		return malformed("ping buffer too small")
	}
	binary.BigEndian.PutUint32(dst[0:4], p.Sequence)
	binary.BigEndian.PutUint32(dst[4:8], p.Reserved)
	return nil
}

// DecodeClose parses a 4-byte Close payload.
func DecodeClose(dst *Close, payload []byte) error {
	if dst == nil {
		return malformed("nil close")
	}
	if len(payload) != 4 {
		return malformed("close payload length is not 4")
	}
	dst.Code = binary.BigEndian.Uint16(payload[0:2])
	dst.Reserved = binary.BigEndian.Uint16(payload[2:4])
	return nil
}

// EncodeClose writes c into dst. dst must be at least 4 bytes.
func EncodeClose(dst []byte, c Close) error {
	if len(dst) < 4 {
		return malformed("close buffer too small")
	}
	binary.BigEndian.PutUint16(dst[0:2], c.Code)
	binary.BigEndian.PutUint16(dst[2:4], c.Reserved)
	return nil
}

// DecodeMTUProbe parses an MTUProbe or MTUProbeAck payload.
func DecodeMTUProbe(dst *MTUProbe, payload []byte) error {
	if dst == nil {
		return malformed("nil mtu probe")
	}
	if len(payload) < 8 {
		return malformed("mtu probe payload shorter than 8")
	}
	dst.Sequence = binary.BigEndian.Uint32(payload[0:4])
	dst.Direction = payload[4]
	dst.Reserved = payload[5]
	dst.ProbedSize = binary.BigEndian.Uint16(payload[6:8])
	dst.Padding = payload[8:]
	return nil
}

// EncodeMTUProbe writes p into dst. dst must hold 8 bytes plus padding.
func EncodeMTUProbe(dst []byte, p MTUProbe) error {
	need := 8 + len(p.Padding)
	if len(dst) < need {
		return malformed("mtu probe buffer too small")
	}
	binary.BigEndian.PutUint32(dst[0:4], p.Sequence)
	dst[4] = p.Direction
	dst[5] = p.Reserved
	binary.BigEndian.PutUint16(dst[6:8], p.ProbedSize)
	copy(dst[8:need], p.Padding)
	return nil
}

// DecodeLoop parses a 16-byte LoopProbe or LoopReply payload.
func DecodeLoop(dst *Loop, payload []byte) error {
	if dst == nil {
		return malformed("nil loop payload")
	}
	if len(payload) != 16 {
		return malformed("loop payload length is not 16")
	}
	dst.GeneratorSequence = binary.BigEndian.Uint64(payload[0:8])
	dst.SendTimestamp = binary.BigEndian.Uint64(payload[8:16])
	return nil
}

// EncodeLoop writes p into dst. dst must be at least 16 bytes.
func EncodeLoop(dst []byte, p Loop) error {
	if len(dst) < 16 {
		return malformed("loop buffer too small")
	}
	binary.BigEndian.PutUint64(dst[0:8], p.GeneratorSequence)
	binary.BigEndian.PutUint64(dst[8:16], p.SendTimestamp)
	return nil
}

// DecodeFragmentValue parses the 8-byte fragment extension value.
func DecodeFragmentValue(dst *Fragment, value []byte) error {
	if dst == nil {
		return malformed("nil fragment")
	}
	if len(value) != fragValueSize {
		return malformed("fragment extension length is not 8")
	}
	dst.Offset = binary.BigEndian.Uint16(value[0:2])
	dst.OriginalLength = binary.BigEndian.Uint16(value[2:4])
	dst.Flags = value[4]
	dst.Reserved = value[5]
	dst.Reserved2 = binary.BigEndian.Uint16(value[6:8])
	return nil
}

// EncodeFragmentValue writes the 8-byte fragment extension value.
func EncodeFragmentValue(dst []byte, f Fragment) error {
	if len(dst) < fragValueSize {
		return malformed("fragment value buffer too small")
	}
	binary.BigEndian.PutUint16(dst[0:2], f.Offset)
	binary.BigEndian.PutUint16(dst[2:4], f.OriginalLength)
	dst[4] = f.Flags
	dst[5] = f.Reserved
	binary.BigEndian.PutUint16(dst[6:8], f.Reserved2)
	return nil
}

// DecodeHello parses a Hello payload. Version on the common header may
// differ from 1; Hello is still parsed so the caller can report the mismatch.
func DecodeHello(dst *Hello, payload []byte) error {
	if dst == nil {
		return malformed("nil hello")
	}
	if len(payload) < helloFixed {
		return malformed("hello payload shorter than 48")
	}
	iLen := int(payload[3])
	sLen := int(payload[4])
	if iLen < 1 || iLen > maxHelloID {
		return malformed("implementation id length exceeds draft bound")
	}
	if sLen < 1 || sLen > maxHelloVersion {
		return malformed("software version length exceeds draft bound")
	}
	if len(payload) != helloFixed+iLen+sLen {
		return malformed("hello payload length does not match 48+I+S")
	}
	id := payload[helloFixed : helloFixed+iLen]
	sw := payload[helloFixed+iLen:]
	if !utf8.Valid(id) || !utf8.Valid(sw) {
		return malformed("hello string is not valid UTF-8")
	}
	dst.WireVersion = payload[0]
	dst.MinWireVersion = payload[1]
	dst.Flags = payload[2]
	dst.Reserved = payload[5]
	dst.ProtocolMajor = binary.BigEndian.Uint16(payload[6:8])
	dst.ProtocolMinor = binary.BigEndian.Uint16(payload[8:10])
	dst.ProtocolPatch = binary.BigEndian.Uint16(payload[10:12])
	dst.SiteID = binary.BigEndian.Uint32(payload[12:16])
	dst.Features = binary.BigEndian.Uint64(payload[16:24])
	copy(dst.NodeID[:], payload[24:40])
	dst.Nonce = binary.BigEndian.Uint64(payload[40:48])
	dst.ImplementationID = string(id)
	dst.SoftwareVersion = string(sw)
	return checkHelloIdentity(dst.SiteID, dst.NodeID, dst.SoftwareVersion)
}

// EncodeHello writes h into dst and returns the payload length.
func EncodeHello(dst []byte, h Hello) (int, error) {
	iLen := len(h.ImplementationID)
	sLen := len(h.SoftwareVersion)
	if iLen < 1 || iLen > maxHelloID {
		return 0, malformed("implementation id length exceeds draft bound")
	}
	if sLen < 1 || sLen > maxHelloVersion {
		return 0, malformed("software version length exceeds draft bound")
	}
	if !utf8.ValidString(h.ImplementationID) || !utf8.ValidString(h.SoftwareVersion) {
		return 0, malformed("hello string is not valid UTF-8")
	}
	if err := checkHelloIdentity(h.SiteID, h.NodeID, h.SoftwareVersion); err != nil {
		return 0, err
	}
	n := helloFixed + iLen + sLen
	if len(dst) < n {
		return 0, malformed("hello buffer too small")
	}
	dst[0] = h.WireVersion
	dst[1] = h.MinWireVersion
	dst[2] = h.Flags
	dst[3] = byte(iLen)
	dst[4] = byte(sLen)
	dst[5] = h.Reserved
	binary.BigEndian.PutUint16(dst[6:8], h.ProtocolMajor)
	binary.BigEndian.PutUint16(dst[8:10], h.ProtocolMinor)
	binary.BigEndian.PutUint16(dst[10:12], h.ProtocolPatch)
	binary.BigEndian.PutUint32(dst[12:16], h.SiteID)
	binary.BigEndian.PutUint64(dst[16:24], h.Features)
	copy(dst[24:40], h.NodeID[:])
	binary.BigEndian.PutUint64(dst[40:48], h.Nonce)
	copy(dst[48:48+iLen], h.ImplementationID)
	copy(dst[48+iLen:n], h.SoftwareVersion)
	return n, nil
}

// DecodeHelloAck parses a HelloAck payload and checks the draft flag rules.
func DecodeHelloAck(dst *HelloAck, payload []byte) error {
	if dst == nil {
		return malformed("nil helloack")
	}
	if len(payload) < helloAckFixed {
		return malformed("helloack payload shorter than 64")
	}
	iLen := int(payload[3])
	sLen := int(payload[4])
	rLen := int(payload[5])
	if iLen < 1 || iLen > maxHelloID {
		return malformed("implementation id length exceeds draft bound")
	}
	if sLen < 1 || sLen > maxHelloVersion {
		return malformed("software version length exceeds draft bound")
	}
	if rLen > maxHelloReason {
		return malformed("reject reason length exceeds draft bound")
	}
	if len(payload) != helloAckFixed+iLen+sLen+rLen {
		return malformed("helloack payload length does not match 64+I+S+R")
	}
	id := payload[helloAckFixed : helloAckFixed+iLen]
	sw := payload[helloAckFixed+iLen : helloAckFixed+iLen+sLen]
	reason := payload[helloAckFixed+iLen+sLen:]
	if !utf8.Valid(id) || !utf8.Valid(sw) || !utf8.Valid(reason) {
		return malformed("helloack string is not valid UTF-8")
	}
	dst.WireVersion = payload[0]
	dst.MinWireVersion = payload[1]
	dst.Flags = payload[2]
	dst.ProtocolMajor = binary.BigEndian.Uint16(payload[6:8])
	dst.ProtocolMinor = binary.BigEndian.Uint16(payload[8:10])
	dst.ProtocolPatch = binary.BigEndian.Uint16(payload[10:12])
	dst.AgreedMajor = binary.BigEndian.Uint16(payload[12:14])
	dst.AgreedMinor = binary.BigEndian.Uint16(payload[14:16])
	dst.AgreedPatch = binary.BigEndian.Uint16(payload[16:18])
	dst.RejectCode = binary.BigEndian.Uint16(payload[18:20])
	dst.SiteID = binary.BigEndian.Uint32(payload[20:24])
	dst.Features = binary.BigEndian.Uint64(payload[24:32])
	dst.AgreedFeatures = binary.BigEndian.Uint64(payload[32:40])
	copy(dst.NodeID[:], payload[40:56])
	dst.Nonce = binary.BigEndian.Uint64(payload[56:64])
	dst.ImplementationID = string(id)
	dst.SoftwareVersion = string(sw)
	dst.Reason = string(reason)
	if err := checkHelloIdentity(dst.SiteID, dst.NodeID, dst.SoftwareVersion); err != nil {
		return err
	}
	return checkHelloAckFlags(*dst, rLen)
}

func checkHelloAckFlags(h HelloAck, rLen int) error {
	reject := h.Reject()
	verdict := h.VerdictPresent()
	deferFlag := h.Defer()
	agreedZero := h.AgreedMajor == 0 && h.AgreedMinor == 0 && h.AgreedPatch == 0 && h.AgreedFeatures == 0
	if reject && !verdict {
		return malformed("helloack reject without verdict present")
	}
	if deferFlag {
		if verdict || reject {
			return malformed("helloack defer with verdict or reject")
		}
		if !agreedZero || h.RejectCode != 0 || rLen != 0 {
			return malformed("helloack defer with agreed fields, reject code, or reason")
		}
		return nil
	}
	if !verdict {
		return malformed("helloack missing verdict present and defer")
	}
	if reject {
		if !agreedZero {
			return malformed("helloack reject with agreed fields set")
		}
		if h.RejectCode == 0 {
			return malformed("helloack reject without catalog code")
		}
		return nil
	}
	if h.RejectCode != 0 || rLen != 0 {
		return malformed("helloack accept with reject code or reason")
	}
	return nil
}

// EncodeHelloAck writes h into dst and returns the payload length.
func EncodeHelloAck(dst []byte, h HelloAck) (int, error) {
	iLen := len(h.ImplementationID)
	sLen := len(h.SoftwareVersion)
	rLen := len(h.Reason)
	if iLen < 1 || iLen > maxHelloID {
		return 0, malformed("implementation id length exceeds draft bound")
	}
	if sLen < 1 || sLen > maxHelloVersion {
		return 0, malformed("software version length exceeds draft bound")
	}
	if rLen > maxHelloReason {
		return 0, malformed("reject reason length exceeds draft bound")
	}
	if !utf8.ValidString(h.ImplementationID) || !utf8.ValidString(h.SoftwareVersion) || !utf8.ValidString(h.Reason) {
		return 0, malformed("helloack string is not valid UTF-8")
	}
	if err := checkHelloIdentity(h.SiteID, h.NodeID, h.SoftwareVersion); err != nil {
		return 0, err
	}
	n := helloAckFixed + iLen + sLen + rLen
	if len(dst) < n {
		return 0, malformed("helloack buffer too small")
	}
	dst[0] = h.WireVersion
	dst[1] = h.MinWireVersion
	dst[2] = h.Flags
	dst[3] = byte(iLen)
	dst[4] = byte(sLen)
	dst[5] = byte(rLen)
	binary.BigEndian.PutUint16(dst[6:8], h.ProtocolMajor)
	binary.BigEndian.PutUint16(dst[8:10], h.ProtocolMinor)
	binary.BigEndian.PutUint16(dst[10:12], h.ProtocolPatch)
	binary.BigEndian.PutUint16(dst[12:14], h.AgreedMajor)
	binary.BigEndian.PutUint16(dst[14:16], h.AgreedMinor)
	binary.BigEndian.PutUint16(dst[16:18], h.AgreedPatch)
	binary.BigEndian.PutUint16(dst[18:20], h.RejectCode)
	binary.BigEndian.PutUint32(dst[20:24], h.SiteID)
	binary.BigEndian.PutUint64(dst[24:32], h.Features)
	binary.BigEndian.PutUint64(dst[32:40], h.AgreedFeatures)
	copy(dst[40:56], h.NodeID[:])
	binary.BigEndian.PutUint64(dst[56:64], h.Nonce)
	copy(dst[64:64+iLen], h.ImplementationID)
	copy(dst[64+iLen:64+iLen+sLen], h.SoftwareVersion)
	copy(dst[64+iLen+sLen:n], h.Reason)
	return n, nil
}

func checkHelloIdentity(siteID uint32, nodeID [16]byte, software string) error {
	if siteID == 0 {
		return malformed("site id 0")
	}
	if nodeID == [16]byte{} {
		return malformed("Node ID all zero")
	}
	if strings.Contains(software, "+") {
		return malformed("software version contains build metadata")
	}
	return nil
}

// StripSoftwareVersion removes build metadata from v, keeping any
// pre-release suffix before '+'.
func StripSoftwareVersion(v string) string {
	if i := strings.IndexByte(v, '+'); i >= 0 {
		return v[:i]
	}
	return v
}

func paddingNonzero(p []byte) bool {
	for _, b := range p {
		if b != 0 {
			return true
		}
	}
	return false
}
