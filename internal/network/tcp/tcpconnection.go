package tcp

import (
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/status"
	"github.com/seanmcadam/octovpn/common/tracker"
	"github.com/seanmcadam/octovpn/interfaces/layers"
	"github.com/seanmcadam/octovpn/interfaces/packet"
)

type TCPConnection struct {
	serial      layers.LayerSerial
	id          string
	cx          *ctx.Ctx
	counter     counter.Counter
	recvch      chan *bufferpool.Buffer
	sendch      chan *bufferpool.Buffer
	pingReply   chan *packet.ProtocolPacketStruct
	countReply  chan *packet.ProtocolPacketStruct
	pongHandle  chan *packet.ProtocolPacketStruct
	recvHandle  chan *packet.ProtocolPacketStruct
	status      *status.StatusStruct
	sendtracker *tracker.TrackerStruct
	//
	conn net.Conn
}

var pool bufferpool.Pool

func init() {
	pool = *bufferpool.New()
}

func connection(cx *ctx.Ctx, conn net.Conn) layers.LayerInterface {

	tc := &TCPConnection{
		serial:      layers.NewSerial(),
		cx:          cx,
		conn:        conn,
		counter:     counter.NewCounter32(cx),
		recvch:      make(chan *bufferpool.Buffer, 5),
		sendch:      make(chan *bufferpool.Buffer, 5),
		status:      status.New(cx),
		sendtracker: tracker.New(cx),
		pingReply:   make(chan *packet.ProtocolPacketStruct, 5),
		countReply:  make(chan *packet.ProtocolPacketStruct, 5),
		pongHandle:  make(chan *packet.ProtocolPacketStruct, 5),
		recvHandle:  make(chan *packet.ProtocolPacketStruct, 5),
	}

	tc.id = fmt.Sprintf("[%d]%s:%s->%s", tc.serial, tc.conn.LocalAddr().Network(), tc.conn.LocalAddr().String(), tc.conn.RemoteAddr().String())

	loggy.Debugf("%s:connection()", tc.id)

	go tc.goSend()
	go tc.goRecv()
	go tc.goCountHandle()
	go tc.goRecvHandle()
	go tc.goPongHandle()
	go tc.goPingHandle()

	return layers.LayerInterface(tc)
}

func (tc *TCPConnection) goSend() {
	if tc == nil {
		loggy.Panicf("nil method pointer")
	}

	var pm = packet.New()

	defer func() {
		loggy.Debugf("%s:goSend() Defer()", tc.id)
		tc.cx.Cancel()
		tc.conn.Close()
		close(tc.sendch)
	}()

	for {
		loggy.Debugf("%s:goSend() mainloop", tc.id)

		select {
		case <-tc.cx.DoneChan():
			loggy.Debugf("%s:goSend() DoneChan()", tc.id)
			return
		case buf := <-tc.sendch:
			if buf == nil {
				loggy.Debugf("%s:goSend() sendch closed", tc.id)
				return
			}

			if buf.Size() == 0 || !buf.Used() {
				loggy.Error("Bad Send Ch Buffer[%d]:%v", buf.Serial(), buf)
				buf.ReturnToPool()
				continue
			}

			pm.SetBuffer(buf)
			//
			// Add Tracker / Count to non-ProtocolType packets
			//
			if pm.NextPacketType() != packet.ProtocolType {
				count := tc.sendtracker.Add(pm.Buf(), time.Millisecond*500, tc.trackerHandle)
				pm.PushCountProtocol(count)
			}

			// loggy.Debugf("%s:goSend Send() Buf:%d", tc.id, buf.Serial())

			if buf.Size() > 0 {
				n, err := tc.conn.Write(buf.Data())
				if err != nil {
					loggy.Debugf("%s:goSend() ERROR Send() Write %s", tc.id, err)
					buf.ReturnToPool()
					return
				}
				if n != buf.Size() {
					loggy.Debugf("%s:goSend() ERROR Send() Size mismatch %s", tc.id, buf.Size(), n)
					buf.ReturnToPool()
					return
				}
			} else {
				loggy.Debugf("%s:goSend ERROR Send() Zero Buf", tc.id)
			}

			pm.UnsetBuffer()
		}
	}
}

func (tc *TCPConnection) trackerHandle(c uint64, b *bufferpool.Buffer) {
	loggy.Debugf("trackerhandle: c:%d buf:%d", c, b.Serial())

	// Resend buffer
	tc.sendch <- b

	// Signal packet loss/latency
	// tc.status.Set()

}

