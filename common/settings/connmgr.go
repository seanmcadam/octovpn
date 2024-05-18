package settings

import "github.com/seanmcadam/loggy"

type ConfigConnMgrStruct struct {
	Name       ConfigNameType         `json:"name"`
	Connection ConfigConnectionStruct `json:"connection"`
	Mtu        *ConfigMtuType         `json:"mtu,omitempty"`
	Inactive   *bool                  `json:"inactive,omitempty"`
}

func (connection ConfigConnMgrStruct) validate() (err error) {

	if len(connection.Name) == 0 {
		return loggy.Err("Server Name Required")
	}

	return nil
}
