package tcp

import (
	"net"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network/connection"
)

// Client()
// Will connect to a target host:port
// If the connection closes it will reconnect
func Client(cx *ctx.Ctx, config settings.ConfigConnectionStruct) (ch chan interfaces.LayerInterface, err error) {
	var addr *net.TCPAddr
	if addr, err = net.ResolveTCPAddr(config.Proto.String(), config.Address()); err != nil {
		return nil, err
	}

	ch = make(chan interfaces.LayerInterface, 1)

	go func(cx *ctx.Ctx) {
		defer func() {
			loggy.Debugf("Net Client() Defer Close %s", addr.String())
			close(ch)
		}()
		for {
			loggy.Debugf("Net Client() %s", addr.String())

			conn, err := net.Dial(addr.Network(), addr.String())
			if err != nil {
				return
			}

			rfunc := connection.NewReadFunc(conn)
			wfunc := connection.NewWriteFunc(conn)
			clientcx := cx.WithCancel()
			ch <- connection.New(clientcx, config, conn, wfunc, rfunc)

			select {
			case <-clientcx.DoneChan():
				loggy.Debugf("Net Client() Closed %s, open a new one", addr.String())
			case <-cx.DoneChan():
				return
			}
		}
	}(cx)

	return ch, err
}
