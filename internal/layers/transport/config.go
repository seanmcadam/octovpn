package transport

import (
	"octovpn/internal/layers/tcpmgmt"
	"octovpn/internal/layers/udpmgmt"
)

type TransportConfig struct {
	Name      string                   `json:"name"`                 // The name of the transport, e.g., "Transport1"
	TcpClient []*tcpmgmt.TcpClientConfig `json:"tcp_client,omitempty"` // TCP client configuration
	TcpListen []*tcpmgmt.TcpListenConfig `json:"tcp_listen,omitempty"` // TCP listen configuration
	UdpClient []*udpmgmt.UdpClientConfig `json:"udp_client,omitempty"` // UDP client configuration
	UdpListen []*udpmgmt.UdpListenConfig `json:"udp_listen,omitempty"` // UDP listen configuration
}

func DefaultTcpClientTransportConfig() *TransportConfig {
	return &TransportConfig{
		Name:      "TestTcpClientTransport",
		TcpClient: []*tcpmgmt.TcpClientConfig{tcpmgmt.TestTcpClientConfig()},
	}
}

func DefaultTcpListenTransportConfig() *TransportConfig {
	return &TransportConfig{
		Name:      "TestTcpListenTransport",
		TcpListen: []*tcpmgmt.TcpListenConfig{tcpmgmt.TestTcpListenConfig()},
	}
}

func DefaultUdpClientTransportConfig() *TransportConfig {
	return &TransportConfig{
		Name:      "TestUdpClientTransport",
		UdpClient: []*udpmgmt.UdpClientConfig{udpmgmt.TestUdpClientConfig()},
	}
}

func DefaultUdpListenTransportConfig() *TransportConfig {
	return &TransportConfig{
		Name:      "TestUdpListenTransport",
		UdpListen: []*udpmgmt.UdpListenConfig{udpmgmt.TestUdpListenConfig()},
	}
}
