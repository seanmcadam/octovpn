package settings

import (
	"github.com/seanmcadam/octovpn/common/vpnerrors"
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
	if err = vpnerrors.CheckForNil(c); err != nil {
		return vpnerrors.NewErrConfigRouter("Nil Ptr")
	}

	if err = c.Name.validate(); err != nil {
		return vpnerrors.NewErrConfigRouter("Name")
	}

	if len(c.Sites) == 0 {
		return vpnerrors.NewErrConfigRouter("Not Sites Defined")
	}

	for _, site := range c.Sites {
		if err = site.validate(); err != nil {
			return vpnerrors.NewErrConfigRouter("Name:%s\n%s", c.Name, err)
		}
	}
	if len(c.Transports) > 0 {
		for _, transport := range c.Transports {
			if err = transport.validate(); err != nil {
				return vpnerrors.NewErrConfigRouter("Name:%s\n%s", c.Name, err)
			}
		}
	}

	return nil
}
