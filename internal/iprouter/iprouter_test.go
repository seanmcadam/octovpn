package iprouter

import (
	"net"
	"testing"
	"time"

	"octovpn/internal/interfaces"
)

func TestNew(t *testing.T) {
	r := New()
	if r == nil {
		t.Fatal("New() returned nil")
	}
	if r.Count() != 0 {
		t.Fatalf("Expected 0 routes, got %d", r.Count())
	}
}

func TestAdd(t *testing.T) {
	r := New()

	// Create mock layers
	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)
	layer3 := createMockLayerSimple(3)
	layer4 := createMockLayerSimple(4)

	// Test adding IPv4 routes with layer values
	err := r.Add(parseNetwork("192.168.1.0/24"), layer1)
	if err != nil {
		t.Fatalf("Failed to add IPv4 route: %v", err)
	}

	err = r.Add(parseNetwork("10.0.0.0/8"), layer2)
	if err != nil {
		t.Fatalf("Failed to add IPv4 route: %v", err)
	}

	// Test adding IPv6 routes
	err = r.Add(parseNetwork("2001:db8::/32"), layer3)
	if err != nil {
		t.Fatalf("Failed to add IPv6 route: %v", err)
	}

	err = r.Add(parseNetwork("::1/128"), layer4)
	if err != nil {
		t.Fatalf("Failed to add IPv6 route: %v", err)
	}

	if r.Count() != 4 {
		t.Fatalf("Expected 4 routes, got %d", r.Count())
	}

	// Test invalid network - parseNetwork returns nil for invalid networks
	invalidNetwork := parseNetwork("invalid-network")
	if invalidNetwork != nil {
		t.Fatal("Expected nil for invalid network")
	}
	// Test that we can't add a nil network
	err = r.Add(invalidNetwork, layer1)
	if err == nil {
		t.Fatal("Expected error when adding nil network")
	}

	// Clean up
	layer1.Close()
	layer2.Close()
	layer3.Close()
	layer4.Close()
}

func TestLookup(t *testing.T) {
	r := New()

	// Create mock layers
	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)
	layer3 := createMockLayerSimple(3)
	layer4 := createMockLayerSimple(4)

	// Add routes with different specificity and layer values
	r.Add(parseNetwork("0.0.0.0/0"), layer1)      // Default route
	r.Add(parseNetwork("192.168.0.0/16"), layer2) // Less specific
	r.Add(parseNetwork("192.168.1.0/24"), layer3) // More specific
	r.Add(parseNetwork("192.168.1.1/32"), layer4) // Most specific

	// Test most specific match
	value, found := r.Lookup("192.168.1.1")
	if !found {
		t.Fatal("Expected to find route for 192.168.1.1")
	}
	if value.GetLayerID() != layer4.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer4.GetLayerID(), value.GetLayerID())
	}

	// Test less specific match
	value, found = r.Lookup("192.168.1.2")
	if !found {
		t.Fatal("Expected to find route for 192.168.1.2")
	}
	if value.GetLayerID() != layer3.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer3.GetLayerID(), value.GetLayerID())
	}

	// Test even less specific match
	value, found = r.Lookup("192.168.2.1")
	if !found {
		t.Fatal("Expected to find route for 192.168.2.1")
	}
	if value.GetLayerID() != layer2.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer2.GetLayerID(), value.GetLayerID())
	}

	// Test default route
	value, found = r.Lookup("8.8.8.8")
	if !found {
		t.Fatal("Expected to find route for 8.8.8.8")
	}
	if value.GetLayerID() != layer1.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer1.GetLayerID(), value.GetLayerID())
	}

	// Test no match
	value, found = r.Lookup("invalid-ip")
	if found {
		t.Fatal("Expected no route for invalid IP")
	}

	// Clean up
	layer1.Close()
	layer2.Close()
	layer3.Close()
	layer4.Close()
}

func TestLookupIP(t *testing.T) {
	r := New()

	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)

	r.Add(parseNetwork("192.168.1.0/24"), layer1)
	r.Add(parseNetwork("2001:db8::/32"), layer2)

	// Test IPv4
	ipv4 := net.ParseIP("192.168.1.1")
	value, found := r.LookupIP(ipv4)
	if !found {
		t.Fatal("Expected to find route for IPv4")
	}
	if value.GetLayerID() != layer1.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer1.GetLayerID(), value.GetLayerID())
	}

	// Test IPv6
	ipv6 := net.ParseIP("2001:db8::1")
	value, found = r.LookupIP(ipv6)
	if !found {
		t.Fatal("Expected to find route for IPv6")
	}
	if value.GetLayerID() != layer2.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer2.GetLayerID(), value.GetLayerID())
	}

	// Test nil IP
	value, found = r.LookupIP(nil)
	if found {
		t.Fatal("Expected no route for nil IP")
	}

	// Clean up
	layer1.Close()
	layer2.Close()
}

