package tcp

import (
	"net"
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/testlib/netlib"
)

// Used for debugging, set high for manual, low for automated
var establishTimeout time.Duration = time.Second

func TestCompile(t *testing.T) {}

// Setup a listen socket
// Create a client to connect to listen socket
// Write and read data over the sockets
func TestConnection(t *testing.T) {

	server, srvconn, cliconn := MakeConnection(t)

	_ = server
	_ = srvconn
	_ = cliconn

	time.Sleep(3 * time.Second)

	server.Close()
}

func TestUseConnection(t *testing.T) {

	b1 := bufpool.Pool.Get()
	b2 := bufpool.Pool.Get()

	b1.Push(data.NewCount(datatypes.PD_Protocol, 1))
	b2.Push(data.NewCount(datatypes.PD_Protocol, 2))

	server, srvconn, cliconn := MakeConnection(t)

	cliconn.Send(b2)
	time.Sleep(time.Millisecond * 100)
	sb2 := srvconn.GetRecv()
	_ = sb2

	time.Sleep(3 * time.Second)
	server.Close()
}

func Test10SecPacketSend(t *testing.T) {

	establishTimeout = time.Minute

	b1 := bufpool.Pool.Get()
	b2 := bufpool.Pool.Get()

	b1.Push(data.NewCount(datatypes.PD_Protocol, 1))
	b2.Push(data.NewCount(datatypes.PD_Protocol, 2))

	server, srvconn, cliconn := MakeConnection(t)

	senddone := make(chan bool)
	recvdone := make(chan bool)

	go func() {
		time.Sleep(10 * time.Second)
		senddone <- true
		time.Sleep(1 * time.Second)
		recvdone <- true
	}()

	go func() {
		for {
			select {
			case <-senddone:
				break
			default:
			}
			srvconn.Send(bufpool.Pool.Clone(b1))
			cliconn.Send(bufpool.Pool.Clone(b2))
			time.Sleep(time.Millisecond * 1)
		}
	}()

FORREAD:
	for {
		select {
		case clidata := <-cliconn.RecvCh():
			if clidata == nil {
				t.Errorf("Cli RecvCh return nil")
				return
			}
			loggy.Debug("Select Cli")
			_ = clidata
			bufpool.Pool.Return(clidata)
		case srvdata := <-srvconn.RecvCh():
			if srvdata == nil {
				t.Errorf("Srv RecvCh return nil")
				return
			}
			loggy.Debug("Select Srv")
			_ = srvdata
			bufpool.Pool.Return(srvdata)
		case <-recvdone:
			break FORREAD
		}
	}

	server.Close()
}

func MakeConnection(t *testing.T) (server *TCPServer, srvconn interfaces.LayerInterface, cliconn interfaces.LayerInterface) {

	cx := ctx.New()
	ip := net.IPv4(127, 0, 0, 1)
	port := int(netlib.GetRandomNetworkPort())
	addr := &net.TCPAddr{IP: ip, Port: port}

	srvch, server, srverr := Server(cx, addr)
	if srverr != nil {
		t.Fatalf("Server Error:%s", srverr)
	}

	time.Sleep(time.Millisecond * 100)

	clich, clierr := Client(cx, addr)
	if clierr != nil {
		t.Fatalf("Server Error:%s", clierr)
	}

	srvconn = <-srvch
	cliconn = <-clich

	if srvconn == nil {
		t.Fatalf("Server conn returned nil")
	}
	if cliconn == nil {
		t.Fatalf("Client conn returned nil")
	}

	return
}
