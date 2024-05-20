package interfaces

import (
	"github.com/seanmcadam/octovpn/common/datatypes"
)

type DataInterface interface {
	GetCount() uint64
	GetDest() datatypes.PDest
	GetPType() datatypes.PType
	ToByte() []byte
	Length() uint16
	String() string
}
