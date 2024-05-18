package flags

type DebugFlags uint32

const (
	DebugNone       DebugFlags = 0
	DebugInit       DebugFlags = 0x0001
	DebugRouter     DebugFlags = 0x0100
	DebugTransport  DebugFlags = 0x0200
	DebugSite       DebugFlags = 0x0400
	DebugConnmgr    DebugFlags = 0x0800
	DebugConnection DebugFlags = 0x1000
)