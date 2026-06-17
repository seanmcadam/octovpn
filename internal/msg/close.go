package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgClose struct {
	msgID    interfaces.MsgIDType
	dir      interfaces.MsgDirection
	Instance interface{}
}

func NewClose(args ...interface{}) (m interfaces.MsgInterface, err error) {
	msg := &MsgClose{
		msgID:    GetNextMsgID(),
		dir:      interfaces.MsgDirectionUp,
		Instance: nil,
	}
	if len(args) > 0 {
		msg.Instance = args[0]
	}
	m = msg
	return m, err
}

func (*MsgClose) MsgName() interfaces.MsgNameType                  { return interfaces.CLOSE }
func (z *MsgClose) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (*MsgClose) MsgLength() interfaces.MsgDataLengthType          { return interfaces.MsgDataLengthType(0) }
func (*MsgClose) DataBytes() []byte                     { return nil }
func (z *MsgClose) Marshal() []uint8                    { return MsgMarshal(z) }
func (z *MsgClose) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgClose) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgClose) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgClose) MsgDebug() string {
	return fmt.Sprintf("MsgClose: %d", z.msgID)
}
