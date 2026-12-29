// SPDX-License-Identifier: GPL-2.0-only

package wire

import (
	"encoding/binary"
	"errors"
	"testing"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func pingFrame() []byte {
	buf := make([]byte, 40)
	h := Header{
		Version:    Version1,
		Type:       TypePing,
		PathID:     1,
		HeaderLen:  HeaderSize,
		Timestamp:  1000000,
		Session:    2712847316,
		PayloadLen: 8,
	}
	if err := EncodeHeader(buf, h); err != nil {
		panic(err)
	}
	if err := EncodePing(buf[HeaderSize:], Ping{Sequence: 1}); err != nil {
		panic(err)
	}
	return buf
}

func helloFrame() []byte {
	h := Hello{
		WireVersion:      1,
		MinWireVersion:   1,
		ProtocolMajor:    1,
		SiteID:           1,
		NodeID:           [16]byte{1},
		ImplementationID: "octovpn",
		SoftwareVersion:  "v0.1.0",
	}
	payload := make([]byte, 64)
	n, err := EncodeHello(payload, h)
	if err != nil {
		panic(err)
	}
	buf := make([]byte, HeaderSize+n)
	hdr := Header{
		Version:    Version1,
		Type:       TypeHello,
		PathID:     1,
		HeaderLen:  HeaderSize,
		Session:    1,
		PayloadLen: uint16(n),
	}
	if err := EncodeHeader(buf, hdr); err != nil {
		panic(err)
	}
	copy(buf[HeaderSize:], payload[:n])
	return buf
}

func helloAckAccept() []byte {
	h := HelloAck{
		WireVersion:      1,
		MinWireVersion:   1,
		Flags:            HelloAckFlagVerdict,
		ProtocolMajor:    1,
		AgreedMajor:      1,
		SiteID:           1,
		NodeID:           [16]byte{2},
		ImplementationID: "octorsvpn",
		SoftwareVersion:  "v0.1.0",
	}
	payload := make([]byte, 96)
	n, err := EncodeHelloAck(payload, h)
	if err != nil {
		panic(err)
	}
	buf := make([]byte, HeaderSize+n)
	hdr := Header{
		Version:    Version1,
		Type:       TypeHelloAck,
		PathID:     1,
		HeaderLen:  HeaderSize,
		Session:    1,
		PayloadLen: uint16(n),
	}
	if err := EncodeHeader(buf, hdr); err != nil {
		panic(err)
	}
	copy(buf[HeaderSize:], payload[:n])
	return buf
}

func TestReceiverRules(t *testing.T) {
	cases := []struct {
		name string
		mut  func([]byte) []byte
		code msgcode.Code
	}{
		{
			name: "truncated",
			mut:  func(b []byte) []byte { return b[:16] },
			code: msgcode.MalformedFrameDropped,
		},
		{
			name: "length mismatch",
			mut: func(b []byte) []byte {
				return append(b, 0)
			},
			code: msgcode.MalformedFrameDropped,
		},
		{
			name: "header length less than 32",
			mut: func(b []byte) []byte {
				binary.BigEndian.PutUint16(b[6:8], 31)
				return b
			},
			code: msgcode.MalformedFrameDropped,
		},
		{
			name: "flags bit 0 set header length 32",
			mut: func(b []byte) []byte {
				binary.BigEndian.PutUint16(b[2:4], 1)
				return b
			},
			code: msgcode.MalformedFrameDropped,
		},
		{
			name: "session zero",
			mut: func(b []byte) []byte {
				binary.BigEndian.PutUint32(b[24:28], 0)
				return b
			},
			code: msgcode.MalformedFrameDropped,
		},
		{
			name: "version not 1",
			mut: func(b []byte) []byte {
				b[0] = 2
				return b
			},
			code: msgcode.MalformedFrameDropped,
		},
		{
			name: "nonzero auth ext",
			mut: func(b []byte) []byte {
				binary.BigEndian.PutUint16(b[30:32], 1)
				return b
			},
			code: msgcode.UnsupportedAuthExtScheme,
		},
		{
			name: "unknown type",
			mut: func(b []byte) []byte {
				b[1] = 99
				return b
			},
			code: msgcode.UnknownFrameTypeDropped,
		},
		{
			name: "reserved type 7",
			mut: func(b []byte) []byte {
				b[1] = byte(TypeAuthHandshake)
				return b
			},
			code: msgcode.UnknownFrameTypeDropped,
		},
		{
			name: "reserved type 8",
			mut: func(b []byte) []byte {
				b[1] = byte(TypeRouteAdv)
				return b
			},
			code: msgcode.UnknownFrameTypeDropped,
		},
		{
			name: "ping payload length",
			mut: func(b []byte) []byte {
				binary.BigEndian.PutUint16(b[28:30], 7)
				return b[:39]
			},
			code: msgcode.MalformedFrameDropped,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var dst Frame
			err := Decode(&dst, tc.mut(pingFrame()))
			if err == nil {
				t.Fatal("expected error")
			}
			var we *Error
			if !errors.As(err, &we) {
				t.Fatalf("got %T %v", err, err)
			}
			if we.Code != tc.code {
				t.Fatalf("code %s want %s", we.Code, tc.code)
			}
		})
	}
}

