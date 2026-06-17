package tcpmgmt

import (
	"net"
	"octovpn/internal/lib/defaults"
	"math/rand"
	"strconv"
)

type TcpClientConfig struct {
	Name string `json:"name"`           // The name of the client, e.g., "MyClient"
	Host string `json:"host,omitempty"` // The target address to connect to, e.g., "server.com"
	Ip   string `json:"ip,omitempty"`   // The target address to connect to, e.g., "127.0.0.1"
	Port string `json:"port,omitempty"` // The target port to connect to, e.g., "8080"
	Mtu  string `json:"mtu,omitempty"`  // The maximum transmission unit, e.g., "1500"
}

type TcpListenConfig struct {
	Name   string `json:"name"`             // The name of the TCP listener, e.g., "TCPListener1"
	Device string `json:"device,omitempty"` // The device to listen on, e.g., "eth0"
	Ip     string `json:"ip,omitempty"`     // The IP address of the TCP listener, e.g., "localhost"
	Port   string `json:"port,omitempty"`   // The port of the TCP listener, e.g., "8080"
	Mtu    string `json:"mtu,omitempty"`    // The MTU of the TCP listener, e.g., 1500
}

func (z *TcpClientConfig) Target() (addr *net.TCPAddr) {
	addr = nil

	portInt, err := strconv.Atoi(z.Port)
	if err != nil {
		panic("invalid port in TcpClientConfig")
	}

	if z.Host != "" {
		ip, err := net.ResolveIPAddr("ip", z.Host)
		if err != nil {
			panic("invalid host in TcpClientConfig")
		}
		addr = &net.TCPAddr{
			IP:   ip.IP,
			Port: portInt,
		}
	} else if z.Ip != "" {
		addr = &net.TCPAddr{
			IP:   net.ParseIP(z.Ip),
			Port: portInt,
		}
	}
	return addr
}

func (z *TcpListenConfig) Target() (addr *net.TCPAddr) {
	addr = nil

	portInt, err := strconv.Atoi(z.Port)
	if err != nil {
		panic("invalid port in TcpListenConfig")
	}

	if z.Ip == "" {
		panic("invalid ip in TcpListenConfig")
	}

	addr = &net.TCPAddr{
		IP:   net.ParseIP(z.Ip),
		Port: portInt,
	}

	return addr
}

func TestTcpClientConfig() *TcpClientConfig {
	return &TcpClientConfig{
		Name: "TestTcpClient",
		Host: "localhost",
		Port: defaults.DefaultPort,
		Mtu:  defaults.DefaultTcpMtu,
	}
}

func TestTcpListenConfig() *TcpListenConfig {
	return &TcpListenConfig{
		Name:   "TestTcpListen",
		Device: "eth0",
		Ip:     "localhost",
		Port:   defaults.DefaultPort,
		Mtu:    defaults.DefaultTcpMtu,
	}
}

func TCPConfigPair() (serverConfig *TcpListenConfig, clientConfig *TcpClientConfig, err error) {
	port := rand.Intn(2000) + 50000

	serverConfig = &TcpListenConfig{
		Name: "TestTcpListenConfig",
		Ip:   "127.0.0.1",
		Port: strconv.Itoa(port),
	}

	clientConfig = &TcpClientConfig{
		Name: "TestTcpClientConfig",
		Ip:   "127.0.0.1",
		Port: strconv.Itoa(port),
	}

	return serverConfig, clientConfig, nil
}

