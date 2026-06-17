package iploop

import (
	"fmt"
	"math/rand"
	"net"
)

// UDPListenAndConnect sets up a UDP listener on localhost at a random port between 20000-50000,
// then connects to it as a client. Returns the port, server-side and client-side net.UDPConn.
func UDPListenAndConnect() (port int, serverConn *net.UDPConn, clientConn *net.UDPConn, err error) {
	port = rand.Intn(30001) + 20000
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return 0, nil, nil, err
	}

	serverConn, err = net.ListenUDP("udp", udpAddr)
	if err != nil {
		return 0, nil, nil, err
	}

	clientConn, err = net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		serverConn.Close()
		return 0, nil, nil, err
	}

	return port, serverConn, clientConn, nil
}
