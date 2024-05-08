// Package Connenction Manager
// Organizes a single target connection over multiple network connections
// Monitors status of the network connections
// Receives packets from each network connection
// Send packets over 1 or more connections (1st available, random, best performing)
//
// Authentication
// To add connection ping
package connmgr

import (
	"net"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network"
)

//
// connmgr
//

type ConnmgrStruct struct {
	layers.LayerStruct
	id string
	//ping         *ping.PingStruct
	//status       *status.StatusStruct
	//tracker      *tracker.TrackerStruct
	connectionch chan interfaces.LayerInterface
	connections  *lockmgr.MapLockUint[uint64, interfaces.LayerInterface]
}

// Takes a configuration object
// Converts to network
// Calls new Network
// Waits on, and managed connections
// Multiplexes the connections
func New(cx *ctx.Ctx, server bool, addr net.Addr) (ret interfaces.LayerInterface, err error) {
	var ch chan interfaces.LayerInterface

	if server {
		ch, err = network.Server(cx, addr)
	} else {
		ch, err = network.Client(cx, addr)
	}

	if err != nil {
		return nil, err
	}

	//
	// New Connections( cx, channel from lower layer ) (layers.LayerInterface, err)
	// Examine send and recv packets
	// Move complexity to the connections package
	//
	cm := &ConnmgrStruct{
		connectionch: ch,
		connections:  lockmgr.NewMapLockUint[uint64, interfaces.LayerInterface](),
		//ping:         ping.New(cx, time.Millisecond*300, time.Millisecond*300).(*ping.PingStruct),
		//status:       status.New(cx).(*status.StatusStruct),
		//tracker:      tracker.New(cx, 3, time.Millisecond*200).(*tracker.TrackerStruct),
	}
	cm.LayerInit(cx, datatypes.PD_Connection, "ConMgr")

	cm.RegisterWithParent(datatypes.PD_Gateway, datatypes.PN_Empty)

	go cm.goRun()

	return cm, nil
}

func (c *ConnmgrStruct) goRun() {
	for {
		select {
		case <-c.Cx.DoneChan():
			return
		case newch := <-c.connectionch:
			if newch == nil {
				return
			}
			c.connections.Add(newch.Serial(), newch)
			go func(newch interfaces.LayerInterface) {
				<-newch.DoneChan()
				c.connections.Delete(newch.Serial())
			}(newch)
		}
	}
}
