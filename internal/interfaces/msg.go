package interfaces

import "fmt"

type MsgMagicNumberType uint8
type MsgNameType uint8
type MsgIDType uint64
type MsgDirection uint8
type MsgPayloadLengthType uint8
type MsgDataLengthType uint16

const MsgMagicNumberV0 MsgMagicNumberType = 0xF0 // Version Not used
const MsgMagicNumberV1 MsgMagicNumberType = 0xF1 // Version 1 of the message protocol
const MsgMagicNumberV2 MsgMagicNumberType = 0xF2 // Version 2 of the message protocol (future proofing)
const MsgMagicNumberV3 MsgMagicNumberType = 0xF3 // Version 3 of the message protocol
const MsgMagicNumberV4 MsgMagicNumberType = 0xF4 // Version 4 of the message protocol
const MsgMagicNumberV5 MsgMagicNumberType = 0xF5 // Version 5 of the message protocol
const MsgDirectionUp MsgDirection = 0x80         //
const MsgDirectionDn MsgDirection = 0x01         //

// -
// Some messages are not serializable, so they do not implement the Bytes() method
// This interface is used to define the common methods for all message types
// Serial representation of the Msg will consist of a
// Magic Number (version 1) (1 byte)
// Name (1 byte)
// ID (8 bytes)
// -
// Length Optional 2 bytes
// Bytes[] Optional Length bytes
// -
// Bytes[] Fixed Lenth
// -
type MsgInterface interface {
	MagicByte() MsgMagicNumberType // 1 byte
	MsgName() MsgNameType          // 1 byte
	MsgID() MsgIDType              // 8 bytes
	MsgLength() MsgDataLengthType  // 2 bytes (Could be fixed size too)
	DataBytes() []uint8            // Optional, for serializable messages
	Marshal() []uint8              // Serializes the message to a byte slice
	Direction() MsgDirection       // Returns the direction of the message (UP or DN)
	SetDirection(MsgDirection)     // Sets the direction of the message (UP or DN)
	MsgDebug() string              // Returns a debug string for the message
}

const (
	UNHANDLED          MsgNameType = iota //
	NOOP               MsgNameType = iota // Do nothing, discarded when received
	CLOSE              MsgNameType = iota // Connection and Parent
	CHAL               MsgNameType = iota // Connection
	AUTH               MsgNameType = iota // Connection
	PING_CONN          MsgNameType = iota // Connection
	PONG_CONN          MsgNameType = iota // Connection
	RECV_CONN          MsgNameType = iota // Connection
	PING_TRANS         MsgNameType = iota // Transport
	PONG_TRANS         MsgNameType = iota // Transport
	RECV_TRANS         MsgNameType = iota // Transport
	PING_SITE          MsgNameType = iota // Site
	PONG_SITE          MsgNameType = iota // Site
	RECV_SITE          MsgNameType = iota // Site
	RECV_ROUTER        MsgNameType = iota // Router
	PACKET_ETH         MsgNameType = iota // Router
	PACKET_IP          MsgNameType = iota // Router
	PACKET_IP4         MsgNameType = iota // Router
	PACKET_IP6         MsgNameType = iota // Router
	ROUTE_ADD          MsgNameType = iota // Router
	ROUTE_DEL          MsgNameType = iota // Router
	MAC_ADD            MsgNameType = iota // Router
	MAC_DEL            MsgNameType = iota // Router
	CONNECTION_UP      MsgNameType = iota // Parent Only
	CONNECTION_DOWN    MsgNameType = iota // Parent Only
	CONNECTION_LATENCY MsgNameType = iota // Parent Only
	CONNECTION_LOSSPCT MsgNameType = iota // Parent Only
	NEW_IP_CONNECTION  MsgNameType = iota // Parent Only
	NEW_TCP_CONNECTION MsgNameType = iota // Parent Only
	NEW_UDP_CONNECTION MsgNameType = iota // Parent Only
	MSG_ERROR          MsgNameType = 127  // Reserved for Error messages
	UNKNOWN_MSG_TYPE   MsgNameType = 255  // Reserved for unknown message types
)

func (m MsgNameType) String() string {
	switch m {
	case NOOP:
		return "NOOP"
	case CHAL:
		return "CHAL"
	case AUTH:
		return "AUTH"
	case PACKET_ETH:
		return "PACKET_ETH"
	case PACKET_IP4:
		return "PACKET_IP4"
	case PACKET_IP6:
		return "PACKET_IP6"
	case CLOSE:
		return "CLOSE"
	case ROUTE_ADD:
		return "ROUTE_ADD"
	case ROUTE_DEL:
		return "ROUTE_DEL"
	case PING_SITE:
		return "PING_SITE"
	case PONG_SITE:
		return "PONG_SITE"
	case RECV_SITE:
		return "RECV_SITE"
	case PING_TRANS:
		return "PING_TRANS"
	case PONG_TRANS:
		return "PONG_TRANS"
	case RECV_TRANS:
		return "RECV_TRANS"
	case PING_CONN:
		return "PING_CONN"
	case PONG_CONN:
		return "PONG_CONN"
	case RECV_CONN:
		return "RECV_CONN"
	case RECV_ROUTER:
		return "RECV_ROUTER"
	case NEW_IP_CONNECTION:
		return "NEW_IP_CONNECTION"
	case NEW_TCP_CONNECTION:
		return "NEW_TCP_CONNECTION"
	case NEW_UDP_CONNECTION:
		return "NEW_UDP_CONNECTION"
	case CONNECTION_UP:
		return "CONNECTION_UP"
	case CONNECTION_DOWN:
		return "CONNECTION_DOWN"
	case CONNECTION_LATENCY:
		return "CONNECTION_LATENCY"
	case CONNECTION_LOSSPCT:
		return "CONNECTION_LOSSPCT"
	case MSG_ERROR:
		return "MSG_ERROR"
	case UNKNOWN_MSG_TYPE:
		return "UNKNOWN_MSG_TYPE"
	case UNHANDLED:
		return "UNHANDLED"
	case PACKET_IP:
		return "PACKET_IP"
	case MAC_ADD:
		return "MAC_ADD"
	case MAC_DEL:
		return "MAC_DEL"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", byte(m))
	}
}

func MsgSprintf(m MsgInterface) string {
	return fmt.Sprintf("%s(%d)", m.MsgName().String(), m.MsgID())
}

func (dir MsgDirection) String() string {
	switch dir {
	case MsgDirectionUp:
		return "UP"
	case MsgDirectionDn:
		return "DN"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", byte(dir))
	}
}
