package ethernet

import (
	"net"
	"testing"
)

// Test data for Ethernet frames
var (
	// Simple IPv4 frame: 00:11:22:33:44:55 -> aa:bb:cc:dd:ee:ff, IPv4
	ipv4Frame = []uint8{
		0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, // Destination MAC
		0x00, 0x11, 0x22, 0x33, 0x44, 0x55, // Source MAC
		0x08, 0x00, // EtherType: IPv4
		// IPv4 packet payload (simplified)
		0x45, 0x00, 0x00, 0x3c, // IPv4 header
		0x1c, 0x46, 0x40, 0x00,
		0x40, 0x01, 0x00, 0x00,
		0xc0, 0xa8, 0x01, 0x01, // Source IP: 192.168.1.1
		0xc0, 0xa8, 0x01, 0x02, // Destination IP: 192.168.1.2
		// ICMP payload
		0x08, 0x00, 0xf7, 0xff,
		0x00, 0x00, 0x00, 0x00,
		0x61, 0x62, 0x63, 0x64,
		0x65, 0x66, 0x67, 0x68,
		0x69, 0x6a, 0x6b, 0x6c,
		0x6d, 0x6e, 0x6f, 0x70,
		0x71, 0x72, 0x73, 0x74,
		0x75, 0x76, 0x77, 0x61,
		0x62, 0x63, 0x64, 0x65,
		0x66, 0x67, 0x68, 0x69,
	}

	// Simple IPv6 frame: 00:11:22:33:44:55 -> aa:bb:cc:dd:ee:ff, IPv6
	ipv6Frame = []uint8{
		0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, // Destination MAC
		0x00, 0x11, 0x22, 0x33, 0x44, 0x55, // Source MAC
		0x86, 0xdd, // EtherType: IPv6
		// IPv6 packet payload (simplified)
		0x60, 0x00, 0x00, 0x00, // IPv6 header
		0x00, 0x20, 0x3a, 0x40,
		0x20, 0x01, 0x0d, 0xb8,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01,
		0x20, 0x01, 0x0d, 0xb8,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x02,
		// ICMPv6 payload
		0x80, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x61, 0x62, 0x63, 0x64,
		0x65, 0x66, 0x67, 0x68,
		0x69, 0x6a, 0x6b, 0x6c,
		0x6d, 0x6e, 0x6f, 0x70,
		0x71, 0x72, 0x73, 0x74,
		0x75, 0x76, 0x77, 0x61,
		0x62, 0x63, 0x64, 0x65,
		0x66, 0x67, 0x68, 0x69,
	}

	// VLAN-tagged IPv4 frame
	vlanFrame = []uint8{
		0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, // Destination MAC
		0x00, 0x11, 0x22, 0x33, 0x44, 0x55, // Source MAC
		0x81, 0x00, // EtherType: VLAN
		0x00, 0x64, // VLAN ID: 100, Priority: 0
		0x08, 0x00, // Inner EtherType: IPv4
		// IPv4 packet payload
		0x45, 0x00, 0x00, 0x3c,
		0x1c, 0x46, 0x40, 0x00,
		0x40, 0x01, 0x00, 0x00,
		0xc0, 0xa8, 0x01, 0x01,
		0xc0, 0xa8, 0x01, 0x02,
		// ICMP payload
		0x08, 0x00, 0xf7, 0xff,
		0x00, 0x00, 0x00, 0x00,
		0x61, 0x62, 0x63, 0x64,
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
	// Test valid IPv4 frame
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create IPv4 frame: %v", err)
	}
	if frame == nil {
		t.Fatal("Frame is nil")
	}

	// Test valid IPv6 frame
	frame, err = New(ipv6Frame)
	if err != nil {
		t.Fatalf("Failed to create IPv6 frame: %v", err)
	}
	if frame == nil {
		t.Fatal("Frame is nil")
	}

	// Test valid VLAN frame
	frame, err = New(vlanFrame)
	if err != nil {
		t.Fatalf("Failed to create VLAN frame: %v", err)
	}
	if frame == nil {
		t.Fatal("Frame is nil")
	}

	// Test empty frame
	_, err = New([]uint8{})
	if err == nil {
		t.Fatal("Expected error for empty frame")
	}

	// Test too short frame
	_, err = New([]uint8{0xaa, 0xbb, 0xcc})
	if err == nil {
		t.Fatal("Expected error for too short frame")
	}

	// Test frame shorter than minimum (64 bytes)
	shortFrame := make([]uint8, 50)
	_, err = New(shortFrame)
	if err == nil {
		t.Fatal("Expected error for frame shorter than 64 bytes")
	}
}

