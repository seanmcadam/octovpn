package ip

import (
	"errors"
	"fmt"
	"net"
)

// Packet represents an IP packet read directly from a TUN interface
type Packet struct {
	data []uint8
}

// New creates a new IP packet from raw data read from a TUN interface
func New(data []uint8) (*Packet, error) {
	if len(data) < 20 {
		return nil, errors.New("IP packet too short: minimum 20 bytes required for IPv4 header")
	}

	// Validate IP version
	version := (data[0] >> 4) & 0x0F
	if version != 4 && version != 6 {
		return nil, errors.New("invalid IP version: only IPv4 and IPv6 are supported")
	}

	// For IPv4, validate minimum header length
	if version == 4 {
		headerLen := (data[0] & 0x0F) * 4
		if headerLen < 20 || len(data) < int(headerLen) {
			return nil, errors.New("invalid IPv4 header length")
		}
	}

	// For IPv6, validate minimum header length
	if version == 6 {
		if len(data) < 40 {
			return nil, errors.New("invalid IPv6 header length: minimum 40 bytes required")
		}
	}

	return &Packet{
		data: data,
	}, nil
}

// Bytes returns the raw []uint8 data of the IP packet
func (p *Packet) Bytes() []uint8 {
	return p.data
}

// Version returns the IP version (4 or 6)
func (p *Packet) Version() uint8 {
	if len(p.data) == 0 {
		return 0
	}
	return (p.data[0] >> 4) & 0x0F
}

// Src returns the source IP address from the packet
func (p *Packet) Src() (net.IP, error) {
	if len(p.data) == 0 {
		return nil, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 20 {
			return nil, errors.New("IPv4 packet too short")
		}
		// IPv4 source address is at bytes 12-15
		return net.IP(p.data[12:16]), nil

	case 6:
		if len(p.data) < 40 {
			return nil, errors.New("IPv6 packet too short")
		}
		// IPv6 source address is at bytes 8-23
		return net.IP(p.data[8:24]), nil

	default:
		return nil, errors.New("unsupported IP version")
	}
}

// Dest returns the destination IP address from the packet
func (p *Packet) Dest() (net.IP, error) {
	if len(p.data) == 0 {
		return nil, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 20 {
			return nil, errors.New("IPv4 packet too short")
		}
		// IPv4 destination address is at bytes 16-19
		return net.IP(p.data[16:20]), nil

	case 6:
		if len(p.data) < 40 {
			return nil, errors.New("IPv6 packet too short")
		}
		// IPv6 destination address is at bytes 24-39
		return net.IP(p.data[24:40]), nil

	default:
		return nil, errors.New("unsupported IP version")
	}
}

// Protocol returns the protocol number from the IP header
func (p *Packet) Protocol() (uint8, error) {
	if len(p.data) == 0 {
		return 0, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 9 {
			return 0, errors.New("IPv4 packet too short")
		}
		// IPv4 protocol is at byte 9
		return p.data[9], nil

	case 6:
		if len(p.data) < 6 {
			return 0, errors.New("IPv6 packet too short")
		}
		// IPv6 next header is at byte 6
		return p.data[6], nil

	default:
		return 0, errors.New("unsupported IP version")
	}
}

// HeaderLength returns the length of the IP header in bytes
func (p *Packet) HeaderLength() (int, error) {
	if len(p.data) == 0 {
		return 0, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 1 {
			return 0, errors.New("IPv4 packet too short")
		}
		// IPv4 header length is in the lower 4 bits of the first byte, multiplied by 4
		return int((p.data[0] & 0x0F) * 4), nil

	case 6:
		// IPv6 header is always 40 bytes
		return 40, nil

	default:
		return 0, errors.New("unsupported IP version")
	}
}

// TotalLength returns the total length of the IP packet
func (p *Packet) TotalLength() (int, error) {
	if len(p.data) == 0 {
		return 0, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 4 {
			return 0, errors.New("IPv4 packet too short")
		}
		// IPv4 total length is at bytes 2-3 (big endian)
		return int(p.data[2])<<8 | int(p.data[3]), nil

	case 6:
		if len(p.data) < 6 {
			return 0, errors.New("IPv6 packet too short")
		}
		// IPv6 payload length is at bytes 4-5 (big endian), plus 40 bytes for header
		payloadLen := int(p.data[4])<<8 | int(p.data[5])
		return 40 + payloadLen, nil

	default:
		return 0, errors.New("unsupported IP version")
	}
}

// Payload returns the payload data (everything after the IP header)
func (p *Packet) Payload() ([]uint8, error) {
	headerLen, err := p.HeaderLength()
	if err != nil {
		return nil, err
	}

	if len(p.data) < headerLen {
		return nil, errors.New("packet shorter than header length")
	}

	return p.data[headerLen:], nil
}

// IsIPv4 returns true if this is an IPv4 packet
func (p *Packet) IsIPv4() bool {
	return p.Version() == 4
}

// IsIPv6 returns true if this is an IPv6 packet
func (p *Packet) IsIPv6() bool {
	return p.Version() == 6
}

// String returns a string representation of the packet
func (p *Packet) String() string {
	if len(p.data) == 0 {
		return "Empty IP packet"
	}

	version := p.Version()
	src, _ := p.Src()
	dest, _ := p.Dest()
	protocol, _ := p.Protocol()

	return fmt.Sprintf("IP%d packet: %s -> %s (protocol: %d, length: %d)",
		version, src, dest, protocol, len(p.data))
}
