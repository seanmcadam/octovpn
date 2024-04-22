package interfaces

import (
	"github.com/seanmcadam/octovpn/common/datatypes"
)

type BufferInterface interface {
	Serial() uint32
	Bytes() []byte
	Len() int
	GetVersion() uint16
	GetHash() uint16
	GetCount() uint16
	GetLength() uint16
	GetDest() datatypes.PDest
	SetDest(datatypes.PDest)
	GetName() datatypes.PName
	SetName(datatypes.PName)
	GetType() datatypes.PType
	PopCopy() DataInterface
	Pop() DataInterface
	Push(DataInterface)
	Truncate()
	ReadRaw() (buf []byte)
	WriteRaw(buf []byte) (int, error)
	String() string
	Dump() string
	ValidateErr() error
}
