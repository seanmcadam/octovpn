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

	server, srvconn, cliconn := MakeTCPConnection(t)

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

	server, srvconn, cliconn := MakeTCPConnection(t)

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

	server, srvconn, cliconn := MakeTCPConnection(t)

	go func() {
		for {
			select {
			case <-server.cx.DoneChan():
				return
			case b := <-srvconn.RecvCh():
				if b == nil {
					loggy.Debug("Server Recv nil")
					return
				}
				loggy.Debugf("Server Recv %s", b.String())
			case b := <-cliconn.RecvCh():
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
				buf.Write(data.NewCount(datatypes.PD_Connection, i).ToByte())
				srvconn.Send(buf)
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
				buf.Write(data.NewCount(datatypes.PD_Connection, i).ToByte())
				cliconn.Send(buf)
				i++
			case <-clidone:
				return
			}
		}
	}()

	go func() {
		time.Sleep(10 * time.Second)
		srvdone <- true
		time.Sleep(5 * time.Second)
		clidone <- true
		time.Sleep(1 * time.Second)
		done <- true
	}()

	<-done
	server.Close()
}

func MakeTCPConnection(t *testing.T) (server *TCPServer, srvconn interfaces.LayerInterface, cliconn interfaces.LayerInterface) {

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
