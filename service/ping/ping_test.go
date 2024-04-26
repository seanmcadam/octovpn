package ping

import (
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {
	ping := New(ctx.New(), time.Second, time.Second)

	var w sync.WaitGroup

	w.Add(10)
	go func() {
		for {
			b := <-ping.ParentChan()
			if b == nil {
				return
			}
			defer bufpool.Pool.Return(b)
			di := b.Pop()
			loggy.Debugf("Parent Chan: DI %s:%s ", di.GetDest(), di.GetPType())
			w.Done()
		}
	}()

	w.Wait()
	ping.Close()
}
