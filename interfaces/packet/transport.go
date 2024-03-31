package packet

import "time"

type TransportPacketStruct struct {
	subtype PSType
	value   uint64
	time    time.Time
	data    []byte
}

func (p *TransportPacketStruct) ToBytes() []byte       { return p.data }
func (p *TransportPacketStruct) Size() int             { return len(p.data) + 2 }
func (p *TransportPacketStruct) GetType() PType        { return TransportType }
func (p *TransportPacketStruct) GetSubType() PSType    { return p.subtype }
func (p *TransportPacketStruct) SetSubType(pst PSType) { p.subtype = pst }
func (p *TransportPacketStruct) GetValue() uint64      { return p.value }
func (p *TransportPacketStruct) SetValue(v uint64)     { p.value = v }
func (p *TransportPacketStruct) GetTime() time.Time    { return p.time }
func (p *TransportPacketStruct) SetTime(t time.Time)   { p.time = t }
