package ipconn

import (
	"context"
	"fmt"
	"log"
	"net"
	"octovpn/internal/lib/safebuffer"
)

const defaultUDPReadBuffer = 1580

type UDPConnStruct struct {
	ctx     context.Context
	cancel  context.CancelFunc
	recvbuf *safebuffer.SafeByteBuffer
	sendbuf *safebuffer.SafeByteBuffer
	conn    net.Conn
	err     error
}

func NewUDPConn(conn net.Conn) *UDPConnStruct {
	if conn == nil {
		panic("NewUDPConn: nil connection provided")
	}

	c, ca := context.WithCancel(context.Background())
	ipc := &UDPConnStruct{
		ctx:     c,
		cancel:  ca,
		recvbuf: safebuffer.NewSafeByteBuffer(),
		sendbuf: safebuffer.NewSafeByteBuffer(),
		conn:    conn,
		err:     nil,
	}

	go ipc.goRead()
	go ipc.goWrite()
	return ipc
}

func (ipc *UDPConnStruct) Ctx() context.Context {
	return ipc.ctx
}

func (ipc *UDPConnStruct) Close() {
	ipc.cancel()
	if ipc.conn != nil {
		ipc.conn.Close()
		ipc.conn = nil
	}
}

func (ipc *UDPConnStruct) setError(e error) {
	if ipc.err == nil {
		ipc.err = e
		if ipc.conn != nil {
			ipc.conn.Close() // Close the underlying connection on error
			ipc.conn = nil
		}
		ipc.cancel() // Signal the context to stop
	}
}

// -
// Read reads data from the connection into the provided buffer.
// It blocks until data is available or an error occurs.
// -
func (ipc *UDPConnStruct) Read(buf []byte) (int, error) {
	select {
	case <-ipc.ctx.Done():
		return 0, ipc.ctx.Err()
	default:
	}

	if err := ipc.ctx.Err(); err != nil {
		return 0, err
	}
	if ipc.err != nil {
		return 0, ipc.err
	}

	return ipc.recvbuf.Read(buf)
}

// -
// Write writes data from the provided buffer to the connection.
// -
func (ipc *UDPConnStruct) Write(buf []byte) (int, error) {
	if len(buf) == 0 {
		return 0, fmt.Errorf("UDPConn: Write called with empty buffer")
	}

	select {
	case <-ipc.ctx.Done():
		return 0, ipc.ctx.Err()
	default:
	}

	if err := ipc.ctx.Err(); err != nil {
		return 0, err
	}
	if ipc.err != nil {
		return 0, ipc.err
	}

	return ipc.sendbuf.Write(buf)
}

func (ipc *UDPConnStruct) goRead() {
	for {
		select {
		case <-ipc.ctx.Done():
		default:
		}

		if ipc.conn == nil {
			log.Println("UDPConn: GoRead exiting, no connection")
			ipc.cancel()
			return
		}

		buf := make([]byte, defaultUDPReadBuffer)
		n, err := ipc.conn.Read(buf)
		if err != nil {
			ipc.setError(err)
			return
		}

		m, err := ipc.recvbuf.Write(buf[:n])
		if err != nil {
			ipc.setError(err)
			return
		}

		if m != n {
			ipc.setError(fmt.Errorf("UDPConn: Read mismatch: expected %d, got %d", n, m))
			return
		}

	}
}

func (ipc *UDPConnStruct) goWrite() {
	// var buf = bytes.NewBuffer(make([]byte, 0, defaultUDPReadBuffer))
	// -
	// HERE
	// Create a reusable buffer space
	// -
	for {
		// buf.Reset()
		var buf = make([]byte, defaultUDPReadBuffer)

		select {
		case <-ipc.ctx.Done():
			return
		default:
		}

		if ipc.err != nil || ipc.ctx.Err() != nil {
			return
		}


		// n, err := ipc.sendbuf.Read(buf.Bytes())
		n, err := ipc.sendbuf.Read(buf)
		if err != nil {
			ipc.setError(err)
			return
		}
		if n == 0 {
			fmt.Printf("IPConn: sendbuf.Read() called with empty send buffer\n")
			continue // Nothing to write
		}

		if ipc.conn == nil {
			log.Println("IPConn: GoWrite exiting, no connection")
			ipc.cancel()
			return
		}
		// m, err := ipc.conn.Write(buf.Bytes())
		m, err := ipc.conn.Write(buf[:n])

		if err != nil {
			ipc.setError(err)
			return
		}
		if n != m {
			ipc.setError(fmt.Errorf("IPConn: GoWrite mismatch: expected %d, got %d", n, m))
			return
		}

		// All written successfully
	}
}
