// SPDX-License-Identifier: GPL-2.0-only

package wire

// Decode parses one frame from b into dst. dst is reset first. Payload,
// Ext, and nested byte slices alias b. Reserved nonzero fields are
// recorded on dst so the caller can count them. Bit 2 is decoded and
// exposed only.
func Decode(dst *Frame, b []byte) error {
	if dst == nil {
		return malformed("nil frame")
	}
	dst.Reset()
	if len(b) > MaxFrameSize {
		return malformed("frame exceeds 65535 bytes")
	}
	if err := DecodeHeader(&dst.Header, b); err != nil {
		return err
	}
	if dst.HeaderLen < HeaderSize {
		return malformed("header length less than 32")
	}
	if int(dst.HeaderLen)+int(dst.PayloadLen) != len(b) {
		return malformed("frame length does not match header length plus payload length")
	}
	extPresent := dst.Flags.ExtensionPresent()
	if extPresent != (dst.HeaderLen > HeaderSize) {
		if extPresent {
			return malformed("flags bit 0 set with header length 32")
		}
		return malformed("flags bit 0 clear with header length greater than 32")
	}
	if dst.Session == 0 {
		return malformed("session is zero")
	}
	if (dst.Type == TypeData || dst.Type == TypeFragment) && dst.PacketID == 0 {
		if dst.Type == TypeData {
			return malformed("Packet ID 0 on Data")
		}
		return malformed("Packet ID 0 on Fragment")
	}
	if dst.Version != Version1 && dst.Type != TypeHello {
		return malformed("wire version is not 1")
	}
	if dst.AuthExt != 0 {
		return unsupportedAuth("nonzero auth/ext with no negotiated scheme")
	}
	if dst.Flags.ReservedNonzero() {
		dst.addReserved("header_flags")
	}

	dst.Ext = b[HeaderSize:dst.HeaderLen]
	dst.Payload = b[dst.HeaderLen:]
	if len(dst.Ext) > 0 {
		if err := decodeTLVs(dst, dst.Ext); err != nil {
			return err
		}
	}

	if !dst.Type.known() {
		return unknownType(dst.Type)
	}

	switch dst.Type {
	case TypeData:
		dst.Data = dst.Payload
	case TypePing, TypePong:
		if err := DecodePing(&dst.Ping, dst.Payload); err != nil {
			return err
		}
		if dst.Ping.Reserved != 0 {
			if dst.Type == TypePing {
				dst.addReserved("ping")
			} else {
				dst.addReserved("pong")
			}
		}
	case TypeClose:
		if err := DecodeClose(&dst.Close, dst.Payload); err != nil {
			return err
		}
		if dst.Close.Reserved != 0 {
			dst.addReserved("close")
		}
	case TypeMTUProbe, TypeMTUProbeAck:
		if err := DecodeMTUProbe(&dst.MTUProbe, dst.Payload); err != nil {
			return err
		}
		field := "mtuprobe"
		if dst.Type == TypeMTUProbeAck {
			field = "mtuprobeack"
		}
		if dst.MTUProbe.Reserved != 0 || paddingNonzero(dst.MTUProbe.Padding) {
			dst.addReserved(field)
		}
	case TypeLoopProbe, TypeLoopReply:
		if err := DecodeLoop(&dst.Loop, dst.Payload); err != nil {
			return err
		}
	case TypeFragment:
		if dst.HeaderLen < HeaderSize+fragTLVSize {
			return malformed("fragment header length less than 44")
		}
		if !hasFragmentTLV(dst.Extensions) {
			return malformed("fragment frame missing fragment extension")
		}
		dst.Fragment.Bytes = dst.Payload
	case TypeHello:
		if err := DecodeHello(&dst.Hello, dst.Payload); err != nil {
			return err
		}
		if dst.Version != dst.Hello.WireVersion {
			return malformed("header Version disagrees with Hello Wire version")
		}
		if dst.Hello.Flags != 0 {
			dst.addReserved("hello_flags")
		}
		if dst.Hello.Reserved != 0 {
			dst.addReserved("hello")
		}
	case TypeHelloAck:
		if err := DecodeHelloAck(&dst.HelloAck, dst.Payload); err != nil {
			return err
		}
		if dst.Version != dst.HelloAck.WireVersion {
			return malformed("header Version disagrees with HelloAck Wire version")
		}
		if dst.HelloAck.Flags&helloAckReserved != 0 {
			dst.addReserved("helloack_flags")
		}
	}
	return nil
}