// --
//
// --
func (tc *TCPConnection) goRecv() {
	if tc == nil {
		loggy.Panicf("nil method pointer")
	}

	var pm = packet.New()

	defer func() {
		loggy.Debugf("%s:goRecv Defer()", tc.id)
		tc.cx.Cancel()
		close(tc.recvch)
	}()

INNERLOOP:
	for {
		loggy.Debugf("%s:goRecv mainloop", tc.id)
		//
		// Load the receive buffer
		//
		b := make([]byte, 2048)
		n, err := tc.conn.Read(b)
		if err != nil {
			if err == io.EOF || isNetClosingError(err) {
				loggy.Debugf("%s:goRecv Read Close Error %s", tc.id, err)
			} else {
				loggy.FatalfStack("%s:Read() Error:%s", tc.id, err)
			}
			loggy.Debugf("%s:goRecv Read Error %s", tc.id, err)
			return
		}

		if n == 0 {
			loggy.Debugf("%s:goRecv() Read Zero", tc.id)
			continue INNERLOOP
		}

		loggy.Debugf("%s:goRecv Read Size=%d", tc.id, n)
		buf := pool.Get()
		buf.Append(b[:n])
		pm.SetBuffer(buf)
		if buf != pm.Buf() {
			loggy.FatalfStack("buffers done match %p %p", buf, pm.Buf())
		}
		for pt := pm.NextPacketType(); pt == packet.ProtocolType; pt = pm.NextPacketType() {
			p := pm.Pop().(*packet.ProtocolPacketStruct)

			switch p.GetSubType() {
			case packet.Count8SubType:
				fallthrough
			case packet.Count16SubType:
				fallthrough
			case packet.Count32SubType:
				fallthrough
			case packet.Count64SubType:
				select {
				case tc.countReply <- p:
				default:
					loggy.Printf("drop count")
				}

			case packet.Recv8SubType:
				fallthrough
			case packet.Recv16SubType:
				fallthrough
			case packet.Recv32SubType:
				fallthrough
			case packet.Recv64SubType:
				select {
				case tc.recvHandle <- p:
				default:
					loggy.Printf("drop recv")
				}

			case packet.Ping8SubType:
				fallthrough
			case packet.Ping16SubType:
				fallthrough
			case packet.Ping32SubType:
				fallthrough
			case packet.Ping64SubType:
				select {
				case tc.pingReply <- p:
				default:
					loggy.Printf("drop count")
				}

			case packet.Pong8SubType:
				fallthrough
			case packet.Pong16SubType:
				fallthrough
			case packet.Pong32SubType:
				fallthrough
			case packet.Pong64SubType:
				select {
				case tc.pongHandle <- p:
				default:
					loggy.Printf("drop recv")
				}

			default:
				loggy.FatalStack("Bad Packet Sub Type")
			}

		}

		if buf.Size() == 0 {
			buf.ReturnToPool()
			continue
		}

		select {
		case <-tc.cx.DoneChan():
			loggy.Debugf("%s:goRecv() DoneCh()", tc.id)
			buf.ReturnToPool()
			return
		case tc.recvch <- buf:
		default:
			loggy.Debugf("%s:goRecv() Failed to send buf()", tc.id)
			buf.ReturnToPool()
		}
	}
}

func (tc *TCPConnection) goCountHandle() {
	for {
		select {
		case p := <-tc.pingReply:
			pm := packet.NewBufSm()
			pm.PushRecvProtocol(p.GetValue())
			tc.sendch <- pm.Buf()
		case <-tc.cx.DoneChan():
			return
		}
	}
}

func (tc *TCPConnection) goPingHandle() {
	for {
		select {
		case p := <-tc.pingReply:
			pm := packet.NewBufSm()
			pm.PushPongProtocol(p.GetValue(), p.GetTime())
			tc.sendch <- pm.Buf()
		case <-tc.cx.DoneChan():
			return
		}
	}
}

func (tc *TCPConnection) goPongHandle() {
	for {
		select {
		case p := <-tc.pongHandle:
			_ = p
		case <-tc.cx.DoneChan():
			return
		}
	}
}

func (tc *TCPConnection) goRecvHandle() {
	for {
		select {
		case p := <-tc.recvHandle:
			tc.sendtracker.Remove(p.GetValue())
		case <-tc.cx.DoneChan():
			return
		}
	}
}

func (tc *TCPConnection) Send(b *bufferpool.Buffer) {
	if tc == nil {
		loggy.Panicf("nil method pointer")
	}
	if b == nil {
		loggy.Panicf("nil data pointer")
	}

	loggy.Debugf("%s:Send() Buf[%d]", tc.id, b.Serial())
	select {

	case <-tc.cx.DoneChan():
		loggy.Debugf("%s:Send() DoneCh", tc.id)
		return
	default:
	}

	select {
	case <-tc.cx.DoneChan():
		loggy.Debugf("%s:Send() DoneCh", tc.id)
		return
	case tc.sendch <- b:
	default:
		loggy.Debugf("%s:Send() Failed to send to sendch", tc.id)
		b.ReturnToPool()
	}

}

func (tc *TCPConnection) Close() {
	tc.cx.Cancel()
}

func (tc *TCPConnection) Reset() {
	tc.cx.Cancel()
}

func (uc *TCPConnection) Serial() layers.LayerSerial {
	return uc.serial
}

func (tc *TCPConnection) RecvCh() (ch chan *bufferpool.Buffer) {
	return tc.recvch
}

func (tc *TCPConnection) Status() (status status.Status) {
	return tc.status.Get()
}

func (tc *TCPConnection) StatusCh() (statusch chan *status.Status) {
	return tc.status.GetCh()
}

func isNetClosingError(err error) bool {
	var netOpError *net.OpError
	if errors.As(err, &netOpError) {
		return netOpError.Err.Error() == "use of closed network connection"
	}
	return false
}