func TestFlagsBit0ClearHeaderLengthGreaterThan32(t *testing.T) {
	b := pingFrame()
	b = append(b[:HeaderSize], append([]byte{0, 0, 0, 0}, b[HeaderSize:]...)...)
	binary.BigEndian.PutUint16(b[6:8], 36)
	var dst Frame
	err := Decode(&dst, b)
	assertCode(t, err, msgcode.MalformedFrameDropped)
}

func TestHelloVersionNot1Accepted(t *testing.T) {
	h := Hello{
		WireVersion: 2, MinWireVersion: 1, ProtocolMajor: 1, SiteID: 1,
		NodeID: [16]byte{1}, ImplementationID: "octovpn", SoftwareVersion: "v0.1.0",
	}
	payload := make([]byte, 64)
	n, err := EncodeHello(payload, h)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, HeaderSize+n)
	hdr := Header{Version: 2, Type: TypeHello, PathID: 1, HeaderLen: HeaderSize, Session: 1, PayloadLen: uint16(n)}
	if err := EncodeHeader(buf, hdr); err != nil {
		t.Fatal(err)
	}
	copy(buf[HeaderSize:], payload[:n])
	var dst Frame
	if err := Decode(&dst, buf); err != nil {
		t.Fatal(err)
	}
	if dst.Version != 2 || dst.Type != TypeHello || dst.Hello.WireVersion != 2 {
		t.Fatalf("version %d type %d wire %d", dst.Version, dst.Type, dst.Hello.WireVersion)
	}
}

func TestHelloHeaderPayloadVersionMismatch(t *testing.T) {
	b := helloFrame()
	b[0] = 2
	var dst Frame
	assertCode(t, Decode(&dst, b), msgcode.MalformedFrameDropped)
}

func TestReservedIgnoredAndReported(t *testing.T) {
	b := pingFrame()
	binary.BigEndian.PutUint16(b[2:4], 8)
	binary.BigEndian.PutUint32(b[HeaderSize+4:], 1)
	var dst Frame
	if err := Decode(&dst, b); err != nil {
		t.Fatal(err)
	}
	if !dst.Flags.ReservedNonzero() {
		t.Fatal("expected reserved header flags")
	}
	if !dst.ReservedPayloadNonzero() {
		t.Fatal("expected reserved payload")
	}
	if dst.Ping.Reserved != 1 {
		t.Fatalf("reserved = %d", dst.Ping.Reserved)
	}
}

func TestRedundantCopyExposedOnly(t *testing.T) {
	payload := []byte{0xde, 0xad, 0xbe, 0xef}
	buf := make([]byte, HeaderSize+len(payload))
	h := Header{
		Version:    Version1,
		Type:       TypeData,
		Flags:      FlagRedundantCopy,
		PathID:     1,
		HeaderLen:  HeaderSize,
		PacketID:   1,
		Session:    1,
		PayloadLen: uint16(len(payload)),
	}
	if err := EncodeHeader(buf, h); err != nil {
		t.Fatal(err)
	}
	copy(buf[HeaderSize:], payload)
	var dst Frame
	if err := Decode(&dst, buf); err != nil {
		t.Fatal(err)
	}
	if !dst.Flags.RedundantCopy() {
		t.Fatal("bit 2 not exposed")
	}
}

func TestHelloBoundsAndUTF8(t *testing.T) {
	b := helloFrame()
	b[HeaderSize+3] = 33
	var dst Frame
	assertCode(t, Decode(&dst, b), msgcode.MalformedFrameDropped)

	b = helloFrame()
	b[HeaderSize+4] = 65
	assertCode(t, Decode(&dst, b), msgcode.MalformedFrameDropped)

	b = helloFrame()
	b[HeaderSize+48] = 0xff
	assertCode(t, Decode(&dst, b), msgcode.MalformedFrameDropped)
}

func TestHelloReservedFlagsReported(t *testing.T) {
	b := helloFrame()
	b[HeaderSize+2] = 1
	var dst Frame
	if err := Decode(&dst, b); err != nil {
		t.Fatal(err)
	}
	if !dst.ReservedPayloadNonzero() {
		t.Fatal("expected hello_flags")
	}
}

func TestHelloAckFlagConsistency(t *testing.T) {
	cases := []struct {
		name string
		mut  func([]byte)
	}{
		{"reject without verdict", func(b []byte) { b[HeaderSize+2] = HelloAckFlagReject }},
		{"defer with verdict", func(b []byte) { b[HeaderSize+2] = HelloAckFlagDefer | HelloAckFlagVerdict }},
		{"accept with reject code", func(b []byte) { binary.BigEndian.PutUint16(b[HeaderSize+18:], 7003) }},
		{"missing verdict and defer", func(b []byte) { b[HeaderSize+2] = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := helloAckAccept()
			tc.mut(b)
			var dst Frame
			assertCode(t, Decode(&dst, b), msgcode.MalformedFrameDropped)
		})
	}
}

