package ip

import (
	"context"
	"net"
	"testing"
	"time"

	"octovpn/internal/interfaces"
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

// Mock layer for testing
type mockLayer struct {
	id   interfaces.LayerIDType
	name string
	ctx  context.Context
}

func (m *mockLayer) GetLayerID() interfaces.LayerIDType       { return m.id }
func (m *mockLayer) GetLayerLevel() interfaces.LayerLevelType { return interfaces.LayerLevelTest }
func (m *mockLayer) Ctx() context.Context                     { return m.ctx }
func (m *mockLayer) Done() <-chan struct{}                    { return m.ctx.Done() }
func (m *mockLayer) String() string                           { return m.name }
func (m *mockLayer) IsUp() bool                               { return true }
func (m *mockLayer) Close()                                   { /* Mock implementation - no-op */ }
func (m *mockLayer) Msg(msg interfaces.MsgInterface) error {
	return nil /* Mock implementation - no-op */
}

func createMockLayer(id interfaces.LayerIDType, name string) interfaces.LayerInterface {
	// Create a simple mock layer without using the complex LayerStruct
	ctx, cancel := context.WithCancel(context.Background())
	layer := &mockLayer{
		id:   id,
		name: name,
		ctx:  ctx,
	}
	// Store cancel function for cleanup
	_ = cancel
	return layer
}

// Router Tests

func TestNewRouter(t *testing.T) {
	router := NewRouter()
	if router == nil {
		t.Fatal("NewRouter() returned nil")
	}
	if router.root == nil {
		t.Fatal("Router root is nil")
	}
}

func TestRouterAdd(t *testing.T) {
	router := NewRouter()
	layer := createMockLayer(1, "test-layer")

	// Test adding IPv4 route
	err := router.Add("192.168.1.0/24", layer)
	if err != nil {
		t.Fatalf("Failed to add IPv4 route: %v", err)
	}

	// Test adding IPv6 route
	layer2 := createMockLayer(2, "test-layer-2")
	err = router.Add("2001:db8::/32", layer2)
	if err != nil {
		t.Fatalf("Failed to add IPv6 route: %v", err)
	}

	// Test invalid network
	err = router.Add("invalid-network", layer)
	if err == nil {
		t.Fatal("Expected error for invalid network")
	}
}

func TestRouterLookup(t *testing.T) {
	router := NewRouter()
	layer := createMockLayer(1, "test-layer")

	// Add route
	err := router.Add("192.168.1.0/24", layer)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	// Test lookup with string
	foundLayer, found := router.Lookup("192.168.1.100")
	if !found {
		t.Fatal("Expected to find route for 192.168.1.100")
	}
	if foundLayer.GetLayerID() != layer.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer.GetLayerID(), foundLayer.GetLayerID())
	}

	// Test lookup with net.IP
	ip := net.ParseIP("192.168.1.200")
	foundLayer, found = router.LookupIP(ip)
	if !found {
		t.Fatal("Expected to find route for 192.168.1.200")
	}
	if foundLayer.GetLayerID() != layer.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer.GetLayerID(), foundLayer.GetLayerID())
	}

	// Test lookup for IP not in route
	foundLayer, found = router.Lookup("10.0.0.1")
	if found {
		t.Fatal("Expected not to find route for 10.0.0.1")
	}
}

func TestRouterDeleteByIP(t *testing.T) {
	router := NewRouter()
	layer := createMockLayer(1, "test-layer")

	// Add route
	err := router.Add("192.168.1.0/24", layer)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	// Verify route exists
	_, found := router.Lookup("192.168.1.100")
	if !found {
		t.Fatal("Expected to find route before deletion")
	}

	// Delete by IP
	ip := net.ParseIP("192.168.1.100")
	router.DeleteByIP(ip)

	// Verify route is deleted
	_, found = router.Lookup("192.168.1.100")
	if found {
		t.Fatal("Expected route to be deleted")
	}
}

func TestRouterDeleteByLayer(t *testing.T) {
	router := NewRouter()
	layer := createMockLayer(1, "test-layer")

	// Add route
	err := router.Add("192.168.1.0/24", layer)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	// Verify route exists
	_, found := router.Lookup("192.168.1.100")
	if !found {
		t.Fatal("Expected to find route before deletion")
	}

	// Delete by layer
	router.DeleteByLayer(layer)

	// Verify route is deleted
	_, found = router.Lookup("192.168.1.100")
	if found {
		t.Fatal("Expected route to be deleted")
	}
}

func TestRouterMultipleRoutes(t *testing.T) {
	router := NewRouter()
	layer1 := createMockLayer(1, "test-layer-1")
	layer2 := createMockLayer(2, "test-layer-2")

	// Add multiple routes
	err := router.Add("192.168.1.0/24", layer1)
	if err != nil {
		t.Fatalf("Failed to add first route: %v", err)
	}

	err = router.Add("192.168.2.0/24", layer2)
	if err != nil {
		t.Fatalf("Failed to add second route: %v", err)
	}

	// Test lookup for first route
	foundLayer, found := router.Lookup("192.168.1.100")
	if !found {
		t.Fatal("Expected to find first route")
	}
	if foundLayer.GetLayerID() != layer1.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer1.GetLayerID(), foundLayer.GetLayerID())
	}

	// Test lookup for second route
	foundLayer, found = router.Lookup("192.168.2.100")
	if !found {
		t.Fatal("Expected to find second route")
	}
	if foundLayer.GetLayerID() != layer2.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer2.GetLayerID(), foundLayer.GetLayerID())
	}
}

func TestRouterIPv6(t *testing.T) {
	router := NewRouter()
	layer := createMockLayer(1, "test-layer-ipv6")

	// Add IPv6 route
	err := router.Add("2001:db8::/32", layer)
	if err != nil {
		t.Fatalf("Failed to add IPv6 route: %v", err)
	}

	// Test lookup
	foundLayer, found := router.Lookup("2001:db8::1")
	if !found {
		t.Fatal("Expected to find IPv6 route")
	}
	if foundLayer.GetLayerID() != layer.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer.GetLayerID(), foundLayer.GetLayerID())
	}

	// Test delete by IP
	ip := net.ParseIP("2001:db8::1")
	router.DeleteByIP(ip)

	// Verify route is deleted
	foundLayer, found = router.Lookup("2001:db8::1")
	if found {
		t.Fatal("Expected IPv6 route to be deleted")
	}
}

func TestRouterConcurrentAccess(t *testing.T) {
	router := NewRouter()
	layer := createMockLayer(1, "test-layer")

	// Add route
	err := router.Add("192.168.1.0/24", layer)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	// Test concurrent lookups
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			foundLayer, found := router.Lookup("192.168.1.100")
			if !found {
				t.Error("Expected to find route in concurrent access")
			}
			if foundLayer.GetLayerID() != layer.GetLayerID() {
				t.Errorf("Expected layer ID %d, got %d", layer.GetLayerID(), foundLayer.GetLayerID())
			}
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Timeout waiting for concurrent access test")
		}
	}
}
