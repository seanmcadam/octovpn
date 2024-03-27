package connections

import (
	"reflect"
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
	statusch      chan status.Status
	recvTickle    chan struct{}
	statusTickle  chan struct{}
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
		serial:       layers.NewSerial(),
		cx:           cx,
		ch:           ch,
		connections:  make(map[layers.LayerSerial]layers.LayerInterface, 0),
		sendch:       make(chan *bufferpool.Buffer, 5),
		recvch:       make(chan *bufferpool.Buffer, 5),
		statusch:     make(chan status.Status, 1),
		recvTickle:   make(chan struct{}, 1),
		statusTickle: make(chan struct{}, 1),
		status:       status.New(cx),
	}

	// NewConnection
	go cm.goConnection()
	// Status Change
	go cm.goStatus()
	go cm.goRecv()
	go cm.goSend()

	return cm
}

// Send()
// The layer above uses send, and this queues the buffer
func (cm *Connections) Send(b *bufferpool.Buffer) {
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
// Watches the list of connections for incoming buffer packets
func (cm *Connections) RecvCh() chan *bufferpool.Buffer {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	// Need to watch for 0, 1 or many
	for {

	}
	return cm.recvch
}

// Status()
// Upper layer can manually get current status
func (cm *Connections) Status() status.Status {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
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
		loggy.FatalStack("nill method pointer")
	}

	return cm.serial
}

// remoteConnection()
func (cm *Connections) removeConnection(c layers.LayerInterface) {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	cm.connectionsmx.Lock()
	defer cm.connectionsmx.Unlock()
	delete(cm.connections, c.Serial())
}

// insertConnection()
func (cm *Connections) insertConnection(c layers.LayerInterface) {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	cm.connectionsmx.Lock()
	defer cm.connectionsmx.Unlock()
	cm.connections[c.Serial()] = c

}

// sendStatus()
func (cm *Connections) sendStatus(s status.Status) {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	cm.statusch <- s
}

// goConnection()
// Monitors for new incoming connections, sets them up, adds them to the connection list, and tickles the connection routines
func (cm *Connections) goConnection() {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	for {
		select {
		case ch := <-cm.ch:
			if ch != nil {
				cm.insertConnection(ch)
				cm.statusTickle <- tickle
				cm.recvTickle <- tickle
				continue
			}
			return
		case <-cm.cx.DoneChan():
			return
		}
	}
}

// goStatus()
// Track status change events on channels and calls update status if needed
func (cm *Connections) goStatus() {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	// charr always has the DoncChan at [0] and the tickel at [1]
	var charr []<-chan struct{} = make([]<-chan struct{}, 2)
	var connarr []layers.LayerInterface = make([]layers.LayerInterface, 2)

	charr[0] = cm.cx.DoneChan()
	charr[1] = cm.statusTickle
	connarr[0] = nil
	connarr[1] = nil

	// monitor 0, 1 or many
	for {
		var count int = len(cm.connections)
		charr = charr[:2]
		connarr = connarr[:2]

		if count == 0 {
			select {
			case <-charr[0]:
				return
			case <-charr[1]:
			}
		} else if count == 1 {
			cm.connectionsmx.RLock()
			conn := cm.connections[0]
			cm.connectionsmx.RUnlock()
			select {
			case <-charr[0]:
				return
			case <-charr[1]:
			case recv := <-conn.StatusCh():
				if recv == nil {
					cm.removeConnection(conn)
				}
				cm.SetOr()
				cm.recvTickle <- tickle
			}
		} else {
			cm.connectionsmx.RLock()
			cases := make([]reflect.SelectCase, len(charr))
			for i, conn := range cm.connections {
				cases[i+2] = reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(conn.StatusCh())}
				connarr[i+2] = conn
			}
			cm.connectionsmx.RUnlock()

			i, _, ok := reflect.Select(cases)
			if i == 0 {
				return
			}
			if i == 1 {
				if !ok {
					loggy.Fatalf("Closed tickle")
					return
				}
			}

			if !ok {
				cm.removeConnection(connarr[i])
			}

			cm.SetOr()
			cm.recvTickle <- tickle
		}
	}
}

// goRecv()
func (cm *Connections) goRecv() {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
	}

	for {
		select {
		case <-cm.recvTickle:
		}

	}

}

// Find the first UP connection and send it
// @HERE - could optimize this, or randomize, or validate latency and loss
func (cm *Connections) goSend() {
	if cm == nil {
		loggy.FatalStack("nill method pointer")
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
	case cm.statusch <- s:
	default:
		go func() {
			loggy.Debugf("Status Chan backup")
			cm.statusch <- s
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
