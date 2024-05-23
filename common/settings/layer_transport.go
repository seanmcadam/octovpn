package settings

import "github.com/seanmcadam/octovpn/common/vpnerrors"

type ConfigTransportStruct struct {
	Name      ConfigNameType  `json:"name"`
	Interface string          `json:"interface"`
	IPv4      *ConfigIPv4Type `json:"ipv4,omitempty"`
	IPv6      *ConfigIPv6Type `json:"ipv6,omitempty"`
	Inactive  *bool           `json:"inactive,omitempty"`
}

func (t ConfigTransportStruct) validate() (err error) {
	if err = vpnerrors.CheckForNil(t); err != nil {
		return vpnerrors.NewErrConfigTransport("Nil Ptr")
	}

	// return vpnerrors.NewErrConfigSite("Name:%s\n%s", s.Name, err)

	return nil
}
