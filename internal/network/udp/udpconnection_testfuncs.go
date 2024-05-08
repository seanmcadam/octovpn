package udp

import (
	"net"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/testlib/netlib"
)

func UDPPair(cx *ctx.Ctx) (srv interfaces.LayerInterface, cli interfaces.LayerInterface, err error) {

	ip := net.IPv4(127, 0, 0, 1)
	port := int(netlib.GetRandomNetworkPort())
	addr := &net.UDPAddr{IP: ip, Port: port}

	_, srv, cli = MakeUDPConnection(cx, addr)
	return srv, cli, nil

}

func MakeUDPConnection(cx *ctx.Ctx, addr *net.UDPAddr) (server *UDPServerStruct, srvconn interfaces.LayerInterface, cliconn interfaces.LayerInterface) {

	srvch, server, srverr := Server(cx, addr)
	if srverr != nil {
		loggy.Fatalf("Server Error:%s", srverr)
	}

	time.Sleep(time.Millisecond * 100)

	clich, clierr := Client(cx, addr)
	if clierr != nil {
		loggy.Fatalf("Server Error:%s", clierr)
	}

	srvconn = <-srvch
	cliconn = <-clich

	if srvconn == nil {
		loggy.Fatalf("Server conn returned nil")
	}
	if cliconn == nil {
		loggy.Fatalf("Client conn returned nil")
	}

	return
}