// Encode writes f into dst and returns the number of bytes written.
// When Payload or Ext is set, those bytes are written as stored so a
// decoded frame round-trips exactly. Otherwise the typed fields are
// encoded. A frame longer than 65535 bytes is rejected.
func Encode(dst []byte, f *Frame) (int, error) {
	if f == nil {
		return 0, malformed("nil frame")
	}
	payload, err := framePayload(f)
	if err != nil {
		return 0, err
	}
	if (f.Type == TypeData || f.Type == TypeFragment) && f.PacketID == 0 {
		if f.Type == TypeData {
			return 0, malformed("Packet ID 0 on Data")
		}
		return 0, malformed("Packet ID 0 on Fragment")
	}
	if f.Type == TypeHello && f.Header.Version != 0 && f.Header.Version != f.Hello.WireVersion && len(f.Payload) == 0 {
		return 0, malformed("header Version disagrees with Hello Wire version")
	}
	if f.Type == TypeHelloAck && f.Header.Version != 0 && f.Header.Version != f.HelloAck.WireVersion && len(f.Payload) == 0 {
		return 0, malformed("header Version disagrees with HelloAck Wire version")
	}
	extLen := extensionSize(f.Extensions, f.Ext)
	total := HeaderSize + extLen + len(payload)
	if total > MaxFrameSize {
		return 0, malformed("frame exceeds 65535 bytes")
	}
	if len(dst) < total {
		return 0, malformed("encode buffer too small")
	}
	h := f.Header
	if h.Version == 0 {
		h.Version = Version1
	}
	h.HeaderLen = uint16(HeaderSize + extLen)
	h.PayloadLen = uint16(len(payload))
	if extLen > 0 {
		h.Flags |= FlagExtensionPresent
	} else {
		h.Flags &^= FlagExtensionPresent
	}
	if err := EncodeHeader(dst, h); err != nil {
		return 0, err
	}
	if len(f.Ext) > 0 {
		copy(dst[HeaderSize:HeaderSize+extLen], f.Ext)
	} else if extLen > 0 {
		n, err := encodeTLVs(dst[HeaderSize:HeaderSize+extLen], f.Extensions)
		if err != nil {
			return 0, err
		}
		if n != extLen {
			return 0, malformed("encoded extension length mismatch")
		}
	}
	copy(dst[HeaderSize+extLen:total], payload)
	return total, nil
}

func framePayload(f *Frame) ([]byte, error) {
	if f.Payload != nil {
		return f.Payload, nil
	}
	switch f.Type {
	case TypeData:
		return f.Data, nil
	case TypePing, TypePong:
		buf := make([]byte, 8)
		if err := EncodePing(buf, f.Ping); err != nil {
			return nil, err
		}
		return buf, nil
	case TypeClose:
		buf := make([]byte, 4)
		if err := EncodeClose(buf, f.Close); err != nil {
			return nil, err
		}
		return buf, nil
	case TypeMTUProbe, TypeMTUProbeAck:
		buf := make([]byte, 8+len(f.MTUProbe.Padding))
		if err := EncodeMTUProbe(buf, f.MTUProbe); err != nil {
			return nil, err
		}
		return buf, nil
	case TypeLoopProbe, TypeLoopReply:
		buf := make([]byte, 16)
		if err := EncodeLoop(buf, f.Loop); err != nil {
			return nil, err
		}
		return buf, nil
	case TypeFragment:
		return f.Fragment.Bytes, nil
	case TypeHello:
		buf := make([]byte, helloFixed+len(f.Hello.ImplementationID)+len(f.Hello.SoftwareVersion))
		n, err := EncodeHello(buf, f.Hello)
		if err != nil {
			return nil, err
		}
		return buf[:n], nil
	case TypeHelloAck:
		buf := make([]byte, helloAckFixed+len(f.HelloAck.ImplementationID)+len(f.HelloAck.SoftwareVersion)+len(f.HelloAck.Reason))
		n, err := EncodeHelloAck(buf, f.HelloAck)
		if err != nil {
			return nil, err
		}
		return buf[:n], nil
	default:
		if !f.Type.known() {
			return nil, unknownType(f.Type)
		}
		return f.Payload, nil
	}
}

// AppendEncode appends the encoded frame to dst.
func AppendEncode(dst []byte, f *Frame) ([]byte, error) {
	payload, err := framePayload(f)
	if err != nil {
		return dst, err
	}
	extLen := extensionSize(f.Extensions, f.Ext)
	total := HeaderSize + extLen + len(payload)
	start := len(dst)
	dst = append(dst, make([]byte, total)...)
	n, err := Encode(dst[start:], f)
	if err != nil {
		return dst[:start], err
	}
	return dst[:start+n], nil
}
