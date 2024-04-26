package multirouter

import (
	"testing"

	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

type TestLayer struct {
	LayerTest
}

func TestCompile(t *testing.T) {}

func TestRouter(t *testing.T) {

	l1 := &TestLayer{}
	l2 := &TestLayer{}
	l3 := &TestLayer{}
	l4 := &TestLayer{}
	l5 := &TestLayer{}
	l6 := &TestLayer{}
	l1.LayerInit()
	l2.LayerInit()
	l3.LayerInit()
	l4.LayerInit()
	l5.LayerInit()
	l6.LayerInit()

	mr := NewMultiRouter(l1)
	mr.Delete(l1.Serial())
	mr.Route(bufpool.Pool.Get())
	mr.Add(l1)
	mr.Add(l1)
	mr.Add(l2)
	mr.Add(l2)
	mr.Add(l3)
	mr.Add(l4)
	mr.Add(l5)
	mr.Add(l6)
	mr.Add(l6)

	mr.Route(bufpool.Pool.Get())
	mr.Delete(l1.Serial())
	mr.Delete(l1.Serial())
	mr.Route(bufpool.Pool.Get())
	mr.Delete(l2.Serial())
	mr.Route(bufpool.Pool.Get())
	mr.Delete(l3.Serial())
	mr.Delete(l3.Serial())
	mr.Route(bufpool.Pool.Get())
	mr.Delete(l4.Serial())
	mr.Delete(l5.Serial())
	mr.Delete(l5.Serial())
	mr.Delete(l6.Serial())
	mr.Delete(l6.Serial())
	mr.Route(bufpool.Pool.Get())

}

func dropbuf(l interfaces.LayerInterface, b interfaces.BufferInterface) {}
