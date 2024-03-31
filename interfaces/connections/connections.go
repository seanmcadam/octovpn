package connections

import (
	"sync"

	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/status"
	"github.com/seanmcadam/octovpn/interfaces/layers"
)

type Connections struct {
	serial        layers.LayerSerial
	cx            *ctx.Ctx
	ch            chan layers.LayerInterface
	connections   map[layers.LayerSerial]layers.LayerInterface
	connectionsmx sync.RWMutex
	sendch        chan *bufferpool.Buffer
	recvch        chan *bufferpool.Buffer
	recvinch      chan *bufferpool.Buffer
	statusch      chan *status.Status
	status        *status.StatusStruct
}

var tickle struct{}

// Takes a configuration object
// Converts to network
// Calls new Network
// Waits on, and managed connections
// Multiplexes the connections
func New(cx *ctx.Ctx, ch chan layers.LayerInterface) (ret *Connections) {

	cm := &Connections{
		serial:      layers.NewSerial(),
		cx:          cx,
		ch:          ch,
		connections: make(map[layers.LayerSerial]layers.LayerInterface, 0),
		sendch:      make(chan *bufferpool.Buffer, 5),
		recvch:      make(chan *bufferpool.Buffer, 5),
		recvinch:    make(chan *bufferpool.Buffer, 5),
		statusch:    make(chan *status.Status, 1),
		status:      status.New(cx),
	}

	go cm.goConnection()
	go cm.goStatus()
	go cm.goRecv()
	go cm.goSend()

	return cm
}

// Send()
// The layer above uses send, and this queues the buffer
func (cm *Connections) Send(b *bufferpool.Buffer) {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	select {
	case cm.sendch <- b:
	default:
		go func() {
			loggy.Debugf("[%d]Send Channel Backed Up, wait to send", cm.Serial())
			cm.sendch <- b
		}()

	}
}

// RecvCh()
// Watches the list of connections for incoming buffer packets
func (cm *Connections) RecvCh() chan *bufferpool.Buffer {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}
	return cm.recvch
}

// Status()
// Upper layer can manually get current status
func (cm *Connections) Status() status.Status {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}
	return cm.status.Get()
}

// StatusCh()
// Queue up status change events
func (cm *Connections) StatusCh() chan *status.Status {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}
	return cm.status.GetCh()
}

// Reset()
// Resets all of the connections
func (cm *Connections) Reset() {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	cm.cx.Cancel()
}

// Close()
// Close all of the connections
func (cm *Connections) Close() {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	cm.cx.Cancel()
}

// Serial()
// Gets the Unique Serial number for this layer
func (cm *Connections) Serial() layers.LayerSerial {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}
	return cm.serial
}

// remoteConnection()
func (cm *Connections) removeConnection(c layers.LayerInterface) {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	cm.connectionsmx.Lock()
	defer cm.connectionsmx.Unlock()
	delete(cm.connections, c.Serial())
}

// insertConnection()
func (cm *Connections) insertConnection(c layers.LayerInterface) {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	cm.connectionsmx.Lock()
	defer cm.connectionsmx.Unlock()
	cm.connections[c.Serial()] = c

}

// goConnection()
// Monitors for new incoming connections, sets them up, adds them to the connection list, and tickles the connection routines
func (cm *Connections) goConnection() {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	for {
		select {
		case ch := <-cm.ch:
			if ch == nil {
				return
			}
			loggy.Debugf("New Connection")
			cm.insertConnection(ch)
			go func(ch layers.LayerInterface) {
				for {
					status := <-ch.StatusCh()
					if status == nil {
						cm.removeConnection(ch)
						return
					}
					cm.statusch <- status
				}
			}(ch)
			go func(ch layers.LayerInterface) {
				for {
					recv := <-ch.RecvCh()
					if recv == nil {
						cm.removeConnection(ch)
						return
					}
					cm.recvch <- recv
				}
			}(ch)
		case <-cm.cx.DoneChan():
			return
		}
	}
}

// goStatus()
// Track status change events on channels and calls update status if needed
func (cm *Connections) goStatus() {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	for {

		select {
		case <-cm.statusch:
			cm.SetOr()
		case <-cm.cx.DoneChan():
			return
		}
	}
}

// goRecv()
func (cm *Connections) goRecv() {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	for {
		select {
		case <-cm.cx.DoneChan():
			return
		case recv := <-cm.recvinch:
			// Have your way with the recv packets here
			cm.recvch <- recv
		}
	}
}

// Find the first UP connection and send it
// @HERE - could optimize this, or randomize, or validate latency and loss
func (cm *Connections) goSend() {
	if cm == nil {
		loggy.FatalStack("nil method pointer")
	}

	for {
		select {
		case b := <-cm.sendch:
			cm.connectionsmx.RLock()
			defer cm.connectionsmx.RUnlock()

			for i := range cm.connections {
				if cm.connections[i].Status().IsUp() {
					cm.connections[i].Send(b)
					continue
				}
			}
			loggy.Warnf("Connmgr[%d] Send Drop...", cm.serial)
		case <-cm.cx.DoneChan():
			return
		}

	}
}

// Take the array, looks for 1 to be down, and marks status as down
func (cm *Connections) SetOr() {
	if cm == nil {
		loggy.FatalfStack("nil pointer")
	}
	s := status.StatusDown

	cm.connectionsmx.RLock()
	for _, l := range cm.connections {
		if l.Status().IsUp() {
			s = status.StatusUp
		}
	}
	cm.connectionsmx.RUnlock()

	select {
	case cm.statusch <- &s:
	default:
		go func() {
			loggy.Debugf("Status Channel Backed Up, wait to send %s", s)
			cm.statusch <- &s
		}()
	}
}

//func (cm *Connections) SetAnd() {
//	if cm == nil {
//		loggy.FatalfStack("nil pointer")
//	}
//	s := status.StatusUp
//	if len(cm.connections) > 0 {
//		cm.connectionsmx.RLock()
//		for _, l := range cm.connections {
//			if l.Status().IsDown() {
//				s = status.StatusDown
//			}
//		}
//		cm.connectionsmx.RUnlock()
//	} else {
//		s = status.StatusDown
//	}
//
//	select {
//	case cm.statusch <- s:
//	default:
//		go func() {
//			loggy.Debugf("Status Chan backup")
//			cm.statusch <- s
//		}()
//	}
//}
//
