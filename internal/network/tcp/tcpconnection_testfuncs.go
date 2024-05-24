package tcp

import (
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/testlib/netlib"
)

func TCPPair(cx *ctx.Ctx) (srv interfaces.LayerInterface, cli interfaces.LayerInterface, err error) {

	port := settings.ConfigPortType(netlib.GetRandomNetworkPort())
	inactive := false

	config := settings.ConfigConnectionStruct{
		Name:     "TCPTestFunc",
		Server:   &settings.False,
		Proto:    settings.TCP,
		Host:     "127.0.0.1",
		Port:     port,
		Mtu:      nil,
		Auth:     nil,
		Inactive: &inactive,
	}
	srv, cli = MakeTCPConnection(cx, config)
	return srv, cli, nil

}

func MakeTCPConnection(cx *ctx.Ctx, config settings.ConfigConnectionStruct) (srvconn interfaces.LayerInterface, cliconn interfaces.LayerInterface) {

	srvconfig := config
	cliconfig := config

	srvconfig.Server = &settings.True

	srvch, srverr := Server(cx, srvconfig)
	if srverr != nil {
		loggy.Fatalf("Server Error:%s", srverr)
	}

	time.Sleep(time.Millisecond * 100)

	clich, clierr := Client(cx, cliconfig)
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
