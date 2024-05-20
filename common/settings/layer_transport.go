package settings

type ConfigTransportStruct struct {
	Name      ConfigNameType  `json:"name"`
	Interface string          `json:"interface"`
	IPv4      *ConfigIPv4Type `json:"ipv4,omitempty"`
	IPv6      *ConfigIPv6Type `json:"ipv6,omitempty"`
	Inactive  *bool           `json:"inactive,omitempty"`
}


func (transport ConfigTransportStruct) validate() (err error) {
	return nil
}
