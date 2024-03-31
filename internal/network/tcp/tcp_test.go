package tcp

import (
	"net"
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/interfaces/layers"
	"github.com/seanmcadam/octovpn/interfaces/packet"
	"github.com/seanmcadam/testlib/netlib"
)

// Used for debugging, set high for manual, low for automated
var establishTimeout time.Duration = time.Second

func TestCompile(t *testing.T) {}

// Setup a listen socket
// Create a client to connect to listen socket
// Write and read data over the sockets
func TestConnection(t *testing.T) {

	pm1 := packet.NewBufSm()
	pm2 := packet.NewBufSm()
	pm3 := packet.New()
	pm4 := packet.New()

	pm1.PushRawEmpty([]byte("rawdata"))
	pm2.PushRawEmpty([]byte("rawdata"))

	server, srvconn, cliconn := MakeConnection(t)

	srvconn.Send(pm1.Buf())
	cliconn.Send(pm2.Buf())

	clidata := <-cliconn.RecvCh()
	if clidata == nil {
		t.Errorf("Cli RecvCh return nil")
		return
	}
	if clidata.Size() == 0 {
		t.Fatalf("clidata is empty")
	}
	pm3.SetBuffer(clidata)

	srvdata := <-srvconn.RecvCh()
	if srvdata == nil {
		t.Errorf("Srv RecvCh return nil")
		return
	}
	if clidata.Size() == 0 {
		t.Fatalf("srvdata is empty")
	}
	pm4.SetBuffer(srvdata)

	b1 := pm3.Pop()
	b2 := pm4.Pop()

	_ = b1
	_ = b2

	server.Close()
}

func Test10SecPacketSend(t *testing.T) {

	establishTimeout = time.Minute

	pm1 := packet.NewBufSm()
	pm2 := packet.NewBufSm()

	pm1.PushRawEmpty([]byte("rawdata"))
	pm2.PushRawEmpty([]byte("rawdata"))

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
			srvconn.Send(pm1.Buf().Copy())
			cliconn.Send(pm2.Buf().Copy())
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
			_ = clidata.Data()
			clidata.ReturnToPool()
		case srvdata := <-srvconn.RecvCh():
			if srvdata == nil {
				t.Errorf("Srv RecvCh return nil")
				return
			}
			loggy.Debug("Select Srv")
			_ = srvdata.Data()
			srvdata.ReturnToPool()
		case <-recvdone:
			break FORREAD
		}
	}

	server.Close()
}

func MakeConnection(t *testing.T) (server *TCPServer, srvcomm layers.LayerInterface, clicomm layers.LayerInterface) {

	cx := ctx.New()
	ip := net.IPv4(127, 0, 0, 1)
	port := int(netlib.GetRandomNetworkPort())
	addr := &net.TCPAddr{IP: ip, Port: port}

	srvch, server, srverr := Server(cx, addr)
	if srverr != nil {
		t.Errorf("Server Error:%s", srverr)
	}

	time.Sleep(time.Millisecond * 100)

	clich, clierr := Client(cx, addr)
	if clierr != nil {
		t.Errorf("Server Error:%s", clierr)
	}

	srvcomm = <-srvch
	clicomm = <-clich

	//server.Close()
	return
}
