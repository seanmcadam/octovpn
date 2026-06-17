package safebuffer

import (
	"bytes"
	"fmt"
	"log"
	"sync"
)

// SafeByteBuffer is a thread-safe wrapper around bytes.Buffer with blocking reads.
type SafeByteBuffer struct {
	mu   sync.Mutex
	cond *sync.Cond
	buf  bytes.Buffer
}

// NewSafeByteBuffer creates a new SafeByteBuffer.
func NewSafeByteBuffer() *SafeByteBuffer {
	sb := &SafeByteBuffer{}
	sb.cond = sync.NewCond(&sb.mu)
	return sb
}

// Len returns the number of bytes in the unread portion of the buffer.
func (sb *SafeByteBuffer) Len() int {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	return sb.buf.Len()
}

// Cap returns the capacity of the buffer's underlying byte slice.
func (sb *SafeByteBuffer) Cap() int {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	return sb.buf.Cap()
}

// Reset resets the buffer to be empty.
func (sb *SafeByteBuffer) Reset() {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.buf.Reset()
}

// Truncate discards all but the first n unread bytes from the buffer.
func (sb *SafeByteBuffer) Truncate(n int) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.buf.Truncate(n)
}

// Read reads the next len(p) bytes from the buffer or until the buffer is drained.
// It blocks if the buffer is empty until data is available.
func (sb *SafeByteBuffer) Read(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, fmt.Errorf("SafeByteBuffer: Read called with empty slice")
	}

	sb.mu.Lock()
	defer sb.mu.Unlock()
	for sb.buf.Len() == 0 {
		sb.cond.Wait()
	}

	if sb.buf.Len() == 0 {
		log.Printf("SafeByteBuffer: Read has no data, returning 0")
		return 0, nil // No data to read
	}

	n, err = sb.buf.Read(p)
	return n, err
}

// ReadByte reads and returns the next byte from the buffer.
// It blocks if the buffer is empty until data is available.
func (sb *SafeByteBuffer) ReadByte() (b byte, err error) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	for sb.buf.Len() == 0 {
		sb.cond.Wait()
		// log.Printf("SafeByteBuffer: ReadByte has data ready")
	}
	return sb.buf.ReadByte()
}

// Write appends the contents of p to the buffer, growing the buffer as needed.
func (sb *SafeByteBuffer) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil // No data to write
	}

	sb.mu.Lock()
	defer sb.mu.Unlock()
	n, err = sb.buf.Write(p)
	if n > 0 {
		sb.cond.Broadcast() // Notify any waiting readers that data is available
		// log.Printf("SafeByteBuffer: Write has data ready")
	}
	return
}
