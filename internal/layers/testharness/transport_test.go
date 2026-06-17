package testharness

import (
	"octovpn/internal/layers/tcpmgmt"
	"octovpn/internal/layers/transport"
	"testing"
	"time"
)

func TestTransport_test(t *testing.T) {
	// Empty test to ensure the package compiles.
}

func TestTransport_Listener(t *testing.T) {
	l := NewTestHarness()
	th := l.(*TestHarness)

	c1, _, err := tcpmgmt.TCPConfigPair()
	if err != nil {
		t.Fatalf("tcpmgmt.TCPConfigPair failed: %v", err)
	}

	tc1 := &transport.TransportConfig{
		TcpListen: []*tcpmgmt.TcpListenConfig{c1},
	}

	fn := th.GetMsgFn()
	ipc1 := transport.NewTransport(tc1, fn)

	th.AddLayer(ipc1)

	time.Sleep(1000 * time.Millisecond) // Allow some time for the connection to be established

}

func TestTransport_Client(t *testing.T) {
	l := NewTestHarness()
	th := l.(*TestHarness)

	_, c2, err := tcpmgmt.TCPConfigPair()
	if err != nil {
		t.Fatalf("tcpmgmt.TCPConfigPair failed: %v", err)
	}

	tc2 := &transport.TransportConfig{
		TcpClient: []*tcpmgmt.TcpClientConfig{c2},
	}

	fn := th.GetMsgFn()
	ipc2 := transport.NewTransport(tc2, fn)

	th.AddLayer(ipc2)

	time.Sleep(2000 * time.Millisecond) // Allow some time for the connection to be established

}

func TestTransport_ReadWrite(t *testing.T) {
	l := NewTestHarness()
	th := l.(*TestHarness)

	c1, c2, _ := tcpmgmt.TCPConfigPair()
	c3, c4, _ := tcpmgmt.TCPConfigPair()

	tc1 := &transport.TransportConfig{
		TcpListen: []*tcpmgmt.TcpListenConfig{c1},
	}
	tc2 := &transport.TransportConfig{
		TcpClient: []*tcpmgmt.TcpClientConfig{c2},
	}
	tc3 := &transport.TransportConfig{
		TcpListen: []*tcpmgmt.TcpListenConfig{c3},
	}
	tc4 := &transport.TransportConfig{
		TcpClient: []*tcpmgmt.TcpClientConfig{c4},
	}

	fn := th.GetMsgFn()
	ipc1 := transport.NewTransport(tc1, fn)
	ipc2 := transport.NewTransport(tc2, fn)
	ipc3 := transport.NewTransport(tc3, fn)
	ipc4 := transport.NewTransport(tc4, fn)

	th.AddLayer(ipc1)
	th.AddLayer(ipc2)
	th.AddLayer(ipc3)
	th.AddLayer(ipc4)

	time.Sleep(2 * time.Second)
	th.Close()
}
