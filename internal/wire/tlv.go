// SPDX-License-Identifier: GPL-2.0-only

package wire

import "encoding/binary"

func tlvPadded(length int) int {
	n := 4 + length
	if rem := n % 4; rem != 0 {
		n += 4 - rem
	}
	return n
}

func decodeTLVs(dst *Frame, area []byte) error {
	dst.Extensions = dst.Extensions[:0]
	off := 0
	for off < len(area) {
		if len(area)-off < 4 {
			return malformed("truncated extension TLV")
		}
		typ := area[off]
		flags := area[off+1]
		length := int(binary.BigEndian.Uint16(area[off+2 : off+4]))
		padded := tlvPadded(length)
		if off+padded > len(area) {
			return malformed("extension TLV overruns header length")
		}
		value := area[off+4 : off+4+length]
		pad := area[off+4+length : off+padded]
		tlv := TLV{Type: typ, Flags: flags, Length: uint16(length), Value: value, Padding: pad}
		if flags&^tlvFlagCritical != 0 {
			dst.addReserved("tlv_flags")
		}
		for _, p := range pad {
			if p != 0 {
				dst.addReserved("tlv_padding")
				break
			}
		}
		switch typ {
		case ExtFragment:
			if !tlv.Critical() {
				return malformed("fragment extension must be critical")
			}
			if length != fragValueSize {
				return malformed("fragment extension length is not 8")
			}
			dst.Fragment.Offset = binary.BigEndian.Uint16(value[0:2])
			dst.Fragment.OriginalLength = binary.BigEndian.Uint16(value[2:4])
			dst.Fragment.Flags = value[4]
			dst.Fragment.Reserved = value[5]
			dst.Fragment.Reserved2 = binary.BigEndian.Uint16(value[6:8])
			if dst.Fragment.Flags&fragmentFlagReserved != 0 || dst.Fragment.Reserved != 0 || dst.Fragment.Reserved2 != 0 {
				dst.addReserved("fragment")
			}
		default:
			if tlv.Critical() {
				return unknownCritical(typ)
			}
		}
		dst.Extensions = append(dst.Extensions, tlv)
		off += padded
	}
	return nil
}

func encodeTLVs(dst []byte, tlvs []TLV) (int, error) {
	off := 0
	for _, tlv := range tlvs {
		length := int(tlv.Length)
		if length == 0 && len(tlv.Value) > 0 {
			length = len(tlv.Value)
		}
		if length != len(tlv.Value) && len(tlv.Value) != 0 {
			return 0, malformed("TLV length does not match value")
		}
		if length == 0 {
			length = len(tlv.Value)
		}
		padded := tlvPadded(length)
		if off+padded > len(dst) {
			return 0, malformed("extension buffer too small")
		}
		dst[off] = tlv.Type
		dst[off+1] = tlv.Flags
		binary.BigEndian.PutUint16(dst[off+2:off+4], uint16(length))
		copy(dst[off+4:off+4+length], tlv.Value)
		pad := dst[off+4+length : off+padded]
		if len(tlv.Padding) > 0 {
			if len(tlv.Padding) != len(pad) {
				return 0, malformed("TLV padding length mismatch")
			}
			copy(pad, tlv.Padding)
		} else {
			for i := range pad {
				pad[i] = 0
			}
		}
		off += padded
	}
	return off, nil
}

func extensionSize(tlvs []TLV, raw []byte) int {
	if len(raw) > 0 {
		return len(raw)
	}
	n := 0
	for _, tlv := range tlvs {
		length := int(tlv.Length)
		if length == 0 {
			length = len(tlv.Value)
		}
		n += tlvPadded(length)
	}
	return n
}

func hasFragmentTLV(tlvs []TLV) bool {
	for _, tlv := range tlvs {
		if tlv.Type == ExtFragment {
			return true
		}
	}
	return false
}
