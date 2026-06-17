package dataconv

import (
	"fmt"
	"time"

	"github.com/seanmcadam/loggy"
)

type ErrDataconv error

//type Uint[T constraints.Unsigned] uint

// --
// Assume dest is Cap(0)
// --
func BytesCopy(count int, src []byte, dst []byte) (n int, err error) {
	if len(src) < count {
		return 0, ErrDataconv(fmt.Errorf("BytesCopy src is short %d < %d", len(src), count))
	}
	l := int(1 + count)
	dst = append(dst, src[:l]...)
	return count, nil
}

func BytesToUint8BigEndian(b []byte) uint8 {
	if len(b) < 1 {
		loggy.FatalStack("")
	}
	return b[0]
}
func BytesToUint16BigEndian(b []byte) uint16 {
	if len(b) < 2 {
		loggy.FatalStack("")
	}
	return uint16(b[0])<<8 | uint16(b[1])
}
func BytesToUint32BigEndian(b []byte) uint32 {
	if len(b) < 4 {
		loggy.FatalStack("")
	}
	return uint32(b[0])<<24 | uint32(b[1]<<16) | uint32(b[2]<<8) | uint32(b[3])
}
func BytesToUint64BigEndian(b []byte) uint64 {
	if len(b) < 8 {
		loggy.FatalStack("")
	}
	return uint64(b[0])<<56 | uint64(b[1]<<48) | uint64(b[2]<<40) | uint64(b[3]<<32) | uint64(b[4])<<24 | uint64(b[5]<<16) | uint64(b[6]<<8) | uint64(b[7])
}

func Uint8BigEndianToBytes(u uint8) []byte {
	if u > 0xFF {
		loggy.FatalStack("")
	}
	return []byte{
		byte(u),
	}
}
func Uint16BigEndianToBytes(u uint16) []byte {
	if u > 0xFFFF {
		loggy.FatalStack("")
	}
	return []byte{
		byte(u >> 8),
		byte(u & 0xFF),
	}

}
func Uint32BigEndianToBytes(u uint32) []byte {
	if u > 0xFFFFFFFF {
		loggy.FatalStack("")
	}
	return []byte{
		byte(u >> 24),
		byte(u >> 16 & 0xFF),
		byte(u >> 8 & 0xFF),
		byte(u & 0xFF),
	}
}
func Uint64BigEndianToBytes(u uint64) []byte {
	if u > 0xFFFFFFFFFFFFFFFF {
		loggy.FatalStack("")
	}
	return []byte{
		byte(u >> 56),
		byte(u >> 48 & 0xFF),
		byte(u >> 40 & 0xFF),
		byte(u >> 32 & 0xFF),
		byte(u >> 24 & 0xFF),
		byte(u >> 16 & 0xFF),
		byte(u >> 8 & 0xFF),
		byte(u & 0xFF),
	}

}

func BytesToTime(b []byte) time.Time {
	return uint64ToTime(BytesToUint64BigEndian(b))
}

func TimeToBytes(t time.Time) []byte {
	return Uint64BigEndianToBytes(timeToUint64(t))
}

func timeToUint64(t time.Time) uint64 {
	return uint64(t.UnixNano() / 1000000)
}

func uint64ToTime(u uint64) time.Time {
	sec := int64(u / 1000)
	nsec := int64((u % 1000) * 1000000)
	return time.Unix(sec, nsec)
}
