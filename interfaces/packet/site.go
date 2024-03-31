package packet

type SitePacketStruct struct {
	subtype PSType
	data    []byte
}

func (pm *PacketManager) SitePop() (p *SitePacketStruct) {
	p = &SitePacketStruct{}

	return p
}

func (p *SitePacketStruct) ToBytes() []byte    { return p.data }
func (p *SitePacketStruct) GetType() PType     { return ConnectionType }
func (p *SitePacketStruct) GetSubType() PSType { return p.subtype }
func (p *SitePacketStruct) Size() int          { return len(p.data) + 2 }
