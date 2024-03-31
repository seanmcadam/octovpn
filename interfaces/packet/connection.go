package packet

import "time"

type ConnectionPacketStruct struct {
	subtype PSType
	value   uint64
	time    time.Time
	data    []byte
}

func (p *ConnectionPacketStruct) ToBytes() []byte       { return p.data }
func (p *ConnectionPacketStruct) Size() int             { return len(p.data) + 2 }
func (p *ConnectionPacketStruct) GetType() PType        { return ConnectionType }
func (p *ConnectionPacketStruct) GetSubType() PSType    { return p.subtype }
func (p *ConnectionPacketStruct) SetSubType(pst PSType) { p.subtype = pst }
func (p *ConnectionPacketStruct) GetValue() uint64      { return p.value }
func (p *ConnectionPacketStruct) SetValue(v uint64)     { p.value = v }
func (p *ConnectionPacketStruct) GetTime() time.Time    { return p.time }
func (p *ConnectionPacketStruct) SetTime(t time.Time)   { p.time = t }
