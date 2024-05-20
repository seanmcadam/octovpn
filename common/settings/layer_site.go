package settings

import "github.com/seanmcadam/loggy"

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

func (site ConfigSiteStruct) validate() (err error) {
	if len(site.Name) == 0 {
		return loggy.Err("Not Site Name")
	}

	if len(site.Connmgr) == 0 {
		return loggy.Err("Need One Server or Client Connection specified")
	}

	for _, connmgr := range site.Connmgr {
		if err = connmgr.validate(); err != nil {
			return err
		}
	}

	if err = site.Mtu.validate(); err != nil {
		return err
	}

	return nil
}
