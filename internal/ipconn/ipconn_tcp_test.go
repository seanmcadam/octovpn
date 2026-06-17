package ipconn

import (
	"bytes"
	"errors"
	"net"
	"octovpn/internal/lib/test/iploop"
	"sync"
	"testing"
)

// TCPConn is a simple in-memory net.Conn for testing.
type TcpConn struct {
	Conn   net.Conn
	closed bool
	mu     sync.Mutex
}

func newTCPConn() (*TcpConn, *TcpConn) {
	_, s, c, err := iploop.TCPListenAndConnect()
	if err != nil {
		panic(err)
	}
	s1 := &TcpConn{Conn: s}
	c1 := &TcpConn{Conn: c}
	return s1, c1
}

func (c *TcpConn) Read(b []byte) (int, error) {
	return c.Conn.Read(b)
}
func (c *TcpConn) Write(b []byte) (int, error) {
	return c.Conn.Write(b)
}
func (c *TcpConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("already closed")
	}
	c.closed = true
	c.Conn.Close()
	return nil
}

func TestTCPConn_ReadWrite(t *testing.T) {
	c1, c2 := newTCPConn()
	ipc1 := NewTCPConn(c1.Conn)
	ipc2 := NewTCPConn(c2.Conn)
	defer ipc1.Close()
	defer ipc2.Close()

	msg := []byte("hello world")
	n, err := ipc1.Write(msg)
	if err != nil || n != len(msg) {
		t.Fatalf("Write failed 1: %v, n=%d", err, n)
	}

	n, err = ipc2.Write(msg)
	if err != nil || n != len(msg) {
		t.Fatalf("Write failed 2: %v, n=%d", err, n)
	}

	buf := make([]byte, 64)
	got := make([]byte, 0, len(msg))
	for len(got) < len(msg) {
		n, err := ipc1.Read(buf)
		if err != nil {
			t.Fatalf("Read failed 1: %v", err)
		}
		got = append(got, buf[:n]...)
	}
	if !bytes.Equal(got, msg) {
		t.Errorf("Read/Write mismatch 1: got %q, want %q", got, msg)
	}

	buf = make([]byte, 64)
	got = make([]byte, 0, len(msg))
	for len(got) < len(msg) {
		n, err := ipc2.Read(buf)
		if err != nil {
			t.Fatalf("Read failed 2: %v", err)
		}
		got = append(got, buf[:n]...)
	}
	if !bytes.Equal(got, msg) {
		t.Errorf("Read/Write mismatch 2: got %q, want %q", got, msg)
	}

}
