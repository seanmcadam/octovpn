package udp

import (
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
	"github.com/seanmcadam/testlib/netlib"
)

// Used for debugging, set high for manual, low for automated
var establishTimeout time.Duration = time.Second * 25

func TestCompile(t *testing.T) {}

func TestConnection(t *testing.T) {

	srvconn, cliconn, err := UDPPair(ctx.New())

	_ = err
	_ = srvconn
	_ = cliconn

	time.Sleep(3 * time.Second)

}

func TestUseConnection(t *testing.T) {

	b1 := bufpool.Pool.Get()
	b2 := bufpool.Pool.Get()

	b1.Push(data.NewCount(datatypes.PD_Protocol, 1))
	b2.Push(data.NewCount(datatypes.PD_Protocol, 2))

	srvconn, cliconn, err := UDPPair(ctx.New())

	_ = err

	cliconn.Send(b2)
	time.Sleep(time.Millisecond * 100)
	_ = <-srvconn.ParentChan()

}

//
//// Setup a listen socket
//// Create a client to connect to listen socket
//// Write and read data over the sockets
//func TestConnection(t *testing.T) {
//
//	var pool *bufferpool.Pool
//	pool = bufferpool.New()
//
//	b1data := []byte("Hi There Cli")
//	b2data := []byte("Hi There Srv")
//
//	server, srvconn, cliconn := MakeConnection(t)
//
//	bufcli := pool.Get()
//	bufcli.Append(b1data)
//	bufsrv := pool.Get()
//	bufsrv.Append(b2data)
//
//	cliconn.Send(bufcli)
//	srvconn.Send(bufsrv)
//
//	select {
//	case clidata := <-cliconn.RecvCh():
//		if clidata == nil {
//			t.Errorf("Cli RecvCh return nil")
//			return
//		}
//		loggy.Debug("Select Cli")
//		b1 := clidata.Data()
//		if string(b1) != string(b2data) {
//			t.Errorf("Cli Read not equal")
//		}
//	case srvdata := <-srvconn.RecvCh():
//		if srvdata == nil {
//			t.Errorf("Srv RecvCh return nil")
//			return
//		}
//		loggy.Debug("Select Srv")
//		b2 := srvdata.Data()
//		if string(b2) != string(b1data) {
//			t.Errorf("Srv Read not equal")
//		}
//	case <-time.After(establishTimeout):
//		t.Errorf("Select Time out")
//	}
//
//	server.Close()
//}
//
//func Test10SecPacketSend(t *testing.T) {
//
//	establishTimeout = time.Minute
//
//	var pool *bufferpool.Pool
//	pool = bufferpool.New()
//	senddone := make(chan bool)
//	recvdone := make(chan bool)
//
//	b1data := []byte("Hi There Cli")
//	b2data := []byte("Hi There Srv")
//
//	server, srvconn, cliconn := MakeConnection(t)
//
//	bufcli := pool.Get()
//	bufcli.Append(b1data)
//	bufsrv := pool.Get()
//	bufsrv.Append(b2data)
//
//	go func() {
//		time.Sleep(10 * time.Second)
//		senddone <- true
//		time.Sleep(1 * time.Second)
//		recvdone <- true
//	}()
//
//	go func() {
//		for {
//			select {
//			case <-senddone:
//				break
//			default:
//			}
//			cliconn.Send(bufcli.Copy())
//			srvconn.Send(bufsrv.Copy())
//			time.Sleep(time.Millisecond * 10)
//		}
//	}()
//
//FORREAD:
//	for {
//		select {
//		case clidata := <-cliconn.RecvCh():
//			if clidata == nil {
//				t.Errorf("Cli RecvCh return nil")
//				return
//			}
//			loggy.Debug("Select Cli")
//			b1 := clidata.Data()
//			if string(b1) != string(b2data) {
//				t.Errorf("Cli Read not equal")
//			}
//			clidata.ReturnToPool()
//		case srvdata := <-srvconn.RecvCh():
//			if srvdata == nil {
//				t.Errorf("Srv RecvCh return nil")
//				return
//			}
//			loggy.Debug("Select Srv")
//			b2 := srvdata.Data()
//			if string(b2) != string(b1data) {
//				t.Errorf("Srv Read not equal")
//			}
//			srvdata.ReturnToPool()
//		case <-recvdone:
//			break FORREAD
//		}
//	}
//
//	server.Close()
//}

func MakeConnection(t *testing.T) (server *UDPServerStruct, srvlayer interfaces.LayerInterface, clilayer interfaces.LayerInterface) {

	inactive := false
	config := settings.ConfigConnectionStruct{
		Name:     "UDPTestFunc",
		Server:   &settings.False,
		Proto:    settings.UDP,
		Host:     "127.0.0.1",
		Port:     settings.ConfigPortType(netlib.GetRandomNetworkPort()),
		Mtu:      nil,
		Auth:     nil,
		Inactive: &inactive,
	}

	srvconfig := config
	cliconfig := config

	srvconfig.Server = &settings.True

	cx := ctx.New()

	srvch, srverr := Server(cx, srvconfig)
	if srverr != nil {
		t.Errorf("Server Error:%s", srverr)
	}

	time.Sleep(time.Millisecond * 50)

	clich, clierr := Client(cx, cliconfig)
	if clierr != nil {
		t.Errorf("Client Error:%s", clierr)
	}

	select {
	case clilayer = <-clich:
		if clilayer == nil {
			t.Fatal("Nil Client")
		}
	case <-time.After(establishTimeout):
		t.Fatalf("Client timeout")
	}

	select {
	case srvlayer = <-srvch:
		if srvlayer == nil {
			t.Fatal("Nil Server")
		}
	case <-time.After(establishTimeout):
		t.Fatalf("Server timeout")
	}

	return server, srvlayer, clilayer
}
