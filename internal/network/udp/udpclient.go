package udp

import (
	"net"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network/connection"
)

type UDPClientStruct struct {
	cx     *ctx.Ctx
	ch     chan interfaces.LayerInterface
	config settings.ConfigConnectionStruct
	conn   *net.UDPConn
	raddr  *net.UDPAddr
}

// Client()
// Will connect to a target host:port
// If the connection closes it will reconnect
func Client(cx *ctx.Ctx, config settings.ConfigConnectionStruct) (ch chan interfaces.LayerInterface, err error) {
	var raddr *net.UDPAddr
	if raddr, err = net.ResolveUDPAddr(config.Proto.String(), config.Address()); err != nil {
		return nil, err
	}

	ch = make(chan interfaces.LayerInterface, 1)
	client := &UDPClientStruct{
		cx:     cx,
		ch:     ch,
		raddr:  raddr,
		config: config,
	}
	go client.goRecv()

	return ch, nil
}

// goRecv()
// Dial the remote side
// Create the connection()
// Loop on receive
func (uc *UDPClientStruct) goRecv() {

	var raddrstr = uc.raddr.String()

	defer func() {
		loggy.Debugf(" Defer() Close %s", raddrstr)
		close(uc.ch)
	}()

	for {
		var err error

		// loggy.Debugf("Dialing() %s", raddrstr)

		uc.conn, err = net.DialUDP(uc.raddr.Network(), nil, uc.raddr)
		if err != nil {
			loggy.Debugf("DialUDP() Err:%s, retry", err)
			time.Sleep(time.Second)
			continue
		}

		// Force an empty write.
		// To establish the connection on UDP
		var b []byte = make([]byte, 0)
		uc.conn.Write(b)

		loggy.Debugf("Dialed() %s", raddrstr)
		clientcx := uc.cx.WithCancel()
		rfunc := connection.NewReadFunc(uc.conn)
		wfunc := connection.NewWriteFunc(uc.conn)
		uc.ch <- connection.New(clientcx, uc.config, uc.conn, wfunc, rfunc)

		select {
		case <-clientcx.DoneChan():
		}
	}
}
