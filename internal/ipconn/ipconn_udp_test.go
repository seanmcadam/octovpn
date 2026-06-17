package ipconn

import (
	"bytes"
	"errors"
	"net"
	"octovpn/internal/lib/test/iploop"
	"sync"
	"testing"
)

// UdpConn is a simple in-memory net.Conn for testing.
type UdpConn struct {
	Conn   net.Conn
	closed bool
	mu     sync.Mutex
}

func newUDPConn() (*UdpConn, *UdpConn) {
	_, s, c, err := iploop.UDPListenAndConnect()
	if err != nil {
		panic(err)
	}
	s1 := &UdpConn{Conn: s}
	c1 := &UdpConn{Conn: c}
	return s1, c1
}

func (c *UdpConn) Read(b []byte) (int, error) {
	return c.Conn.Read(b)
}
func (c *UdpConn) Write(b []byte) (int, error) {
	return c.Conn.Write(b)
}
func (c *UdpConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("already closed")
	}
	c.closed = true
	c.Conn.Close()
	return nil
}

func TestUDPConn_ReadWrite(t *testing.T) {
	c1, c2 := newUDPConn()
	ipc1 := NewUDPConn(c1.Conn)
	ipc2 := NewUDPConn(c2.Conn)
	defer ipc1.Close()
	defer ipc2.Close()

	msg := []byte("hello world")
	n, err := ipc2.Write(msg)
	if err != nil || n != len(msg) {
		t.Fatalf("Write failed: %v, n=%d", err, n)
	}

	buf := make([]byte, 64)
	got := make([]byte, 0, len(msg))
	for len(got) < len(msg) {
		n, err := ipc1.Read(buf)
		if err != nil {
			t.Fatalf("Read failed: %v", err)
		}
		got = append(got, buf[:n]...)
	}
	if !bytes.Equal(got, msg) {
		t.Errorf("Read/Write mismatch: got %q, want %q", got, msg)
	}


}

//
//func TestTCPConn_ContextCancel(t *testing.T) {
//	c1, _ := newTCPConn()
//	ipc := NewPipeConn(c1)
//	// Simulate context cancellation by closing the connection
//	ipc.Close()
//	time.Sleep(10 * time.Millisecond)
//	_, err := ipc.Write([]byte("test"))
//	if err == nil {
//		t.Error("expected error after context cancel")
//	}
//	_, err = ipc.Read(make([]byte, 10))
//	if err == nil {
//		t.Error("expected error after context cancel")
//	}
//}
//
//func TestIPConn_ErrorPropagation(t *testing.T) {
//	c1, c2 := newMockConn()
//	ipc := NewIPConn(c1)
//	defer ipc.Close()
//	// Close the other end to cause a read error
//	c2.Close()
//	time.Sleep(10 * time.Millisecond)
//	_, err := ipc.Read(make([]byte, 10))
//	if err == nil {
//		t.Error("expected error after peer close")
//	}
//}
//
//func TestIPConn_WriteAfterError(t *testing.T) {
//	c1, c2 := newMockConn()
//	ipc := NewIPConn(c1)
//	defer ipc.Close()
//	c2.Close()
//	time.Sleep(10 * time.Millisecond)
//	_, _ = ipc.Read(make([]byte, 10))
//	_, err := ipc.Write([]byte("should fail"))
//	if err == nil {
//		t.Error("expected error after connection error")
//	}
//}
//
//func TestIPConn_Close_Idempotent(t *testing.T) {
//	c1, _ := newMockConn()
//	ipc := NewIPConn(c1)
//	ipc.Close()
//	// Should not panic or error if called again
//	ipc.Close()
//}
//
//func TestIPConn_ReadBlocksUntilDataAvailable(t *testing.T) {
//	c1, c2 := newMockConn()
//	ipc := NewIPConn(c1)
//	defer ipc.Close()
//
//	readDone := make(chan []byte)
//	go func() {
//		buf := make([]byte, 32)
//		n, err := ipc.Read(buf)
//		if err != nil {
//			readDone <- nil
//			return
//		}
//		readDone <- buf[:n]
//	}()
//
//	time.Sleep(10 * time.Millisecond) // Ensure goroutine is waiting
//	msg := []byte("delayed data")
//	c2.Write(msg)
//
//	got := <-readDone
//	if !bytes.Equal(got, msg) {
//		t.Errorf("ReadBlocksUntilDataAvailable: got %q, want %q", got, msg)
//	}
//}
//
//// ??
//func NOWORKEITestIPConn_WriteMultiplePackets(t *testing.T) {
//	c1, c2 := newMockConn()
//	ipc1 := NewIPConn(c1)
//	ipc2 := NewIPConn(c2)
//	defer ipc1.Close()
//	defer ipc2.Close()
//
//	msgs := [][]byte{
//		[]byte("first"),
//		[]byte("second"),
//		[]byte("third"),
//	}
//	for _, m := range msgs {
//		n, err := ipc1.Write(m)
//		if err != nil || n != len(m) {
//			t.Fatalf("Write failed: %v, n=%d", err, n)
//		}
//	}
//
//	buf := make([]byte, 32)
//	for _, want := range msgs {
//		n, err := ipc2.Read(buf)
//		if err != nil {
//			t.Fatalf("Read failed: %v", err)
//		}
//		got := buf[:n]
//		if !bytes.Equal(got, want) {
//			t.Errorf("WriteMultiplePackets: got %q, want %q", got, want)
//		}
//	}
//}
//
//func TestIPConn_SetError_ClosesConnAndCancelsContext(t *testing.T) {
//	c1, _ := newMockConn()
//	ipc := NewIPConn(c1)
//	ipc.setError(io.EOF)
//	if ipc.err != io.EOF {
//		t.Errorf("setError did not set error")
//	}
//	if ipc.conn != nil {
//		t.Errorf("setError did not close conn")
//	}
//	select {
//	case <-ipc.ctx.Done():
//		// ok
//	default:
//		t.Errorf("setError did not cancel context")
//	}
//}
//
//func TestIPConn_ReadAfterCloseReturnsError(t *testing.T) {
//	c1, _ := newMockConn()
//	ipc := NewIPConn(c1)
//	ipc.Close()
//	_, err := ipc.Read(make([]byte, 10))
//	if err == nil {
//		t.Error("expected error after Close")
//	}
//}
//
//func TestIPConn_WriteAfterCloseReturnsError(t *testing.T) {
//	c1, _ := newMockConn()
//	ipc := NewIPConn(c1)
//	ipc.Close()
//	_, err := ipc.Write([]byte("data"))
//	if err == nil {
//		t.Error("expected error after Close")
//	}
//}
//