func TestHelloAckReservedFlagBits(t *testing.T) {
	b := helloAckAccept()
	b[HeaderSize+2] |= 1 << 3
	var dst Frame
	if err := Decode(&dst, b); err != nil {
		t.Fatal(err)
	}
	if !dst.ReservedPayloadNonzero() {
		t.Fatal("expected helloack_flags")
	}
	if !dst.HelloAck.VerdictPresent() {
		t.Fatal("verdict lost")
	}
}

func TestUnknownCriticalTLV(t *testing.T) {
	b := pingFrame()
	ext := []byte{200, 1, 0, 0}
	frame := make([]byte, 0, len(b)+len(ext))
	frame = append(frame, b[:HeaderSize]...)
	frame = append(frame, ext...)
	frame = append(frame, b[HeaderSize:]...)
	binary.BigEndian.PutUint16(frame[2:4], 1)
	binary.BigEndian.PutUint16(frame[6:8], 36)
	var dst Frame
	assertCode(t, Decode(&dst, frame), msgcode.UnknownCriticalExtension)
}

func TestUnknownNoncriticalTLVSkipped(t *testing.T) {
	b := pingFrame()
	ext := []byte{200, 0, 0, 0}
	frame := make([]byte, 0, len(b)+len(ext))
	frame = append(frame, b[:HeaderSize]...)
	frame = append(frame, ext...)
	frame = append(frame, b[HeaderSize:]...)
	binary.BigEndian.PutUint16(frame[2:4], 1)
	binary.BigEndian.PutUint16(frame[6:8], 36)
	var dst Frame
	if err := Decode(&dst, frame); err != nil {
		t.Fatal(err)
	}
	if len(dst.Extensions) != 1 || dst.Extensions[0].Type != 200 {
		t.Fatalf("extensions %#v", dst.Extensions)
	}
}

func TestTCPFraming(t *testing.T) {
	frame := pingFrame()
	out, err := AppendTCPFrame(nil, frame)
	if err != nil {
		t.Fatal(err)
	}
	n, err := DecodeTCPPrefix(out)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(frame) {
		t.Fatalf("length %d want %d", n, len(frame))
	}
	if n == len(out) {
		t.Fatal("prefix counted itself")
	}
	tooBig := make([]byte, MaxFrameSize+1)
	if _, err := AppendTCPFrame(nil, tooBig); err == nil {
		t.Fatal("expected sender reject over 65535")
	}
}

func TestMetricsNames(t *testing.T) {
	r := metrics.New()
	if err := RegisterMetrics(r); err != nil {
		t.Fatal(err)
	}
	var dst Frame
	err := Decode(&dst, pingFrame()[:10])
	if recErr := RecordDecode(r, &dst, err); recErr != nil {
		t.Fatal(recErr)
	}
	b := pingFrame()
	b[1] = 99
	err = Decode(&dst, b)
	if recErr := RecordDecode(r, &dst, err); recErr != nil {
		t.Fatal(recErr)
	}
	b = pingFrame()
	binary.BigEndian.PutUint16(b[2:4], 8)
	if err := Decode(&dst, b); err != nil {
		t.Fatal(err)
	}
	if recErr := RecordDecode(r, &dst, nil); recErr != nil {
		t.Fatal(recErr)
	}
	snap := r.Snapshot()
	got := map[string]float64{}
	for _, s := range snap.Series {
		key := s.Name
		if reason := s.Labels["reason"]; reason != "" {
			key += "{reason=" + reason + "}"
		}
		if field := s.Labels["field"]; field != "" {
			key += "{field=" + field + "}"
		}
		if typ := s.Labels["type"]; typ != "" {
			key += "{type=" + typ + "}"
		}
		got[key] = s.Value
	}
	if got[MetricDecodeErrors+"{reason=OVPN-W3001}"] != 1 {
		t.Fatalf("W3001 count %v", got[MetricDecodeErrors+"{reason=OVPN-W3001}"])
	}
	if got[MetricDecodeErrorsDeprecated+"{reason=OVPN-W3001}"] != 1 {
		t.Fatalf("deprecated W3001 count %v", got[MetricDecodeErrorsDeprecated+"{reason=OVPN-W3001}"])
	}
	if got[MetricDecodeErrors+"{reason=OVPN-W3002}"] != 1 {
		t.Fatalf("W3002 count %v", got[MetricDecodeErrors+"{reason=OVPN-W3002}"])
	}
	if got[MetricUnknownType+"{type=99}"] != 1 {
		t.Fatalf("unknown type 99 count %v", got[MetricUnknownType+"{type=99}"])
	}
	if got[MetricReservedNonzero+"{field=header_flags}"] != 1 {
		t.Fatalf("header_flags count %v", got[MetricReservedNonzero+"{field=header_flags}"])
	}
}

func assertCode(t *testing.T, err error, code msgcode.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s", code)
	}
	var we *Error
	if !errors.As(err, &we) {
		t.Fatalf("got %T %v", err, err)
	}
	if we.Code != code {
		t.Fatalf("code %s want %s (%v)", we.Code, code, err)
	}
}
