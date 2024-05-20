package connection

import (
	"bytes"
	"net"
)

func NewReadFunc(conn net.Conn) (f func(*bytes.Buffer) (int, error)) {
	f = func(bb *bytes.Buffer) (n int, err error) {
		b := make([]byte, 2048)
		if n, err = conn.Read(b); err != nil {
			return 0, err
		}
		n, err = bb.Write(b[:n])
		return n, err
	}
	return f
}

func NewWriteFunc(conn net.Conn) (f func(*bytes.Buffer) (int, error)) {
	f = func(bb *bytes.Buffer) (n int, err error) {
		return conn.Write(bb.Next(bb.Len()))
	}
	return f
}
