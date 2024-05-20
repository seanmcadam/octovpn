package settings

import (
	"fmt"

	"github.com/seanmcadam/loggy"
)

type ConfigRouterStruct struct {
	Name         ConfigNameType          `json:"name"`
	Sites        []ConfigSiteStruct      `json:"sites"`
	Transports   []ConfigTransportStruct `json:"transports,omitempty"`
	StaticRoutes string                  `json:"staticroutes,omitempty"`
	Inactive     *bool                   `json:"inactive,omitempty"`
}

func NewConfigRouter(name ConfigNameType, sites []ConfigSiteStruct, transports []ConfigTransportStruct) (config ConfigRouterStruct) {
	config = ConfigRouterStruct{
		Name:         name,
		Sites:        sites,
		Transports:   transports,
		StaticRoutes: "",
		Inactive:     new(bool),
	}
	return config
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

	for i, site := range c.Sites {
		if err = site.Name.validate(); err != nil {
			return fmt.Errorf("ConfigRouterValidate: Site[%d] %s", i, err)
		}
		if err = site.validate(); err != nil {
			loggy.Errorf("[%d]%s: %s", i, site.Name, err)
			return err
		}
	}
	if len(c.Transports) > 0 {
		for i, transport := range c.Transports {
			if err = transport.Name.validate(); err != nil {
				return fmt.Errorf("ConfigRouterValidate: Transport[%d] %s", i, err)
			}
			if err = transport.validate(); err != nil {
				loggy.Errorf("[%d]%s: %s", i, transport.Name, err)
				return err
			}
		}
	}

	return nil
}