func TestBytes(t *testing.T) {
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create frame: %v", err)
	}

	bytes := frame.Bytes()
	if len(bytes) != len(ipv4Frame) {
		t.Fatalf("Expected %d bytes, got %d", len(ipv4Frame), len(bytes))
	}

	for i, b := range bytes {
		if b != ipv4Frame[i] {
			t.Fatalf("Byte %d: expected 0x%02x, got 0x%02x", i, ipv4Frame[i], b)
		}
	}
}

func TestSrc(t *testing.T) {
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create frame: %v", err)
	}

	src, err := frame.Src()
	if err != nil {
		t.Fatalf("Failed to get source MAC: %v", err)
	}

	expected := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	if src.String() != expected.String() {
		t.Fatalf("Expected source MAC %s, got %s", expected, src)
	}
}

func TestDest(t *testing.T) {
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create frame: %v", err)
	}

	dest, err := frame.Dest()
	if err != nil {
		t.Fatalf("Failed to get destination MAC: %v", err)
	}

	expected := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	if dest.String() != expected.String() {
		t.Fatalf("Expected destination MAC %s, got %s", expected, dest)
	}
}

func TestEtherType(t *testing.T) {
	// Test IPv4 EtherType
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create IPv4 frame: %v", err)
	}

	etherType, err := frame.EtherType()
	if err != nil {
		t.Fatalf("Failed to get EtherType: %v", err)
	}

	if etherType != 0x0800 {
		t.Fatalf("Expected EtherType 0x0800 (IPv4), got 0x%04X", etherType)
	}

	// Test IPv6 EtherType
	frame, err = New(ipv6Frame)
	if err != nil {
		t.Fatalf("Failed to create IPv6 frame: %v", err)
	}

	etherType, err = frame.EtherType()
	if err != nil {
		t.Fatalf("Failed to get IPv6 EtherType: %v", err)
	}

	if etherType != 0x86DD {
		t.Fatalf("Expected EtherType 0x86DD (IPv6), got 0x%04X", etherType)
	}
}

func TestPayload(t *testing.T) {
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create frame: %v", err)
	}

	payload, err := frame.Payload()
	if err != nil {
		t.Fatalf("Failed to get payload: %v", err)
	}

	// Payload should start after 14-byte Ethernet header
	expectedPayload := ipv4Frame[14:]
	if len(payload) != len(expectedPayload) {
		t.Fatalf("Expected payload length %d, got %d", len(expectedPayload), len(payload))
	}

	for i, b := range payload {
		if b != expectedPayload[i] {
			t.Fatalf("Payload byte %d: expected 0x%02x, got 0x%02x", i, expectedPayload[i], b)
		}
	}
}

func TestIsVLAN(t *testing.T) {
	// Test non-VLAN frame
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create frame: %v", err)
	}

	if frame.IsVLAN() {
		t.Fatal("Expected IsVLAN() to return false for non-VLAN frame")
	}

	// Test VLAN frame
	frame, err = New(vlanFrame)
	if err != nil {
		t.Fatalf("Failed to create VLAN frame: %v", err)
	}

	if !frame.IsVLAN() {
		t.Fatal("Expected IsVLAN() to return true for VLAN frame")
	}
}

func TestVLANID(t *testing.T) {
	// Test non-VLAN frame
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create frame: %v", err)
	}

	_, err = frame.VLANID()
	if err == nil {
		t.Fatal("Expected error for non-VLAN frame")
	}

	// Test VLAN frame
	frame, err = New(vlanFrame)
	if err != nil {
		t.Fatalf("Failed to create VLAN frame: %v", err)
	}

	vlanID, err := frame.VLANID()
	if err != nil {
		t.Fatalf("Failed to get VLAN ID: %v", err)
	}

	if vlanID != 100 {
		t.Fatalf("Expected VLAN ID 100, got %d", vlanID)
	}
}

