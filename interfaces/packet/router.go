package packet

type RouterPacketStruct struct {
	subtype PSType
	data    []byte
}

func (pm *PacketManager) RouterPop() (p *RouterPacketStruct) {
	p = &RouterPacketStruct{}

	return p
}

func (p *RouterPacketStruct) ToBytes() []byte    { return p.data }
func (p *RouterPacketStruct) GetType() PType     { return ConnectionType }
func (p *RouterPacketStruct) GetSubType() PSType { return p.subtype }
func (p *RouterPacketStruct) Size() int          { return len(p.data) + 2 }
