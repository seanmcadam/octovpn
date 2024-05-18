// Package Connenction Manager
// Organizes a single target connection over multiple network connections
// Monitors status of the network connections
// Receives packets from each network connection
// Send packets over 1 or more connections (1st available, random, best performing)
//
// Authentication
// To add connection ping
package router

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/site"
	"github.com/seanmcadam/octovpn/internal/transport"
)

//
// connmgr
//

type RouterStruct struct {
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
func New(cx *ctx.Ctx, router *settings.ConfigRouterStruct) (ret interfaces.LayerInterface, err error) {
	var ch chan interfaces.LayerInterface

	if *router.Inactive {
		loggy.Fatalf("Inactive Router Config for %s", router.Name)
	}

	// Process Static Routes

	//
	r := &RouterStruct{
		connectionch: ch,
		connections:  lockmgr.NewMapLockUint[uint64, interfaces.LayerInterface](),
	}
	r.LayerInit(cx, datatypes.PD_Connection, string(router.Name))

	//r.RegisterWithParent(datatypes.PD_Gateway, datatypes.PN_Empty)

	go r.goRun()

	for _, tranConfig := range router.Transports {
		var newt interfaces.LayerInterface
		if newt, err = transport.New(cx, tranConfig); err != nil {
			return nil, err
		}

		r.AddChild(newt)
	}

	for _, siteConfig := range router.Sites {
		var news interfaces.LayerInterface
		if news, err = site.New(cx, siteConfig); err != nil {
			return nil, err
		}
		r.AddChild(news)
	}

	return r, nil
}

func (r *RouterStruct) goRun() {
	for {
		select {
		case <-r.Cx.DoneChan():
			return
		case newch := <-r.connectionch:
			if newch == nil {
				return
			}
			r.connections.Add(newch.Serial(), newch)
			go func(newch interfaces.LayerInterface) {
				<-newch.DoneChan()
				r.connections.Delete(newch.Serial())
			}(newch)
		}
	}
}
