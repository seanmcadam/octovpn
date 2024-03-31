
package packet

type TransportPacketStruct struct {
	subtype PSType
	data    []byte
}

func (pm *PacketManager) TransportPop() (p *TransportPacketStruct) {
	p = &TransportPacketStruct{}

	return p
}

func (p *TransportPacketStruct) ToBytes() []byte    { return p.data }
func (p *TransportPacketStruct) GetType() PType     { return ConnectionType }
func (p *TransportPacketStruct) GetSubType() PSType { return p.subtype }
func (p *TransportPacketStruct) Size() int          { return len(p.data) + 2 }
