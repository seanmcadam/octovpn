package ping

import (
	"sync"
	"testing"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {

	freq := settings.ConfigPingFreqType(10)
	config, err := settings.NewConfigPing(&freq, nil, nil)
	if err != nil {
		t.Errorf("NewConfigPing failed:%s", err)
		return 
	}
	ping := New(ctx.New(), config)

	var w sync.WaitGroup

	w.Add(10)
	go func() {
		for {
			b := <-ping.ParentChan()
			if b == nil {
				return
			}
			defer bufpool.Pool.Return(b)
			di, err := b.Pop()
			if err != nil {
				t.Errorf("Pop() Err: %s",err)
			}
			loggy.Debugf("Parent Chan: DI %s:%s ", di.GetDest(), di.GetPType())
			w.Done()
		}
	}()

	w.Wait()
	ping.Close()
}
