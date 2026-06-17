package safebuffer

import (
	"bytes"
	"sync"
	"testing"
	"time"
)

func TestSafeByteBuffer_WriteAndRead(t *testing.T) {
	sb := NewSafeByteBuffer()
	data := []byte("hello world")
	n, err := sb.Write(data)
	if err != nil {
		t.Fatalf("Write error: %v", err)
	}
	if n != len(data) {
		t.Fatalf("Write length mismatch: got %d, want %d", n, len(data))
	}

	read := make([]byte, len(data))
	n, err = sb.Read(read)
	if err != nil {
		t.Fatalf("Read error: %v", err)
	}
	if n != len(data) {
		t.Fatalf("Read length mismatch: got %d, want %d", n, len(data))
	}
	if !bytes.Equal(read, data) {
		t.Fatalf("Read data mismatch: got %q, want %q", read, data)
	}
}

func TestSafeByteBuffer_ReadBlocksUntilWrite(t *testing.T) {
	sb := NewSafeByteBuffer()
	readDone := make(chan struct{})
	go func() {
		buf := make([]byte, 5)
		n, err := sb.Read(buf)
		if err != nil {
			t.Errorf("Read error: %v", err)
		}
		if n != 5 || string(buf) != "hello" {
			t.Errorf("Read got %q, want %q", buf, "hello")
		}
		close(readDone)
	}()
	time.Sleep(50 * time.Millisecond) // Give goroutine time to block
	sb.Write([]byte("hello"))
	select {
	case <-readDone:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Read did not unblock after Write")
	}
}

func TestSafeByteBuffer_ReadByte(t *testing.T) {
	sb := NewSafeByteBuffer()
	sb.Write([]byte("abc"))
	for _, want := range []byte("abc") {
		got, err := sb.ReadByte()
		if err != nil {
			t.Fatalf("ReadByte error: %v", err)
		}
		if got != want {
			t.Fatalf("ReadByte got %q, want %q", got, want)
		}
	}
}

func TestSafeByteBuffer_ReadByteBlocksUntilWrite(t *testing.T) {
	sb := NewSafeByteBuffer()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		b, err := sb.ReadByte()
		if err != nil {
			t.Errorf("ReadByte error: %v", err)
		}
		if b != 'x' {
			t.Errorf("ReadByte got %q, want %q", b, 'x')
		}
	}()
	time.Sleep(50 * time.Millisecond)
	sb.Write([]byte("x"))
	wg.Wait()
}

func TestSafeByteBuffer_LenAndCap(t *testing.T) {
	sb := NewSafeByteBuffer()
	if sb.Len() != 0 {
		t.Fatalf("Len should be 0, got %d", sb.Len())
	}
	sb.Write([]byte("foo"))
	if sb.Len() != 3 {
		t.Fatalf("Len should be 3, got %d", sb.Len())
	}
	if sb.Cap() < 3 {
		t.Fatalf("Cap should be at least 3, got %d", sb.Cap())
	}
}

func TestSafeByteBuffer_Reset(t *testing.T) {
	sb := NewSafeByteBuffer()
	sb.Write([]byte("abc"))
	sb.Reset()
	if sb.Len() != 0 {
		t.Fatalf("Len after Reset should be 0, got %d", sb.Len())
	}
}

func TestSafeByteBuffer_Truncate(t *testing.T) {
	sb := NewSafeByteBuffer()
	sb.Write([]byte("abcdef"))
	sb.Truncate(3)
	if sb.Len() != 3 {
		t.Fatalf("Len after Truncate should be 3, got %d", sb.Len())
	}
	buf := make([]byte, 3)
	sb.Read(buf)
	if string(buf) != "abc" {
		t.Fatalf("After Truncate, got %q, want %q", buf, "abc")
	}
}
