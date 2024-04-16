package ping

import (
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
)


func TestConnection(t *testing.T) {
	var w sync.WaitGroup

	l1, l2 := layers.NewConnect(datatypes.PD_Protocol, datatypes.PD_Connection)

	ping1 := New(ctx.New(), time.Second, time.Second)
	ping2 := New(ctx.New(), time.Second, time.Second)

	l1.AddChild(ping1)
	w.Wait()
	l2.AddChild(ping2)

	w.Add(10)
	go func() {
		for {
			b := <-l2.ParentChan()
			if b == nil {
				return
			}
			defer bufpool.Pool.Return(b)
			di := b.Pop()
			loggy.Debugf("Parent Chan2: DI%s:%s ", di.GetDest(), di.GetPType())
			w.Done()
			b = <-l1.ParentChan()
			if b == nil {
				return
			}
			defer bufpool.Pool.Return(b)
			di = b.Pop()
			loggy.Debugf("Parent Chan1: DI%s:%s ", di.GetDest(), di.GetPType())
			w.Done()
		}
	}()

	w.Wait()
	ping1.Close()
	ping2.Close()
	l1.Close()
	l2.Close()
}
