package ethernet

import (
	"errors"
	"fmt"
	"net"
)

// Packet represents an Ethernet frame read directly from a TAP interface
type Packet struct {
	data []uint8
}

// New creates a new Ethernet packet from raw data read from a TAP interface
func New(data []uint8) (*Packet, error) {
	if len(data) < 14 {
		return nil, errors.New("Ethernet frame too short: minimum 14 bytes required")
	}

	// Validate minimum frame size (including FCS if present)
	if len(data) < 64 {
		return nil, errors.New("Ethernet frame too short: minimum 64 bytes required (including FCS)")
	}

	return &Packet{
		data: data,
	}, nil
}

// Bytes returns the raw []uint8 data of the Ethernet frame
func (p *Packet) Bytes() []uint8 {
	return p.data
}

// Src returns the source MAC address from the frame
func (p *Packet) Src() (net.HardwareAddr, error) {
	if len(p.data) < 12 {
		return nil, errors.New("Ethernet frame too short")
	}

	// Source MAC address is at bytes 6-11
	return net.HardwareAddr(p.data[6:12]), nil
}

// Dest returns the destination MAC address from the frame
func (p *Packet) Dest() (net.HardwareAddr, error) {
	if len(p.data) < 12 {
		return nil, errors.New("Ethernet frame too short")
	}

	// Destination MAC address is at bytes 0-5
	return net.HardwareAddr(p.data[0:6]), nil
}

// EtherType returns the EtherType field from the frame
func (p *Packet) EtherType() (uint16, error) {
	if len(p.data) < 14 {
		return 0, errors.New("Ethernet frame too short")
	}

	// EtherType is at bytes 12-13 (big endian)
	return uint16(p.data[12])<<8 | uint16(p.data[13]), nil
}

// Payload returns the payload data (everything after the Ethernet header)
func (p *Packet) Payload() ([]uint8, error) {
	if len(p.data) < 14 {
		return nil, errors.New("Ethernet frame too short")
	}

	// Payload starts after 14-byte Ethernet header
	return p.data[14:], nil
}

// IsVLAN returns true if this is a VLAN-tagged frame
func (p *Packet) IsVLAN() bool {
	if len(p.data) < 18 {
		return false
	}

	// Check if EtherType is 0x8100 (VLAN tag)
	etherType := uint16(p.data[12])<<8 | uint16(p.data[13])
	return etherType == 0x8100
}

// VLANID returns the VLAN ID if this is a VLAN-tagged frame
func (p *Packet) VLANID() (uint16, error) {
	if !p.IsVLAN() {
		return 0, errors.New("not a VLAN-tagged frame")
	}

	if len(p.data) < 18 {
		return 0, errors.New("VLAN frame too short")
	}

	// VLAN ID is in the lower 12 bits of bytes 14-15
	vlanTag := uint16(p.data[14])<<8 | uint16(p.data[15])
	return vlanTag & 0x0FFF, nil
}

// VLANPayload returns the payload data for VLAN-tagged frames
func (p *Packet) VLANPayload() ([]uint8, error) {
	if !p.IsVLAN() {
		return nil, errors.New("not a VLAN-tagged frame")
	}

	if len(p.data) < 18 {
		return nil, errors.New("VLAN frame too short")
	}

	// VLAN payload starts after 18-byte header (14 + 4 for VLAN tag)
	return p.data[18:], nil
}

// IsIPv4 returns true if the payload is IPv4
func (p *Packet) IsIPv4() bool {
	etherType, err := p.EtherType()
	if err != nil {
		return false
	}

	// Check for IPv4 EtherType (0x0800) or VLAN with IPv4
	if etherType == 0x0800 {
		return true
	}

	// Check for VLAN-tagged IPv4
	if p.IsVLAN() {
		if len(p.data) >= 18 {
			vlanEtherType := uint16(p.data[16])<<8 | uint16(p.data[17])
			return vlanEtherType == 0x0800
		}
	}

	return false
}

// IsIPv6 returns true if the payload is IPv6
func (p *Packet) IsIPv6() bool {
	etherType, err := p.EtherType()
	if err != nil {
		return false
	}

	// Check for IPv6 EtherType (0x86DD) or VLAN with IPv6
	if etherType == 0x86DD {
		return true
	}

	// Check for VLAN-tagged IPv6
	if p.IsVLAN() {
		if len(p.data) >= 18 {
			vlanEtherType := uint16(p.data[16])<<8 | uint16(p.data[17])
			return vlanEtherType == 0x86DD
		}
	}

	return false
}

// IsARP returns true if the payload is ARP
func (p *Packet) IsARP() bool {
	etherType, err := p.EtherType()
	if err != nil {
		return false
	}

	// Check for ARP EtherType (0x0806) or VLAN with ARP
	if etherType == 0x0806 {
		return true
	}

	// Check for VLAN-tagged ARP
	if p.IsVLAN() {
		if len(p.data) >= 18 {
			vlanEtherType := uint16(p.data[16])<<8 | uint16(p.data[17])
			return vlanEtherType == 0x0806
		}
	}

	return false
}

// Length returns the total length of the Ethernet frame
func (p *Packet) Length() int {
	return len(p.data)
}

// HasFCS returns true if the frame includes Frame Check Sequence
func (p *Packet) HasFCS() bool {
	// FCS is typically 4 bytes at the end
	// This is a heuristic - in practice, you'd need to know the interface configuration
	return len(p.data) >= 68 // 64 bytes minimum + 4 bytes FCS
}

// String returns a string representation of the frame
func (p *Packet) String() string {
	if len(p.data) == 0 {
		return "Empty Ethernet frame"
	}

	src, _ := p.Src()
	dest, _ := p.Dest()
	etherType, _ := p.EtherType()

	vlanInfo := ""
	if p.IsVLAN() {
		vlanID, _ := p.VLANID()
		vlanInfo = fmt.Sprintf(" (VLAN %d)", vlanID)
	}

	payloadType := "Unknown"
	if p.IsIPv4() {
		payloadType = "IPv4"
	} else if p.IsIPv6() {
		payloadType = "IPv6"
	} else if p.IsARP() {
		payloadType = "ARP"
	}

	return fmt.Sprintf("Ethernet frame: %s -> %s (EtherType: 0x%04X, %s, length: %d)%s",
		dest, src, etherType, payloadType, len(p.data), vlanInfo)
}

// EtherType constants
const (
	EtherTypeIPv4   = 0x0800
	EtherTypeIPv6   = 0x86DD
	EtherTypeARP    = 0x0806
	EtherTypeVLAN   = 0x8100
	EtherTypeLLDP   = 0x88CC
	EtherTypeMPLS   = 0x8847
	EtherTypeMPLSMC = 0x8848
)

// EtherTypeString returns a string representation of the EtherType
func EtherTypeString(etherType uint16) string {
	switch etherType {
	case EtherTypeIPv4:
		return "IPv4"
	case EtherTypeIPv6:
		return "IPv6"
	case EtherTypeARP:
		return "ARP"
	case EtherTypeVLAN:
		return "VLAN"
	case EtherTypeLLDP:
		return "LLDP"
	case EtherTypeMPLS:
		return "MPLS"
	case EtherTypeMPLSMC:
		return "MPLS-MC"
	default:
		return fmt.Sprintf("0x%04X", etherType)
	}
}
