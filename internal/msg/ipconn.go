package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/ipconn"
)

type MsgIPConn struct {
	msgID interfaces.MsgIDType
	conn  ipconn.IPConn
	mtu   ipconn.IPMtuType
	dir   interfaces.MsgDirection
}

func NewIPConnection(i ...interface{}) (interfaces.MsgInterface, error) {
	var conn ipconn.IPConn
	if len(i) > 0 {
		if c, ok := i[0].(ipconn.IPConn); ok {
			conn = c
		} else {
			return nil, fmt.Errorf("NewMsgUDPConn: Invalid argument type %T, expected *ipconn.IPConn", i[0])
		}
	}
	return &MsgIPConn{
		msgID: GetNextMsgID(),
		conn:  conn,
		mtu:   ipconn.IPMtuDefault,
		dir:   interfaces.MsgDirectionUp,
	}, nil
}

func (z *MsgIPConn) Conn() ipconn.IPConn                            { return z.conn }
func (*MsgIPConn) MsgName() interfaces.MsgNameType                  { return interfaces.NEW_IP_CONNECTION }
func (z *MsgIPConn) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (*MsgIPConn) MsgLength() interfaces.MsgDataLengthType          { return interfaces.MsgDataLengthType(0) }
func (*MsgIPConn) DataBytes() []byte                                { return nil }
func (*MsgIPConn) Marshal() []uint8                                 { return nil }
func (z *MsgIPConn) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgIPConn) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgIPConn) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV0 }
func (z *MsgIPConn) MsgDebug() string {
	return fmt.Sprintf("MsgIPConn: %d, conn: %v, mtu: %d", z.msgID, z.conn, z.mtu)
}
