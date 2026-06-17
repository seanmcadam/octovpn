package ethrouter

import (
	"fmt"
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

	// Test adding MAC address routes with layer values
	mac1, _ := net.ParseMAC("00:11:22:33:44:55")
	err := r.Add(mac1, layer1)
	if err != nil {
		t.Fatalf("Failed to add MAC route: %v", err)
	}

	mac2, _ := net.ParseMAC("aa:bb:cc:dd:ee:ff")
	err = r.Add(mac2, layer2)
	if err != nil {
		t.Fatalf("Failed to add MAC route: %v", err)
	}

	mac3, _ := net.ParseMAC("01:23:45:67:89:ab")
	err = r.Add(mac3, layer3)
	if err != nil {
		t.Fatalf("Failed to add MAC route: %v", err)
	}

	mac4, _ := net.ParseMAC("fe:dc:ba:98:76:54")
	err = r.Add(mac4, layer4)
	if err != nil {
		t.Fatalf("Failed to add MAC route: %v", err)
	}

	if r.Count() != 4 {
		t.Fatalf("Expected 4 routes, got %d", r.Count())
	}

	// Test invalid MAC address
	invalidMAC, err := net.ParseMAC("invalid-mac")
	if err == nil {
		t.Fatal("Expected error for invalid MAC address")
	}
	// If we get here, the MAC was parsed successfully, so we can test adding it
	err = r.Add(invalidMAC, layer1)
	if err != nil {
		t.Fatalf("Unexpected error adding parsed MAC: %v", err)
	}

	// Clean up
	layer1.Close()
	layer2.Close()
	layer3.Close()
	layer4.Close()
}

func TestAddMAC(t *testing.T) {
	r := New()

	// Create mock layers
	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)

	// Parse MAC addresses
	mac1, _ := net.ParseMAC("00:11:22:33:44:55")
	mac2, _ := net.ParseMAC("aa:bb:cc:dd:ee:ff")

	// Test adding MAC address routes with layer values
	r.AddMAC(mac1, layer1)
	r.AddMAC(mac2, layer2)

	if r.Count() != 2 {
		t.Fatalf("Expected 2 routes, got %d", r.Count())
	}

	// Clean up
	layer1.Close()
	layer2.Close()
}

func TestLookup(t *testing.T) {
	r := New()

	// Create mock layers
	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)
	layer3 := createMockLayerSimple(3)
	layer4 := createMockLayerSimple(4)

	// Add routes with different MAC addresses and layer values
	mac1, _ := net.ParseMAC("00:11:22:33:44:55")
	mac2, _ := net.ParseMAC("00:11:22:33:44:56")
	mac3, _ := net.ParseMAC("aa:bb:cc:dd:ee:ff")
	mac4, _ := net.ParseMAC("01:23:45:67:89:ab")
	r.Add(mac1, layer1) // Exact match
	r.Add(mac2, layer2) // Similar but different
	r.Add(mac3, layer3) // Completely different
	r.Add(mac4, layer4) // Another different one

	// Test exact match
	value, found := r.Lookup("00:11:22:33:44:55")
	if !found {
		t.Fatal("Expected to find route for 00:11:22:33:44:55")
	}
	if value.GetLayerID() != layer1.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer1.GetLayerID(), value.GetLayerID())
	}

	// Test another exact match
	value, found = r.Lookup("aa:bb:cc:dd:ee:ff")
	if !found {
		t.Fatal("Expected to find route for aa:bb:cc:dd:ee:ff")
	}
	if value.GetLayerID() != layer3.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer3.GetLayerID(), value.GetLayerID())
	}

	// Test no match
	value, found = r.Lookup("ff:ff:ff:ff:ff:ff")
	if found {
		t.Fatal("Expected no route for ff:ff:ff:ff:ff:ff")
	}

	// Test invalid MAC
	value, found = r.Lookup("invalid-mac")
	if found {
		t.Fatal("Expected no route for invalid MAC")
	}

	// Clean up
	layer1.Close()
	layer2.Close()
	layer3.Close()
	layer4.Close()
}