func TestDelete(t *testing.T) {
	r := New()

	// Create mock layers
	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)

	// Add multiple routes with same layer
	r.Add(parseNetwork("192.168.1.0/24"), layer1)
	r.Add(parseNetwork("192.168.2.0/24"), layer1)
	r.Add(parseNetwork("10.0.0.0/8"), layer2)
	r.Add(parseNetwork("172.16.0.0/12"), layer2)

	if r.Count() != 4 {
		t.Fatalf("Expected 4 routes, got %d", r.Count())
	}

	// Delete all routes with layer1
	r.Delete(layer1)
	if r.Count() != 2 {
		t.Fatalf("Expected 2 routes after delete, got %d", r.Count())
	}

	// Verify remaining routes
	routes := r.GetRoutes()
	for _, route := range routes {
		if route.Layer.GetLayerID() == layer1.GetLayerID() {
			t.Fatal("Found route with deleted layer1")
		}
	}

	// Delete all routes with layer2
	r.Delete(layer2)
	if r.Count() != 0 {
		t.Fatalf("Expected 0 routes after delete, got %d", r.Count())
	}

	// Clean up
	layer1.Close()
	layer2.Close()
}

func TestGetRoutesByLayer(t *testing.T) {
	r := New()

	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)

	r.Add(parseNetwork("192.168.1.0/24"), layer1)
	r.Add(parseNetwork("192.168.2.0/24"), layer1)
	r.Add(parseNetwork("10.0.0.0/8"), layer2)
	r.Add(parseNetwork("172.16.0.0/12"), layer2)

	// Get routes for layer1
	routes1 := r.GetRoutesByLayer(layer1)
	if len(routes1) != 2 {
		t.Fatalf("Expected 2 routes for layer1, got %d", len(routes1))
	}

	// Get routes for layer2
	routes2 := r.GetRoutesByLayer(layer2)
	if len(routes2) != 2 {
		t.Fatalf("Expected 2 routes for layer2, got %d", len(routes2))
	}

	// Get routes for non-existent layer
	layer3 := createMockLayerSimple(3)
	routes3 := r.GetRoutesByLayer(layer3)
	if len(routes3) != 0 {
		t.Fatalf("Expected 0 routes for layer3, got %d", len(routes3))
	}

	// Clean up
	layer1.Close()
	layer2.Close()
	layer3.Close()
}

func TestClear(t *testing.T) {
	r := New()

	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)
	layer3 := createMockLayerSimple(3)

	r.Add(parseNetwork("192.168.1.0/24"), layer1)
	r.Add(parseNetwork("10.0.0.0/8"), layer2)
	r.Add(parseNetwork("2001:db8::/32"), layer3)

	if r.Count() != 3 {
		t.Fatalf("Expected 3 routes, got %d", r.Count())
	}

	r.Clear()
	if r.Count() != 0 {
		t.Fatalf("Expected 0 routes after clear, got %d", r.Count())
	}

	// Clean up
	layer1.Close()
	layer2.Close()
	layer3.Close()
}

func TestConcurrentAccess(t *testing.T) {
	r := New()

	// Test concurrent reads and writes
	done := make(chan bool, 10)

	// Start goroutines that add routes
	for i := 0; i < 5; i++ {
		go func(i int) {
			for j := 0; j < 10; j++ {
				layer := createMockLayerSimple(interfaces.LayerIDType(i*10 + j))
				network := net.IPv4(192, 168, byte(i), 0).String() + "/24"
				r.Add(parseNetwork(network), layer)
			}
			done <- true
		}(i)
	}

	// Start goroutines that do lookups
	for i := 0; i < 5; i++ {
		go func(i int) {
			for j := 0; j < 10; j++ {
				ip := net.IPv4(192, 168, byte(i), 1).String()
				r.Lookup(ip)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify we have some routes
	if r.Count() == 0 {
		t.Fatal("Expected some routes after concurrent access")
	}

	// Clean up all routes
	routes := r.GetRoutes()
	for _, route := range routes {
		route.Layer.Close()
	}
}

func TestIPv6Support(t *testing.T) {
	r := New()

	// Create mock layers
	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)
	layer3 := createMockLayerSimple(3)
	layer4 := createMockLayerSimple(4)
	layer5 := createMockLayerSimple(5)

	// Add various IPv6 routes
	r.Add(parseNetwork("::/0"), layer1)                // Default route
	r.Add(parseNetwork("2001:db8::/32"), layer2)       // Less specific
	r.Add(parseNetwork("2001:db8:1::/48"), layer3)     // More specific
	r.Add(parseNetwork("2001:db8:1:1::/64"), layer4)   // Even more specific
	r.Add(parseNetwork("2001:db8:1:1:1::/80"), layer5) // Most specific

	// Test most specific match
	value, found := r.Lookup("2001:db8:1:1:1::1")
	if !found {
		t.Fatal("Expected to find route for IPv6 address")
	}
	if value.GetLayerID() != layer5.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer5.GetLayerID(), value.GetLayerID())
	}

	// Test less specific match
	value, found = r.Lookup("2001:db8:1:1:2::1")
	if !found {
		t.Fatal("Expected to find route for IPv6 address")
	}
	if value.GetLayerID() != layer4.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer4.GetLayerID(), value.GetLayerID())
	}

	// Test default route
	value, found = r.Lookup("2001:4860:4860::8888")
	if !found {
		t.Fatal("Expected to find route for IPv6 address")
	}
	if value.GetLayerID() != layer1.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer1.GetLayerID(), value.GetLayerID())
	}

	// Clean up
	layer1.Close()
	layer2.Close()
	layer3.Close()
	layer4.Close()
	layer5.Close()
}

