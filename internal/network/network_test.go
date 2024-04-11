package network

import (
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network/tcp"
	"github.com/seanmcadam/octovpn/internal/network/udp"
)

// Used for debugging, set high for manual, low for automated
var establishTimeout time.Duration = time.Second

func TestCompile(t *testing.T) {}

func TestTCPPair(t *testing.T) {
	s, c, e := createTCPPair(t)
	if e != nil {
		t.Fatalf("TCPPair Err:%s", e)
	}

	connectionValidate(t, s, c)
	s.Close()
	c.Close()
}
func TestUDPPair(t *testing.T) {
	s, c, e := createUDPPair(t)
	if e != nil {
		t.Fatalf("UDPPair Err:%s", e)
	}
	connectionValidate(t, s, c)

}

//func TestLayersConnection(t *testing.T) {
//	var server, client interfaces.LayerInterface
//
//	server, client = interfaces.CreateLayerPair()
//	connectionValidate(t, server, client)
//}

func TestTCPConnection(t *testing.T) {
	var server, client interfaces.LayerInterface
	var err error

	server, client, err = createTCPPair(t)
	if err != nil {
		t.Errorf("Error:%s", err)
		return
	}

	server.AddRecvDefault(func(b interfaces.BufferInterface) { loggy.Debugf("DefaultRecv:%s", b) })
	client.AddRecvDefault(func(b interfaces.BufferInterface) { loggy.Debugf("DefaultRecv:%s", b) })
	client.AddSendDefault(func(b interfaces.BufferInterface) { loggy.Debugf("DefaultSend:%s", b) })

	b1 := bufpool.Pool.Get()
	b2 := bufpool.Pool.Get()
	b1.Push(data.NewRaw(datatypes.PD_Any, []byte("Hi There")))
	b2.Push(data.NewRaw(datatypes.PD_Any, []byte("Hello There")))
	server.Send(b1)
	client.Send(b2)

	time.Sleep(time.Second * 5)
}

func TestUDPConnection(t *testing.T) {
	var server, client interfaces.LayerInterface
	var err error

	server, client, err = createUDPPair(t)
	if err != nil {
		t.Errorf("Error:%s", err)
		return
	}
	connectionValidate(t, server, client)

}

//func Test10SecPacketSend(t *testing.T, server layers.LayerInterface, client layers.LayerInterface) {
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

func createTCPPair(t *testing.T) (server interfaces.LayerInterface, client interfaces.LayerInterface, err error) {
	cx := ctx.New()

	return tcp.TCPPair(cx)

}

func createUDPPair(t *testing.T) (server interfaces.LayerInterface, client interfaces.LayerInterface, err error) {
	cx := ctx.New()

	return udp.UDPPair(cx)
}

func createPair(t *testing.T, cx *ctx.Ctx, addr net.Addr) (server interfaces.LayerInterface, client interfaces.LayerInterface, err error) {
	serverch, err := Server(cx, addr)
	if err != nil {
		t.Errorf("Server Err:%s", err)
		return nil, nil, fmt.Errorf("Server Err:%s", err)
	}

	clientch, err := Client(cx, addr)
	if err != nil {
		t.Errorf("Client Err:%s", err)
		return nil, nil, fmt.Errorf("Client Err:%s", err)
	}

	select {
	case server = <-serverch:
		if server == nil {
			t.Errorf("Bad Server")
			return nil, nil, fmt.Errorf("No Server")
		}
	case <-time.After(time.Second * 5):
		t.Errorf("Server timeout")
		return nil, nil, fmt.Errorf("Server Timeout")
	}

	select {
	case client = <-clientch:
		if client == nil {
			t.Errorf("Bad Client")
			return nil, nil, fmt.Errorf("No Client")
		}
	case <-time.After(time.Second):
		t.Errorf("Client timeout")
		return nil, nil, fmt.Errorf("Client Timeout")
	}

	loggy.Debugf("Testing Pair Created for %s", addr.String())
	return server, client, err
}

func connectionValidate(t *testing.T, server interfaces.LayerInterface, client interfaces.LayerInterface) {

	var wait sync.WaitGroup

	packetLog := func(b interfaces.BufferInterface) {
		loggy.Debugf("Packet: %s", b)
		wait.Done()
	}

	server.AddRecvDestNameHandle(datatypes.PD_Any, datatypes.PN_Raw, packetLog)
	client.AddRecvDestNameHandle(datatypes.PD_Any, datatypes.PN_Raw, packetLog)
	server.AddSendDestNameHandle(datatypes.PD_Any, datatypes.PN_Raw, server.SendToChild)
	client.AddSendDestNameHandle(datatypes.PD_Any, datatypes.PN_Raw, client.SendToChild)

	b1 := bufpool.Pool.Get()
	b2 := bufpool.Pool.Get()
	b1.Push(data.NewRaw(datatypes.PD_Any, []byte("Hi There")))
	b2.Push(data.NewRaw(datatypes.PD_Any, []byte("Hello There")))
	wait.Add(1)
	server.Send(b1)
	wait.Add(1)
	client.Send(b2)

	wait.Wait()

	t.Logf("connection test completed")
}
