package ip

import (
	"net"
	"testing"
)

// Test data for IPv4 packets
var (
	// Simple IPv4 packet: 192.168.1.1 -> 192.168.1.2, ICMP
	ipv4Packet = []uint8{
		0x45, 0x00, 0x00, 0x3c, // Version(4), IHL(5), ToS(0), Total Length(60)
		0x1c, 0x46, 0x40, 0x00, // ID(7238), Flags(0), Fragment Offset(0)
		0x40, 0x01, 0x00, 0x00, // TTL(64), Protocol(1=ICMP), Header Checksum(0)
		0xc0, 0xa8, 0x01, 0x01, // Source IP: 192.168.1.1
		0xc0, 0xa8, 0x01, 0x02, // Destination IP: 192.168.1.2
		// ICMP payload (ping request)
		0x08, 0x00, 0xf7, 0xff, // Type(8), Code(0), Checksum, ID
		0x00, 0x00, 0x00, 0x00, // Sequence, Timestamp
		0x61, 0x62, 0x63, 0x64, // Data
		0x65, 0x66, 0x67, 0x68,
		0x69, 0x6a, 0x6b, 0x6c,
		0x6d, 0x6e, 0x6f, 0x70,
		0x71, 0x72, 0x73, 0x74,
		0x75, 0x76, 0x77, 0x61,
		0x62, 0x63, 0x64, 0x65,
		0x66, 0x67, 0x68, 0x69,
	}

	// Simple IPv6 packet: 2001:db8::1 -> 2001:db8::2, ICMPv6
	ipv6Packet = []uint8{
		0x60, 0x00, 0x00, 0x00, // Version(6), Traffic Class(0), Flow Label(0)
		0x00, 0x28, 0x3a, 0x40, // Payload Length(40), Next Header(58=ICMPv6), Hop Limit(64)
		0x20, 0x01, 0x0d, 0xb8, // Source IP: 2001:db8::1
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01,
		0x20, 0x01, 0x0d, 0xb8, // Destination IP: 2001:db8::2
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x02,
		// ICMPv6 payload (ping request)
		0x80, 0x00, 0x00, 0x00, // Type(128), Code(0), Checksum, ID
		0x00, 0x00, 0x00, 0x00, // Sequence, Timestamp
		0x61, 0x62, 0x63, 0x64, // Data
		0x65, 0x66, 0x67, 0x68,
		0x69, 0x6a, 0x6b, 0x6c,
		0x6d, 0x6e, 0x6f, 0x70,
		0x71, 0x72, 0x73, 0x74,
		0x75, 0x76, 0x77, 0x61,
		0x62, 0x63, 0x64, 0x65,
		0x66, 0x67, 0x68, 0x69,
	}
)

func TestNew(t *testing.T) {
	// Test valid IPv4 packet
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}
	if pkt == nil {
		t.Fatal("Packet is nil")
	}

	// Test valid IPv6 packet
	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}
	if pkt == nil {
		t.Fatal("Packet is nil")
	}

	// Test empty packet
	_, err = New([]uint8{})
	if err == nil {
		t.Fatal("Expected error for empty packet")
	}

	// Test too short packet
	_, err = New([]uint8{0x45, 0x00})
	if err == nil {
		t.Fatal("Expected error for too short packet")
	}

	// Test invalid IP version
	_, err = New([]uint8{0x50, 0x00, 0x00, 0x14}) // Version 5
	if err == nil {
		t.Fatal("Expected error for invalid IP version")
	}
}

func TestBytes(t *testing.T) {
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create packet: %v", err)
	}

	bytes := pkt.Bytes()
	if len(bytes) != len(ipv4Packet) {
		t.Fatalf("Expected %d bytes, got %d", len(ipv4Packet), len(bytes))
	}

	for i, b := range bytes {
		if b != ipv4Packet[i] {
			t.Fatalf("Byte %d: expected 0x%02x, got 0x%02x", i, ipv4Packet[i], b)
		}
	}
}

func TestVersion(t *testing.T) {
	// Test IPv4
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}
	if pkt.Version() != 4 {
		t.Fatalf("Expected version 4, got %d", pkt.Version())
	}

	// Test IPv6
	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}
	if pkt.Version() != 6 {
		t.Fatalf("Expected version 6, got %d", pkt.Version())
	}
}

func TestSrc(t *testing.T) {
	// Test IPv4 source
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}

	src, err := pkt.Src()
	if err != nil {
		t.Fatalf("Failed to get source IP: %v", err)
	}

	expected := net.IPv4(192, 168, 1, 1)
	if !src.Equal(expected) {
		t.Fatalf("Expected source IP %s, got %s", expected, src)
	}

	// Test IPv6 source
	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}

	src, err = pkt.Src()
	if err != nil {
		t.Fatalf("Failed to get IPv6 source IP: %v", err)
	}

	expected = net.ParseIP("2001:db8::1")
	if !src.Equal(expected) {
		t.Fatalf("Expected IPv6 source IP %s, got %s", expected, src)
	}
}

func TestDest(t *testing.T) {
	// Test IPv4 destination
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}

	dest, err := pkt.Dest()
	if err != nil {
		t.Fatalf("Failed to get destination IP: %v", err)
	}

	expected := net.IPv4(192, 168, 1, 2)
	if !dest.Equal(expected) {
		t.Fatalf("Expected destination IP %s, got %s", expected, dest)
	}

	// Test IPv6 destination
	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}

	dest, err = pkt.Dest()
	if err != nil {
		t.Fatalf("Failed to get IPv6 destination IP: %v", err)
	}

	expected = net.ParseIP("2001:db8::2")
	if !dest.Equal(expected) {
		t.Fatalf("Expected IPv6 destination IP %s, got %s", expected, dest)
	}
}