func TestRouteSorting(t *testing.T) {
	r := New()

	// Create mock layers
	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)
	layer3 := createMockLayerSimple(3)
	layer4 := createMockLayerSimple(4)

	// Add routes in random order
	r.Add(parseNetwork("192.168.1.0/24"), layer1)
	r.Add(parseNetwork("0.0.0.0/0"), layer2)
	r.Add(parseNetwork("192.168.0.0/16"), layer3)
	r.Add(parseNetwork("192.168.1.1/32"), layer4)

	routes := r.GetRoutes()

	// Verify we have all 4 routes
	if len(routes) != 4 {
		t.Fatalf("Expected 4 routes, got %d", len(routes))
	}

	// Verify all expected routes are present (order doesn't matter in trie)
	expectedLayerIDs := map[interfaces.LayerIDType]bool{
		layer1.GetLayerID(): true,
		layer2.GetLayerID(): true,
		layer3.GetLayerID(): true,
		layer4.GetLayerID(): true,
	}
	for _, route := range routes {
		layerID := route.Layer.GetLayerID()
		if !expectedLayerIDs[layerID] {
			t.Fatalf("Unexpected route layer ID: %d", layerID)
		}
	}

	// Clean up
	layer1.Close()
	layer2.Close()
	layer3.Close()
	layer4.Close()
}

func TestAutomaticDeletionOnLayerDone(t *testing.T) {
	r := New()

	// Create a layer that we can control
	layer := createMockLayerSimple(1)

	// Add a route
	err := r.Add(parseNetwork("192.168.1.0/24"), layer)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	// Verify route exists
	if r.Count() != 1 {
		t.Fatalf("Expected 1 route, got %d", r.Count())
	}

	// Verify lookup works
	value, found := r.Lookup("192.168.1.1")
	if !found {
		t.Fatal("Expected to find route")
	}
	if value.GetLayerID() != layer.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer.GetLayerID(), value.GetLayerID())
	}

	// Close the layer (this should trigger automatic deletion)
	layer.Close()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if r.Count() == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Verify route was automatically deleted
	if r.Count() != 0 {
		t.Fatalf("Expected 0 routes after layer closed, got %d", r.Count())
	}

	// Verify lookup no longer works
	value, found = r.Lookup("192.168.1.1")
	if found {
		t.Fatal("Expected no route after layer closed")
	}
}

func TestDeleteByIP(t *testing.T) {
	r := New()
	layer := createMockLayerSimple(1)

	network := parseNetwork("192.168.1.0/24")
	err := r.Add(network, layer)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	_, found := r.Lookup("192.168.1.1")
	if !found {
		t.Fatal("Expected to find route before deletion")
	}

	r.DeleteByIP(net.ParseIP("192.168.1.1"))

	_, found = r.Lookup("192.168.1.1")
	if found {
		t.Fatal("Expected route to be deleted")
	}

	layer.Close()
}

func TestDeleteByNetwork(t *testing.T) {
	r := New()
	layer24 := createMockLayerSimple(1)
	layer16 := createMockLayerSimple(2)

	r.Add(parseNetwork("192.168.0.0/16"), layer16)
	r.Add(parseNetwork("192.168.1.0/24"), layer24)

	if r.Count() != 2 {
		t.Fatalf("Expected 2 routes, got %d", r.Count())
	}

	r.DeleteByNetwork(parseNetwork("192.168.1.0/24"))

	if r.Count() != 1 {
		t.Fatalf("Expected 1 route after deleting /24, got %d", r.Count())
	}

	value, found := r.Lookup("192.168.1.1")
	if !found {
		t.Fatal("Expected /16 route to still match 192.168.1.1")
	}
	if value.GetLayerID() != layer16.GetLayerID() {
		t.Fatalf("Expected layer ID %d after deleting /24, got %d", layer16.GetLayerID(), value.GetLayerID())
	}

	value, found = r.Lookup("192.168.2.1")
	if !found {
		t.Fatal("Expected /16 route to remain")
	}
	if value.GetLayerID() != layer16.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer16.GetLayerID(), value.GetLayerID())
	}

	layer16.Close()
	layer24.Close()
}
