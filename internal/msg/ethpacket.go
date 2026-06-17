package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/packets/ethernet"
)

type MsgEthPacket struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	eth   *ethernet.Packet
}

func NewEthPacket(i ...interface{}) (interfaces.MsgInterface, error) {

	// Data Error checking here
	if len(i) == 0 {
		return nil, fmt.Errorf("NewEthPacket: Missing data argument")
	}
	if data, ok := i[0].([]uint8); ok {
		packet, err := ethernet.New(data)
		if err != nil {
			return nil, fmt.Errorf("NewEthPacket: %w", err)
		}
		return &MsgEthPacket{
			msgID: GetNextMsgID(),
			dir:   interfaces.MsgDirectionUp,
			eth:   packet,
		}, nil
	}
	return nil, fmt.Errorf("NewIP4Packet: Invalid argument type %T, expected []uint8", i)
}

func UnmarshalEthPacket(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	packet, err := ethernet.New(data)
	if err != nil {
		return nil, fmt.Errorf("UnmarshalEthPacket: %w", err)
	}
	return &MsgEthPacket{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		eth:   packet,
	}, nil
}

func (*MsgEthPacket) MsgName() interfaces.MsgNameType { return interfaces.PACKET_ETH }
func (z *MsgEthPacket) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgEthPacket) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.eth.Bytes()))
}
func (z *MsgEthPacket) DataBytes() []uint8                             { return z.eth.Bytes() }
func (z *MsgEthPacket) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgEthPacket) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgEthPacket) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgEthPacket) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgEthPacket) MsgDebug() string {
	return fmt.Sprintf("MsgEthPacket: %d, len: %d", z.msgID, z.MsgLength())
}
