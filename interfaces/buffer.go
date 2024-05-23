package interfaces

import (
	"bytes"

	"github.com/seanmcadam/octovpn/common/datatypes"
)

type BufferInterface interface {
	Bytes() []byte
	Clone() *bytes.Buffer
	Dump() string
	GetDest() datatypes.PDest
	GetHeaderVersion() uint16
	GetHeaderCount() uint16
	GetHeaderHash() uint16
	GetHeaderLength() uint16
	GetName() datatypes.PName
	GetType() datatypes.PType
	Len() (int, error)
	PopCopy() (DataInterface, error)
	Pop() (DataInterface, error)
	Push(DataInterface) error
	Serial() uint32
	SetActive()
	SetDest(datatypes.PDest) error
	SetInactive()
	SetName(datatypes.PName) error
	String() string
	RawBytesBuffer() *bytes.Buffer
	ReadRaw() []byte
	Truncate()
	ValidateErr() error
	WriteRaw(*bytes.Buffer) (int, error)
}
