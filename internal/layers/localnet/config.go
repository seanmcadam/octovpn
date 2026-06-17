package localnet

// Layer 2 TAP interface configuration -> Ethernet Packet
type TapConfig struct {
	Name string `json:"name"`           // The name of the TAP interface, e.g., "MyTap"
	Ip   string `json:"ip,omitempty"`   // The IP address of the TAP interface, e.g., "10.0.0.1"
	Mask string `json:"mask,omitempty"` // The IP address of the TAP interface, e.g., "10.0.0.1"
	MTU  int    `json:"mtu,omitempty"`  // The MTU of the TAP interface, e.g., 1500
}

// Layer 3 TUN interface configuration -> IP Packet
type TunConfig struct {
	Name string `json:"name"`           // The name of the TUN interface, e.g., "MyTun"
	Ip   string `json:"ip,omitempty"`   // The IP address of the TUN interface, e.g., "
	Mask string `json:"mask,omitempty"` // The IP address of the TAP interface, e.g., "10.0.0.1"
	MTU  int    `json:"mtu,omitempty"`  // The MTU of the TUN interface, e.g., 1500
}

// Layer 2 SINK interface configuration -> Drop all packets
type SinkConfig struct {
	Name string `json:"name"`           // The name of the TUN interface, e.g., "MyTun"
	Ip   string `json:"ip,omitempty"`   // The IP address of the TUN interface, e.g., "
	Mask string `json:"mask,omitempty"` // The IP address of the TAP interface, e.g., "10.0.0.1"
	MTU  int    `json:"mtu,omitempty"`  // The MTU of the TUN interface, e.g., 1500
}

func DefaultTapConfig() *TapConfig {
	return &TapConfig{
		Name: "DefaultTap",
		Ip:   "10.0.0.1",
		Mask: "255.255.255.0",
		MTU:  1500,
	}
}

func DefaultTunConfig() *TunConfig {
	return &TunConfig{
		Name: "DefaultTun",
		Ip:   "10.0.0.2",
		Mask: "255.255.255.0",
		MTU:  1500,
	}
}

func DefaultSinkConfig() *SinkConfig {
	return &SinkConfig{
		Name: "DefaultSink",
		Ip:   "10.255.255.1",
		Mask: "255.255.255.255",
		MTU:  1500,
	}
}
