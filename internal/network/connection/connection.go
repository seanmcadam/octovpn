package connection

import (
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

type ConnectionStruct struct {
	layers.LayerStruct
	conn   net.Conn
	id     string
	config settings.ConfigConnectionStruct
	//ping       *ping.PingStruct
	//status     *status.StatusStruct
	//tracker    *tracker.TrackerStruct
	write      func([]byte) (int, error)
	read       func([]byte) (int, error)
	readcount  int
	writecount int
}

func New(cx *ctx.Ctx, config settings.ConfigConnectionStruct, conn net.Conn, rw ...func([]byte) (int, error)) interfaces.LayerInterface {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	cs := &ConnectionStruct{
		conn:   conn,
		config: config,
		//ping:       ping.New(cx, time.Millisecond*300, time.Millisecond*300).(*ping.PingStruct),
		//status:     status.New(cx).(*status.StatusStruct),
		//tracker:    tracker.New(cx, 3, time.Millisecond*200).(*tracker.TrackerStruct),
		write:      nil,
		read:       nil,
		readcount:  0,
		writecount: 0,
	}
	cs.LayerInit(cx, datatypes.PD_Protocol, "ProtoConn")
	//cs.AddChild(cs.ping)
	//cs.AddChild(cs.status)
	//cs.AddChild(cs.tracker)

	if len(rw) > 0 {
		cs.write = rw[0]
		if len(rw) > 1 {
			cs.read = rw[1]
		}
	}

	cs.RegisterWithParent(datatypes.PD_Gateway, datatypes.PN_Empty)

	// Send Buffer to Network Connection via write()
	cs.AddDestFunc(datatypes.PD_Gateway, cs.sendToChild)

	if conn != nil {
		var r string
		p := cs.conn.LocalAddr().Network()
		l := cs.conn.LocalAddr().String()
		if ra := cs.conn.RemoteAddr(); ra != nil {
			r = cs.conn.RemoteAddr().String()
		} else {
			r = "remote"
		}

		cs.id = fmt.Sprintf("%s %s:%s->%s", cs.Id(), p, l, r)
	} else {
		cs.id = fmt.Sprintf("%s no net info", cs.Id())
	}

	//
	// For Network Connections Immediatly send PD_Remote, PN_Empty -> so it can be discarded
	// On UDP connections is forces the client to send and establish a connection
	// It is just a bonus on TCP connections
	//
	b := bufpool.Pool.Get()
	b.Push(data.NewEmpty(datatypes.PD_Remote))
	cs.Send(b)

	go cs.goReadServices()
	go cs.goReadChild()

	loggy.Debugf("[%d]%s: New Connection", cs.S, cs.id)
	return interfaces.LayerInterface(cs)
}

// -
// send()
// Wraps packet with a Counter
// Writes packet to the scoket
// Adds packet to the Tracker
//

func (cs *ConnectionStruct) sendToChild(_ interfaces.LayerInterface, b interfaces.BufferInterface) {
	cs.Checkmethodfornil()
	cs.Checkbufferfornil(b)

	defer bufpool.Pool.Return(b)

	//loggy.Errorf("%s:SendToChild() %s", cs.id, b)

	if b.Len() == 0 {
		loggy.FatalStack("Trying to Write empty buffer")
	}

	loggy.Debugf("[%s]write() :%s", cs.Id(), b)

	n, err := cs.write(b.ReadRaw())
	if err != nil {
		loggy.Errorf("%s:SendToChild() ERROR Write() Write %s", cs.id, err)
		return
	}
	if n != b.Len() {
		loggy.Errorf("%s:SendToChild() ERROR Write() Size mismatch %s", cs.id, b.Len(), n)
		return
	}
	cs.writecount += 1
	loggy.Debugf("%s write count %d", cs.Id(), cs.writecount)

}

// --
//
// --
func (cs *ConnectionStruct) goReadServices() {
	cs.Checkmethodfornil()
	for {

		var b interfaces.BufferInterface
		select {
		case <-cs.Cx.DoneChan():
			return
			//case b = <-cs.ping.ParentChan():
			//case b = <-cs.status.ParentChan():
			//case b = <-cs.tracker.ParentChan():
		}
		loggy.Debugf("[%s]:goReadServices() Read Packet %s %s", cs.Id(), b.GetDest(), b.GetName())
		cs.Send(b)

	}
}

// --
//
// --
func (cs *ConnectionStruct) goReadChild() {
	cs.Checkmethodfornil()

	if cs.read == nil {
		return
	}

INNERLOOP:
	for {

		//
		// Load the receive buffer
		//
		buf := bufpool.Pool.Get()
		b := make([]byte, 2048)
		n, err := cs.read(b)

		cs.readcount += 1
		loggy.Debugf("[%s]:goReadChild() count:%d read:%d", cs.Id(), cs.readcount, n)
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
			loggy.FatalfStack("WriteRaw() Size mismatch Got:%d Wrote:%d", n, m)
		}

		loggy.Printf("%s:goRecv Buffer(%d) %s", cs.id, m, buf.String())
		cs.Send(buf)
	}
}

func isNetClosingError(err error) bool {
	var netOpError *net.OpError
	if errors.As(err, &netOpError) {
		return netOpError.Err.Error() == "use of closed network connection"
	}
	return false
}
