package ethrouter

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
				// Generate random MAC addresses
				mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)))
				layer := createMockLayerSimple(interfaces.LayerIDType(i))
				r.Add(parseMAC(mac), layer)
			}

			// Generate test MACs
			testMACs := make([]string, 100)
			for i := 0; i < 100; i++ {
				mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)))
				testMACs[i] = mac
			}

			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					mac := testMACs[rand.Intn(len(testMACs))]
					r.Lookup(mac)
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
		mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)))
		layer := createMockLayerSimple(interfaces.LayerIDType(i))
		r.Add(parseMAC(mac), layer)
	}

	// Clean up
	routes := r.GetRoutes()
	for _, route := range routes {
		route.Layer.Close()
	}
}

// BenchmarkAddMAC benchmarks the AddMAC performance
func BenchmarkAddMAC(b *testing.B) {
	r := New()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mac := make(net.HardwareAddr, 6)
		rand.Read(mac)
		layer := createMockLayerSimple(interfaces.LayerIDType(i))
		r.AddMAC(mac, layer)
	}

	// Clean up
	routes := r.GetRoutes()
	for _, route := range routes {
		route.Layer.Close()
	}
}

// BenchmarkLookupMAC benchmarks the LookupMAC performance
func BenchmarkLookupMAC(b *testing.B) {
	r := New()

	// Add routes
	for i := 0; i < 1000; i++ {
		mac := make(net.HardwareAddr, 6)
		rand.Read(mac)
		layer := createMockLayerSimple(interfaces.LayerIDType(i))
		r.AddMAC(mac, layer)
	}

	// Generate test MAC addresses
	testMACs := make([]net.HardwareAddr, 100)
	for i := 0; i < 100; i++ {
		mac := make(net.HardwareAddr, 6)
		rand.Read(mac)
		testMACs[i] = mac
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			mac := testMACs[rand.Intn(len(testMACs))]
			r.LookupMAC(mac)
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
		mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)))
		layer := createMockLayerSimple(interfaces.LayerIDType(i))
		r.Add(parseMAC(mac), layer)
	}

	// Generate test MACs
	testMACs := make([]string, 1000)
	for i := 0; i < 1000; i++ {
		mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)))
		testMACs[i] = mac
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			mac := testMACs[rand.Intn(len(testMACs))]
			r.Lookup(mac)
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
				mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)))
				layer := createMockLayerSimple(interfaces.LayerIDType(i))
				r.Add(parseMAC(mac), layer)
			}

			// Perform some lookups to ensure the trie is fully built
			for i := 0; i < 100; i++ {
				mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)),
					byte(rand.Intn(256)))
				r.Lookup(mac)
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
		mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)),
			byte(rand.Intn(256)))
		layer := createMockLayerSimple(interfaces.LayerIDType(i))
		layers[i] = layer
		r.Add(parseMAC(mac), layer)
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
