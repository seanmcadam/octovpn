// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"encoding/binary"
	"fmt"
	"net"

	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

// Generator payload after the IP header:
//
//	0  4  magic "OVG1"
//	4  8  sequence, big-endian, starts at 1
//	12 8  send timestamp, microseconds, big-endian
//	20 1  flags, bit 0 = reply marker
//	21 .. padding to the chosen packet size
const (
	payloadMagic = "OVG1"
	payloadMin   = 21
	flagReply    = 1 << 0
	ipProto      = 253
	ipv4Header   = 20
	ipv6Header   = 40
)

var (
	src4 = net.ParseIP("192.0.2.1").To4()
	dst4 = net.ParseIP("192.0.2.2").To4()
	src6 = net.ParseIP("2001:db8::1")
	dst6 = net.ParseIP("2001:db8::2")
)

// FamilyOf returns ipv4 or ipv6 from the packet version nibble, or "".
func FamilyOf(pkt []byte) string {
	if len(pkt) < 1 {
		return ""
	}
	switch pkt[0] >> 4 {
	case 4:
		if len(pkt) < ipv4Header {
			return ""
		}
		return string(family.IPv4)
	case 6:
		if len(pkt) < ipv6Header {
			return ""
		}
		return string(family.IPv6)
	default:
		return ""
	}
}

func headerLen(fam string) int {
	if fam == string(family.IPv6) {
		return ipv6Header
	}
	return ipv4Header
}

func minPacketSize(fam string) int {
	return headerLen(fam) + payloadMin
}

// BuildPacket returns an inner IPv4 or IPv6 packet of size bytes carrying
// the generator sequence and send timestamp. size must fit the header
// plus the 21-byte generator payload.
func BuildPacket(fam family.Family, seq, ts uint64, size int, reply bool) ([]byte, error) {
	if !fam.Valid() {
		return nil, fmt.Errorf("endpoint: family %q is not ipv4 or ipv6", fam)
	}
	name := string(fam)
	min := minPacketSize(name)
	if size < min {
		return nil, fmt.Errorf("endpoint: packet size %d is below %d for %s", size, min, name)
	}
	pkt := make([]byte, size)
	if fam == family.IPv6 {
		pkt[0] = 0x60
		binary.BigEndian.PutUint16(pkt[4:6], uint16(size-ipv6Header))
		pkt[6] = ipProto
		pkt[7] = 64
		copy(pkt[8:24], src6)
		copy(pkt[24:40], dst6)
		writePayload(pkt[ipv6Header:], seq, ts, reply)
		return pkt, nil
	}
	pkt[0] = 0x45
	binary.BigEndian.PutUint16(pkt[2:4], uint16(size))
	binary.BigEndian.PutUint16(pkt[4:6], uint16(seq))
	pkt[6] = 0x40
	pkt[8] = 64
	pkt[9] = ipProto
	copy(pkt[12:16], src4)
	copy(pkt[16:20], dst4)
	writePayload(pkt[ipv4Header:], seq, ts, reply)
	binary.BigEndian.PutUint16(pkt[10:12], ipv4Checksum(pkt[:ipv4Header]))
	return pkt, nil
}

func writePayload(p []byte, seq, ts uint64, reply bool) {
	copy(p[0:4], payloadMagic)
	binary.BigEndian.PutUint64(p[4:12], seq)
	binary.BigEndian.PutUint64(p[12:20], ts)
	if reply {
		p[20] = flagReply
	}
}

// ParsePacket reads the generator payload. ok is false when the packet
// is not a generator packet.
func ParsePacket(pkt []byte) (fam string, seq, ts uint64, reply bool, ok bool) {
	fam = FamilyOf(pkt)
	if fam == "" {
		return "", 0, 0, false, false
	}
	off := headerLen(fam)
	if len(pkt) < off+payloadMin {
		return fam, 0, 0, false, false
	}
	p := pkt[off:]
	if string(p[0:4]) != payloadMagic {
		return fam, 0, 0, false, false
	}
	seq = binary.BigEndian.Uint64(p[4:12])
	ts = binary.BigEndian.Uint64(p[12:20])
	reply = p[20]&flagReply != 0
	return fam, seq, ts, reply, true
}

// Bounce copies pkt, swaps source and destination, and sets the reply
// marker when the generator payload is present.
func Bounce(pkt []byte) ([]byte, error) {
	fam := FamilyOf(pkt)
	if fam == "" {
		return nil, fmt.Errorf("endpoint: packet is not IPv4 or IPv6")
	}
	out := make([]byte, len(pkt))
	copy(out, pkt)
	if fam == string(family.IPv6) {
		var tmp [16]byte
		copy(tmp[:], out[8:24])
		copy(out[8:24], out[24:40])
		copy(out[24:40], tmp[:])
	} else {
		var tmp [4]byte
		copy(tmp[:], out[12:16])
		copy(out[12:16], out[16:20])
		copy(out[16:20], tmp[:])
		out[10], out[11] = 0, 0
		binary.BigEndian.PutUint16(out[10:12], ipv4Checksum(out[:ipv4Header]))
	}
	off := headerLen(fam)
	if len(out) >= off+payloadMin && string(out[off:off+4]) == payloadMagic {
		out[off+20] |= flagReply
	}
	return out, nil
}

func ipv4Checksum(hdr []byte) uint16 {
	var sum uint32
	for i := 0; i+1 < len(hdr); i += 2 {
		sum += uint32(hdr[i])<<8 | uint32(hdr[i+1])
	}
	if len(hdr)%2 == 1 {
		sum += uint32(hdr[len(hdr)-1]) << 8
	}
	for sum > 0xffff {
		sum = (sum >> 16) + (sum & 0xffff)
	}
	return ^uint16(sum)
}
