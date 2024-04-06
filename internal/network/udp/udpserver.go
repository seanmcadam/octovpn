package udp

import (
	"net"
	"net/netip"
	"reflect"
	"sync"

	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/interfaces"
)

type UDPServerStruct struct {
	cx            *ctx.Ctx
	ch            chan interfaces.LayerInterface
	laddr         *net.UDPAddr
	conn          *net.UDPConn
	connections   map[netip.AddrPort]*UDPConnection
	connectionsmx sync.RWMutex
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
		cx:          cx,
		ch:          ch,
		conn:        conn,
		laddr:       laddr,
		connections: make(map[netip.AddrPort]*UDPConnection, 0),
	}
	go server.goRecv()
	go server.goStatus()

	return ch, server, nil
}

func (u *UDPServerStruct) goRecv() {
	defer func(u *UDPServerStruct) {
		loggy.Debugf("goRecv() Defer() called %s", u.laddr)
	}(u)

	pool := bufferpool.New()

	for !u.cx.Done() {
		var buffer = make([]byte, 2048)
		n, clientAddr, err := u.conn.ReadFromUDP(buffer)
		if err != nil {
			loggy.Fatalf("Err:%s", err)
		}

		loggy.Debugf("%s->%s ReadFromUDP()", u.laddr.String(), clientAddr.String())

		b := pool.Get().Append(buffer[:n])
		addrPort := clientAddr.AddrPort()

		u.connectionsmx.RLock()
		_, ok := u.connections[addrPort]
		u.connectionsmx.RUnlock()

		if !ok {
			u.addConnection(clientAddr)
			u.ch <- interfaces.LayerInterface(u.connections[addrPort])
		}

		u.connectionsmx.RLock()
		u.connections[addrPort].PushRecv(b)
		u.connectionsmx.RUnlock()
	}
}

func (u *UDPServerStruct) Close() {
	u.cx.Cancel()
}

func (u *UDPServerStruct) addConnection(raddr *net.UDPAddr) {
	u.connectionsmx.Lock()
	defer u.connectionsmx.Unlock()

	addrPort := raddr.AddrPort()
	u.connections[addrPort] = NewConnection(u.cx.WithCancel(), u.conn, raddr)
}

func (u *UDPServerStruct) delConnection(addrport netip.AddrPort) {
	if _, ok := u.connections[addrport]; ok {
		u.connectionsmx.Lock()
		defer u.connectionsmx.Unlock()
		delete(u.connections, addrport)
	} else {
		loggy.Errorf("AddrPort:%s not in connections table", addrport)
	}
}

// goStatus
// Monitor connections for closure
// Remove them from the connections table
func (u *UDPServerStruct) goStatus() {

	var charr []<-chan struct{} = make([]<-chan struct{}, 1)
	var connarr []*UDPConnection = make([]*UDPConnection, 1)

	charr[0] = u.cx.DoneChan()
	connarr[0] = nil

	for {
		// zero out the array, except for the ChanDone()
		charr = charr[:1]
		connarr = connarr[:1]

		u.connectionsmx.RLock()
		for _, s := range u.connections {
			charr = append(charr, s.cx.DoneChan())
		}
		u.connectionsmx.RUnlock()

		cases := make([]reflect.SelectCase, len(charr))
		for i, ch := range charr {
			cases[i] = reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ch)}
		}

		i, _, _ := reflect.Select(cases)
		if i == 0 {
			return
		}

		u.delConnection(connarr[i].AddrPort)
	}
}