func TestIsIPv4(t *testing.T) {
	// Test IPv4 frame
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create IPv4 frame: %v", err)
	}

	if !frame.IsIPv4() {
		t.Fatal("Expected IsIPv4() to return true")
	}

	// Test IPv6 frame
	frame, err = New(ipv6Frame)
	if err != nil {
		t.Fatalf("Failed to create IPv6 frame: %v", err)
	}

	if frame.IsIPv4() {
		t.Fatal("Expected IsIPv4() to return false for IPv6 frame")
	}

	// Test VLAN IPv4 frame
	frame, err = New(vlanFrame)
	if err != nil {
		t.Fatalf("Failed to create VLAN frame: %v", err)
	}

	if !frame.IsIPv4() {
		t.Fatal("Expected IsIPv4() to return true for VLAN IPv4 frame")
	}
}

func TestIsIPv6(t *testing.T) {
	// Test IPv6 frame
	frame, err := New(ipv6Frame)
	if err != nil {
		t.Fatalf("Failed to create IPv6 frame: %v", err)
	}

	if !frame.IsIPv6() {
		t.Fatal("Expected IsIPv6() to return true")
	}

	// Test IPv4 frame
	frame, err = New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create IPv4 frame: %v", err)
	}

	if frame.IsIPv6() {
		t.Fatal("Expected IsIPv6() to return false for IPv4 frame")
	}
}

func TestLength(t *testing.T) {
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create frame: %v", err)
	}

	length := frame.Length()
	if length != len(ipv4Frame) {
		t.Fatalf("Expected length %d, got %d", len(ipv4Frame), length)
	}
}

func TestString(t *testing.T) {
	frame, err := New(ipv4Frame)
	if err != nil {
		t.Fatalf("Failed to create frame: %v", err)
	}

	str := frame.String()
	if str == "" {
		t.Fatal("String() returned empty string")
	}

	// Should contain MAC addresses, EtherType, and payload type
	expectedParts := []string{"aa:bb:cc:dd:ee:ff", "00:11:22:33:44:55", "0x0800", "IPv4"}
	for _, part := range expectedParts {
		if !contains(str, part) {
			t.Fatalf("String() should contain '%s', got: %s", part, str)
		}
	}

	// Test VLAN frame
	frame, err = New(vlanFrame)
	if err != nil {
		t.Fatalf("Failed to create VLAN frame: %v", err)
	}

	str = frame.String()
	expectedParts = []string{"VLAN 100"}
	for _, part := range expectedParts {
		if !contains(str, part) {
			t.Fatalf("VLAN String() should contain '%s', got: %s", part, str)
		}
	}
}

func TestEtherTypeString(t *testing.T) {
	tests := []struct {
		etherType uint16
		expected  string
	}{
		{EtherTypeIPv4, "IPv4"},
		{EtherTypeIPv6, "IPv6"},
		{EtherTypeARP, "ARP"},
		{EtherTypeVLAN, "VLAN"},
		{EtherTypeLLDP, "LLDP"},
		{EtherTypeMPLS, "MPLS"},
		{EtherTypeMPLSMC, "MPLS-MC"},
		{0x1234, "0x1234"},
	}

	for _, test := range tests {
		result := EtherTypeString(test.etherType)
		if result != test.expected {
			t.Fatalf("EtherTypeString(0x%04X): expected '%s', got '%s'",
				test.etherType, test.expected, result)
		}
	}
}

func TestErrorCases(t *testing.T) {
	// Test empty frame
	frame := &Packet{data: []uint8{}}

	_, err := frame.Src()
	if err == nil {
		t.Fatal("Expected error for empty frame Src()")
	}

	_, err = frame.Dest()
	if err == nil {
		t.Fatal("Expected error for empty frame Dest()")
	}

	_, err = frame.EtherType()
	if err == nil {
		t.Fatal("Expected error for empty frame EtherType()")
	}

	_, err = frame.Payload()
	if err == nil {
		t.Fatal("Expected error for empty frame Payload()")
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
