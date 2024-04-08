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
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network"
	"github.com/seanmcadam/octovpn/internal/ping"
	"github.com/seanmcadam/octovpn/internal/status"
	"github.com/seanmcadam/octovpn/internal/tracker"
)

//
// connmgr
//

type ConnmgrStruct struct {
	layers.LayerStruct
	id           string
	ping         *ping.PingStruct
	status       *status.StatusStruct
	tracker      *tracker.TrackerStruct
	connectionch chan interfaces.LayerInterface
	connections  lockmgr.MapUint[uint64, interfaces.LayerInterface]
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
		ping:         ping.New(cx, time.Millisecond*300, time.Millisecond*300).(*ping.PingStruct),
		status:       status.New(cx).(*status.StatusStruct),
		tracker:      tracker.New(cx, 3, time.Millisecond*200).(*tracker.TrackerStruct),
	}
	cm.LayerInit(cx)
	// Send from Parent, or support layers
	cm.AddSendDestNameHandle(datatypes.PD_Local, datatypes.PN_Recv, cm.sendSetDestProto)
	cm.AddSendDestNameHandle(datatypes.PD_Local, datatypes.PN_Ping, cm.sendSetDestProto)
	cm.AddSendDestNameHandle(datatypes.PD_Local, datatypes.PN_Pong, cm.sendSetDestProto)
	cm.AddSendDestNameHandle(datatypes.PD_Local, datatypes.PN_Status, cm.status.Send)
	cm.AddSendDestNameHandle(datatypes.PD_Parent, datatypes.PN_Status, cm.SendToParent)
	cm.AddSendDestNameHandle(datatypes.PD_Connection, datatypes.PN_Status, cm.SendToChild)
	cm.AddSendDestHandle(datatypes.PD_Connection, cm.sendAddCount)
	cm.AddSendDestHandle(datatypes.PD_Any, cm.sendAddCount)
	cm.AddSendDestNameHandle(datatypes.PD_Error, datatypes.PN_Error, cm.SendToParent)
	cm.AddSendDefault(cm.sendDefaultHandler)
	// Recv (up from child)
	cm.AddRecvDestNameHandle(datatypes.PD_Connection, datatypes.PN_Count, cm.tracker.Send)
	cm.AddRecvDestNameHandle(datatypes.PD_Connection, datatypes.PN_Recv, cm.tracker.Send)
	cm.AddRecvDestNameHandle(datatypes.PD_Connection, datatypes.PN_Ping, cm.ping.Send)
	cm.AddRecvDestNameHandle(datatypes.PD_Connection, datatypes.PN_Pong, cm.ping.Send)
	cm.AddRecvDestNameHandle(datatypes.PD_Connection, datatypes.PN_Status, cm.ping.Send)
	cm.AddRecvDestNameHandle(datatypes.PD_Error, datatypes.PN_Error, cm.SendToChild)
	cm.AddRecvDestNameHandle(datatypes.PD_Site, datatypes.PN_Error, cm.SendToChild)
	cm.AddRecvDestNameHandle(datatypes.PD_Site, datatypes.PN_Error, cm.SendToChild)
	cm.AddRecvDestHandle(datatypes.PD_Site, cm.SendToParent)
	cm.AddRecvDestHandle(datatypes.PD_Any, cm.SendToParent)
	cm.AddSendDestNameHandle(datatypes.PD_Error, datatypes.PN_Error, cm.SendToParent)
	cm.AddRecvDefault(cm.recvDefaultHandler)

	go cm.goRun()

	return cm, nil
}

func (cs *ConnmgrStruct) sendSetDestProto(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)
	b.SetDest(datatypes.PD_Connection)
	cs.SendToChild(b)
}

func (cs *ConnmgrStruct) sendAddCount(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)
	b.Write(data.NewCount(datatypes.PD_Connection, cs.C.Next().Uint()).ToByte())
	cs.tracker.Send(bufpool.Pool.Clone(b))
	cs.SendToChild(b)
}

func (cs *ConnmgrStruct) sendDefaultHandler(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)
	loggy.ErrorfStack("send Default Buf:%s", b)
}

func (cs *ConnmgrStruct) recvDefaultHandler(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)
	loggy.ErrorfStack("send Default Buf:%s", b)
}


// --
// ROUTING TO CHILD REQUIRED
// --
func (cs *ConnmgrStruct) SendToChild(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)

	if b.Len() == 0 {
		loggy.FatalStack("")
	}

	// Routing

}

func (c *ConnmgrStruct) goRun() {
	for {
		select {
		case newch := <-c.connectionch:
			c.connections.Add(newch.Serial(), &newch)
			go func(newch interfaces.LayerInterface) {
				<-newch.DoneChan()
				c.connections.Delete(newch.Serial())
			}(newch)
		}
	}

}
