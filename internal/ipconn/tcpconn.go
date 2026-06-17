package ipconn

import (
	"context"
	"fmt"
	"log"
	"net"
	"octovpn/internal/lib/safebuffer"
)

const defaultTCPReadBuffer = 1580

type TCPConnStruct struct {
	ctx     context.Context
	cancel  context.CancelFunc
	recvbuf *safebuffer.SafeByteBuffer
	sendbuf *safebuffer.SafeByteBuffer
	conn    net.Conn
	err     error
}

func NewTCPConn(conn net.Conn) *TCPConnStruct {
	if conn == nil {
		panic("NewTCPConn: nil connection provided")
	}

	c, ca := context.WithCancel(context.Background())
	ipc := &TCPConnStruct{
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

func (ipc *TCPConnStruct) Ctx() context.Context {
	return ipc.ctx
}

func (ipc *TCPConnStruct) Close() {
	ipc.cancel()
	if ipc.conn != nil {
		ipc.conn.Close()
		//ipc.conn = nil
	}
}

func (ipc *TCPConnStruct) setError(e error) {
	if ipc.err == nil {
		ipc.err = e
		if ipc.conn != nil {
			ipc.conn.Close() // Close the underlying connection on error
		}
		ipc.cancel() // Signal the context to stop
	}
}

// -
// Read reads data from the connection into the provided buffer.
// It blocks until data is available or an error occurs.
// -
func (ipc *TCPConnStruct) Read(buf []byte) (int, error) {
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

	n, err := ipc.recvbuf.Read(buf)
	if err != nil {
		ipc.setError(err)
		return 0, err
	}
	// fmt.Printf("TCPConn: Read %d bytes from recvbuf\n", n) 

	return n, err
}

// -
// Write writes data from the provided buffer to the connection.
// -
func (ipc *TCPConnStruct) Write(buf []byte) (int, error) {
	if len(buf) == 0 {
		return 0, fmt.Errorf("TCPConn: Write called with empty buffer")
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

	n, err := ipc.sendbuf.Write(buf)
	if err != nil {
		ipc.setError(err)
		return 0, err
	}
	//fmt.Printf("TCPConn: Write %d bytes into sendbuf\n", n) 

	return n, nil
}

func (ipc *TCPConnStruct) goRead() {
	for {
		select {
		case <-ipc.ctx.Done():
		default:
		}

		if ipc.conn == nil {
			log.Println("TCPConn: GoRead exiting, no connection")
			ipc.cancel()
			return
		}

		buf := make([]byte, defaultTCPReadBuffer)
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
			ipc.setError(fmt.Errorf("TCPConn: Read mismatch: expected %d, got %d", n, m))
			return
		}

		//fmt.Printf("TCPConn: GoRead read %d bytes\n", m) // Debug log for successful read

	}
}

func (ipc *TCPConnStruct) goWrite() {
	// var buf = bytes.NewBuffer(make([]byte, 0, defaultTCPReadBuffer))
	// -
	// HERE
	// Create a reusable buffer space
	// -
	for {
		// buf.Reset()
		var buf = make([]byte, defaultTCPReadBuffer)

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

		// fmt.Printf("TCPConn: GoWrite wrote %d bytes\n", m) // Debug log for successful write
		// All written successfully
	}
}
