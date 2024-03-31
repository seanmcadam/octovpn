package packet

import (
	"testing"

	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/counter"
)

func TestCompile(t *testing.T) {}

func TestCreate(t *testing.T) {
	pool := bufferpool.New()
	buf := pool.Get()
	pm := New()
	pm.SetBuffer(buf)
	defer pm.UnsetBuffer()
}

func TestPushPop(t *testing.T) {
	val := uint16(257)
	c := counter.NewCount(uint64(val)).Uint()
	pool := bufferpool.New()
	buf := pool.Get()
	pm := New()
	pm.SetBuffer(buf)
	defer pm.UnsetBuffer()

	pm.PushCountProtocol(c)

	if pm.NextPacketType() != ProtocolType {
		t.Errorf("Bad packet type")
	}

	pi := pm.Pop()
	proto := pi.(*ProtocolPacketStruct)
	if proto.GetType() != ProtocolType {
		t.Errorf("Bad packet type")
	}
	if proto.GetSubType() != Count16SubType {
		t.Errorf("Bad packet sub type")
	}
	if proto.GetValue() != uint64(val) {
		t.Errorf("Bad count")
	}

}
