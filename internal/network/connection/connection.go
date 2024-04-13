package connection

import (
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/ping"
	"github.com/seanmcadam/octovpn/internal/status"
	"github.com/seanmcadam/octovpn/internal/tracker"
)

type ConnectionStruct struct {
	layers.LayerStruct
	conn    net.Conn
	id      string
	ping    *ping.PingStruct
	status  *status.StatusStruct
	tracker *tracker.TrackerStruct
	write   func([]byte) (int, error)
	read    func([]byte) (int, error)
}

func New(cx *ctx.Ctx, conn net.Conn, rw ...func([]byte) (int, error)) interfaces.LayerInterface {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	cs := &ConnectionStruct{
		conn:    conn,
		ping:    ping.New(cx, time.Millisecond*300, time.Millisecond*300).(*ping.PingStruct),
		status:  status.New(cx).(*status.StatusStruct),
		tracker: tracker.New(cx, 3, time.Millisecond*200).(*tracker.TrackerStruct),
		write:   nil,
		read:    nil,
	}

	if len(rw) > 0 {
		cs.write = rw[0]
		if len(rw) > 1 {
			cs.read = rw[1]
		}
	}

	cs.LayerInit(cx)
	// Send from Parent, or support layers
	cs.AddParentDestHandle(datatypes.PD_Connection, cs.sendAddCount)
	cs.AddParentDestHandle(datatypes.PD_Any, cs.sendAddCount)
	cs.AddParentDestNameHandle(datatypes.PD_Error, datatypes.PN_Error, cs.SendToParent)
	cs.AddParentDefault(cs.sendDefaultHandler)
	// Recv (up from child)
	cs.AddChildDestNameHandle(datatypes.PD_Any, datatypes.PN_Empty, cs.Discard)
	cs.AddChildDestNameHandle(datatypes.PD_Local, datatypes.PN_Recv, cs.sendSetDestProto)
	cs.AddChildDestNameHandle(datatypes.PD_Local, datatypes.PN_Ping, cs.sendSetDestProto)
	cs.AddChildDestNameHandle(datatypes.PD_Local, datatypes.PN_Pong, cs.sendSetDestProto)
	cs.AddChildDestNameHandle(datatypes.PD_Local, datatypes.PN_Status, cs.status.Send)
	cs.AddChildDestNameHandle(datatypes.PD_Parent, datatypes.PN_Status, cs.SendToParent)
	cs.AddChildDestNameHandle(datatypes.PD_Protocol, datatypes.PN_Status, cs.SendToChild)
	cs.AddChildDestNameHandle(datatypes.PD_Protocol, datatypes.PN_Count, cs.tracker.Send)
	cs.AddChildDestNameHandle(datatypes.PD_Protocol, datatypes.PN_Recv, cs.tracker.Send)
	cs.AddChildDestNameHandle(datatypes.PD_Protocol, datatypes.PN_Ping, cs.ping.Send)
	cs.AddChildDestNameHandle(datatypes.PD_Protocol, datatypes.PN_Pong, cs.ping.Send)
	cs.AddChildDestNameHandle(datatypes.PD_Protocol, datatypes.PN_Status, cs.ping.Send)
	cs.AddChildDestNameHandle(datatypes.PD_Error, datatypes.PN_Error, cs.SendToChild)
	cs.AddChildDestNameHandle(datatypes.PD_Connection, datatypes.PN_Error, cs.SendToChild)
	cs.AddChildDestNameHandle(datatypes.PD_Connection, datatypes.PN_Error, cs.SendToChild)
	cs.AddChildDestHandle(datatypes.PD_Connection, cs.SendToParent)
	cs.AddChildDestHandle(datatypes.PD_Any, cs.SendToParent)
	cs.AddParentDestNameHandle(datatypes.PD_Error, datatypes.PN_Error, cs.SendToParent)
	cs.AddChildDefault(cs.recvDefaultHandler)

	if conn != nil {
		s := cs.Serial()
		p := cs.conn.LocalAddr().Network()
		l := cs.conn.LocalAddr().String()
		// r := cs.conn.RemoteAddr().String()
		r := "remote"

		cs.id = fmt.Sprintf("[%d]%s:%s->%s", s, p, l, r)
	} else {
		cs.id = fmt.Sprintf("[%d]no net info", cs.Serial())
	}

	//
	// For Network Connections Immediatly send PD_Any, PN_Empty -> so it can be discarded
	// On UDP connections is forces the client to send and establish a connection
	// It is just a bonus on TCP connections
	//
	b := bufpool.Pool.Get()
	b.Push(data.NewEmpty(datatypes.PD_Any))
	cs.Send(b)

	loggy.Debugf("[%d]%s: New Connection", cs.S, cs.id)
	return interfaces.LayerInterface(cs)
}

