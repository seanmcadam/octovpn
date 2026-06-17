package iprouter

import (
	"fmt"
	"net"
)

func ExampleIprouter() {
	// Create a new router
	r := New()

	// Create mock layers for different routes
	gateway1 := createMockLayer(1, "Gateway1")
	gateway2 := createMockLayer(2, "Gateway2")
	gateway3 := createMockLayer(3, "Gateway3")
	gateway4 := createMockLayer(4, "Gateway4")
	gateway5 := createMockLayer(5, "Gateway5")
	gateway6 := createMockLayer(6, "Gateway6")

	// Add some routes
	r.Add(parseNetwork("0.0.0.0/0"), gateway1)       // Default route
	r.Add(parseNetwork("192.168.0.0/16"), gateway2)  // Private network
	r.Add(parseNetwork("192.168.1.0/24"), gateway3)  // More specific private network
	r.Add(parseNetwork("192.168.1.1/32"), gateway4)  // Specific host
	r.Add(parseNetwork("2001:db8::/32"), gateway5)   // IPv6 network
	r.Add(parseNetwork("2001:db8:1::/48"), gateway6) // More specific IPv6 network

	// Lookup routes for different IPs
	ips := []string{
		"192.168.1.1",   // Should match /32 route
		"192.168.1.100", // Should match /24 route
		"192.168.2.1",   // Should match /16 route
		"8.8.8.8",       // Should match default route
		"2001:db8:1::1", // Should match IPv6 /48 route
		"2001:db8:2::1", // Should match IPv6 /32 route
	}

	for _, ip := range ips {
		layer, found := r.Lookup(ip)
		if found {
			fmt.Printf("IP %s -> Route layer %s (ID: %d)\n", ip, layer, layer.GetLayerID())
		} else {
			fmt.Printf("IP %s -> No route found\n", ip)
		}
	}

	// Get all routes for a specific layer
	routes := r.GetRoutesByLayer(gateway3)
	fmt.Printf("Routes with layer Gateway3: %d routes\n", len(routes))

	// Delete all routes with gateway2
	r.Delete(gateway2)
	fmt.Printf("Total routes after deleting Gateway2: %d\n", r.Count())

	// Clean up
	gateway1.Close()
	gateway2.Close()
	gateway3.Close()
	gateway4.Close()
	gateway5.Close()
	gateway6.Close()

	// Output:
	// IP 192.168.1.1 -> Route layer Gateway4 (ID: 4)
	// IP 192.168.1.100 -> Route layer Gateway3 (ID: 3)
	// IP 192.168.2.1 -> Route layer Gateway2 (ID: 2)
	// IP 8.8.8.8 -> Route layer Gateway1 (ID: 1)
	// IP 2001:db8:1::1 -> Route layer Gateway6 (ID: 6)
	// IP 2001:db8:2::1 -> Route layer Gateway5 (ID: 5)
	// Routes with layer Gateway3: 1 routes
	// Total routes after deleting Gateway2: 5
}

func ExampleIprouter_IPv6() {
	// Create a new router
	r := New()

	// Create mock layers for IPv6 routes
	gateway1 := createMockLayer(1, "IPv6-Gateway1")
	gateway2 := createMockLayer(2, "IPv6-Gateway2")
	gateway3 := createMockLayer(3, "IPv6-Gateway3")
	gateway4 := createMockLayer(4, "IPv6-Gateway4")
	gateway5 := createMockLayer(5, "IPv6-Gateway5")

	// Add IPv6 routes
	r.Add(parseNetwork("::/0"), gateway1)                // Default IPv6 route
	r.Add(parseNetwork("2001:db8::/32"), gateway2)       // Documentation network
	r.Add(parseNetwork("2001:db8:1::/48"), gateway3)     // More specific
	r.Add(parseNetwork("2001:db8:1:1::/64"), gateway4)   // Even more specific
	r.Add(parseNetwork("2001:db8:1:1:1::/80"), gateway5) // Most specific

	// Test IPv6 lookups
	ipv6 := net.ParseIP("2001:db8:1:1:1::1")
	layer, found := r.LookupIP(ipv6)
	if found {
		fmt.Printf("IPv6 %s -> Route layer %s (ID: %d)\n", ipv6.String(), layer, layer.GetLayerID())
	}

	// Clean up
	gateway1.Close()
	gateway2.Close()
	gateway3.Close()
	gateway4.Close()
	gateway5.Close()

	// Output:
	// IPv6 2001:db8:1:1:1::1 -> Route layer IPv6-Gateway5 (ID: 5)
}
