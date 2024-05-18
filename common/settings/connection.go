package settings

import (
	"fmt"

	"github.com/seanmcadam/loggy"
)

type ConfigConnectionStruct struct {
	Name     ConfigNameType  `json:"name"`
	Server   bool            `json:"server"`
	Proto    ConfigProtoType `json:"proto"`
	Host     ConfigHostType  `json:"host"`
	Port     ConfigPortType  `json:"port"`
	Mtu      *ConfigMtuType  `json:"mtu,omitempty"`
	Auth     *ConfigAuthType `json:"auth,omitempty"`
	Inactive *bool           `json:"inactive,omitempty"`
}

func (c ConfigConnectionStruct) Address() string{
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c ConfigConnectionStruct) validateFatal() {
	if err := c.validate(); err != nil {
		loggy.Fatalf("%s", err)
	}
}

func (c ConfigConnectionStruct) validate() (err error) {
	if c.Inactive != nil && *c.Inactive == true {
		return fmt.Errorf("Client:%s is inactive", c.Name)
	}
	if err = c.Name.validate(); err != nil {
		return err
	}
	if err = c.Proto.validate(); err != nil {
		return err
	}
	if err = c.Host.validate(); err != nil {
		return err
	}
	if err = c.Port.validate(); err != nil {
		return err
	}
	if c.Mtu != nil {
		if err = c.Mtu.validate(); err != nil {
			return err
		}
	}
	if c.Auth != nil {
		if err = c.Auth.validate(); err != nil {
			return err
		}
	}
	return nil
}

func NewConnectionStruct(
	name ConfigNameType,
	server bool,
	proto ConfigProtoType,
	host ConfigHostType,
	port ConfigPortType,
	mtu *ConfigMtuType,
	auth *ConfigAuthType,
	inactive *bool) (c *ConfigConnectionStruct) {

	name.validateFatal()
	proto.validateFatal()
	host.validateFatal()
	port.validateFatal()
	mtu.validateFatal()
	auth.validateFatal()

	c = &ConfigConnectionStruct{
		Name:     name,
		Server:   server,
		Proto:    proto,
		Host:     host,
		Port:     port,
		Mtu:      mtu,
		Auth:     auth,
		Inactive: inactive,
	}

	return c
}
