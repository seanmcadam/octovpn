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

	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/status"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/interfaces/connections"
	"github.com/seanmcadam/octovpn/internal/network"
)

//
// connmgr
//

type Connmgr struct {
	serial       layers.LayerSerial
	cx           *ctx.Ctx
	connectionch chan interfaces.LayerInterface
	connections  *connections.Connections
	sendch       chan *bufferpool.Buffer
	recvch       chan *bufferpool.Buffer
}

var tickle struct{}

// Takes a configuration object
// Converts to network
// Calls new Network
// Waits on, and managed connections
// Multiplexes the connections
func New(cx *ctx.Ctx, server bool, addr net.Addr) (ret layers.LayerInterface, err error) {
	var ch chan layers.LayerInterface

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
		serial:       layers.NewSerial(),
		cx:           cx,
		connectionch: ch,
		connections:  connections.New(cx, ch),
		sendch:       make(chan *bufferpool.Buffer, 5),
		recvch:       make(chan *bufferpool.Buffer, 5),
	}

	go cm.goRecv()
	go cm.goSend()

	return cm, nil
}

// Send()
func (cm *Connmgr) Send(b *bufferpool.Buffer) {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	select {
	case cm.sendch <- b:
	default:
		loggy.Errorf("Sendch full, dropping")

	}
}

// RecvCh()
func (cm *Connmgr) RecvCh() chan *bufferpool.Buffer {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	return cm.recvch
}

// Status()
func (cm *Connmgr) Status() status.Status {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	return cm.connections.Status()
}

// StatusCh()
func (cm *Connmgr) StatusCh() chan *status.Status {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	return cm.connections.StatusCh()
}

// Close()
func (cm *Connmgr) Close() {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	cm.cx.Cancel()
}

// Reset()
func (cm *Connmgr) Reset() {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	cm.cx.Cancel()
}

func (cm *Connmgr) Serial() layers.LayerSerial {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	return cm.serial
}

func (cm *Connmgr) goRecv() {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	connrecv := cm.connections.RecvCh()

	select {
	case <-cm.cx.DoneChan():
		return
	case b := <-connrecv:
		//
		// Intercept RecvCh Here if needed
		//
		cm.recvch <- b
	}
}

// Find the first UP connection and send it
// @HERE - could optimize this, or randomize, or validate latency and loss
func (cm *Connmgr) goSend() {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	for {
		select {
		case b := <-cm.sendch:
			if cm.connections.Status().IsUp() {
				cm.connections.Send(b)
			} else {
				b.ReturnToPool()
				loggy.Warnf("Connmgr[%d] Send Drop Buf[%d]...", cm.serial, b.Serial())
			}
		case <-cm.cx.DoneChan():
			return
		}

	}
}
