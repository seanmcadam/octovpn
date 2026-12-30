// SPDX-License-Identifier: GPL-2.0-only

package wire

import (
	"errors"
	"testing"
)

func TestPacketIDZeroRejected(t *testing.T) {
	src := Frame{
		Header: Header{Version: Version1, Type: TypeData, Session: 1, PathID: 1, PacketID: 0},
		Data:   []byte{0x45},
	}
	buf := make([]byte, MaxFrameSize)
	if _, err := Encode(buf, &src); err == nil {
		t.Fatal("encode accepted Packet ID 0")
	}

	raw := []byte{
		0x01, 0x01, 0x00, 0x00, 0x00, 0x01, 0x00, 0x20,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x0f, 0x42, 0x40,
		0xa1, 0xb2, 0xc3, 0xd4, 0x00, 0x04, 0x00, 0x00,
		0xde, 0xad, 0xbe, 0xef,
	}
	var dst Frame
	err := Decode(&dst, raw)
	var we *Error
	if !errors.As(err, &we) || we.Code != "OVPN-W3001" {
		t.Fatalf("decode = %v", err)
	}
}
