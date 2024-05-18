package transport

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
)

//
// transport
//

type TransportStruct struct {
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
func New(cx *ctx.Ctx, transportConfig settings.ConfigTransportStruct) (ret interfaces.LayerInterface, err error) {
	var ch chan interfaces.LayerInterface

	ts := &TransportStruct{
		connectionch: ch,
		connections:  lockmgr.NewMapLockUint[uint64, interfaces.LayerInterface](),
	}
	ts.LayerInit(cx, datatypes.PD_Connection, string(transportConfig.Name))

	ts.RegisterWithParent(datatypes.PD_Gateway, datatypes.PN_Empty)

	go ts.goRun()

	// Setup Interface

	return ts, nil
}

func (ts *TransportStruct) goRun() {
	for {
		select {
		case <-ts.Cx.DoneChan():
			return
		case newch := <-ts.connectionch:
			if newch == nil {
				return
			}
			ts.connections.Add(newch.Serial(), newch)
			go func(newch interfaces.LayerInterface) {
				<-newch.DoneChan()
				ts.connections.Delete(newch.Serial())
			}(newch)
		}
	}
}
