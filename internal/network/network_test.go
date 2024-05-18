package network

import (
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network/tcp"
	"github.com/seanmcadam/octovpn/internal/network/udp"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

// Used for debugging, set high for manual, low for automated
var establishTimeout time.Duration = time.Second

func TestCompile(t *testing.T) {}

func TestTCPPair(t *testing.T) {
	s, c, e := CreateTCPPair(t)
	if e != nil {
		t.Fatalf("TCPPair Err:%s", e)
	}

	connectionValidate(t, s, c)
	s.Close()
	c.Close()
}
func TestUDPPair(t *testing.T) {
	s, c, e := CreateUDPPair(t)
	if e != nil {
		t.Fatalf("UDPPair Err:%s", e)
	}
	connectionValidate(t, s, c)
	s.Close()
	c.Close()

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

	server, client, err = CreateTCPPair(t)
	if err != nil {
		t.Errorf("Error:%s", err)
		return
	}
	connectionValidate(t, server, client)

}

func TestUDPConnection(t *testing.T) {
	var server, client interfaces.LayerInterface
	var err error

	server, client, err = CreateUDPPair(t)
	if err != nil {
		t.Errorf("Error:%s", err)
		return
	}
	connectionValidate(t, server, client)

}

func CreateTCPPair(t *testing.T) (server interfaces.LayerInterface, client interfaces.LayerInterface, err error) {
	cx := ctx.New()
	return tcp.TCPPair(cx)
}

func CreateUDPPair(t *testing.T) (server interfaces.LayerInterface, client interfaces.LayerInterface, err error) {
	cx := ctx.New()
	return udp.UDPPair(cx)
}

//func CreatePair(t *testing.T, cx *ctx.Ctx, addr net.Addr) (server interfaces.LayerInterface, client interfaces.LayerInterface, err error) {
//	serverch, err := Server(cx, addr)
//	if err != nil {
//		t.Errorf("Server Err:%s", err)
//		return nil, nil, fmt.Errorf("Server Err:%s", err)
//	}
//
//	clientch, err := Client(cx, addr)
//	if err != nil {
//		t.Errorf("Client Err:%s", err)
//		return nil, nil, fmt.Errorf("Client Err:%s", err)
//	}
//
//	select {
//	case server = <-serverch:
//		if server == nil {
//			t.Errorf("Bad Server")
//			return nil, nil, fmt.Errorf("No Server")
//		}
//	case <-time.After(time.Second * 5):
//		t.Errorf("Server timeout")
//		return nil, nil, fmt.Errorf("Server Timeout")
//	}
//
//	select {
//	case client = <-clientch:
//		if client == nil {
//			t.Errorf("Bad Client")
//			return nil, nil, fmt.Errorf("No Client")
//		}
//	case <-time.After(time.Second):
//		t.Errorf("Client timeout")
//		return nil, nil, fmt.Errorf("Client Timeout")
//	}
//
//	loggy.Debugf("Testing Pair Created for %s", addr.String())
//	return server, client, err
//}

func connectionValidate(t *testing.T, server interfaces.LayerInterface, client interfaces.LayerInterface) {

	var wait sync.WaitGroup

	//packetLog := func(b interfaces.BufferInterface) {
	//	loggy.Debugf("Packet: %s", b)
	//	wait.Done()
	//}

	b1 := bufpool.Pool.Get()
	b2 := bufpool.Pool.Get()
	b1.Push(data.NewRaw(datatypes.PD_Remote, []byte("Hi There")))
	b2.Push(data.NewRaw(datatypes.PD_Remote, []byte("Hello There")))
	wait.Add(1)
	server.Send(b1)
	wait.Add(1)
	client.Send(b2)

	go func() {
		<-server.ParentChan()
		wait.Done()
	}()
	go func() {
		<-client.ParentChan()
		wait.Done()
	}()

	wait.Wait()

	t.Logf("connection test completed")
}
