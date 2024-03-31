package packet

import "github.com/seanmcadam/loggy"

type PType uint8
type PSType uint8

//
// Count/Recv 8  [PType] [PSType] [Count0]
// Count/Recv 16 [PType] [PSType] [Count0][Count1]
// Count/Recv 32 [PType] [PSType] [Count0]...[Count3]
// Count/Recv 64 [PType] [PSType] [Count0]...[Count7]
//

//
// Ping/Pong 8  [PType] [PSType] [Count0]            [TimeStamp0]...[TimeStamp7]
// Ping/Pong 16 [PType] [PSType] [Count0][Count1]    [TimeStamp0]...[TimeStamp7]
// Ping/Pong 32 [PType] [PSType] [Count0]...[Count3] [TimeStamp0]...[TimeStamp7]
// Ping/Pong 64 [PType] [PSType] [Count0]...[Count7] [TimeStamp0]...[TimeStamp7]
//

const (
	EmptyType      PType = 0x00
	ProtocolType   PType = 0x01
	ConnectionType PType = 0x02
	SiteType       PType = 0x04
	RouterType     PType = 0x08
	TransportType  PType = 0x80
	ErrorType      PType = 0xFF
	//
	Count8SubType    PSType = 0x00 //
	Count16SubType   PSType = 0x02 //
	Count32SubType   PSType = 0x04 //
	Count64SubType   PSType = 0x08 //
	Recv8SubType     PSType = 0x01 //
	Recv16SubType    PSType = 0x03 //
	Recv32SubType    PSType = 0x05 //
	Recv64SubType    PSType = 0x09 //
	Ping8SubType     PSType = 0x10 //
	Ping16SubType    PSType = 0x12 //
	Ping32SubType    PSType = 0x14 //
	Ping64SubType    PSType = 0x18 //
	Pong8SubType     PSType = 0x11 //
	Pong16SubType    PSType = 0x13 //
	Pong32SubType    PSType = 0x15 //
	Pong64SubType    PSType = 0x19 //
	ChalSubType      PSType = 0x80 // Sends challenge
	AuthSubType      PSType = 0x81 // Replies with auth
	AuthAckSubType   PSType = 0x82 // Auth Ack
	AuthNakSubType   PSType = 0x83 // Auth Nak
	EncryptedSubType PSType = 0x8F // Buffer data is encrypted (Connections layer) Pop and convert to another buffer packet
	SiteIDSubType    PSType = 0xE5 // Sends site ID
	RouteSubType     PSType = 0xE6 //
	EthSubType       PSType = 0xF0 //
	ArpSubType       PSType = 0xF1 //
	IP4SubType       PSType = 0xF2 //
	IP6SubType       PSType = 0xF4 //
	RawSubType       PSType = 0xFF //
)

func (p PType) String() string {
	switch p {
	case EmptyType:
		return "EmptyType"
	case ProtocolType:
		return "ProtocolType"
	case ConnectionType:
		return "ConnectionType"
	case SiteType:
		return "SiteType"
	case RouterType:
		return "RouterType"
	case TransportType:
		return "TransportType"
	case ErrorType:
		return "ErrorType"
	default:
		loggy.FatalStack("Bad PType")
	}
	return "This should not happen"
}
func (p PSType) String() string {
	switch p {
	case Count8SubType:
		return "Count8SubType"
	case Count16SubType:
		return "Count16SubType"
	case Count32SubType:
		return "Count32SubType"
	case Count64SubType:
		return "Count64SubType"
	case Recv8SubType:
		return "Recv8SubType"
	case Recv16SubType:
		return "Recv16SubType"
	case Recv32SubType:
		return "Recv32SubType"
	case Recv64SubType:
		return "Recv64SubType"
	case Ping8SubType:
		return "Ping8SubType"
	case Ping16SubType:
		return "Ping16SubType"
	case Ping32SubType:
		return "Ping32SubType"
	case Ping64SubType:
		return "Ping64SubType"
	case Pong8SubType:
		return "Pong8SubType"
	case Pong16SubType:
		return "Pong16SubType"
	case Pong32SubType:
		return "Pong32SubType"
	case Pong64SubType:
		return "Pong64SubType"
	case ChalSubType:
		return "ChalSubType"
	case AuthSubType:
		return "AuthSubType"
	case AuthAckSubType:
		return "AuthAckSubType"
	case AuthNakSubType:
		return "AuthNakSubType"
	case EncryptedSubType:
		return "EncryptedSubType"
	case SiteIDSubType:
		return "SiteIDSubType"
	case RouteSubType:
		return "RouteSubType"
	case EthSubType:
		return "EthSubType"
	case ArpSubType:
		return "ArpSubType"
	case IP4SubType:
		return "IP4SubType"
	case IP6SubType:
		return "IP6SubType"
	default:
		loggy.FatalStack("Bad PSType")
	}
	return "This should not happen"
}
