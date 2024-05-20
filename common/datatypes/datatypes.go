package datatypes

import "github.com/seanmcadam/loggy"

type PDest uint8
type PType uint8
type PName uint8
type PLen uint8
type PStatus uint8
type PChal uint8
type PEth uint8

const (
	PD_None       PDest = 0x00
	PD_Protocol   PDest = 0x01
	PD_Connection PDest = 0x02
	PD_Site       PDest = 0x03
	PD_Router     PDest = 0x04
	PD_Transport  PDest = 0x05
	PD_Local      PDest = 0x10 // Destined for me
	PD_Remote     PDest = 0x20 // Find me the gateway
	PD_Gateway    PDest = 0x30 // Path to the other side
	PD_Parent     PDest = 0x40 // Send up the chain
	PD_Error      PDest = 0xFF
)

const (
	PL_0     PLen = 0x00
	PL_8     PLen = 0x01
	PL_16    PLen = 0x02
	PL_32    PLen = 0x04
	PL_64    PLen = 0x08
	PL_Error PLen = 0x0F
)

const (
	PS_Down    PStatus = 0x00
	PS_Up      PStatus = 0x01
	PS_Loss    PStatus = 0x02
	PS_Latency PStatus = 0x03
	PS_Error   PStatus = 0x0F
)

const (
	PC_Chal  PChal = 0x01
	PC_Auth  PChal = 0x02
	PC_Ack   PChal = 0x04
	PC_Nak   PChal = 0x08
	PC_Error PChal = 0x0F
)

const (
	PE_Ether PEth = 0x0
	PE_IP4   PEth = 0x1
	PE_IP6   PEth = 0x2
	PE_Arp   PEth = 0x4
	PE_Error PEth = 0xF
)

const (
	PN_Empty     PName = 0x00
	PN_Count     PName = 0x10
	PN_Recv      PName = 0x20
	PN_Ping      PName = 0x30
	PN_Pong      PName = 0x40
	PN_Status    PName = 0x50
	PN_Challenge PName = 0x60
	PN_Auth      PName = 0x70
	PN_Site      PName = 0x80
	PN_Router    PName = 0x90
	PN_Transport PName = 0xA0
	PN_Unused1   PName = 0xB0
	PN_Encrypted PName = 0xC0
	PN_Raw       PName = 0xD0
	PN_Register  PName = 0xE0
	PN_Error     PName = 0xF0
)
const (
	ET_Whatever = 0x01
	ET_General  = 0x0F
)
const (
	PT_Empty          = PType(PN_Empty)
	PT_Count8         = PType(PN_Count) | PType(PL_8)
	PT_Count16        = PType(PN_Count) | PType(PL_16)
	PT_Count32        = PType(PN_Count) | PType(PL_32)
	PT_Count64        = PType(PN_Count) | PType(PL_64)
	PT_CountError     = PType(PN_Count) | PType(PL_Error)
	PT_Recv8          = PType(PN_Recv) | PType(PL_8)
	PT_Recv16         = PType(PN_Recv) | PType(PL_16)
	PT_Recv32         = PType(PN_Recv) | PType(PL_32)
	PT_Recv64         = PType(PN_Recv) | PType(PL_64)
	PT_RecvError      = PType(PN_Recv) | PType(PL_Error)
	PT_Ping8          = PType(PN_Ping) | PType(PL_8)
	PT_Ping16         = PType(PN_Ping) | PType(PL_16)
	PT_Ping32         = PType(PN_Ping) | PType(PL_32)
	PT_Ping64         = PType(PN_Ping) | PType(PL_64)
	PT_PingError      = PType(PN_Ping) | PType(PL_Error)
	PT_Pong8          = PType(PN_Pong) | PType(PL_8)
	PT_Pong16         = PType(PN_Pong) | PType(PL_16)
	PT_Pong32         = PType(PN_Pong) | PType(PL_32)
	PT_Pong64         = PType(PN_Pong) | PType(PL_64)
	PT_PongError      = PType(PN_Pong) | PType(PL_Error)
	PT_StatusDown     = PType(PN_Status) | PType(PS_Down)
	PT_StatusUp       = PType(PN_Status) | PType(PS_Up)
	PT_StatusLoss     = PType(PN_Status) | PType(PS_Loss)
	PT_StatusLatency  = PType(PN_Status) | PType(PS_Latency)
	PT_StatusError    = PType(PN_Status) | PType(PS_Error)
	PT_Chal           = PType(PN_Challenge) | PType(PC_Chal)
	PT_Auth           = PType(PN_Challenge) | PType(PC_Auth)
	PT_AuthAck        = PType(PN_Challenge) | PType(PC_Ack)
	PT_AuthNak        = PType(PN_Challenge) | PType(PC_Nak)
	PT_ChalError      = PType(PN_Challenge) | PType(PC_Error)
	PT_Site           = PType(PN_Site)
	PT_Route          = PType(PN_Router)
	PT_Ether          = PType(PN_Transport) | PType(PE_Ether)
	PT_IP4            = PType(PN_Transport) | PType(PE_IP4)
	PT_IP6            = PType(PN_Transport) | PType(PE_IP6)
	PT_Arp            = PType(PN_Transport) | PType(PE_Arp)
	PT_TransportError = PType(PN_Transport) | PType(PE_Error)
	PT_Encrypted      = PType(PN_Encrypted)
	PT_Raw            = PType(PN_Raw)
	PT_Register       = PType(PN_Register)
	PT_Error          = PType(PN_Error)
	PT_ErrorGeneral   = PType(PN_Error) | PType(ET_General)
)

