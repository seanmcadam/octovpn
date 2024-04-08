package udp

import (
	"net"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network/connection"
)

type UDPServerStruct struct {
	cx          *ctx.Ctx
	ch          chan interfaces.LayerInterface
	laddr       *net.UDPAddr
	conn        *net.UDPConn
	connections lockmgr.MapString[string, interfaces.LayerInterface]
}

//
// Open connection
// create Server Struct
// Accept Connection
// Return connection on chan
//
//

func Server(cx *ctx.Ctx, laddr *net.UDPAddr) (ch chan interfaces.LayerInterface, server *UDPServerStruct, err error) {

	laddr, err = net.ResolveUDPAddr(laddr.Network(), laddr.String())
	if err != nil {
		loggy.Fatalf("bad addr %s", laddr)
	}

	conn, err := net.ListenUDP(laddr.Network(), laddr)
	if err != nil {
		loggy.Fatalf("Error net.ListenTCP(%s) Err:%s", laddr.String(), err)
		return
	}

	loggy.Debugf("Listening %s", laddr)

	ch = make(chan interfaces.LayerInterface, 1)
	server = &UDPServerStruct{
		cx:    cx,
		ch:    ch,
		conn:  conn,
		laddr: laddr,
	}
	server.connections.InitMap()

	go server.goRecv()

	return ch, server, nil
}

func (u *UDPServerStruct) goRecv() {
	defer func(u *UDPServerStruct) {
		loggy.Debugf("goRecv() Defer() called %s", u.laddr)
	}(u)

	for !u.cx.Done() {
		var buffer = make([]byte, 2048)
		n, clientAddr, err := u.conn.ReadFromUDP(buffer)
		if err != nil {
			loggy.Fatalf("Err:%s", err)
		}

		buf := bufpool.Pool.Get()
		buf.Write(buffer[:n-1])
		addr := clientAddr.String()

		// Validate Buffer here

		loggy.Debugf("%s->%s ReadFromUDP()", u.laddr.String(), clientAddr.String())

		con := u.connections.Get(addr)
		if con == nil {
			con := connection.New(u.cx.WithCancel(), u.conn, u.conn.Write)
			u.connections.Add(addr, con)
			// Clear the connection when Done()
			go func(con interfaces.LayerInterface, addr string) {
				select {
				case <-con.DoneChan():
					u.connections.Delete(addr)
				}
			}(con, addr)
		}

		con.PutRecv(buf)

	}
}

func (u *UDPServerStruct) Close() {
	u.cx.Cancel()
}
