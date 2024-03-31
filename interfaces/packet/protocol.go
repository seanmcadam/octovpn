package packet

import (
	"time"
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

func (p *ProtocolPacketStruct) ToBytes() []byte       { return p.data }
func (p *ProtocolPacketStruct) Size() int             { return len(p.data) + 2 }
func (p *ProtocolPacketStruct) GetType() PType        { return ProtocolType }
func (p *ProtocolPacketStruct) GetSubType() PSType    { return p.subtype }
func (p *ProtocolPacketStruct) SetSubType(pst PSType) { p.subtype = pst }
func (p *ProtocolPacketStruct) GetValue() uint64      { return p.value }
func (p *ProtocolPacketStruct) SetValue(v uint64)     { p.value = v }
func (p *ProtocolPacketStruct) GetTime() time.Time    { return p.time }
func (p *ProtocolPacketStruct) SetTime(t time.Time)   { p.time = t }
