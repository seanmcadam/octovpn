package connection

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
	"github.com/seanmcadam/octovpn/service/ping"
)

const MAXREADRETRIES = 8

type ConnectionStruct struct {
	layers.LayerStruct
	conn       net.Conn
	id         string
	config     settings.ConfigConnectionStruct
	write      func(*bytes.Buffer) (int, error)
	read       func(*bytes.Buffer) (int, error)
	readcount  int
	writecount int
}

func New(cx *ctx.Ctx, config settings.ConfigConnectionStruct, conn net.Conn, rw ...func(*bytes.Buffer) (int, error)) interfaces.LayerInterface {
	vpnerrors.CheckForNilFatal(cx)

	cs := &ConnectionStruct{
		conn:       conn,
		config:     config,
		write:      nil,
		read:       nil,
		readcount:  0,
		writecount: 0,
	}
	cs.LayerInit(cx, datatypes.PD_Protocol, "ProtoConn")

	if config.Ping != nil && config.Ping.Inactive != nil && !*config.Ping.Inactive {
		cs.AddChild(ping.New(cx, config.Ping))
	}
	//status:     status.New(cx).(*status.StatusStruct),
	//tracker:    tracker.New(cx, 3, time.Millisecond*200).(*tracker.TrackerStruct),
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

func (cs *ConnectionStruct) sendToChild(_ interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(cs); err == nil {
		return err
	}
	if err = vpnerrors.CheckForNil(b); err != nil {
		return err
	}

	defer bufpool.Pool.Return(b)

	var len int

	if len, err = b.Len(); err != nil {
		loggy.FatalfStack("Trying to Write empty buffer:%v", b)
	}

	n, err := cs.write(b.RawBytesBuffer())
	if err != nil {
		loggy.Errorf("%s:SendToChild() ERROR Write() Write %s", cs.id, err)
		return
	}

	if n != len {
		loggy.Errorf("%s:SendToChild() ERROR Write() Size mismatch wrote:%d, Len:%d", cs.id, n, len)
		return
	}
	cs.writecount += 1

	return nil
}

// --
//
// --
func (cs *ConnectionStruct) goReadServices() {
	vpnerrors.CheckForNilFatal(cs)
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
	vpnerrors.CheckForNilFatal(cs)
	var tcp bool = false
	var BytesBuffer *bytes.Buffer

	BytesBuffer = bytes.NewBuffer(make([]byte, 4096))
	BytesBuffer.Truncate(0)

	if cs.read == nil {
		return
	}

	switch cs.conn.LocalAddr().Network() {
	case "tcp":
		fallthrough
	case "tcp4":
		fallthrough
	case "tcp6":
		tcp = true
	}

OUTTERLOOP:
	for {
		//
		// Load the receive buffer
		//
		var err error
		readtries := 0

	INNERLOOP:
		for {
			var n int
			readtries++
			n, err = cs.read(BytesBuffer)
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
			bufLen := BytesBuffer.Len()

			if n > bufLen {
				loggy.FatalfStack("%s:goRecv() Read:%d > BytesBuffer Len:%d", cs.id, n, bufLen)
			}

			cs.readcount += 1
			if bufLen < int(buffer.BufferHeaderLen) && bufLen > int(buffer.GetRawLength(BytesBuffer.Bytes())) {
				if tcp {
					if readtries > MAXREADRETRIES {
						loggy.Errorf("MAXREADRETRIES reached... closing connection")
						return
					}
					continue INNERLOOP
				}
				continue OUTTERLOOP
			}

			rawLength := int(buffer.GetRawLength(BytesBuffer.Bytes()))
			//
			// Validate that b[] has the signature, and is the appropriate size
			//
			buf := bufpool.Pool.Get()
			// m, err := buf.WriteRaw(BytesBuffer.Bytes()[:pl])
			m, err := buf.WriteRaw(BytesBuffer)
			if err != nil {
				loggy.FatalfStack("m:%d n:%d Err:%s", m, n, err)
			}
			if rawLength != m {
				loggy.FatalfStack("WriteRaw() Size mismatch Got:%d Wrote:%d", rawLength, m)
			}

			loggy.Printf("%s:goRecv Buffer(%d) %s", cs.id, m, buf.String())
			cs.Send(buf)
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
