package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/packets/ip"
)

type MsgIPPacket struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	ip    *ip.Packet
}

func NewIPPacket(i ...interface{}) (interfaces.MsgInterface, error) {
	// Data Error checking here
	if len(i) == 0 {
		return nil, fmt.Errorf("NewMsgIPPacket: Missing data argument")
	}
	if d, ok := i[0].([]uint8); ok {
		packet, err := ip.New(d)
		if err != nil {
			return nil, fmt.Errorf("NewMsgIPPacket: %w", err)
		}
		return &MsgIPPacket{
			msgID: GetNextMsgID(),
			dir:   interfaces.MsgDirectionUp,
			ip:    packet,
		}, nil
	} else {
		return nil, fmt.Errorf("NewMsgIPPacket: Invalid argument type %T, expected []uint8", i[0])
	}

}

func UnmarshalIPPacket(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	packet, err := ip.New(data)
	if err != nil {
		return nil, fmt.Errorf("UnmarshalIPPacket: %w", err)
	}
	return &MsgIPPacket{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		ip:    packet,
	}, nil
}

func (*MsgIPPacket) MsgName() interfaces.MsgNameType { return interfaces.PACKET_IP4 }
func (z *MsgIPPacket) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgIPPacket) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.ip.Bytes()))
}
func (z *MsgIPPacket) DataBytes() []uint8                             { return z.ip.Bytes() }
func (z *MsgIPPacket) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgIPPacket) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgIPPacket) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgIPPacket) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgIPPacket) MsgDebug() string {
	return fmt.Sprintf("MsgIPPacket: %d, len: %d", z.msgID, z.MsgLength())
}
