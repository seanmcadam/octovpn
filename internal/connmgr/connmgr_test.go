package connmgr

import (
	"net"
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
	"github.com/seanmcadam/testlib/netlib"
)

func TestCompile(t *testing.T) {}

func TestTCPNew(t *testing.T) {
	config := createConfig(settings.TCP)
	srv, cli, err := createConnmgrPair(t, config)
	if err != nil {
		t.Fatalf("Err: %s", err)
	}

	_ = srv
	_ = cli

}

func TestUDPNew(t *testing.T) {
	config := createConfig(settings.UDP)
	srv, cli, err := createConnmgrPair(t, config)
	if err != nil {
		t.Fatalf("Err: %s", err)
	}

	_ = srv
	_ = cli

}

func TestTCP10SecPacketSend(t *testing.T) {
	config := createConfig(settings.TCP)
	srv, cli, err := createConnmgrPair(t, config)
	if err != nil {
		t.Fatalf("Err: %s", err)
	}
	test5SecPacketSend(t, srv, cli)
}

func TestUDP10SecPacketSend(t *testing.T) {
	config := createConfig(settings.TCP)
	srv, cli, err := createConnmgrPair(t, config)
	if err != nil {
		t.Fatalf("Err: %s", err)
	}
	test5SecPacketSend(t, srv, cli)
}

func test5SecPacketSend(t *testing.T, srv interfaces.LayerInterface, cli interfaces.LayerInterface) {

	b1 := bufpool.Pool.Get()
	b2 := bufpool.Pool.Get()

	b1.Push(data.NewCount(datatypes.PD_Connection, 1))
	b2.Push(data.NewCount(datatypes.PD_Connection, 2))

	go func() {
		for {
			select {
			case b := <-srv.ParentChan():
				if b == nil {
					loggy.Debug("Server Recv nil")
					return
				}
				loggy.Debugf("Server Recv %s", b.String())
			case b := <-cli.ParentChan():
				if b == nil {
					loggy.Debug("Client Recv nil")
					return
				}
				loggy.Debugf("Client Recv %s", b.String())
			}
		}
	}()

	srvdone := make(chan bool)
	clidone := make(chan bool)
	done := make(chan bool)

	go func() {
		var i uint64 = 65534
		for {
			select {
			case <-time.After(time.Second):
				buf := bufpool.Pool.Get()
				buf.Push(data.NewCount(datatypes.PD_Connection, i))
				srv.Send(buf)
				i++
			case <-srvdone:
				return
			}
		}
	}()

	go func() {
		var i uint64 = 255
		for {
			select {
			case <-time.After(time.Second):
				buf := bufpool.Pool.Get()
				buf.Push(data.NewCount(datatypes.PD_Connection, i))
				cli.Send(buf)
				i++
			case <-clidone:
				return
			}
		}
	}()

	go func() {
		time.Sleep(5 * time.Second)
		srvdone <- true
		time.Sleep(2 * time.Second)
		clidone <- true
		time.Sleep(1 * time.Second)
		done <- true
	}()

	<-done
}

// --
//
// --
func createConnmgrPair(t *testing.T, config settings.ConfigConnMgrStruct) (server interfaces.LayerInterface, client interfaces.LayerInterface, err error) {
	cx := ctx.New()

	s := config
	c := config

	srv, err := New(cx, s)
	if err != nil {
		return nil, nil, err
	}
	cli, err := New(cx, c)
	if err != nil {
		return nil, nil, err
	}

	return srv, cli, err
}

func createTCPAddr() (addr net.Addr) {
	ip := net.IPv4(127, 0, 0, 1)
	port := int(netlib.GetRandomNetworkPort())
	addr = &net.TCPAddr{IP: ip, Port: port}
	return addr
}

func createUDPAddr() (addr net.Addr) {
	ip := net.IPv4(127, 0, 0, 1)
	port := int(netlib.GetRandomNetworkPort())
	addr = &net.UDPAddr{IP: ip, Port: port}
	return addr
}

func createConfig(proto settings.ConfigProtoType) (config settings.ConfigConnMgrStruct) {
	inactive := false

	conn := settings.ConfigConnectionStruct{
		Name:     "TCPConnection1",
		Server:   &settings.False,
		Proto:    proto,
		Host:     "127.0.0.1",
		Port:     settings.ConfigPortType(netlib.GetRandomNetworkPort()),
		Mtu:      nil,
		Auth:     nil,
		Inactive: &inactive,
	}

	config = settings.ConfigConnMgrStruct{
		Name:       "ConnMgtTCPTest",
		Connection: []settings.ConfigConnectionStruct{conn},
		Mtu:        nil,
		Inactive:   &inactive,
	}
	return config
}
