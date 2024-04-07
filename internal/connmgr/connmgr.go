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
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network"
	"github.com/seanmcadam/octovpn/internal/ping"
	"github.com/seanmcadam/octovpn/internal/status"
)

//
// connmgr
//

type Connmgr struct {
	layers.LayerStruct
	id           string
	ping         *ping.PingStruct
	status       *status.StatusStruct
	connectionch chan interfaces.LayerInterface
	connections  map[uint64]connmgrStruct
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
	cm := &Connmgr{
		connectionch: ch,
		connections:  connections.New(cx, ch),
		ping:         ping.New(cx),
		status:       status.New(cx),
	}
	cm.LayerInit(cx)

	go cm.goRun()

	return cm, nil
}

func (c *Connmgr) goRun() {

}
