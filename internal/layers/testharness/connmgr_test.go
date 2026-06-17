package testharness

import (
	"octovpn/internal/ipconn"
	"octovpn/internal/layers/connmgr"
	"octovpn/internal/lib/test/iploop"
	"testing"
	"time"
)

func TestConnmgr_test(t *testing.T) {
	// Empty test to ensure the package compiles.
}

func TestConn_ReadWrite(t *testing.T) {
	l := NewTestHarness()
	th := l.(*TestHarness)

	_, c1, c2, err := iploop.TCPListenAndConnect()
	if err != nil {
		t.Fatalf("iploop.TCPListenAndConnect failed: %v", err)
	}
	ipc1 := ipconn.NewTCPConn(c1)
	ipc2 := ipconn.NewTCPConn(c2)
	defer ipc1.Close()
	defer ipc2.Close()

	cm1 := connmgr.NewConnMgr(th.GetMsgFn(), ipc1)
	cm2 := connmgr.NewConnMgr(th.GetMsgFn(), ipc2)

	th.AddLayer(cm1)
	th.AddLayer(cm2)

	time.Sleep(50000 * time.Millisecond) // Allow some time for the connection to be established
}
