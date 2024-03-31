package packet

import (
	"time"

	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/loggy"
)

//
// Counts and Ping
// Recv and Pongs
//

type ProtocolPacketStruct struct {
	subtype PSType
	value   uint64
	time    time.Time
	data    []byte
}

func (p *ProtocolPacketStruct) ToBytes() []byte    { return p.data }
func (p *ProtocolPacketStruct) GetType() PType     { return ProtocolType }
func (p *ProtocolPacketStruct) GetSubType() PSType { return p.subtype }
func (p *ProtocolPacketStruct) Size() int          { return len(p.data) + 2 }
func (p *ProtocolPacketStruct) Value() uint64      { return p.value }
func (p *ProtocolPacketStruct) Time() time.Time    { return p.time }

func NewProtocolCount(c counter.Count) (p *ProtocolPacketStruct) {
	p = &ProtocolPacketStruct{
		data: make([]byte, 0, 4),
	}

	p.data = append(p.data, c.ToByte()...)
	switch len(p.data) {
	case 1:
		p.subtype = Count8SubType
	case 2:
		p.subtype = Count16SubType
	case 4:
		p.subtype = Count32SubType
	case 8:
		p.subtype = Count64SubType
	}

	return p

}

func (pm *PacketManager) ProtocolPop() (p *ProtocolPacketStruct) {
	p = &ProtocolPacketStruct{}

	p.subtype = PSType(pm.b.TrimByte())
	switch p.subtype {
	case Count8SubType:
		fallthrough
	case Recv8SubType:
		p.value = uint64(pm.PopUint8())
	case Count16SubType:
		fallthrough
	case Recv16SubType:
		p.value = uint64(pm.PopUint16())
	case Count32SubType:
		fallthrough
	case Recv32SubType:
		p.value = uint64(pm.PopUint32())
	case Count64SubType:
		fallthrough
	case Recv64SubType:
		p.value = uint64(pm.PopUint64())
	case Ping8SubType:
		fallthrough
	case Pong8SubType:
		p.value = uint64(pm.PopUint8())
		p.time = pm.PopTime()
	case Ping16SubType:
		fallthrough
	case Pong16SubType:
		p.value = uint64(pm.PopUint16())
		p.time = pm.PopTime()
	case Ping32SubType:
		fallthrough
	case Pong32SubType:
		p.value = uint64(pm.PopUint32())
		p.time = pm.PopTime()
	case Ping64SubType:
		fallthrough
	case Pong64SubType:
		p.value = pm.PopUint64()
		p.time = pm.PopTime()
	default:
		loggy.FatalfStack("Unknown PSType:%x", p.subtype)
	}

	return p
}

func (pm *PacketManager) PushCountProtocol(v uint64) {
	if v < 0x0000000000000100 {
		pm.PushUint8(uint8(v))
		pm.PushSubType(Count8SubType)
	} else if v < 0x0000000000010000 {
		pm.PushUint16(uint16(v))
		pm.PushSubType(Count16SubType)
	} else if v < 0x0000000100000000 {
		pm.PushUint32(uint32(v))
		pm.PushSubType(Count32SubType)
	} else {
		pm.PushUint64(uint64(v))
		pm.PushSubType(Count64SubType)
	}
	pm.PushType(ProtocolType)
}

func (pm *PacketManager) PushRecvProtocol(v uint64) {
	if v < 0x0000000000000100 {
		pm.PushUint8(uint8(v))
		pm.PushSubType(Recv8SubType)
	} else if v < 0x0000000000010000 {
		pm.PushUint16(uint16(v))
		pm.PushSubType(Recv16SubType)
	} else if v < 0x0000000100000000 {
		pm.PushUint32(uint32(v))
		pm.PushSubType(Recv32SubType)
	} else {
		pm.PushUint64(uint64(v))
		pm.PushSubType(Recv64SubType)
	}
	pm.PushType(ProtocolType)
}

func (pm *PacketManager) PushPingProtocol(v uint64) {

	pm.PushTimeNow()
	if v < 0x0000000000000100 {
		pm.PushUint8(uint8(v))
		pm.PushSubType(Ping8SubType)
	} else if v < 0x0000000000010000 {
		pm.PushUint16(uint16(v))
		pm.PushSubType(Ping16SubType)
	} else if v < 0x0000000100000000 {
		pm.PushUint32(uint32(v))
		pm.PushSubType(Ping32SubType)
	} else {
		pm.PushUint64(uint64(v))
		pm.PushSubType(Ping64SubType)
	}
	pm.PushType(ProtocolType)
}

func (pm *PacketManager) PushPongProtocol(v uint64, t time.Time) {
	pm.PushTime(t)
	if v < 0x0000000000000100 {
		pm.PushUint8(uint8(v))
		pm.PushSubType(Pong8SubType)
	} else if v < 0x0000000000010000 {
		pm.PushUint16(uint16(v))
		pm.PushSubType(Pong16SubType)
	} else if v < 0x0000000100000000 {
		pm.PushUint32(uint32(v))
		pm.PushSubType(Pong32SubType)
	} else {
		pm.PushUint64(uint64(v))
		pm.PushSubType(Pong64SubType)
	}
	pm.PushType(ProtocolType)
}
