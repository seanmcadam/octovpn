package site

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/internal/connmgr"
	"github.com/seanmcadam/octovpn/interfaces"
)

//
// site
//

type SiteStruct struct {
	layers.LayerStruct
	id           string
	connectionch chan interfaces.LayerInterface
	connections  *lockmgr.MapLockUint[uint64, interfaces.LayerInterface]
}

// Takes a configuration object
// Converts to network
// Calls new Network
// Waits on, and managed connections
// Multiplexes the connections
func New(cx *ctx.Ctx, siteConfig settings.ConfigSiteStruct) (ret interfaces.LayerInterface, err error) {
	var ch chan interfaces.LayerInterface

	s := &SiteStruct{
		connectionch: ch,
		connections:  lockmgr.NewMapLockUint[uint64, interfaces.LayerInterface](),
	}
	s.LayerInit(cx, datatypes.PD_Connection, string(siteConfig.Name))

	s.RegisterWithParent(datatypes.PD_Gateway, datatypes.PN_Empty)

	go s.goRun()

	for _, connmgrConfig := range siteConfig.Connmgr {
		var cmgr interfaces.LayerInterface
		if cmgr, err = connmgr.New(cx, connmgrConfig); err != nil {
			return nil, err
		}
		s.AddChild(cmgr)
	}

	return s, nil
}

func (s *SiteStruct) goRun() {
	for {
		select {
		case <-s.Cx.DoneChan():
			return
		case newch := <-s.connectionch:
			if newch == nil {
				return
			}
			s.connections.Add(newch.Serial(), newch)
			go func(newch interfaces.LayerInterface) {
				<-newch.DoneChan()
				s.connections.Delete(newch.Serial())
			}(newch)
		}
	}
}
