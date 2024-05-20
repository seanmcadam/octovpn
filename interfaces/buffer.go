package interfaces

import (
	"bytes"

	"github.com/seanmcadam/octovpn/common/datatypes"
)

type BufferInterface interface {
	Serial() uint32
	Bytes() []byte
	Len() (int, error)
	GetHeaderVersion() uint16
	GetHeaderHash() uint16
	GetHeaderCount() uint16
	GetHeaderLength() uint16
	GetDest() datatypes.PDest
	SetDest(datatypes.PDest) error
	GetName() datatypes.PName
	SetName(datatypes.PName) error
	GetType() datatypes.PType
	PopCopy() (DataInterface, error)
	Pop() (DataInterface, error)
	Push(DataInterface) error
	Truncate()
	ReadRaw() []byte
	RawBytesBuffer() *bytes.Buffer
	Clone() *bytes.Buffer
	WriteRaw(*bytes.Buffer) (int, error)
	String() string
	Dump() string
	ValidateErr() error
	SetActive()
	SetInactive()
}
