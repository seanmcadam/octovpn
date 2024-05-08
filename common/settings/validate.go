package settings

import (
	"fmt"

	"github.com/seanmcadam/loggy"
)

func (n ConfigNameType) validate() error {
	if len(n) == 0 {
		return fmt.Errorf("Empty Name Value")
	}
	return nil
}

func (c *ConfigRouterStruct) Validate() (err error) {
	if c == nil {
		loggy.FatalStack("nil method ptr")
	}

	if err = c.Name.validate(); err != nil {
		return fmt.Errorf("ConfigRouterValidate: %s", err)
	}

	if len(c.Sites) == 0 {
		return loggy.Err("ConfigRouterValidate: No Sites defined")
	}

	if len(c.Transports) == 0 {
		//loggy.Debug("No Transports defined")
	}

	for i, site := range c.Sites {
		if err = site.Name.validate(); err != nil {
			return fmt.Errorf("ConfigRouterValidate: Site[%d] %s", i, err)
		}
		if err = site.validate(); err != nil {
			// loggy.Errorf("[%d]%s: %s", i, site.Name, err)
			return err
		}
	}
	if len(c.Transports) > 0 {
		for i, transport := range c.Transports {
			if err = transport.Name.validate(); err != nil {
				return fmt.Errorf("ConfigRouterValidate: Transport[%d] %s", i, err)
			}
			if err = transport.validate(); err != nil {
				// loggy.Errorf("[%d]%s: %s", i, transport.Name, err)
				return err
			}
		}
	}

	return nil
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

func (transport ConfigTransportStruct) validate() (err error) {
	return nil
}

func (connection ConfigConnMgrStruct) validate() (err error) {

	if len(connection.Name) == 0 {
		return loggy.Err("Server Name Required")
	}

	return nil
}

func (mtu ConfigMtuType) validate() (err error) {

	if mtu < ConfigMtuMin || mtu > ConfigMtuMax {
		return loggy.Errf("MTU Size:%d outside the MIN/MAX boundries %d/%d", mtu, ConfigMtuMin, ConfigMtuMax)
	}

	return nil
}

func (port ConfigPortType) validate() (err error) {

	if port < ConfigPortMin || port > ConfigPortMax {
		return loggy.Errf("MTU Size:%d outside the MIN/MAX boundries %d/%d", port, ConfigPortMin, ConfigPortMax)
	}

	return nil
}

func (proto ConfigProtoType) validate() (err error) {
	if string(proto) == "" {
		return loggy.Errf("Protocol Required")
	}

	switch proto {
	case TCP:
	case TCP4:
	case TCP6:
	case UDP:
	case UDP4:
	case UDP6:
	default:
		return loggy.Errf("Unknown Protocol:%s", proto)
	}

	return nil
}
