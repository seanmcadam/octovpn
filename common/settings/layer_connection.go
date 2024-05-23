package settings

import (
	"fmt"

	"github.com/seanmcadam/octovpn/common/vpnerrors"
)

type ConfigConnectionStruct struct {
	Name      ConfigNameType    `json:"name"`
	Server    *bool             `json:"server,omitempty"`
	Proto     ConfigProtoType   `json:"proto"`
	Host      ConfigHostType    `json:"host"`
	Port      ConfigPortType    `json:"port"`
	Mtu       *ConfigMtuType    `json:"mtu,omitempty"`
	Auth      *ConfigAuthType   `json:"auth,omitempty"`
	Ping      *ConfigPingStruct `json:"ping,omitempty"`
	NoTracker *bool             `json:"notracker,omitempty"`
	NoStatus  *bool             `json:"nostatus,omitempty"`
	Inactive  *bool             `json:"inactive,omitempty"`
}

func (c ConfigConnectionStruct) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c ConfigConnectionStruct) validate() (err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return vpnerrors.NewErrConfigConnection("Nil Ptr")
	}

	//if c.Inactive != nil && *c.Inactive == true {
	//	return vpnerrors.NewErrConfigConnection(fmt.Sprintf("Connection %s is Inactive", c.Name))
	//}

	if err = c.Name.validate(); err != nil {
		return vpnerrors.NewErrConfigConnection("Name:%s", c.Name)
	}
	if err = c.Proto.validate(); err != nil {
		return vpnerrors.NewErrConfigConnection("Proto")
	}
	if err = c.Host.validate(); err != nil {
		return vpnerrors.NewErrConfigConnection("Host")
	}
	if err = c.Port.validate(); err != nil {
		return vpnerrors.NewErrConfigConnection("Port")
	}
	if c.Mtu != nil {
		if err = c.Mtu.validate(); err != nil {
			return vpnerrors.NewErrConfigConnection("MTU")
		}
	}
	if c.Auth != nil {
		if err = c.Auth.validate(); err != nil {
			return vpnerrors.NewErrConfigConnection("Auth")
		}
	}
	if c.Ping != nil {
		if err = c.Ping.validate(); err != nil {
			return vpnerrors.NewErrConfigConnection("Name:%s\n%s", c.Name, err)
		}
	}
	return nil
}

func NewConnectionStruct(
	name ConfigNameType,
	server *bool,
	proto ConfigProtoType,
	host ConfigHostType,
	port ConfigPortType,
	mtu *ConfigMtuType,
	auth *ConfigAuthType,
	ping *ConfigPingStruct,
	inactive *bool) (c *ConfigConnectionStruct, err error) {

	if err = name.validate(); err != nil {
		return nil, err
	}
	
	if err = proto.validate(); err != nil {
		return nil, err
	}

	if err = host.validate(); err != nil {
		return nil, err
	}

	if err = port.validate(); err != nil {
		return nil, err
	}

	if auth != nil {
		if err = auth.validate(); err != nil {
			return nil, err
		}
	}

	if ping != nil {
		if err = ping.validate(); err != nil {
			return nil, err
		}
	}

	c = &ConfigConnectionStruct{
		Name:     name,
		Server:   server,
		Proto:    proto,
		Host:     host,
		Port:     port,
		Mtu:      mtu,
		Auth:     auth,
		Ping:     ping,
		Inactive: inactive,
	}

	return c, nil
}
