package tracker

import (
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {

	cx := ctx.New()
	pst := New(cx, 3, time.Millisecond*200)
	pst.Close()

}

func TestAddRemove(t *testing.T) {
	cx := ctx.New()
	tracker := New(cx, 3, time.Millisecond*2)

	go func() {
		for {
			r := <-tracker.RecvCh()
			if r == nil {
				break
			}
			loggy.Printf("%s", r.String())
		}
	}()

	for i := 0; i < 300; i++ {
		count := buffer.New()
		pi := data.NewCount(datatypes.PD_Local, uint64(i))
		count.Push(pi)
		tracker.Send(count)
	}

	for i := 0; i < 305; i++ {
		recv := buffer.New()
		pi := data.NewRecv(datatypes.PD_Local, uint64(i))
		recv.Push(pi)
		tracker.Send(recv)
	}

	cx.Cancel()
	time.Sleep(time.Millisecond * 500)
}

//func PrintSerial(c uint64, b *buffer.Buffer) {
//	loggy.Printf("Buffer Serial:%d", b.Serial())
//}
