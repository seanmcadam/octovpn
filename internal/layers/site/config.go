package site

import (
	"octovpn/internal/layers/localnet"
	"octovpn/internal/layers/transport"
)

const (
	defaultSiteTapName = "DefaultSiteTap"
	defaultSiteTunName = "DefaultSiteTun"
	defaultSiteSinkName = "DefaultSiteSink"
	defaultSiteTransTcpClientName = "DefaultSiteTransTcpClient"
	defaultSiteTransTcpListenName = "DefaultSiteTransTcpListen"
	defaultSiteTransUdpClientName = "DefaultSiteTransUdpClient"
	defaultSiteTransUdpListenName = "DefaultSiteTransUdpListen"
	defaultSiteTransGreClientName = "DefaultSiteTransGreClient"
	defaultSiteTransGreListenName = "DefaultSiteTransGreListen"
)
type SiteConfig struct {
	Name      string                       `json:"name"`                // The name of the site, e.g., "Site1"
	Tap       *localnet.TapConfig          `json:"tap,omitempty"`       // The local network configurations, e.g., [{"name": "LocalNet1", "ip": "LocalNet1"}]
	Tun       *localnet.TunConfig          `json:"tun,omitempty"`       // The TUN interface configurations, e.g., [{"name": "MyTun", "ip": "MyTun"}]
	Sink      *localnet.SinkConfig         `json:"sink,omitempty"`      // The SINK interface configurations, e.g., [{"name": "MySink", "ip": "MySink"}]
	Transport []*transport.TransportConfig `json:"transport,omitempty"` // The transport configurations, e.g., [{"name": "Transport1", "ip": "Transport1"}]
}

func DefaultSiteTapConfig() *SiteConfig {
	return &SiteConfig{
		Name: defaultSiteTapName,
		Tap:  localnet.DefaultTapConfig(),
	}
}

func DefaultSiteTunConfig() *SiteConfig {
	return &SiteConfig{
		Name: defaultSiteTunName,
		Tun:  localnet.DefaultTunConfig(),
	}
}

func DefaultSiteSinkConfig() *SiteConfig {
	return &SiteConfig{
		Name: defaultSiteSinkName,
		Sink: localnet.DefaultSinkConfig(),
	}
}

func DefaultSiteTransTcpClientConfig() *SiteConfig {
	return &SiteConfig{
		Name: defaultSiteTransTcpClientName,
		Transport: []*transport.TransportConfig{
			transport.DefaultTcpClientTransportConfig(),
		},
	}
}

func DefaultSiteTransTcpListenConfig() *SiteConfig {
	return &SiteConfig{
		Name: defaultSiteTransTcpListenName,
		Transport: []*transport.TransportConfig{
			transport.DefaultTcpListenTransportConfig(),
		},
	}
}