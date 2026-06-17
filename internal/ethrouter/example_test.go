package ethrouter

import (
	"fmt"
	"net"
)

func ExampleEthrouter() {
	// Create a new router
	r := New()

	// Create mock layers for different routes
	switch1 := createMockLayer(1, "Switch1")
	switch2 := createMockLayer(2, "Switch2")
	switch3 := createMockLayer(3, "Switch3")
	switch4 := createMockLayer(4, "Switch4")
	switch5 := createMockLayer(5, "Switch5")
	switch6 := createMockLayer(6, "Switch6")

	// Add some routes
	r.Add(parseMAC("00:11:22:33:44:55"), switch1) // Device 1
	r.Add(parseMAC("aa:bb:cc:dd:ee:ff"), switch2) // Device 2
	r.Add(parseMAC("01:23:45:67:89:ab"), switch3) // Device 3
	r.Add(parseMAC("fe:dc:ba:98:76:54"), switch4) // Device 4
	r.Add(parseMAC("12:34:56:78:9a:bc"), switch5) // Device 5
	r.Add(parseMAC("98:76:54:32:10:fe"), switch6) // Device 6

	// Lookup routes for different MAC addresses
	macs := []string{
		"00:11:22:33:44:55", // Should match switch1
		"aa:bb:cc:dd:ee:ff", // Should match switch2
		"01:23:45:67:89:ab", // Should match switch3
		"fe:dc:ba:98:76:54", // Should match switch4
		"12:34:56:78:9a:bc", // Should match switch5
		"98:76:54:32:10:fe", // Should match switch6
	}

	for _, mac := range macs {
		layer, found := r.Lookup(mac)
		if found {
			fmt.Printf("MAC %s -> Route layer %s (ID: %d)\n", mac, layer, layer.GetLayerID())
		} else {
			fmt.Printf("MAC %s -> No route found\n", mac)
		}
	}

	// Get all routes for a specific layer
	routes := r.GetRoutesByLayer(switch3)
	fmt.Printf("Routes with layer Switch3: %d routes\n", len(routes))

	// Delete all routes with switch2
	r.Delete(switch2)
	fmt.Printf("Total routes after deleting Switch2: %d\n", r.Count())

	// Clean up
	switch1.Close()
	switch2.Close()
	switch3.Close()
	switch4.Close()
	switch5.Close()
	switch6.Close()

	// Output:
	// MAC 00:11:22:33:44:55 -> Route layer Switch1 (ID: 1)
	// MAC aa:bb:cc:dd:ee:ff -> Route layer Switch2 (ID: 2)
	// MAC 01:23:45:67:89:ab -> Route layer Switch3 (ID: 3)
	// MAC fe:dc:ba:98:76:54 -> Route layer Switch4 (ID: 4)
	// MAC 12:34:56:78:9a:bc -> Route layer Switch5 (ID: 5)
	// MAC 98:76:54:32:10:fe -> Route layer Switch6 (ID: 6)
	// Routes with layer Switch3: 1 routes
	// Total routes after deleting Switch2: 5
}

func ExampleEthrouter_MAC() {
	// Create a new router
	r := New()

	// Create mock layers for different switches
	switch1 := createMockLayer(1, "Core-Switch")
	switch2 := createMockLayer(2, "Access-Switch1")
	switch3 := createMockLayer(3, "Access-Switch2")
	switch4 := createMockLayer(4, "Access-Switch3")
	switch5 := createMockLayer(5, "Access-Switch4")

	// Parse MAC addresses
	mac1, _ := net.ParseMAC("00:11:22:33:44:55")
	mac2, _ := net.ParseMAC("aa:bb:cc:dd:ee:ff")
	mac3, _ := net.ParseMAC("01:23:45:67:89:ab")
	mac4, _ := net.ParseMAC("fe:dc:ba:98:76:54")
	mac5, _ := net.ParseMAC("12:34:56:78:9a:bc")

	// Add routes using net.HardwareAddr
	r.AddMAC(mac1, switch1)
	r.AddMAC(mac2, switch2)
	r.AddMAC(mac3, switch3)
	r.AddMAC(mac4, switch4)
	r.AddMAC(mac5, switch5)

	// Test MAC lookups
	layer, found := r.LookupMAC(mac1)
	if found {
		fmt.Printf("MAC %s -> Route layer %s (ID: %d)\n", mac1.String(), layer, layer.GetLayerID())
	}

	layer, found = r.LookupMAC(mac3)
	if found {
		fmt.Printf("MAC %s -> Route layer %s (ID: %d)\n", mac3.String(), layer, layer.GetLayerID())
	}

	// Clean up
	switch1.Close()
	switch2.Close()
	switch3.Close()
	switch4.Close()
	switch5.Close()

	// Output:
	// MAC 00:11:22:33:44:55 -> Route layer Core-Switch (ID: 1)
	// MAC 01:23:45:67:89:ab -> Route layer Access-Switch2 (ID: 3)
}
