package ipconn

import (
	"bytes"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

// mockConn is a simple in-memory net.Conn for testing.
type mockConn struct {
	r      *io.PipeReader
	w      *io.PipeWriter
	closed bool
	mu     sync.Mutex
}

func newMockConn() (*mockConn, *mockConn) {
	r1, w1 := io.Pipe()
	r2, w2 := io.Pipe()
	c1 := &mockConn{r: r1, w: w2}
	c2 := &mockConn{r: r2, w: w1}
	return c1, c2
}

func (c *mockConn) Read(b []byte) (int, error) {
	return c.r.Read(b)
}
func (c *mockConn) Write(b []byte) (int, error) {
	return c.w.Write(b)
}
func (c *mockConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("already closed")
	}
	c.closed = true
	c.r.Close()
	c.w.Close()
	return nil
}
func (c *mockConn) LocalAddr() net.Addr                { return nil }
func (c *mockConn) RemoteAddr() net.Addr               { return nil }
func (c *mockConn) SetDeadline(t time.Time) error      { return nil }
func (c *mockConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *mockConn) SetWriteDeadline(t time.Time) error { return nil }

func TestNewPipeConn_PanicsOnNilConn(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on nil conn")
		}
	}()
	NewTCPConn(nil)
}

func TestPipeConn_ReadWrite(t *testing.T) {
	c1, c2 := newMockConn()
	ipc1 := NewTCPConn(c1)
	ipc2 := NewTCPConn(c2)
	defer ipc1.Close()
	defer ipc2.Close()

	msg := []byte("hello world")
	n, err := ipc1.Write(msg)
	if err != nil || n != len(msg) {
		t.Fatalf("Write failed: %v, n=%d", err, n)
	}

	buf := make([]byte, 64)
	got := make([]byte, 0, len(msg))
	for len(got) < len(msg) {
		n, err := ipc2.Read(buf)
		if err != nil {
			t.Fatalf("Read failed: %v", err)
		}
		got = append(got, buf[:n]...)
	}
	if !bytes.Equal(got, msg) {
		t.Errorf("Read/Write mismatch: got %q, want %q", got, msg)
	}
}

func TestPipeConn_ContextCancel(t *testing.T) {
	c1, _ := newMockConn()
	ipc := NewTCPConn(c1)
	// Simulate context cancellation by closing the connection
	ipc.Close()
	time.Sleep(10 * time.Millisecond)
	_, err := ipc.Write([]byte("test"))
	if err == nil {
		t.Error("expected error after context cancel")
	}
	_, err = ipc.Read(make([]byte, 10))
	if err == nil {
		t.Error("expected error after context cancel")
	}
}

func TestPipeConn_ErrorPropagation(t *testing.T) {
	c1, c2 := newMockConn()
	ipc := NewTCPConn(c1)
	defer ipc.Close()
	// Close the other end to cause a read error
	c2.Close()
	time.Sleep(10 * time.Millisecond)
	_, err := ipc.Read(make([]byte, 10))
	if err == nil {
		t.Error("expected error after peer close")
	}
}

func TestPipeConn_WriteAfterError(t *testing.T) {
	c1, c2 := newMockConn()
	ipc := NewTCPConn(c1)
	defer ipc.Close()
	c2.Close()
	time.Sleep(10 * time.Millisecond)
	_, _ = ipc.Read(make([]byte, 10))
	_, err := ipc.Write([]byte("should fail"))
	if err == nil {
		t.Error("expected error after connection error")
	}
}

func TestPipeConn_Close_Idempotent(t *testing.T) {
	c1, _ := newMockConn()
	ipc := NewTCPConn(c1)
	ipc.Close()
	// Should not panic or error if called again
	ipc.Close()
}

func TestPipeConn_ReadBlocksUntilDataAvailable(t *testing.T) {
	c1, c2 := newMockConn()
	ipc := NewTCPConn(c1)
	defer ipc.Close()

	readDone := make(chan []byte)
	go func() {
		buf := make([]byte, 32)
		n, err := ipc.Read(buf)
		if err != nil {
			readDone <- nil
			return
		}
		readDone <- buf[:n]
	}()

	time.Sleep(10 * time.Millisecond) // Ensure goroutine is waiting
	msg := []byte("delayed data")
	c2.Write(msg)

	got := <-readDone
	if !bytes.Equal(got, msg) {
		t.Errorf("ReadBlocksUntilDataAvailable: got %q, want %q", got, msg)
	}
}


func TestPipeConn_SetError_ClosesConnAndCancelsContext(t *testing.T) {
	c1, _ := newMockConn()
	ipc := NewTCPConn(c1)
	ipc.setError(io.EOF)
	if ipc.err != io.EOF {
		t.Errorf("setError did not set error")
	}
	if ipc.conn != nil {
		t.Errorf("setError did not close conn")
	}
	select {
	case <-ipc.ctx.Done():
		// ok
	default:
		t.Errorf("setError did not cancel context")
	}
}

func TestPipeConn_ReadAfterCloseReturnsError(t *testing.T) {
	c1, _ := newMockConn()
	ipc := NewTCPConn(c1)
	ipc.Close()
	_, err := ipc.Read(make([]byte, 10))
	if err == nil {
		t.Error("expected error after Close")
	}
}

func TestPipeConn_WriteAfterCloseReturnsError(t *testing.T) {
	c1, _ := newMockConn()
	ipc := NewTCPConn(c1)
	ipc.Close()
	_, err := ipc.Write([]byte("data"))
	if err == nil {
		t.Error("expected error after Close")
	}
}

