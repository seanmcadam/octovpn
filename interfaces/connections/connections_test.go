package connections

import (
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/interfaces/layers"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {

	cx := ctx.New()
	ch := make(chan layers.LayerInterface)

	New(cx, ch)

}

func TestConnections(t *testing.T) {

	cx := ctx.New()
	ch := make(chan layers.LayerInterface)

	ca, cb := layers.CreateLayerPair()

	conn := New(cx, ch)

	go func(){
		for {
			select{
			case s := <-conn.StatusCh():
				loggy.Printf("Status Change to:%s\n", s)
			}
		}
	}()

	ch <- ca
	ch <- cb

	time.Sleep(time.Second)
	conn.Close()
}
