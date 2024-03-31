package tcp

import (
	"net"
	"testing"
	"time"

	"github.com/seanmcadam/bufferpool"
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

	pm1.PushCountProtocol(0x01)
	pm2.PushCountProtocol(0x02)

	server, srvconn, cliconn := MakeConnection(t)

	srvconn.Send(pm1.Buf())
	cliconn.Send(pm2.Buf())

	clidata := <-cliconn.RecvCh()
	if clidata == nil {
		t.Errorf("Cli RecvCh return nil")
		return
	}
	pm3.SetBuffer(clidata)

	srvdata := <-srvconn.RecvCh()
	if srvdata == nil {
		t.Errorf("Srv RecvCh return nil")
		return
	}
	pm4.SetBuffer(srvdata)

	b1 := pm3.Pop().(*packet.ProtocolPacketStruct)
	b2 := pm4.Pop().(*packet.ProtocolPacketStruct)

	if b1.Value() != 0x01 {
		t.Errorf("Cli Read not equal")
	}
	if b2.Value() != 0x02 {
		t.Errorf("Srv Read not equal")
	}

	server.Close()
}

func Test10SecPacketSend(t *testing.T) {

	establishTimeout = time.Minute

	var pool *bufferpool.Pool
	pool = bufferpool.New()
	senddone := make(chan bool)
	recvdone := make(chan bool)

	b1data := []byte("Hi There Cli")
	b2data := []byte("Hi There Srv")

	server, srvconn, cliconn := MakeConnection(t)

	bufcli := pool.Get()
	bufcli.Append(b1data)
	bufsrv := pool.Get()
	bufsrv.Append(b2data)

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
			cliconn.Send(bufcli.Copy())
			srvconn.Send(bufsrv.Copy())
			time.Sleep(time.Millisecond * 10)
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
			b1 := clidata.Data()
			if string(b1) != string(b2data) {
				t.Errorf("Cli Read not equal")
			}
			clidata.ReturnToPool()
		case srvdata := <-srvconn.RecvCh():
			if srvdata == nil {
				t.Errorf("Srv RecvCh return nil")
				return
			}
			loggy.Debug("Select Srv")
			b2 := srvdata.Data()
			if string(b2) != string(b1data) {
				t.Errorf("Srv Read not equal")
			}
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
