// SPDX-License-Identifier: GPL-2.0-only

package wire

import "encoding/binary"

// TCPPrefixSize is the 2-byte TCP length prefix.
const TCPPrefixSize = 2

// EncodeTCPPrefix writes the 2-byte big-endian length of frame. The
// length counts only the frame bytes. A sender MUST NOT emit a frame
// larger than 65535 bytes.
func EncodeTCPPrefix(dst []byte, frameLen int) error {
	if len(dst) < TCPPrefixSize {
		return malformed("tcp prefix buffer too small")
	}
	if frameLen < 0 || frameLen > MaxFrameSize {
		return malformed("tcp frame length exceeds 65535")
	}
	binary.BigEndian.PutUint16(dst[:TCPPrefixSize], uint16(frameLen))
	return nil
}

// DecodeTCPPrefix reads the 2-byte big-endian frame length. The length
// counts only the frame bytes, not the prefix.
func DecodeTCPPrefix(prefix []byte) (int, error) {
	if len(prefix) < TCPPrefixSize {
		return 0, malformed("truncated tcp length prefix")
	}
	return int(binary.BigEndian.Uint16(prefix[:TCPPrefixSize])), nil
}

// AppendTCPFrame appends the length prefix and frame bytes to dst.
func AppendTCPFrame(dst, frame []byte) ([]byte, error) {
	if len(frame) > MaxFrameSize {
		return dst, malformed("tcp frame length exceeds 65535")
	}
	var prefix [TCPPrefixSize]byte
	if err := EncodeTCPPrefix(prefix[:], len(frame)); err != nil {
		return dst, err
	}
	dst = append(dst, prefix[:]...)
	dst = append(dst, frame...)
	return dst, nil
}
