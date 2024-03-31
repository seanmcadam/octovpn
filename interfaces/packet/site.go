package packet

import "time"

type SitePacketStruct struct {
	subtype PSType
	value   uint64
	time    time.Time
	data    []byte
}

func (p *SitePacketStruct) ToBytes() []byte       { return p.data }
func (p *SitePacketStruct) Size() int             { return len(p.data) + 2 }
func (p *SitePacketStruct) GetType() PType        { return SiteType }
func (p *SitePacketStruct) GetSubType() PSType    { return p.subtype }
func (p *SitePacketStruct) SetSubType(pst PSType) { p.subtype = pst }
func (p *SitePacketStruct) GetValue() uint64      { return p.value }
func (p *SitePacketStruct) SetValue(v uint64)     { p.value = v }
func (p *SitePacketStruct) GetTime() time.Time    { return p.time }
func (p *SitePacketStruct) SetTime(t time.Time)   { p.time = t }
