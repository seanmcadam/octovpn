package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgIP4Packet struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

func NewIP4Packet(i ...interface{}) (interfaces.MsgInterface, error) {

	// Data Error checking here
	if len(i) == 0 {
		return nil, fmt.Errorf("NewIP4Packet: Missing data argument")
	}
	if data, ok := i[0].([]uint8); ok {
		return &MsgIP4Packet{
			msgID: GetNextMsgID(),
			dir:   interfaces.MsgDirectionDn,
			data:  data,
		}, nil
	}
	return nil, fmt.Errorf("NewIP4Packet: Invalid argument type %T, expected []uint8", i)
}

func UnmarshalIP4Packet(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgIP4Packet{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgIP4Packet) MsgName() interfaces.MsgNameType                  { return interfaces.PACKET_IP4 }
func (z *MsgIP4Packet) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (z *MsgIP4Packet) MsgLength() interfaces.MsgDataLengthType        { return interfaces.MsgDataLengthType(len(z.data)) }
func (z *MsgIP4Packet) DataBytes() []uint8                      { return z.data }
func (z *MsgIP4Packet) Marshal() []uint8                    { return MsgMarshal(z) }
func (z *MsgIP4Packet) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgIP4Packet) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgIP4Packet) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgIP4Packet) MsgDebug() string {
	return fmt.Sprintf("MsgIP4Packet: %d, len: %d", z.msgID, z.MsgLength())
}	