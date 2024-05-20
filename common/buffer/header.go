package buffer

import (
	"encoding/binary"
)

const locVersion = 0
const locHash = 2
const locLength = 4
const locCount = 6

func (h *Buffer) GetHeaderVersion() uint16 {
	if h.buffer.Len() < int(BufferHeaderLen) {
		return 0
	}
	return binary.BigEndian.Uint16(h.buffer.Bytes()[locVersion : locVersion+2])
}

func (h *Buffer) SetHeaderVersion(v VersionType) {
	binary.BigEndian.PutUint16(h.buffer.Bytes()[locVersion:locVersion+2], uint16(v))
}

func (h *Buffer) GetHeaderHash() (hash uint16) {
	if h.buffer.Len() < int(BufferHeaderLen) {
		return 0
	}
	return binary.BigEndian.Uint16(h.buffer.Bytes()[locHash : locHash+2])
}

func (h *Buffer) SetHeaderHash(v uint16) {
	binary.BigEndian.PutUint16(h.buffer.Bytes()[locHash:locHash+2], v)
}

func (h *Buffer) IncHeaderLength(v uint16) {
	h.SetHeaderLength(h.GetHeaderLength() + v)
}
func (h *Buffer) DecHeaderLength(v uint16) {
	h.SetHeaderLength(h.GetHeaderLength() - v)
}
func (h *Buffer) GetHeaderLength() uint16 {
	if h.buffer.Len() < int(BufferHeaderLen) {
		return 0
	}
	return binary.BigEndian.Uint16(h.buffer.Bytes()[locLength : locLength+2])
}
func GetRawLength(buf []byte) uint16 {
	if len(buf) < int(BufferHeaderLen) {
		return 0
	}
	return BufferHeaderLen + binary.BigEndian.Uint16(buf[locLength:locLength+2])
}
func (h *Buffer) SetHeaderLength(v uint16) {
	binary.BigEndian.PutUint16(h.buffer.Bytes()[locLength:locLength+2], v)
}

func (h *Buffer) IncHeaderCount() {
	h.SetHeaderCount(h.GetHeaderCount() + 1)
}
func (h *Buffer) DecHeaderCount() {
	h.SetHeaderCount(h.GetHeaderCount() - 1)
}
func (h *Buffer) GetHeaderCount() uint16 {
	if h.buffer.Len() < int(BufferHeaderLen) {
		return 0
	}
	return binary.BigEndian.Uint16(h.buffer.Bytes()[locCount : locCount+2])
}
func (h *Buffer) SetHeaderCount(v uint16) {
	binary.BigEndian.PutUint16(h.buffer.Bytes()[locCount:locCount+2], v)
}
