package udp

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces/layers"
	"github.com/seanmcadam/octovpn/internal/ping"
	"github.com/seanmcadam/octovpn/internal/status"
	"github.com/seanmcadam/octovpn/internal/tracker"
)

type UDPConnection struct {
	layers.LayerStruct
	id       string
	conn     *net.UDPConn
	raddr    *net.UDPAddr
	AddrPort netip.AddrPort
	ping     *ping.PingStruct
	status   *status.StatusStruct
	tracker  *tracker.TrackerStruct
}

func NewConnection(cx *ctx.Ctx, conn *net.UDPConn, udpport *net.UDPAddr) (uc *UDPConnection) {

	uc = &UDPConnection{
		conn:     conn,
		raddr:    udpport,
		AddrPort: udpport.AddrPort(),
		ping:     ping.New(cx, time.Millisecond*300, time.Millisecond*300).(*ping.PingStruct),
		status:   status.New(cx).(*status.StatusStruct),
		tracker:  tracker.New(cx, 3, time.Millisecond*200).(*tracker.TrackerStruct),
	}

	var connType string = "Server"
	if conn.RemoteAddr() == nil {
		connType = "Client"
	}

	uc.id = fmt.Sprintf("[%s[%d]%s:%s->%s]", connType, uc.Serial, uc.conn.LocalAddr().Network(), uc.conn.LocalAddr().String(), uc.raddr.String())

	loggy.Debugf("%s: connection()", uc.id)

	go uc.goRun()
	go uc.goRecv()

	return uc
}

func (uc *UDPConnection) goRun() {
	for {
		select {
		case <-uc.Cx.DoneChan():
			return
		case b := <-uc.Sendch:
			// Handle Parent Input
			uc.sendhandle(b)
		case b := <-uc.ping.RecvCh():
			uc.send(b)
		case b := <-uc.tracker.RecvCh():
			uc.send(b)
		case b := <-uc.status.RecvCh():
			uc.send(b)
		}
	}
}

func (uc *UDPConnection) sendhandle(b *buffer.Buffer) {
	if uc == nil {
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
				uc.send(b)
			case datatypes.PN_Status:
				uc.status.Send(b)
			case datatypes.PN_Recv:
				uc.status.Send(b)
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
				uc.ping.Send(b)
			case datatypes.PN_Recv:
				uc.tracker.Send(b)
			case datatypes.PN_Status:
				uc.status.Send(b)
			default:
				uc.SendToParent(b)
				return
			}
		case datatypes.PD_Parent:
			uc.SendToParent(b)
		default:
			loggy.FatalStack("")
		}
	}
}

func (uc *UDPConnection) send(b *buffer.Buffer) {
	if uc == nil {
		loggy.Panicf("nil method pointer")
	}

	if b.Len() == 0 {
		loggy.FatalStack("")
	}

	var resend = false
	var count *data.DataCountStruct

	if b.GetDest() == datatypes.PD_Protocol && b.GetPName() == datatypes.PN_Count {
		resend = true
	} else {
		count = data.NewCount(datatypes.PD_Protocol, uc.GetCount())
		b.Push(count)
	}

	var n int
	if uc.conn.RemoteAddr() == nil {
		n, err = uc.conn.WriteToUDP(buf.Data(), uc.raddr)
	} else {
		n, err = uc.conn.Write(buf.Data())
	}

	if err != nil {
		loggy.Debugf("%s:goSend() ERROR Send() Write %s", uc.id, err)
		b.ReturnToPool()
		return
	}
	if n != b.Len() {
		loggy.Debugf("%s:goSend() ERROR Send() Size mismatch %s", uc.id, b.Len(), n)
		b.ReturnToPool()
		return
	}

	if !resend {
		uc.tracker.Send(b)
	}
}

// --
//
// --
func (uc *UDPConnection) goRecv() {
	if uc == nil {
		loggy.Panicf("nil method pointer")
	}

INNERLOOP:
	for {
		loggy.Debugf("%s:goRecv mainloop", uc.id)
		//
		// Load the receive buffer
		//
		buf := buffer.Pool.Get()
		b := make([]byte, 2048)
		n, err := uc.conn.Read(b)

		if err != nil {
			if err == io.EOF || isNetClosingError(err) {
				loggy.Debugf("%s:goRecv Read Close Error %s", uc.id, err)
			} else {
				loggy.FatalfStack("%s:Read() Error:%s", uc.id, err)
			}
			loggy.Debugf("%s:goRecv Read Error %s", uc.id, err)
			return
		}

		if n == 0 {
			loggy.Debugf("%s:goRecv() Read Zero", uc.id)
			continue INNERLOOP
		}

		loggy.Debugf("%s:goRecv Read Size=%d", uc.id, n)
		m, err := buf.Write(b[:n])
		if err != nil {
			loggy.FatalStack("")
		}
		if n != m {
			loggy.FatalStack("")
		}
	}
}

func isNetClosingError(err error) bool {
	var netOpError *net.OpError
	if errors.As(err, &netOpError) {
		return netOpError.Err.Error() == "use of closed network connection"
	}
	return false
}
