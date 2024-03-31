package packet

import (
	"testing"
	"time"

	"github.com/seanmcadam/bufferpool"
)

func init() {
	pool = bufferpool.New()
}

func TestProtocolPacketStruct(t *testing.T) {

	p := &ProtocolPacketStruct{
		subtype: Count8SubType,
		value:   1,
		time:    time.Now(),
		data:    nil,
	}

	p.ToBytes()
	p.Size()
	p.GetType()
	p.GetSubType()
	p.GetValue()
	p.GetTime()
	p.SetSubType(Count8SubType)
	p.SetTime(time.Now())
	p.SetValue(0x1)

}

func TestProtocolPop(t *testing.T) {

	tm := time.Now()

	type countStruct struct {
		sr      func(uint64)
		value   uint64
		subtype PSType
	}

	type pingStruct struct {
		sr      func(uint64, time.Time)
		value   uint64
		subtype PSType
		time    time.Time
	}

	u8 := uint64(0x000000000000001F)
	u16 := uint64(0x0000000000002FFF)
	u32 := uint64(0x00000000003FFFFF)
	u64 := uint64(0x0000004FFFFFFFFF)

	pm := New()

	var count [12]countStruct
	count[0] = countStruct{sr: pm.PushCountProtocol, value: u8, subtype: Count8SubType}
	count[1] = countStruct{sr: pm.PushCountProtocol, value: u16, subtype: Count16SubType}
	count[2] = countStruct{sr: pm.PushCountProtocol, value: u32, subtype: Count32SubType}
	count[3] = countStruct{sr: pm.PushCountProtocol, value: u64, subtype: Count64SubType}
	count[4] = countStruct{sr: pm.PushRecvProtocol, value: u8, subtype: Recv8SubType}
	count[5] = countStruct{sr: pm.PushRecvProtocol, value: u16, subtype: Recv16SubType}
	count[6] = countStruct{sr: pm.PushRecvProtocol, value: u32, subtype: Recv32SubType}
	count[7] = countStruct{sr: pm.PushRecvProtocol, value: u64, subtype: Recv64SubType}
	count[8] = countStruct{sr: pm.PushPingProtocol, value: u8, subtype: Ping8SubType}
	count[9] = countStruct{sr: pm.PushPingProtocol, value: u16, subtype: Ping16SubType}
	count[10] = countStruct{sr: pm.PushPingProtocol, value: u32, subtype: Ping32SubType}
	count[11] = countStruct{sr: pm.PushPingProtocol, value: u64, subtype: Ping64SubType}

	var ping [4]pingStruct
	ping[0] = pingStruct{sr: pm.PushPongProtocol, value: u8, subtype: Pong8SubType, time: tm}
	ping[1] = pingStruct{sr: pm.PushPongProtocol, value: u16, subtype: Pong16SubType, time: tm}
	ping[2] = pingStruct{sr: pm.PushPongProtocol, value: u32, subtype: Pong32SubType, time: tm}
	ping[3] = pingStruct{sr: pm.PushPongProtocol, value: u64, subtype: Pong64SubType, time: tm}

	for i, x := range count {
		pm.SetBuffer(pool.Get())
		x.sr(x.value)
		p := pm.Pop().(*ProtocolPacketStruct)
		if p.GetType() != ProtocolType {
			t.Errorf("Wrong Protocol Type:%s:%s", ProtocolType.String(), ProtocolType.String())
		}
		if p.GetSubType() != x.subtype {
			t.Errorf("Wrong Protocol Sub Type: %s:%s", p.GetSubType().String(), x.subtype.String())
		}
		if p.GetValue() != x.value {
			t.Errorf("Wrong Value:%d", i)
		}
		pm.UnsetBuffer()
	}

	for i, x := range ping {
		pm.SetBuffer(pool.Get())
		x.sr(x.value, x.time)
		p := pm.Pop().(*ProtocolPacketStruct)
		if p.GetType() != ProtocolType {
			t.Errorf("Wrong Protocol Type:%s", ProtocolType.String())
		}
		if p.GetSubType() != x.subtype {
			t.Errorf("Wrong Protocol Sub Type: %s", p.GetSubType().String())
		}
		if p.GetValue() != x.value {
			t.Errorf("Wrong Value:%d", i)
		}
		if 0 == p.GetTime().Compare(x.time) {
			t.Errorf("Wrong Time:%d", i)
		}
	}
}
