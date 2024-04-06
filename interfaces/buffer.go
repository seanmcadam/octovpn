package interfaces

import (
	"github.com/seanmcadam/octovpn/common/datatypes"
)

type BufferInterface interface {
	Bytes() []byte
	Len() int
	Clone() BufferInterface
	GetDest() datatypes.PDest
	SetDest(datatypes.PDest)
	GetPName() datatypes.PName
	GetType() datatypes.PType
	PopCopy() DataInterface
	Pop() DataInterface
	Push(DataInterface)
	Write(buf []byte) (int, error)
	ReturnToPool()
	String() string
}