func TestProtocol(t *testing.T) {
	// Test IPv4 protocol (ICMP = 1)
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}

	protocol, err := pkt.Protocol()
	if err != nil {
		t.Fatalf("Failed to get protocol: %v", err)
	}

	if protocol != 1 {
		t.Fatalf("Expected protocol 1 (ICMP), got %d", protocol)
	}

	// Test IPv6 next header (ICMPv6 = 58)
	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}

	protocol, err = pkt.Protocol()
	if err != nil {
		t.Fatalf("Failed to get IPv6 next header: %v", err)
	}

	if protocol != 58 {
		t.Fatalf("Expected next header 58 (ICMPv6), got %d", protocol)
	}
}

func TestHeaderLength(t *testing.T) {
	// Test IPv4 header length
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}

	headerLen, err := pkt.HeaderLength()
	if err != nil {
		t.Fatalf("Failed to get header length: %v", err)
	}

	if headerLen != 20 {
		t.Fatalf("Expected IPv4 header length 20, got %d", headerLen)
	}

	// Test IPv6 header length
	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}

	headerLen, err = pkt.HeaderLength()
	if err != nil {
		t.Fatalf("Failed to get IPv6 header length: %v", err)
	}

	if headerLen != 40 {
		t.Fatalf("Expected IPv6 header length 40, got %d", headerLen)
	}
}

func TestTotalLength(t *testing.T) {
	// Test IPv4 total length
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}

	totalLen, err := pkt.TotalLength()
	if err != nil {
		t.Fatalf("Failed to get total length: %v", err)
	}

	if totalLen != 60 {
		t.Fatalf("Expected total length 60, got %d", totalLen)
	}

	// Test IPv6 total length
	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}

	totalLen, err = pkt.TotalLength()
	if err != nil {
		t.Fatalf("Failed to get IPv6 total length: %v", err)
	}

	// IPv6: 40 bytes header + 40 bytes payload = 80 bytes
	if totalLen != 80 {
		t.Fatalf("Expected IPv6 total length 80, got %d", totalLen)
	}
}

func TestPayload(t *testing.T) {
	// Test IPv4 payload
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}

	payload, err := pkt.Payload()
	if err != nil {
		t.Fatalf("Failed to get payload: %v", err)
	}

	// IPv4 payload should start after 20-byte header
	expectedPayload := ipv4Packet[20:]
	if len(payload) != len(expectedPayload) {
		t.Fatalf("Expected payload length %d, got %d", len(expectedPayload), len(payload))
	}

	for i, b := range payload {
		if b != expectedPayload[i] {
			t.Fatalf("Payload byte %d: expected 0x%02x, got 0x%02x", i, expectedPayload[i], b)
		}
	}

	// Test IPv6 payload
	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}

	payload, err = pkt.Payload()
	if err != nil {
		t.Fatalf("Failed to get IPv6 payload: %v", err)
	}

	// IPv6 payload should start after 40-byte header
	expectedPayload = ipv6Packet[40:]
	if len(payload) != len(expectedPayload) {
		t.Fatalf("Expected IPv6 payload length %d, got %d", len(expectedPayload), len(payload))
	}
}

func TestIsIPv4(t *testing.T) {
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}

	if !pkt.IsIPv4() {
		t.Fatal("Expected IsIPv4() to return true")
	}

	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}

	if pkt.IsIPv4() {
		t.Fatal("Expected IsIPv4() to return false for IPv6 packet")
	}
}

func TestIsIPv6(t *testing.T) {
	pkt, err := New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}

	if !pkt.IsIPv6() {
		t.Fatal("Expected IsIPv6() to return true")
	}

	pkt, err = New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}

	if pkt.IsIPv6() {
		t.Fatal("Expected IsIPv6() to return false for IPv4 packet")
	}
}

func TestString(t *testing.T) {
	pkt, err := New(ipv4Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv4 packet: %v", err)
	}

	str := pkt.String()
	if str == "" {
		t.Fatal("String() returned empty string")
	}

	// Should contain version, source, destination, protocol, and length
	expectedParts := []string{"IP4", "192.168.1.1", "192.168.1.2", "protocol: 1", "length: 60"}
	for _, part := range expectedParts {
		if !contains(str, part) {
			t.Fatalf("String() should contain '%s', got: %s", part, str)
		}
	}

	// Test IPv6
	pkt, err = New(ipv6Packet)
	if err != nil {
		t.Fatalf("Failed to create IPv6 packet: %v", err)
	}

	str = pkt.String()
	expectedParts = []string{"IP6", "2001:db8::1", "2001:db8::2", "protocol: 58", "length: 80"}
	for _, part := range expectedParts {
		if !contains(str, part) {
			t.Fatalf("IPv6 String() should contain '%s', got: %s", part, str)
		}
	}
}

func TestErrorCases(t *testing.T) {
	// Test empty packet
	pkt := &Packet{data: []uint8{}}

	_, err := pkt.Src()
	if err == nil {
		t.Fatal("Expected error for empty packet Src()")
	}

	_, err = pkt.Dest()
	if err == nil {
		t.Fatal("Expected error for empty packet Dest()")
	}

	_, err = pkt.Protocol()
	if err == nil {
		t.Fatal("Expected error for empty packet Protocol()")
	}

	_, err = pkt.HeaderLength()
	if err == nil {
		t.Fatal("Expected error for empty packet HeaderLength()")
	}

	_, err = pkt.TotalLength()
	if err == nil {
		t.Fatal("Expected error for empty packet TotalLength()")
	}

	_, err = pkt.Payload()
	if err == nil {
		t.Fatal("Expected error for empty packet Payload()")
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
