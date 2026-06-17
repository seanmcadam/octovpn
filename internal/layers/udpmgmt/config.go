package udpmgmt

import (
	"net"
	"octovpn/internal/lib/defaults"
	"strconv"
)

type UdpClientConfig struct {
	Name string `json:"name"`           // The name of the UDP management layer, e.g., "UdpMgmt1"
	Host string `json:"host"`           // The host of the UDP management layer, e.g., "localhost"
	Ip   string `json:"ip,omitempty"`   // The IP address of the UDP management layer, e.g., "localhost"
	Port string `json:"port,omitempty"` // The port of the UDP management layer, e.g., "8080"
	Mtu  string `json:"mtu,omitempty"`  // The MTU of the UDP management layer, e.g., 1500
}

type UdpListenConfig struct {
	Name   string `json:"name"`             // The name of the UDP management layer, e.g., "UdpMgmt1"
	Device string `json:"device,omitempty"` // The device to listen on, e.g., "eth0"
	Ip     string `json:"ip,omitempty"`     // The IP address of the UDP management layer, e.g., "localhost"
	Port   string `json:"port,omitempty"`   // The port of the UDP management layer, e.g., "8080"
	Mtu    string `json:"mtu,omitempty"`    // The MTU of the UDP management layer, e.g., "1500"
}

func (z *UdpClientConfig) Target() (addr *net.UDPAddr) {
	addr = nil

	portInt, err := strconv.Atoi(z.Port)
	if err != nil {
		panic("invalid port in UdpClientConfig")
	}

	if z.Host != "" {
		ip, err := net.ResolveIPAddr("ip", z.Host)
		if err != nil {
			panic("invalid host in UdpClientConfig")
		}
		addr = &net.UDPAddr{
			IP:   ip.IP,
			Port: portInt,
		}
	} else if z.Ip != "" {
		addr = &net.UDPAddr{
			IP:   net.ParseIP(z.Ip),
			Port: portInt,
		}
	}
	return addr
}

func (z *UdpListenConfig) Target() (addr *net.UDPAddr) {
	addr = nil

	portInt, err := strconv.Atoi(z.Port)
	if err != nil {
		panic("invalid port in TcpListenConfig")
	}

	if z.Ip == "" {
		panic("invalid ip in TcpListenConfig")
	}

	addr = &net.UDPAddr{
		IP:   net.ParseIP(z.Ip),
		Port: portInt,
	}

	return addr
}


func TestUdpClientConfig() *UdpClientConfig {
	return &UdpClientConfig{
		Name: "TestUdpMgmtClient",
		Host: "localhost",
		Port: defaults.DefaultPort,
		Mtu:  defaults.DefaultUdpMtu,
	}
}

func TestUdpListenConfig() *UdpListenConfig {
	return &UdpListenConfig{
		Name:   "TestUdpMgmtListen",
		Device: "eth0",
		Ip:     "localhost",
		Port:   defaults.DefaultPort,
		Mtu:    defaults.DefaultUdpMtu,
	}
}
