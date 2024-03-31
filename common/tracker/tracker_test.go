package tracker

import (
	"testing"
	"time"

	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {

	cx := ctx.New()
	New(cx)
	cx.Cancel()

}

func TestAddRemove(t *testing.T) {
	pool := bufferpool.New()
	cx := ctx.New()
	tracker := New(cx)

	for i := 0; i < 100; i++ {
		tracker.Add(pool.Get(), time.Millisecond*time.Duration(i), PrintSerial)
	}

	for i := 0; i < 10; i++ {
		tracker.Remove(uint64(i))
	}

	cx.Cancel()
	time.Sleep(time.Millisecond * 500)
}

func PrintSerial(c uint64, b *bufferpool.Buffer) {
	loggy.Printf("Buffer Serial:%d", b.Serial())
}
