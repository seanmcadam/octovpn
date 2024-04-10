package interfaces

import (
	"github.com/seanmcadam/octovpn/common/datatypes"
)

type BufferInterface interface {
	Bytes() []byte
	Len() int
	GetDest() datatypes.PDest
	SetDest(datatypes.PDest)
	GetName() datatypes.PName
	SetName(datatypes.PName)
	GetType() datatypes.PType
	PopCopy() DataInterface
	Pop() DataInterface
	Push(DataInterface)
	Truncate()
	ReadRaw()(buf []byte)
	WriteRaw(buf []byte) (int, error)
	String() string
	ValidateErr() error
}