func (pt PType) usn() PType {
	return pt & 0xF0
}

func (pt PType) lsn() PType {
	return pt & 0x0F
}

func (pt PType) PN() PName {
	return PName(pt.usn())
}

func (pt PType) PL() PLen {
	return PLen(pt.lsn())
}

func (pt PType) PS() PStatus {
	return PStatus(pt.lsn())
}

func (pt PType) PC() PChal {
	return PChal(pt.lsn())
}

func (pt PType) PE() PEth {
	return PEth(pt.lsn())
}

func (p PDest) String() string {
	switch p {
	case PD_None:
		return "PD_None"
	case PD_Protocol:
		return "PD_Protocol"
	case PD_Connection:
		return "PD_Connection"
	case PD_Site:
		return "PD_Site"
	case PD_Router:
		return "PD_Router"
	case PD_Transport:
		return "PD_Transport"
	case PD_Local:
		return "PD_Local"
	case PD_Remote:
		return "PD_Remote"
	case PD_Gateway:
		return "PD_Gateway"
	case PD_Parent:
		return "PD_Parent"
	case PD_Error:
		return "PD_Error"
	default:
		loggy.FatalfStack("Bad Dest %s", string(p))
	}
	return "This should not happen"
}

func (p PType) String() string {
	switch p {
	case PT_Count8:
		return "Count8PType"
	case PT_Count16:
		return "Count16PType"
	case PT_Count32:
		return "Count32PType"
	case PT_Count64:
		return "Count64PType"
	case PT_Recv8:
		return "Recv8PType"
	case PT_Recv16:
		return "Recv16PType"
	case PT_Recv32:
		return "Recv32PType"
	case PT_Recv64:
		return "Recv64PType"
	case PT_Ping8:
		return "Ping8PType"
	case PT_Ping16:
		return "Ping16PType"
	case PT_Ping32:
		return "Ping32PType"
	case PT_Ping64:
		return "Ping64PType"
	case PT_Pong8:
		return "Pong8PType"
	case PT_Pong16:
		return "Pong16PType"
	case PT_Pong32:
		return "Pong32PType"
	case PT_Pong64:
		return "Pong64PType"
	case PT_Chal:
		return "ChalPType"
	case PT_Auth:
		return "AuthPType"
	case PT_AuthAck:
		return "AuthAckPType"
	case PT_AuthNak:
		return "AuthNakPType"
	case PT_Encrypted:
		return "EncryptedPType"
	case PT_Site:
		return "SiteIDPType"
	case PT_Route:
		return "RoutePType"
	case PT_Ether:
		return "EthPType"
	case PT_IP4:
		return "IP4PType"
	case PT_IP6:
		return "IP6PType"
	case PT_Arp:
		return "ArpPType"
	case PT_Register:
		return "RegisterPType"
	case PT_Raw:
		return "RawPType"
	case PT_Empty:
		return "EmptyPType"
	case PT_Error:
		return "ErrorPType"
	default:
		loggy.FatalStack("Bad PType")
	}
	loggy.ErrorfStack("PType:%x is not expected", p)
	return "PType Unknown"
}

func (n PName) String() string {
	switch n {
	case PN_Empty:
		return "Empty Name"
	case PN_Count:
		return "Count"
	case PN_Recv:
		return "Recv"
	case PN_Ping:
		return "Ping"
	case PN_Pong:
		return "Pong"
	case PN_Status:
		return "Status"
	case PN_Challenge:
		return "Challenge"
	case PN_Auth:
		return "Auth"
	case PN_Site:
		return "Site"
	case PN_Router:
		return "Router"
	case PN_Transport:
		return "Transport"
	case PN_Unused1:
		return "UNUSED"
	case PN_Encrypted:
		return "Encrypted Name"
	case PN_Register:
		return "Register Name"
	case PN_Raw:
		return "Raw Name"
	case PN_Error:
		return "ERROR Name"
	default:
		loggy.FatalStack("")
	}
	return "PN FAILED"
}

func (s PStatus) String() string {
	switch s {
	case PS_Down:
		return "Down"
	case PS_Up:
		return "Up"
	case PS_Loss:
		return "Loss"
	case PS_Latency:
		return "Latency"
	case PS_Error:
		return "ERROR"
	default:
		loggy.FatalStack("PS")
	}
	return "PS FAILED"
}
