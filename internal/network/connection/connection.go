package connection

import (
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/buffer"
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

func New(cx *ctx.Ctx, conn net.Conn, write func([]byte) (int, error), read func([]byte) (int, error)) interfaces.LayerInterface {

	cs := &ConnectionStruct{
		conn:    conn,
		ping:    ping.New(cx, time.Millisecond*300, time.Millisecond*300).(*ping.PingStruct),
		status:  status.New(cx).(*status.StatusStruct),
		tracker: tracker.New(cx, 3, time.Millisecond*200).(*tracker.TrackerStruct),
		write:   write,
		read:    read,
	}
	cs.LayerInit(cx)

	if conn != nil {
		cs.id = fmt.Sprintf("[%d]%s:%s->%s", cs.Serial(), cs.conn.LocalAddr().Network(), cs.conn.LocalAddr().String(), cs.conn.RemoteAddr().String())
	} else {
		cs.id = fmt.Sprintf("[%d]no net info", cs.Serial())
	}

	loggy.Debugf("%s:connection()", cs.id)

	go cs.goRun()
	go cs.goRecv()

	return interfaces.LayerInterface(cs)
}

func (cs *ConnectionStruct) goRun() {
	for {
		select {
		case <-cs.Cx.DoneChan():
			return
		case b := <-cs.Sendch:
			// Handle Parent Input
			cs.sendhandle(b)
		case b := <-cs.ping.RecvCh():
			cs.send(b)
		case b := <-cs.tracker.RecvCh():
			cs.send(b)
		case b := <-cs.status.RecvCh():
			cs.send(b)
		}
	}
}

func (cs *ConnectionStruct) sendhandle(b *buffer.Buffer) {
	if cs == nil {
		loggy.Panicf("nil method pointer")
	}

	// Pop data from stack until empty or sent to parent
	for size := b.Len(); size < 0; size = b.Len() {
		pdest := b.GetDest()
		switch pdest {
		case datatypes.PD_Local:
			// Pop status, ping, tracker
			name := b.GetPName()
			switch name {
			case datatypes.PN_Ping:
				b.SetDest(datatypes.PD_Protocol)
				cs.send(b)
			case datatypes.PN_Status:
				cs.status.Send(b)
			case datatypes.PN_Recv:
				cs.status.Send(b)
			default:
				loggy.FatalfStack("")
			}
		case datatypes.PD_Protocol:
			// Pop Recv, Pong
			name := b.GetPName()
			switch name {
			case datatypes.PN_Ping:
				fallthrough
			case datatypes.PN_Pong:
				cs.ping.Send(b)
			case datatypes.PN_Recv:
				cs.tracker.Send(b)
			case datatypes.PN_Status:
				cs.status.Send(b)
			default:
				cs.SendToParent(b)
				return
			}
		case datatypes.PD_Parent:
			cs.SendToParent(b)
		default:
			loggy.FatalStack("")
		}
	}
}

// -
// send()
// Wraps packet with a Counter
// Writes packet to the scoket
// Adds packet to the Tracker
//

func (cs *ConnectionStruct) send(b *buffer.Buffer) {

	if b.Len() == 0 {
		loggy.FatalStack("")
	}

	var resend = false
	var count *data.DataCountStruct

	if b.GetDest() == datatypes.PD_Protocol && b.GetPName() == datatypes.PN_Count {
		resend = true
	} else {
		count = data.NewCount(datatypes.PD_Protocol, cs.GetCount())
		b.Push(count)
	}

	loggy.Printf("%s:send %s", cs.id, b.String())
	// n, err := cs.conn.Write(b.Bytes())
	n, err := cs.write(b.Bytes())
	if err != nil {
		loggy.Debugf("%s:goSend() ERROR Send() Write %s", cs.id, err)
		b.ReturnToPool()
		return
	}
	if n != b.Len() {
		loggy.Debugf("%s:goSend() ERROR Send() Size mismatch %s", cs.id, b.Len(), n)
		b.ReturnToPool()
		return
	}

	if !resend {
		cs.tracker.Send(b)
	}

}

// --
//
// --
func (cs *ConnectionStruct) goRecv() {
	if cs == nil {
		loggy.Panicf("nil method pointer")
	}

INNERLOOP:
	for {
		// loggy.Debugf("%s:goRecv mainloop", cs.id)

		//
		// Load the receive buffer
		//
		buf := buffer.Pool.Get()
		b := make([]byte, 2048)
		n, err := cs.read(b)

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

		// loggy.Debugf("%s:goRecv Read Size=%d", cs.id, n)
		m, err := buf.Write(b[:n])
		if err != nil {
			loggy.FatalStack("")
		}
		if n != m {
			loggy.FatalStack("")
		}
		loggy.Printf("%s:goRecv Buffer(%d) %s", cs.id, m, buf.String())
	}
}

func isNetClosingError(err error) bool {
	var netOpError *net.OpError
	if errors.As(err, &netOpError) {
		return netOpError.Err.Error() == "use of closed network connection"
	}
	return false
}
