package ping

import (
	"sync"
	"testing"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

func TestConnection(t *testing.T) {
	var w sync.WaitGroup

	// Creates two Protocol layers with parent out to connection layer
	l1, l2 := layers.NewConnect(datatypes.PD_Protocol, datatypes.PD_Connection)

	freq := settings.ConfigPingFreqType(10)
	config, err := settings.NewConfigPing(&freq, nil, nil)
	if err != nil {
		t.Errorf("NewConfigPing failed:%s", err)
		return 
	}

	ping1 := New(ctx.New(), config)
	ping2 := New(ctx.New(), config)

	l1.AddChild(ping1)
	l2.AddChild(ping2)

	w.Add(1000)
	go func() {
		for {
			b := <-l2.ParentChan()
			if b == nil {
				return
			}
			defer bufpool.Pool.Return(b)
			di, err := b.Pop()
			if err != nil {
				t.Errorf("L2 Pop() Err: %s",err)
			}
			loggy.Debugf("Parent Chan2: DI%s:%s ", di.GetDest(), di.GetPType())
			w.Done()
		}
	}()

	go func() {
		for {
			b := <-l1.ParentChan()
			if b == nil {
				return
			}
			defer bufpool.Pool.Return(b)
			di, err := b.Pop()
			if err != nil {
				t.Errorf("L1 Pop() Err: %s",err)
			}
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
