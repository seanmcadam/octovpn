package tcp

import (
	"net"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network/connection"
)

type TCPServerStruct struct {
	cx       *ctx.Ctx
	listener *net.TCPListener
}

func Server(cx *ctx.Ctx, addr net.Addr) (ch chan interfaces.LayerInterface, server *TCPServerStruct, err error) {

	server = &TCPServerStruct{
		cx: cx,
	}

	ch = make(chan interfaces.LayerInterface, 1)
	laddr, err := net.ResolveTCPAddr(addr.Network(), addr.String())
	if err != nil {
		return nil, nil, err
	}

	go func(cx *ctx.Ctx) {
		server.listener, err = net.ListenTCP(addr.Network(), laddr)
		if err != nil {
			loggy.FatalfStack("Error net.ListenTCP(%s) Err:%s", addr.String(), err)
			return
		}
		defer func() {
			loggy.Debugf("Net Server() Defer Close %s", addr.String())
			close(ch)
			server.listener.Close()
		}()

		loggy.Debugf("Net Listener(%s) Running", addr.String())

		for {
			select {
			case <-cx.DoneChan():
				return
			default:
			}

			var conn net.Conn
			conn, err = server.listener.Accept()
			if err != nil {
				loggy.Errorf("TCP Accpet() Error:%s", err)
				return

			}

			loggy.Debug("New TCP Conn: %s:%s",conn.LocalAddr().String(), conn.RemoteAddr().String())

			clientcx := cx.WithCancel()
			go func(cx *ctx.Ctx, conn net.Conn) {
				ch <- connection.New(clientcx, conn, conn.Write, conn.Read)
			}(clientcx, conn)
		}
	}(cx)

	return ch, server, err
}

func (t *TCPServerStruct) Close() {
	t.cx.Cancel()
}
