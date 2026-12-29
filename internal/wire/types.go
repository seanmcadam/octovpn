// SPDX-License-Identifier: GPL-2.0-only

// Package wire is the octovpn wire-version-1 codec. It has no I/O and
// starts no goroutines. Decode writes into a caller-owned Frame and
// points payload and extension slices at the input buffer.
package wire

const (
	// HeaderSize is the common header length in bytes.
	HeaderSize = 32
	// MaxFrameSize is the largest frame a TCP sender may emit.
	MaxFrameSize = 65535
	// Version1 is the on-wire version this codec implements.
	Version1 = 1

	maxHelloID      = 32
	maxHelloVersion = 64
	maxHelloReason  = 128
	helloFixed      = 48
	helloAckFixed   = 64
	fragTLVSize     = 12
	fragValueSize   = 8
)

// FrameType is the common-header Type field.
type FrameType uint8

const (
	TypeData          FrameType = 1
	TypePing          FrameType = 2
	TypePong          FrameType = 3
	TypeLoopProbe     FrameType = 4
	TypeLoopReply     FrameType = 5
	TypeClose         FrameType = 6
	TypeAuthHandshake FrameType = 7 // reserved; payload layout is TODO
	TypeRouteAdv      FrameType = 8 // reserved; payload layout is TODO
	TypeMTUProbe      FrameType = 9
	TypeMTUProbeAck   FrameType = 10
	TypeFragment      FrameType = 11
	TypeHello         FrameType = 12
	TypeHelloAck      FrameType = 13
)

// Name returns the registry name for t, or "" when t is unassigned.
func (t FrameType) Name() string {
	switch t {
	case TypeData:
		return "Data"
	case TypePing:
		return "Ping"
	case TypePong:
		return "Pong"
	case TypeLoopProbe:
		return "LoopProbe"
	case TypeLoopReply:
		return "LoopReply"
	case TypeClose:
		return "Close"
	case TypeAuthHandshake:
		return "AuthHandshake"
	case TypeRouteAdv:
		return "RouteAdv"
	case TypeMTUProbe:
		return "MTUProbe"
	case TypeMTUProbeAck:
		return "MTUProbeAck"
	case TypeFragment:
		return "Fragment"
	case TypeHello:
		return "Hello"
	case TypeHelloAck:
		return "HelloAck"
	default:
		return ""
	}
}

func (t FrameType) known() bool {
	switch t {
	case TypeData, TypePing, TypePong, TypeLoopProbe, TypeLoopReply, TypeClose,
		TypeMTUProbe, TypeMTUProbeAck, TypeFragment, TypeHello, TypeHelloAck:
		return true
	default:
		return false
	}
}

// Flags is the common-header Flags field.
type Flags uint16

const (
	FlagExtensionPresent  Flags = 1 << 0
	FlagExtensionCritical Flags = 1 << 1
	FlagRedundantCopy     Flags = 1 << 2
	flagReservedMask      Flags = 0xfff8
)

// ExtensionPresent reports Flags bit 0.
func (f Flags) ExtensionPresent() bool { return f&FlagExtensionPresent != 0 }

// ExtensionCritical reports Flags bit 1.
func (f Flags) ExtensionCritical() bool { return f&FlagExtensionCritical != 0 }

// RedundantCopy reports Flags bit 2. The codec exposes the bit and never
// uses it for dedup or delivery.
func (f Flags) RedundantCopy() bool { return f&FlagRedundantCopy != 0 }

// ReservedNonzero reports whether any reserved header Flag bit 3–15 is set.
func (f Flags) ReservedNonzero() bool { return f&flagReservedMask != 0 }

// HelloAck payload Flags bits.
const (
	HelloAckFlagReject  = 1 << 0
	HelloAckFlagVerdict = 1 << 1
	HelloAckFlagDefer   = 1 << 2
	helloAckReserved    = 0xf8
)

// Fragment extension flag bits.
const (
	FragmentFlagMore     = 1 << 0
	fragmentFlagReserved = 0xfe
)

// TLV Flags bit 0 is critical.
const tlvFlagCritical = 1 << 0

// Extension type 1 is the fragment TLV.
const ExtFragment uint8 = 1