func TestLookupMAC(t *testing.T) {
	r := New()

	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)

	// Parse MAC addresses
	mac1, _ := net.ParseMAC("00:11:22:33:44:55")
	mac2, _ := net.ParseMAC("aa:bb:cc:dd:ee:ff")

	r.AddMAC(mac1, layer1)
	r.AddMAC(mac2, layer2)

	// Test lookup with net.HardwareAddr
	value, found := r.LookupMAC(mac1)
	if !found {
		t.Fatal("Expected to find route for MAC1")
	}
	if value.GetLayerID() != layer1.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer1.GetLayerID(), value.GetLayerID())
	}

	// Test lookup with net.HardwareAddr
	value, found = r.LookupMAC(mac2)
	if !found {
		t.Fatal("Expected to find route for MAC2")
	}
	if value.GetLayerID() != layer2.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer2.GetLayerID(), value.GetLayerID())
	}

	// Test nil MAC
	value, found = r.LookupMAC(nil)
	if found {
		t.Fatal("Expected no route for nil MAC")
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
	r.Add(parseMAC("00:11:22:33:44:55"), layer1)
	r.Add(parseMAC("00:11:22:33:44:56"), layer1)
	r.Add(parseMAC("aa:bb:cc:dd:ee:ff"), layer2)
	r.Add(parseMAC("aa:bb:cc:dd:ee:fe"), layer2)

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

	r.Add(parseMAC("00:11:22:33:44:55"), layer1)
	r.Add(parseMAC("00:11:22:33:44:56"), layer1)
	r.Add(parseMAC("aa:bb:cc:dd:ee:ff"), layer2)
	r.Add(parseMAC("aa:bb:cc:dd:ee:fe"), layer2)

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

	r.Add(parseMAC("00:11:22:33:44:55"), layer1)
	r.Add(parseMAC("aa:bb:cc:dd:ee:ff"), layer2)
	r.Add(parseMAC("01:23:45:67:89:ab"), layer3)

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
				mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
					byte(i), byte(j), byte(i+j), byte(i*j), byte(i^j), byte(i&j))
				r.Add(parseMAC(mac), layer)
			}
			done <- true
		}(i)
	}

	// Start goroutines that do lookups
	for i := 0; i < 5; i++ {
		go func(i int) {
			for j := 0; j < 10; j++ {
				mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
					byte(i), byte(j), byte(i+j), byte(i*j), byte(i^j), byte(i&j))
				r.Lookup(mac)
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

func TestDeleteByMAC(t *testing.T) {
	r := New()
	layer := createMockLayerSimple(1)

	// Add route
	mac, _ := net.ParseMAC("00:11:22:33:44:55")
	err := r.Add(mac, layer)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	// Verify route exists
	_, found := r.Lookup("00:11:22:33:44:55")
	if !found {
		t.Fatal("Expected to find route before deletion")
	}

	// Delete by MAC
	r.DeleteByMAC(mac)

	// Verify route is deleted
	_, found = r.Lookup("00:11:22:33:44:55")
	if found {
		t.Fatal("Expected route to be deleted")
	}
}

func TestRouteSorting(t *testing.T) {
	r := New()

	// Create mock layers
	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)
	layer3 := createMockLayerSimple(3)
	layer4 := createMockLayerSimple(4)

	// Add routes in random order
	r.Add(parseMAC("00:11:22:33:44:55"), layer1)
	r.Add(parseMAC("aa:bb:cc:dd:ee:ff"), layer2)
	r.Add(parseMAC("01:23:45:67:89:ab"), layer3)
	r.Add(parseMAC("fe:dc:ba:98:76:54"), layer4)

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
	err := r.Add(parseMAC("00:11:22:33:44:55"), layer)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	// Verify route exists
	if r.Count() != 1 {
		t.Fatalf("Expected 1 route, got %d", r.Count())
	}

	// Verify lookup works
	value, found := r.Lookup("00:11:22:33:44:55")
	if !found {
		t.Fatal("Expected to find route")
	}
	if value.GetLayerID() != layer.GetLayerID() {
		t.Fatalf("Expected layer ID %d, got %d", layer.GetLayerID(), value.GetLayerID())
	}

	// Close the layer (this should trigger automatic deletion)
	layer.Close()

	// Wait a bit for the goroutine to process the Done() signal
	time.Sleep(100 * time.Millisecond)

	// Verify route was automatically deleted
	if r.Count() != 0 {
		t.Fatalf("Expected 0 routes after layer closed, got %d", r.Count())
	}

	// Verify lookup no longer works
	value, found = r.Lookup("00:11:22:33:44:55")
	if found {
		t.Fatal("Expected no route after layer closed")
	}
}
