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
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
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
func New(cx *ctx.Ctx, connmgrConfig settings.ConfigConnMgrStruct) (ret interfaces.LayerInterface, err error) {
	vpnerrors.CheckForNilFatal(cx)
	var ch chan interfaces.LayerInterface

	l := &ConnmgrStruct{
		connectionch: ch,
		connections:  lockmgr.NewMapLockUint[uint64, interfaces.LayerInterface](),
	}
	if err = l.LayerInit(cx, datatypes.PD_Connection, string(connmgrConfig.Name)); err != nil {
		return nil, err
	}

	if err = l.RegisterWithParent(datatypes.PD_Gateway, datatypes.PN_Empty); err != nil {
		return nil, err
	}

	go l.goRun()

	for _, connConfig := range connmgrConfig.Connection {
		var connch chan interfaces.LayerInterface
		if connch, err = network.New(cx, connConfig); err != nil {
			return nil, err
		}

		go func(l *ConnmgrStruct, connsh chan interfaces.LayerInterface) {
			for conn := range connch {
				if err := l.AddChild(conn); err != nil {
					loggy.Errorf("%s AddChild Error:%s", vpnerrors.FileLocationData(1), err)
				}
			}
		}(l, connch)
	}

	//
	// New Connections( cx, channel from lower layer ) (layers.LayerInterface, err)
	// Examine send and recv packets
	// Move complexity to the connections package
	//
	//cm := &ConnmgrStruct{
	//	connectionch: ch,
	//	connections:  lockmgr.NewMapLockUint[uint64, interfaces.LayerInterface](),
	//	//ping:         ping.New(cx, time.Millisecond*300, time.Millisecond*300).(*ping.PingStruct),
	//	//status:       status.New(cx).(*status.StatusStruct),
	//	//tracker:      tracker.New(cx, 3, time.Millisecond*200).(*tracker.TrackerStruct),
	//}

	return l, nil
}

func (c *ConnmgrStruct) goRun() {
	vpnerrors.CheckForNilFatal(c)
	for {
		select {
		case <-c.Cx.DoneChan():
			return
		case newch := <-c.connectionch:
			if newch == nil {
				return
			}
			c.connections.Add(newch.Serial(), newch)
			c.AddChild(newch)
			go func(newch interfaces.LayerInterface) {
				<-newch.DoneChan()
				c.connections.Delete(newch.Serial())
			}(newch)
		}
	}
}
