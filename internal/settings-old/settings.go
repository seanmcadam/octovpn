package settings


type ConnectionStruct struct {
	Name   string          `json:"name"`
	Width  ConfigWidthType `json:"width,omitempty"`
	Proto  ConfigProtoType `json:"proto"`
	Host   string          `json:"host"`
	Port   ConfigPortType  `json:"port"`
	Mtu    ConfigMtuType   `json:"mtu,omitempty"`
	Auth   string          `json:"auth,omitempty"`
}

type ConfigSiteStruct struct {
	Sitename string             `json:"sitename"`
	Width    ConfigWidthType    `json:"width,omitempty"`
	Servers  []ConnectionStruct `json:"servers,omitempty"`
	Clients  []ConnectionStruct `json:"clients,omitempty"`
	Mtu      ConfigMtuType      `json:"mtu,omitempty"`
}

//
// This Node
// What sites am I connected with
//
type ConfigStruct struct {
	NodeName string             `json:"nodename"`
	Sites    []ConfigSiteStruct `json:"sites"`
}

func (c ConfigProtoType) String() string {
	return string(c)
}

func (c ConfigEndpointNameType) String() string {
	return string(c)
}
