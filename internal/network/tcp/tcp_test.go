package tcp

import (
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/service/bufpool"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
)

// Used for debugging, set high for manual, low for automated
var establishTimeout time.Duration = time.Second

func TestCompile(t *testing.T) {}

// Setup a listen socket
// Create a client to connect to listen socket
// Write and read data over the sockets
func TestConnection(t *testing.T) {

	srvconn, cliconn, err := TCPPair(ctx.New())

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

	srvconn, cliconn, err := TCPPair(ctx.New())

	_ = err

	cliconn.Send(b2)
	time.Sleep(time.Millisecond * 100)
	sb2 := srvconn.ParentChan()
	_ = sb2

	time.Sleep(3 * time.Second)
}

func Test10SecPacketSend(t *testing.T) {

	establishTimeout = time.Minute

	b1 := bufpool.Pool.Get()
	b2 := bufpool.Pool.Get()

	b1.Push(data.NewCount(datatypes.PD_Protocol, 1))
	b2.Push(data.NewCount(datatypes.PD_Protocol, 2))

	srvconn, cliconn, err := TCPPair(ctx.New())
	if err != nil {
		t.Fatalf("Err:%s", err)
	}

	go func() {
		for {
			select {
			case b := <-srvconn.ParentChan():
				if b == nil {
					loggy.Debug("Server Recv nil")
					return
				}
				loggy.Debugf("Server Recv %s", b.String())
			case b := <-cliconn.ParentChan():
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
				buf.Push(data.NewCount(datatypes.PD_Connection, i))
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
}
