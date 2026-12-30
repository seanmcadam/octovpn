// SPDX-License-Identifier: GPL-2.0-only

package wire

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestEncodeDecodeRoundTripProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 200; i++ {
		session := rng.Uint32()
		if session == 0 {
			session = 1
		}
		payload := make([]byte, rng.Intn(64))
		rng.Read(payload)
		src := Frame{
			Header: Header{
				Version:   Version1,
				Type:      TypeData,
				PathID:    uint16(rng.Uint32()),
				PacketID:  rng.Uint64() | 1,
				Timestamp: rng.Uint64(),
				Session:   session,
			},
			Data: payload,
		}
		if rng.Intn(2) == 0 {
			src.Flags = FlagRedundantCopy
		}
		buf := make([]byte, MaxFrameSize)
		n, err := Encode(buf, &src)
		if err != nil {
			t.Fatal(err)
		}
		var dst Frame
		if err := Decode(&dst, buf[:n]); err != nil {
			t.Fatal(err)
		}
		if dst.PacketID != src.PacketID || dst.Session != src.Session || dst.PathID != src.PathID {
			t.Fatalf("header mismatch on iter %d", i)
		}
		if !bytes.Equal(dst.Data, payload) {
			t.Fatalf("payload mismatch on iter %d", i)
		}
		if dst.Flags.RedundantCopy() != src.Flags.RedundantCopy() {
			t.Fatalf("bit 2 mismatch on iter %d", i)
		}
		out := make([]byte, MaxFrameSize)
		m, err := Encode(out, &dst)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out[:m], buf[:n]) {
			t.Fatalf("bytes differ on iter %d", i)
		}
	}
}

func TestTypedRoundTripEachFrame(t *testing.T) {
	cases := []Frame{
		{Header: Header{Version: 1, Type: TypePing, Session: 1, PathID: 1}, Ping: Ping{Sequence: 9}},
		{Header: Header{Version: 1, Type: TypePong, Session: 1, PathID: 1}, Ping: Ping{Sequence: 9}},
		{Header: Header{Version: 1, Type: TypeClose, Session: 1, PathID: 1}, Close: Close{Code: 7001}},
		{Header: Header{Version: 1, Type: TypeLoopProbe, Session: 1, PathID: 1}, Loop: Loop{GeneratorSequence: 3, SendTimestamp: 4}},
		{Header: Header{Version: 1, Type: TypeLoopReply, Session: 1, PathID: 1}, Loop: Loop{GeneratorSequence: 3, SendTimestamp: 4}},
		{Header: Header{Version: 1, Type: TypeMTUProbe, Session: 1, PathID: 1}, MTUProbe: MTUProbe{Sequence: 1, ProbedSize: 40, Padding: make([]byte, 8)}},
		{Header: Header{Version: 1, Type: TypeMTUProbeAck, Session: 1, PathID: 1}, MTUProbe: MTUProbe{Sequence: 1, ProbedSize: 40, Padding: make([]byte, 8)}},
		{
			Header: Header{Version: 1, Type: TypeHello, Session: 1, PathID: 1},
			Hello:  Hello{WireVersion: 1, MinWireVersion: 1, ProtocolMajor: 1, SiteID: 1, NodeID: [16]byte{1}, ImplementationID: "octovpn", SoftwareVersion: "v0.1.0"},
		},
		{
			Header: Header{Version: 1, Type: TypeHelloAck, Session: 1, PathID: 1},
			HelloAck: HelloAck{
				WireVersion: 1, MinWireVersion: 1, Flags: HelloAckFlagVerdict,
				ProtocolMajor: 1, AgreedMajor: 1, SiteID: 1, NodeID: [16]byte{2}, ImplementationID: "octorsvpn", SoftwareVersion: "v0.1.0",
			},
		},
	}
	for _, src := range cases {
		src := src
		t.Run(src.Type.Name(), func(t *testing.T) {
			buf := make([]byte, MaxFrameSize)
			n, err := Encode(buf, &src)
			if err != nil {
				t.Fatal(err)
			}
			var dst Frame
			if err := Decode(&dst, buf[:n]); err != nil {
				t.Fatal(err)
			}
			out := make([]byte, MaxFrameSize)
			m, err := Encode(out, &dst)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out[:m], buf[:n]) {
				t.Fatalf("round-trip mismatch")
			}
		})
	}
}

func TestFragmentTypedRoundTrip(t *testing.T) {
	value := make([]byte, 8)
	frag := Fragment{Offset: 0, OriginalLength: 8, Bytes: []byte{1, 2, 3, 4, 5, 6, 7, 8}}
	if err := EncodeFragmentValue(value, frag); err != nil {
		t.Fatal(err)
	}
	src := Frame{
		Header: Header{Version: 1, Type: TypeFragment, Session: 1, PathID: 1, PacketID: 1, Flags: FlagExtensionPresent},
		Extensions: []TLV{{
			Type:   ExtFragment,
			Flags:  tlvFlagCritical,
			Length: 8,
			Value:  value,
		}},
		Fragment: frag,
	}
	buf := make([]byte, MaxFrameSize)
	n, err := Encode(buf, &src)
	if err != nil {
		t.Fatal(err)
	}
	var dst Frame
	if err := Decode(&dst, buf[:n]); err != nil {
		t.Fatal(err)
	}
	if dst.HeaderLen != 44 {
		t.Fatalf("header length %d", dst.HeaderLen)
	}
	if !bytes.Equal(dst.Fragment.Bytes, frag.Bytes) {
		t.Fatal("fragment bytes")
	}
}
