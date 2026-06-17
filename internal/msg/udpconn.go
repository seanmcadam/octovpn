package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/ipconn"
)

type MsgUDPConn struct {
	msgID interfaces.MsgIDType
	conn  *ipconn.UDPConnStruct
	mtu   ipconn.IPMtuType
	dir   interfaces.MsgDirection
}

func NewUDPConnection(i ...interface{}) (interfaces.MsgInterface, error) {
	var conn *ipconn.UDPConnStruct
	if len(i) > 0 {
		if c, ok := i[0].(*ipconn.UDPConnStruct); ok {
			conn = c
		} else {
			return nil, fmt.Errorf("NewMsgUDPConn: Invalid argument type %T, expected *ipconn.UDPConnStruct", i[0])
		}
	}
	return &MsgUDPConn{
		msgID: GetNextMsgID(),
		conn:  conn,
		mtu:   ipconn.IPMtuDefault,
		dir:   interfaces.MsgDirectionUp,
	}, nil
}


func (z *MsgUDPConn) Conn() *ipconn.UDPConnStruct          { return z.conn }
func (*MsgUDPConn) MsgName() interfaces.MsgNameType                  { return interfaces.NEW_UDP_CONNECTION }
func (z *MsgUDPConn) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (*MsgUDPConn) MsgLength() interfaces.MsgDataLengthType            { return interfaces.MsgDataLengthType(0) }
func (*MsgUDPConn) DataBytes() []byte                         { return nil }
func (*MsgUDPConn) Marshal() []uint8                      { return nil }
func (z *MsgUDPConn) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgUDPConn) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgUDPConn) MagicByte() interfaces.MsgMagicNumberType { return interfaces.MsgMagicNumberV0 }
func (z *MsgUDPConn) MsgDebug() string {
	return fmt.Sprintf("MsgUDPConn: %d, conn: %v, mtu: %d", z.msgID, z.conn, z.mtu)
}		