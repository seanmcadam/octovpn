package iploop

import (
	"fmt"
	"math/rand"
	"net"
)

// TCPListenAndConnect sets up a TCP listener on localhost at a random port between 20000-50000,
// then connects to it as a client. Returns the port, server-side and client-side net.Conn.
func TCPListenAndConnect() (port int, serverConn net.Conn, clientConn net.Conn, err error) {
	// rand.Seed(time.Now().UnixNano())
	port = rand.Intn(30001) + 20000
	addr := fmt.Sprintf("127.0.0.1:%d", port)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return 0, nil, nil, err
	}

	done := make(chan struct{})
	go func() {
		serverConn, err = ln.Accept()
		if err != nil {
			panic("Failed to accept connection: " + err.Error())
		}
		close(done)
	}()

	clientConn, err = net.Dial("tcp", addr)
	if err != nil {
		ln.Close()
		return 0, nil, nil, err
	}

	<-done
	ln.Close()
	return port, serverConn, clientConn, err
}
