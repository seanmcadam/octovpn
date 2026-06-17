package iprouter

import (
	"fmt"
	"math/rand"
	"net"
	"testing"
	"time"

	"octovpn/internal/interfaces"
)

// BenchmarkLookup benchmarks the lookup performance with varying numbers of routes
func BenchmarkLookup(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("Size_%d", size), func(b *testing.B) {
			r := New()

			// Add routes
			for i := 0; i < size; i++ {
				// Generate random IP networks
				ip := net.IPv4(
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
				)
				prefixLen := rand.Intn(32) + 1
				network := &net.IPNet{
					IP:   ip,
					Mask: net.CIDRMask(prefixLen, 32),
				}
				layer := createMockLayerSimple(interfaces.LayerIDType(i))
				r.Add(network, layer)
			}

			// Generate test IPs
			testIPs := make([]string, 100)
			for i := 0; i < 100; i++ {
				ip := net.IPv4(
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
				)
				testIPs[i] = ip.String()
			}

			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					ip := testIPs[rand.Intn(len(testIPs))]
					r.Lookup(ip)
				}
			})

			// Clean up
			routes := r.GetRoutes()
			for _, route := range routes {
				route.Layer.Close()
			}
		})
	}
}

// BenchmarkAdd benchmarks the add performance
func BenchmarkAdd(b *testing.B) {
	r := New()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ip := net.IPv4(
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
		)
		prefixLen := rand.Intn(32) + 1
		network := &net.IPNet{
			IP:   ip,
			Mask: net.CIDRMask(prefixLen, 32),
		}
		layer := createMockLayerSimple(interfaces.LayerIDType(i))
		r.Add(network, layer)
	}

	// Clean up
	routes := r.GetRoutes()
	for _, route := range routes {
		route.Layer.Close()
	}
}

// BenchmarkIPv6Lookup benchmarks IPv6 lookup performance
func BenchmarkIPv6Lookup(b *testing.B) {
	r := New()

	// Add IPv6 routes
	for i := 0; i < 1000; i++ {
		ip := make(net.IP, 16)
		rand.Read(ip)
		prefixLen := rand.Intn(128) + 1
		network := &net.IPNet{
			IP:   ip,
			Mask: net.CIDRMask(prefixLen, 128),
		}
		layer := createMockLayerSimple(interfaces.LayerIDType(i))
		r.Add(network, layer)
	}

	// Generate test IPv6 addresses
	testIPs := make([]string, 100)
	for i := 0; i < 100; i++ {
		ip := make(net.IP, 16)
		rand.Read(ip)
		testIPs[i] = ip.String()
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			ip := testIPs[rand.Intn(len(testIPs))]
			r.Lookup(ip)
		}
	})

	// Clean up
	routes := r.GetRoutes()
	for _, route := range routes {
		route.Layer.Close()
	}
}

// BenchmarkConcurrentLookup benchmarks concurrent lookup performance
func BenchmarkConcurrentLookup(b *testing.B) {
	r := New()

	// Add routes
	for i := 0; i < 1000; i++ {
		ip := net.IPv4(
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
		)
		prefixLen := rand.Intn(32) + 1
		network := &net.IPNet{
			IP:   ip,
			Mask: net.CIDRMask(prefixLen, 32),
		}
		layer := createMockLayerSimple(interfaces.LayerIDType(i))
		r.Add(network, layer)
	}

	// Generate test IPs
	testIPs := make([]string, 1000)
	for i := 0; i < 1000; i++ {
		ip := net.IPv4(
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
		)
		testIPs[i] = ip.String()
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			ip := testIPs[rand.Intn(len(testIPs))]
			r.Lookup(ip)
		}
	})

	// Clean up
	routes := r.GetRoutes()
	for _, route := range routes {
		route.Layer.Close()
	}
}

// BenchmarkSpecificity benchmarks lookup with routes of varying specificity
func BenchmarkSpecificity(b *testing.B) {
	r := New()

	// Create mock layers for different specificity levels
	layer1 := createMockLayerSimple(1)
	layer2 := createMockLayerSimple(2)
	layer3 := createMockLayerSimple(3)
	layer4 := createMockLayerSimple(4)

	// Add routes with different specificity levels
	r.Add(parseNetwork("0.0.0.0/0"), layer1)      // Default route
	r.Add(parseNetwork("192.168.0.0/16"), layer2) // /16
	r.Add(parseNetwork("192.168.1.0/24"), layer3) // /24
	r.Add(parseNetwork("192.168.1.1/32"), layer4) // /32 (most specific)

	// Add more routes to make it more realistic
	for i := 0; i < 100; i++ {
		ip := net.IPv4(
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
		)
		prefixLen := rand.Intn(32) + 1
		network := &net.IPNet{
			IP:   ip,
			Mask: net.CIDRMask(prefixLen, 32),
		}
		layer := createMockLayerSimple(interfaces.LayerIDType(i + 10))
		r.Add(network, layer)
	}

	testIPs := []string{
		"192.168.1.1",   // Should match /32
		"192.168.1.100", // Should match /24
		"192.168.2.1",   // Should match /16
		"8.8.8.8",       // Should match default
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			ip := testIPs[rand.Intn(len(testIPs))]
			r.Lookup(ip)
		}
	})

	// Clean up
	routes := r.GetRoutes()
	for _, route := range routes {
		route.Layer.Close()
	}
}

// BenchmarkMemoryUsage benchmarks memory usage with large numbers of routes
func BenchmarkMemoryUsage(b *testing.B) {
	sizes := []int{1000, 10000, 100000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("Memory_%d", size), func(b *testing.B) {
			r := New()

			// Add routes
			for i := 0; i < size; i++ {
				ip := net.IPv4(
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
				)
				prefixLen := rand.Intn(32) + 1
				network := &net.IPNet{
					IP:   ip,
					Mask: net.CIDRMask(prefixLen, 32),
				}
				layer := createMockLayerSimple(interfaces.LayerIDType(i))
				r.Add(network, layer)
			}

			// Perform some lookups to ensure the trie is fully built
			for i := 0; i < 100; i++ {
				ip := net.IPv4(
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
				)
				r.Lookup(ip.String())
			}

			b.ReportMetric(float64(r.Count()), "routes")

			// Clean up
			routes := r.GetRoutes()
			for _, route := range routes {
				route.Layer.Close()
			}
		})
	}
}

// BenchmarkDelete benchmarks delete performance
func BenchmarkDelete(b *testing.B) {
	r := New()

	// Pre-populate with routes
	layers := make([]interfaces.LayerInterface, 1000)
	for i := 0; i < 1000; i++ {
		ip := net.IPv4(
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
		)
		prefixLen := rand.Intn(32) + 1
		network := &net.IPNet{
			IP:   ip,
			Mask: net.CIDRMask(prefixLen, 32),
		}
		layer := createMockLayerSimple(interfaces.LayerIDType(i))
		layers[i] = layer
		r.Add(network, layer)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		layer := layers[rand.Intn(len(layers))]
		r.Delete(layer)
	}

	// Clean up remaining layers
	routes := r.GetRoutes()
	for _, route := range routes {
		route.Layer.Close()
	}
	for _, layer := range layers {
		layer.Close()
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
