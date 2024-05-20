package tcp

import (
	"net"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network/connection"
)

type TCPServerStruct struct {
	cx       *ctx.Ctx
	listener *net.TCPListener
	config   settings.ConfigConnectionStruct
}

// func Server(cx *ctx.Ctx, config settings.ConfigConnectionStruct) (ch chan interfaces.LayerInterface, server *TCPServerStruct, err error) {
func Server(cx *ctx.Ctx, config settings.ConfigConnectionStruct) (ch chan interfaces.LayerInterface, err error) {
	var addr *net.TCPAddr
	if addr, err = net.ResolveTCPAddr(config.Proto.String(), config.Address()); err != nil {
		return nil, err
	}

	server := &TCPServerStruct{
		cx:     cx,
		config: config,
	}

	ch = make(chan interfaces.LayerInterface, 1)
	laddr, err := net.ResolveTCPAddr(addr.Network(), addr.String())
	if err != nil {
		return nil, err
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

			loggy.Debug("New TCP Conn: %s:%s", conn.LocalAddr().String(), conn.RemoteAddr().String())

			clientcx := cx.WithCancel()
			go func(cx *ctx.Ctx, conn net.Conn) {
				rfunc := connection.NewReadFunc(conn)
				wfunc := connection.NewWriteFunc(conn)
				ch <- connection.New(clientcx, config, conn, wfunc, rfunc)
			}(clientcx, conn)
		}
	}(cx)

	return ch, err
}

func (t *TCPServerStruct) Close() {
	t.cx.Cancel()
}
