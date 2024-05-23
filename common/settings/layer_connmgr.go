package settings

import (
	"github.com/seanmcadam/octovpn/common/vpnerrors"
)

type ConfigConnMgrStruct struct {
	Name       ConfigNameType           `json:"name"`
	Connection []ConfigConnectionStruct `json:"connection"`
	Mtu        *ConfigMtuType           `json:"mtu,omitempty"`
	Inactive   *bool                    `json:"inactive,omitempty"`
	NoPing     *bool                    `json:"noping,omitempty"`
	NoTracker  *bool                    `json:"notracker,omitempty"`
	NoStatus   *bool                    `json:"nostatus,omitempty"`
}

func (c ConfigConnMgrStruct) validate() (err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return vpnerrors.NewErrConfigConnmgr("Nil Ptr")
	}

	if err = c.Name.validate(); err != nil {
		return vpnerrors.NewErrConfigConnmgr("Name")
	}

	if c.Mtu != nil {
		if err = c.Mtu.validate(); err != nil {
			return vpnerrors.NewErrConfigConnmgr("Name:%s\n%s", c.Name, err)
		}
	}

	if len(c.Connection) == 0 {
		return vpnerrors.NewErrConfigConnmgr("Name:%s\nNo Connections Defined", c.Name)

	}

	for _, conn := range c.Connection {
		if err = conn.validate(); err != nil {
			return vpnerrors.NewErrConfigConnmgr("Name:%s\n%s", c.Name, err)
		}
	}

	return nil
}
