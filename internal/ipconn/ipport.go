package ipconn

import (
	"fmt"
	"net"
)

type IPProtoType string
type IPType *net.IPAddr
type IPMtuType uint16
type IPPortType uint16

const (
	IPProtoTCP      IPProtoType = "tcp"
	IPProtoTCP4     IPProtoType = "tcp4"
	IPProtoTCP4Only IPProtoType = "tcp4-only"
	IPProtoTCP6     IPProtoType = "tcp6"
	IPProtoTCP6Only IPProtoType = "tcp6-only"
	IPProtoUDP      IPProtoType = "udp"
	IPProtoUDP4     IPProtoType = "udp4"
	IPProtoUDP4Only IPProtoType = "udp4-only"
	IPProtoUDP6     IPProtoType = "udp6"
	IPProtoUDP6Only IPProtoType = "udp6-only"
	IPProtoDefault  IPProtoType = IPProtoTCP
	IPMtuDefault    IPMtuType   = 1500 // Default MTU for Ethernet
)

var ANY_IP = net.IP("0.0.0.0")
var LOOPBACK_IP = net.IP("127.0.0.1")

type IPPortStruct struct {
	IP    IPType
	Port  IPPortType
	Proto IPProtoType
}

func NewIPPort(proto IPProtoType, ip IPType, port IPPortType) (*IPPortStruct, error) {
	if ip == nil {
		return nil, fmt.Errorf("NewIPPort: nil IP provided")
	}
	if port == 0 || port == 65535 {
		return nil, fmt.Errorf("NewIPPort: port cannot be 0 or 65535")
	}

	return &IPPortStruct{
		IP:    ip,
		Port:  port,
		Proto: proto,
	}, nil
}

func NewIPPortHost(proto IPProtoType, host string, port IPPortType) (*IPPortStruct, error) {
	if host == "" {
		return nil, fmt.Errorf("NewIPPort: no host provided")
	}
	if port == 0 || port == 65535 {
		return nil, fmt.Errorf("NewIPPort: port cannot be 0 or 65535")
	}

	ipa, err := net.ResolveIPAddr("ip", host)
	if err != nil {
		return nil, fmt.Errorf("NewIPPort: ResolveIPAddr failed: %w", err)
	}
	if ipa == nil || ipa.IP == nil {
		return nil, fmt.Errorf("NewIPPort: ResolveIPAddr returned nil IP for host %s", host)
	}

	return &IPPortStruct{
		IP:    IPType(ipa),
		Port:  port,
		Proto: proto,
	}, nil
}
