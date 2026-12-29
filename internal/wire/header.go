// SPDX-License-Identifier: GPL-2.0-only

package wire

import "encoding/binary"

// DecodeHeader parses the 32-byte common header from b. It does not
// inspect the rest of the frame.
func DecodeHeader(dst *Header, b []byte) error {
	if dst == nil {
		return malformed("nil header")
	}
	if len(b) < HeaderSize {
		return malformed("truncated frame")
	}
	dst.Version = b[0]
	dst.Type = FrameType(b[1])
	dst.Flags = Flags(binary.BigEndian.Uint16(b[2:4]))
	dst.PathID = binary.BigEndian.Uint16(b[4:6])
	dst.HeaderLen = binary.BigEndian.Uint16(b[6:8])
	dst.PacketID = binary.BigEndian.Uint64(b[8:16])
	dst.Timestamp = binary.BigEndian.Uint64(b[16:24])
	dst.Session = binary.BigEndian.Uint32(b[24:28])
	dst.PayloadLen = binary.BigEndian.Uint16(b[28:30])
	dst.AuthExt = binary.BigEndian.Uint16(b[30:32])
	return nil
}

// EncodeHeader writes h into dst. dst must be at least HeaderSize bytes.
func EncodeHeader(dst []byte, h Header) error {
	if len(dst) < HeaderSize {
		return malformed("header buffer too small")
	}
	dst[0] = h.Version
	dst[1] = byte(h.Type)
	binary.BigEndian.PutUint16(dst[2:4], uint16(h.Flags))
	binary.BigEndian.PutUint16(dst[4:6], h.PathID)
	binary.BigEndian.PutUint16(dst[6:8], h.HeaderLen)
	binary.BigEndian.PutUint64(dst[8:16], h.PacketID)
	binary.BigEndian.PutUint64(dst[16:24], h.Timestamp)
	binary.BigEndian.PutUint32(dst[24:28], h.Session)
	binary.BigEndian.PutUint16(dst[28:30], h.PayloadLen)
	binary.BigEndian.PutUint16(dst[30:32], h.AuthExt)
	return nil
}
