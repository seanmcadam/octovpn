// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"

	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

// Generator payload after the IP header:
//
//	0  4  magic "OVG1"
//	4  8  sequence, big-endian, starts at 1
//	12 8  send timestamp, microseconds, big-endian
//	20 .. zero padding to the chosen packet size
const (
	payloadMagic = "OVG1"
	payloadMin   = 20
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

// Addrs holds generator source and destination addresses.
type Addrs struct {
	Src4 net.IP
	Dst4 net.IP
	Src6 net.IP
	Dst6 net.IP
}

// DefaultAddrs returns the documentation addresses from the pinned spec.
func DefaultAddrs() Addrs {
	return Addrs{
		Src4: append(net.IP(nil), src4...),
		Dst4: append(net.IP(nil), dst4...),
		Src6: append(net.IP(nil), src6...),
		Dst6: append(net.IP(nil), dst6...),
	}
}

// ParseAddrs reads generator source and destination addresses from a
// config addresses list. The first IPv4 prefix is the source and the
// second is the destination; IPv6 uses the same rule. Missing families
// keep the documentation defaults.
func ParseAddrs(prefixes []string) (Addrs, error) {
	out := DefaultAddrs()
	var v4, v6 []net.IP
	for _, p := range prefixes {
		pref, err := netip.ParsePrefix(p)
		if err != nil {
			ip := net.ParseIP(p)
			if ip == nil {
				return Addrs{}, fmt.Errorf("endpoint: address %q is not an IP or prefix", p)
			}
			pref = netip.PrefixFrom(mustAddr(ip), ipBits(ip))
		}
		ip := net.IP(pref.Addr().AsSlice())
		if pref.Addr().Is4() {
			v4 = append(v4, ip.To4())
		} else {
			v6 = append(v6, ip)
		}
	}
	if len(v4) > 0 {
		out.Src4 = v4[0]
	}
	if len(v4) > 1 {
		out.Dst4 = v4[1]
	}
	if len(v6) > 0 {
		out.Src6 = v6[0]
	}
	if len(v6) > 1 {
		out.Dst6 = v6[1]
	}
	return out, nil
}

func mustAddr(ip net.IP) netip.Addr {
	a, _ := netip.AddrFromSlice(ip)
	return a
}

func ipBits(ip net.IP) int {
	if ip.To4() != nil {
		return 32
	}
	return 128
}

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

// PacketAddrs returns the inner source and destination addresses.
func PacketAddrs(pkt []byte) (src, dst net.IP, ok bool) {
	switch FamilyOf(pkt) {
	case string(family.IPv4):
		return append(net.IP(nil), pkt[12:16]...), append(net.IP(nil), pkt[16:20]...), true
	case string(family.IPv6):
		return append(net.IP(nil), pkt[8:24]...), append(net.IP(nil), pkt[24:40]...), true
	default:
		return nil, nil, false
	}
}

// BuildPacket returns an inner IPv4 or IPv6 packet of size bytes carrying
// the generator sequence and send timestamp. size must fit the header
// plus the 20-byte generator payload.
func BuildPacket(fam family.Family, seq, ts uint64, size int) ([]byte, error) {
	return BuildPacketAddrs(fam, seq, ts, size, DefaultAddrs())
}

// BuildPacketAddrs builds a generator packet with the given addresses.
func BuildPacketAddrs(fam family.Family, seq, ts uint64, size int, addrs Addrs) ([]byte, error) {
	if !fam.Valid() {
		return nil, fmt.Errorf("endpoint: family %q is not ipv4 or ipv6", fam)
	}
	name := string(fam)
	min := minPacketSize(name)
	if size < min {
		return nil, fmt.Errorf("endpoint: packet size %d is below %d for %s", size, min, name)
	}
	if addrs.Src4 == nil {
		addrs = DefaultAddrs()
	}
	pkt := make([]byte, size)
	if fam == family.IPv6 {
		pkt[0] = 0x60
		binary.BigEndian.PutUint16(pkt[4:6], uint16(size-ipv6Header))
		pkt[6] = ipProto
		pkt[7] = 64
		copy(pkt[8:24], addrs.Src6)
		copy(pkt[24:40], addrs.Dst6)
		writePayload(pkt[ipv6Header:], seq, ts)
		return pkt, nil
	}
	pkt[0] = 0x45
	binary.BigEndian.PutUint16(pkt[2:4], uint16(size))
	pkt[8] = 64
	pkt[9] = ipProto
	copy(pkt[12:16], addrs.Src4)
	copy(pkt[16:20], addrs.Dst4)
	writePayload(pkt[ipv4Header:], seq, ts)
	binary.BigEndian.PutUint16(pkt[10:12], ipv4Checksum(pkt[:ipv4Header]))
	return pkt, nil
}

func writePayload(p []byte, seq, ts uint64) {
	copy(p[0:4], payloadMagic)
	binary.BigEndian.PutUint64(p[4:12], seq)
	binary.BigEndian.PutUint64(p[12:20], ts)
}

// ParsePacket reads the generator payload. ok is false when the packet
// is not a generator packet.
func ParsePacket(pkt []byte) (fam string, seq, ts uint64, ok bool) {
	fam = FamilyOf(pkt)
	if fam == "" {
		return "", 0, 0, false
	}
	off := headerLen(fam)
	if len(pkt) < off+payloadMin {
		return fam, 0, 0, false
	}
	p := pkt[off:]
	if string(p[0:4]) != payloadMagic {
		return fam, 0, 0, false
	}
	seq = binary.BigEndian.Uint64(p[4:12])
	ts = binary.BigEndian.Uint64(p[12:20])
	return fam, seq, ts, true
}

// Bounce copies pkt, swaps source and destination, recomputes the IPv4
// header checksum, and leaves every other byte unchanged.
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
		return out, nil
	}
	var tmp [4]byte
	copy(tmp[:], out[12:16])
	copy(out[12:16], out[16:20])
	copy(out[16:20], tmp[:])
	out[10], out[11] = 0, 0
	binary.BigEndian.PutUint16(out[10:12], ipv4Checksum(out[:ipv4Header]))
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

// IsLoopReply reports whether pkt is a bounce of a packet sent with addrs.
func IsLoopReply(pkt []byte, addrs Addrs) bool {
	src, dst, ok := PacketAddrs(pkt)
	if !ok {
		return false
	}
	switch FamilyOf(pkt) {
	case string(family.IPv4):
		return src.Equal(addrs.Dst4) && dst.Equal(addrs.Src4)
	case string(family.IPv6):
		return src.Equal(addrs.Dst6) && dst.Equal(addrs.Src6)
	default:
		return false
	}
}
