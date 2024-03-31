package packet

import "time"

type RouterPacketStruct struct {
	subtype PSType
	value   uint64
	time    time.Time
	data    []byte
}

func (p *RouterPacketStruct) ToBytes() []byte       { return p.data }
func (p *RouterPacketStruct) Size() int             { return len(p.data) + 2 }
func (p *RouterPacketStruct) GetType() PType        { return RouterType }
func (p *RouterPacketStruct) GetSubType() PSType    { return p.subtype }
func (p *RouterPacketStruct) SetSubType(pst PSType) { p.subtype = pst }
func (p *RouterPacketStruct) GetValue() uint64      { return p.value }
func (p *RouterPacketStruct) SetValue(v uint64)     { p.value = v }
func (p *RouterPacketStruct) GetTime() time.Time    { return p.time }
func (p *RouterPacketStruct) SetTime(t time.Time)   { p.time = t }
