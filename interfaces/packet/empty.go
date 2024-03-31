package packet

import "time"

type EmptyPacketStruct struct {
	subtype PSType
	value   uint64
	time    time.Time
	data    []byte
}

func (p *EmptyPacketStruct) ToBytes() []byte       { return p.data }
func (p *EmptyPacketStruct) Size() int             { return len(p.data) + 2 }
func (p *EmptyPacketStruct) GetType() PType        { return EmptyType }
func (p *EmptyPacketStruct) GetSubType() PSType    { return p.subtype }
func (p *EmptyPacketStruct) SetSubType(pst PSType) { p.subtype = pst }
func (p *EmptyPacketStruct) GetValue() uint64      { return p.value }
func (p *EmptyPacketStruct) SetValue(v uint64)     { p.value = v }
func (p *EmptyPacketStruct) GetTime() time.Time    { return p.time }
func (p *EmptyPacketStruct) SetTime(t time.Time)   { p.time = t }