// Header is the 32-byte common header.
type Header struct {
	Version    uint8
	Type       FrameType
	Flags      Flags
	PathID     uint16
	HeaderLen  uint16
	PacketID   uint64
	Timestamp  uint64
	Session    uint32
	PayloadLen uint16
	AuthExt    uint16
}

// TLV is one extension. Value and Padding are slices of the input buffer
// after Decode.
type TLV struct {
	Type    uint8
	Flags   uint8
	Length  uint16
	Value   []byte
	Padding []byte
}

// Critical reports TLV Flags bit 0.
func (t TLV) Critical() bool { return t.Flags&tlvFlagCritical != 0 }

// Ping is the Ping and Pong payload.
type Ping struct {
	Sequence uint32
	Reserved uint32
}

// Close is the Close payload.
type Close struct {
	Code     uint16
	Reserved uint16
}

// MTUProbe is the MTUProbe and MTUProbeAck payload. Padding is a slice of
// the input buffer after Decode.
type MTUProbe struct {
	Sequence   uint32
	Direction  uint8
	Reserved   uint8
	ProbedSize uint16
	Padding    []byte
}

// Loop is the LoopProbe and LoopReply payload.
type Loop struct {
	GeneratorSequence uint64
	SendTimestamp     uint64
}

// Fragment is the type 1 fragment extension plus the fragment bytes.
type Fragment struct {
	Offset         uint16
	OriginalLength uint16
	Flags          uint8
	Reserved       uint8
	Reserved2      uint16
	Bytes          []byte
}

// More reports fragment Flags bit 0.
func (f Fragment) More() bool { return f.Flags&FragmentFlagMore != 0 }

// Hello is the Hello payload.
type Hello struct {
	WireVersion      uint8
	MinWireVersion   uint8
	Flags            uint8
	Reserved         uint8
	ProtocolMajor    uint16
	ProtocolMinor    uint16
	ProtocolPatch    uint16
	Reserved2        uint32
	Features         uint64
	NodeID           [16]byte
	Nonce            uint64
	ImplementationID string
	SoftwareVersion  string
}

// HelloAck is the HelloAck payload.
type HelloAck struct {
	WireVersion      uint8
	MinWireVersion   uint8
	Flags            uint8
	ProtocolMajor    uint16
	ProtocolMinor    uint16
	ProtocolPatch    uint16
	AgreedMajor      uint16
	AgreedMinor      uint16
	AgreedPatch      uint16
	RejectCode       uint16
	Reserved         uint32
	Features         uint64
	AgreedFeatures   uint64
	NodeID           [16]byte
	Nonce            uint64
	ImplementationID string
	SoftwareVersion  string
	Reason           string
}

// Reject reports HelloAck Flags bit 0.
func (h HelloAck) Reject() bool { return h.Flags&HelloAckFlagReject != 0 }

// VerdictPresent reports HelloAck Flags bit 1.
func (h HelloAck) VerdictPresent() bool { return h.Flags&HelloAckFlagVerdict != 0 }

// Defer reports HelloAck Flags bit 2.
func (h HelloAck) Defer() bool { return h.Flags&HelloAckFlagDefer != 0 }

// Reserved is one ignored reserved field that the caller can count.
type Reserved struct {
	Field string
}

// Frame is one decoded frame. Payload, Ext, and nested byte slices point
// at the input buffer. Typed payload fields are filled for the frame Type.
type Frame struct {
	Header
	Ext        []byte
	Payload    []byte
	Extensions []TLV

	Data     []byte
	Ping     Ping
	Close    Close
	MTUProbe MTUProbe
	Loop     Loop
	Fragment Fragment
	Hello    Hello
	HelloAck HelloAck

	Reserved []Reserved
}

// Reset clears f so Decode can reuse it. Slice capacity is kept.
func (f *Frame) Reset() {
	ext := f.Extensions[:0]
	res := f.Reserved[:0]
	*f = Frame{Extensions: ext, Reserved: res}
}

func (f *Frame) addReserved(field string) {
	f.Reserved = append(f.Reserved, Reserved{Field: field})
}

// ReservedPayloadNonzero reports whether any reserved payload field was nonzero.
func (f *Frame) ReservedPayloadNonzero() bool {
	for _, r := range f.Reserved {
		if r.Field != "header_flags" {
			return true
		}
	}
	return false
}
