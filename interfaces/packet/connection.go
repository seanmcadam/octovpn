package packet

import "time"

type ConnectionPacketStruct struct {
	subtype PSType
	value   uint64
	time    time.Time
	data    []byte
}

func (pm *PacketManager) ConnectionPop() (p *ConnectionPacketStruct) {
	p = &ConnectionPacketStruct{}

	return p
}

func (p *ConnectionPacketStruct) ToBytes() []byte    { return p.data }
func (p *ConnectionPacketStruct) GetType() PType     { return ConnectionType }
func (p *ConnectionPacketStruct) GetSubType() PSType { return p.subtype }
func (p *ConnectionPacketStruct) Size() int          { return len(p.data) + 2 }
