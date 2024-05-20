package udp

import (
	"bytes"
	"fmt"
	"net"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network/connection"
)

type connStruct struct {
	conn interfaces.LayerInterface
	ch   chan *bytes.Buffer
}

type UDPServerStruct struct {
	cx          *ctx.Ctx
	ch          chan interfaces.LayerInterface
	config      settings.ConfigConnectionStruct
	laddr       *net.UDPAddr
	conn        *net.UDPConn
	connections *lockmgr.MapLockString[*connStruct]
	buffers     lockmgr.Lifo[bytes.Buffer]
}

//
// Open connection
// create Server Struct
// Accept Connection
// Return connection on chan
//
//

// func Server(cx *ctx.Ctx, config settings.ConfigConnectionStruct) (ch chan interfaces.LayerInterface, server *UDPServerStruct, err error) {
func Server(cx *ctx.Ctx, config settings.ConfigConnectionStruct) (ch chan interfaces.LayerInterface, err error) {
	var laddr *net.UDPAddr
	if laddr, err = net.ResolveUDPAddr(config.Proto.String(), config.Address()); err != nil {
		return nil, err
	}

	conn, err := net.ListenUDP(laddr.Network(), laddr)
	if err != nil {
		loggy.Fatalf("Error net.ListenTCP(%s) Err:%s", laddr.String(), err)
		return
	}

	loggy.Debugf("Server Listening %s", laddr)

	ch = make(chan interfaces.LayerInterface, 1)
	server := &UDPServerStruct{
		cx:     cx,
		ch:     ch,
		conn:   conn,
		laddr:  laddr,
		config: config,
	}
	server.connections = lockmgr.NewMapLockString[*connStruct]()

	go server.goListen()

	return ch, nil
}

func (u *UDPServerStruct) goListen() {
	defer func(u *UDPServerStruct) {
		loggy.Debugf("goListen() Defer() called %s", u.laddr)
	}(u)

	var buffer []byte = make([]byte, 0, 2048)
	for !u.cx.Done() {
		b := u.get()
		n, clientAddr, err := u.conn.ReadFromUDP(buffer)
		if err != nil {
			loggy.Fatalf("Err:%s", err)
		}

		loggy.Debugf("%s->%s ReadFromUDP() bytes:%d", u.laddr.String(), clientAddr.String(), n)

		if n > 0 {
			b.Write(buffer[:n-1])
			buffer = buffer[:0]
		}

		addr := clientAddr.String()
		con := u.connections.Get(addr)
		if con == nil {
			con := &connStruct{
				ch: make(chan *bytes.Buffer, 5),
			}
			// --
			// Read()
			// Assumed that Dst has capacity, and is zeroed out already
			// --
			rfunc := func(dst *bytes.Buffer) (n int, err error) {
				n = 0
				select {
				case <-u.cx.DoneChan():
				case src := <-con.ch:
					if src == nil {
						err = fmt.Errorf("Channel Closed")
					} else if src.Len() > 0 {
						n, err = dst.Write(src.Next(src.Len()))
					}
				}
				return n, err
			}
			wfunc := connection.NewWriteFunc(u.conn)
			con.conn = connection.New(u.cx.WithCancel(), u.config, u.conn, wfunc, rfunc)
			u.connections.Add(addr, con)

			// Clear the connection when Done()
			go func(con interfaces.LayerInterface, addr string) {
				<-con.DoneChan()
				u.connections.Delete(addr)
			}(con.conn, addr)

			u.ch <- con.conn
		}

		if n > 0 {
			con.ch <- b
		}
	}
}

func (u *UDPServerStruct) Close() {
	u.cx.Cancel()
}

func (u *UDPServerStruct) put(buf *bytes.Buffer) {
	buf.Truncate(0)
	u.buffers.Push(buf)

}
func (u *UDPServerStruct) get() (buf *bytes.Buffer) {
	buf = u.buffers.Pop()
	if buf == nil {
		var b *bytes.Buffer
		buf = b
	}
	return buf
}