func (cs *ConnectionStruct) Start() (err error) {
	if err = cs.StartLayer(); err != nil {
		cs.Close()
		return err
	}
	if err = cs.status.Start(); err != nil {
		cs.Close()
		return err
	}
	if err = cs.tracker.Start(); err != nil {
		cs.Close()
		return err
	}
	if err = cs.ping.Start(); err != nil {
		cs.Close()
		return err
	}
	go cs.goServices()
	go cs.goChild()
	return nil
}

func (cs *ConnectionStruct) sendSetDestProto(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)
	b.SetDest(datatypes.PD_Protocol)
	cs.SendToChild(b)
}

func (cs *ConnectionStruct) sendAddCount(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)
	b.Push(data.NewCount(datatypes.PD_Protocol, cs.C.Next().Uint()))
	cs.tracker.Send(bufpool.Pool.Clone(b))
	cs.SendToChild(b)
}

func (cs *ConnectionStruct) sendDefaultHandler(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)
	loggy.ErrorfStack("SEND Default Buf:%s", b)
}

func (cs *ConnectionStruct) recvDefaultHandler(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)
	loggy.ErrorfStack("RECV Default Buf:%s", b)
}

// -
// send()
// Wraps packet with a Counter
// Writes packet to the scoket
// Adds packet to the Tracker
//

func (cs *ConnectionStruct) SendToChild(b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)

	defer bufpool.Pool.Return(b)

	//loggy.Errorf("%s:SendToChild() %s", cs.id, b)

	if b.Len() == 0 {
		loggy.FatalStack("")
	}

	loggy.Debugf("[%s]write() :%s", cs.id, b.String())
	n, err := cs.write(b.ReadRaw())
	if err != nil {
		loggy.Errorf("%s:SendToChild() ERROR Write() Write %s", cs.id, err)
		return
	}
	if n != b.Len() {
		loggy.Errorf("%s:SendToChild() ERROR Write() Size mismatch %s", cs.id, b.Len(), n)
		return
	}
}

// --
//
// --
func (cs *ConnectionStruct) goServices() {
	cs.Checkmethodfornil()
	for {
		loggy.Debugf("[%s]:goServices() mainloop", cs.id)

		select {
		case <-cs.Cx.DoneChan():
			return
		case b := <-cs.ping.ParentChan():
			//loggy.Debugf("goServices() Ping")
			cs.PutChildIn(b)
		case b := <-cs.status.ParentChan():
			//loggy.Debugf("goServices() status")
			cs.PutChildIn(b)
		case b := <-cs.tracker.ParentChan():
			//loggy.Debugf("goServices() tracker")
			cs.PutChildIn(b)
		}

	}
}

// --
//
// --
func (cs *ConnectionStruct) goChild() {
	cs.Checkmethodfornil()

	if cs.read == nil {
		return
	}

INNERLOOP:
	for {
		// loggy.Debugf("[%s]:goChild() mainloop", cs.id)

		//
		// Load the receive buffer
		//
		buf := bufpool.Pool.Get()
		b := make([]byte, 2048)
		n, err := cs.read(b)

		//loggy.Debugf("[%s]:goRecv() read() n:%d", cs.id, n)

		if err != nil {
			if err == io.EOF || isNetClosingError(err) {
				loggy.Debugf("%s:goRecv Read Close Error %s", cs.id, err)
			} else {
				loggy.FatalfStack("%s:Read() Error:%s", cs.id, err)
			}
			loggy.Debugf("%s:goRecv Read Error %s", cs.id, err)
			return
		}

		if n == 0 {
			loggy.Debugf("%s:goRecv() Read Zero", cs.id)
			continue INNERLOOP
		}

		//loggy.Debugf("%s:goRecv Read Size=%d", cs.id, n)
		m, err := buf.WriteRaw(b[:n])
		if err != nil {
			loggy.FatalfStack("m:%d n:%d Err:%s", m, n, err)
		}
		if n != m {
			loggy.FatalStack("WriteRaw() Size mismatch Got:%d Wrote:%d", n, m)
		}
		loggy.Printf("%s:goRecv Buffer(%d) %s", cs.id, m, buf.String())
		cs.PutChildIn(buf)
	}
}

func isNetClosingError(err error) bool {
	var netOpError *net.OpError
	if errors.As(err, &netOpError) {
		return netOpError.Err.Error() == "use of closed network connection"
	}
	return false
}
