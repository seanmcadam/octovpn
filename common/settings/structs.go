package settings

type ConfigNameType string
type ConfigInterfaceType string
type ConfigProtoType string
type ConfigEndpointNameType string
type ConfigIPv4Type string
type ConfigIPv6Type string
type ConfigPortType uint16
type ConfigMtuType uint16

const TUN ConfigInterfaceType = "tun"
const TAP ConfigInterfaceType = "tap"
const TCP ConfigProtoType = "tcp"
const TCP4 ConfigProtoType = "tcp4"
const TCP6 ConfigProtoType = "tcp6"
const UDP ConfigProtoType = "udp"
const UDP4 ConfigProtoType = "udp4"
const UDP6 ConfigProtoType = "udp6"
const ConfigMtuMin ConfigMtuType = 512
const ConfigMtuMax ConfigMtuType = 1520
const ConfigPortMin ConfigPortType = 1024
const ConfigPortMax ConfigPortType = 65534

type ConfigConnectionStruct struct {
	Name     ConfigNameType  `json:"name"`
	Proto    ConfigProtoType `json:"proto"`
	Host     string          `json:"host"`
	Port     ConfigPortType  `json:"port"`
	Mtu      *ConfigMtuType  `json:"mtu,omitempty"`
	Auth     *string         `json:"auth,omitempty"`
	Inactive *bool           `json:"inactive,omitempty"`
}

type ConfigConnMgrStruct struct {
	Name     ConfigNameType           `json:"name"`
	Servers  []ConfigConnectionStruct `json:"servers,omitempty"`
	Clients  []ConfigConnectionStruct `json:"clients,omitempty"`
	Mtu      *ConfigMtuType           `json:"mtu,omitempty"`
	Inactive *bool                    `json:"inactive,omitempty"`
}

type ConfigSiteStruct struct {
	Name     ConfigNameType        `json:"name"`
	Connmgr  []ConfigConnMgrStruct `json:"connmgr"`
	Mtu      *ConfigMtuType        `json:"mtu,omitempty"`
	Inactive *bool                 `json:"inactive,omitempty"`
}

type ConfigTransportStruct struct {
	Name      ConfigNameType  `json:"name"`
	Interface string          `json:"interface"`
	IPv4      *ConfigIPv4Type `json:"ipv4,omitempty"`
	IPv6      *ConfigIPv6Type `json:"ipv6,omitempty"`
	Inactive  *bool           `json:"inactive,omitempty"`
}

type ConfigRouterStruct struct {
	Name         ConfigNameType          `json:"name"`
	Sites        []ConfigSiteStruct      `json:"sites"`
	Transports   []ConfigTransportStruct `json:"transports,omitempty"`
	StaticRoutes string                  `json:"staticroutes,omitempty"`
	Inactive     *bool                   `json:"inactive,omitempty"`
}

func (c ConfigProtoType) String() string {
	return string(c)
}

func (c ConfigEndpointNameType) String() string {
	return string(c)
}
