package multirouter

import (
	"fmt"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/interfaces"
)

type LayerTest struct {
	serial uint64
}

var serial *counter.CounterStruct[uint64]

func init() {
	serial = counter.New64(ctx.New())
	serial.Next() // Get 0, so we start at 1
}
func (l *LayerTest) LayerInit()     { l.serial = serial.Next().Uint() }
func (l *LayerTest) Serial() uint64 { return l.serial }
func (l *LayerTest) Id() string     { return fmt.Sprintf("[%d]LayerTest", l.serial) }
func (l *LayerTest) ParentChan() chan interfaces.BufferInterface {
	return make(chan interfaces.BufferInterface)
}
func (l *LayerTest) Send(b interfaces.BufferInterface)  { loggy.Debugf("Drop Buffer:%d", b.Serial()) }
func (l *LayerTest) AddChild(interfaces.LayerInterface) {}
func (l *LayerTest) Close()                             {}
func (l *LayerTest) DoneChan() <-chan struct{}          { return make(<-chan struct{}) }
