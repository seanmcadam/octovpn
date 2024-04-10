package buffer

import (
	"encoding/binary"
)

const locVersion = 0
const locHash = 2
const locLength = 4
const locCount = 6

func (h *Buffer) GetVersion() VersionType {
	return VersionType(binary.BigEndian.Uint16(h.buffer.Bytes()[locVersion : locVersion+2]))
}

func (h *Buffer) SetVersion(v VersionType) {
	binary.BigEndian.PutUint16(h.buffer.Bytes()[locVersion:locVersion+2], uint16(v))
}

func (h *Buffer) GetHash() uint16 {
	return binary.BigEndian.Uint16(h.buffer.Bytes()[locHash : locHash+2])
}

func (h *Buffer) SetHash(v uint16) {
	binary.BigEndian.PutUint16(h.buffer.Bytes()[locHash:locHash+2], v)
}


func (h *Buffer) IncLength(v uint16) {
	h.SetLength( h.GetLength() + v)
}
func (h *Buffer) DecLength(v uint16) {
	h.SetLength( h.GetLength() - v)
}
func (h *Buffer) GetLength() uint16 {
	return binary.BigEndian.Uint16(h.buffer.Bytes()[locLength : locLength+2])
}
func (h *Buffer) SetLength(v uint16) {
	binary.BigEndian.PutUint16(h.buffer.Bytes()[locLength:locLength+2], v)
}

func (h *Buffer) IncCount() {
	h.SetCount(h.GetCount() + 1)
}
func (h *Buffer) DecCount() {
	h.SetCount(h.GetCount() - 1)
}
func (h *Buffer) GetCount() uint16 {
	return binary.BigEndian.Uint16(h.buffer.Bytes()[locCount : locCount+2])
}
func (h *Buffer) SetCount(v uint16) {
	binary.BigEndian.PutUint16(h.buffer.Bytes()[locCount:locCount+2], v)
}
