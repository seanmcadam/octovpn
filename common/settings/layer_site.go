package settings

import (
	"github.com/seanmcadam/octovpn/common/vpnerrors"
)

type ConfigSiteStruct struct {
	Name      ConfigNameType        `json:"name"`
	Connmgr   []ConfigConnMgrStruct `json:"connmgr"`
	Mtu       *ConfigMtuType        `json:"mtu,omitempty"`
	Inactive  *bool                 `json:"inactive,omitempty"`
	NoPing    *bool                 `json:"noping,omitempty"`
	NoTracker *bool                 `json:"notracker,omitempty"`
	NoStatus  *bool                 `json:"nostatus,omitempty"`
}

func NewConfigSite(name ConfigNameType, connmgr []ConfigConnMgrStruct, mtu *ConfigMtuType) (config ConfigSiteStruct) {
	config = ConfigSiteStruct{
		Name:    name,
		Connmgr: connmgr,
		Mtu:     mtu,
	}
	return config
}

func (s ConfigSiteStruct) validate() (err error) {
	if err = vpnerrors.CheckForNil(s); err != nil {
		return vpnerrors.NewErrConfigSite("Nil Ptr")
	}

	if err = s.Name.validate(); err != nil {
		return vpnerrors.NewErrConfigSite("Name")
	}

	if len(s.Connmgr) == 0 {
		return vpnerrors.NewErrConfigSite("No Connmgr defined")
	}

	if s.Mtu != nil {
		if err = s.Mtu.validate(); err != nil {
			return vpnerrors.NewErrConfigSite("Name:%s\n%s", s.Name, err)
		}
	}

	for _, connmgr := range s.Connmgr {
		if err = connmgr.validate(); err != nil {
			return vpnerrors.NewErrConfigSite("Name:%s\n%s", s.Name, err)
		}
	}

	return nil
}
