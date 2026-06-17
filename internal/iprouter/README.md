# IP Router Module

The IP router module provides a high-performance IP routing table that supports both IPv4 and IPv6 addresses with CIDR notation. It uses a trie-based data structure for optimal lookup performance and integrates with the layer system for automatic route management.

## Features

- **Dual Protocol Support**: Handles both IPv4 and IPv6 addresses
- **CIDR Notation**: Supports network ranges using CIDR notation (e.g., `192.168.1.0/24`)
- **Most Specific Match**: Returns the most specific route for any given IP address
- **Layer Integration**: Routes store `interfaces.LayerInterface` values for integration with the layer system
- **Automatic Cleanup**: Routes are automatically removed when their associated layer terminates
- **Thread-Safe**: All operations are protected by read-write mutexes
- **High Performance**: O(prefix_length) lookup time using trie-based storage
- **Memory Efficient**: No memory allocations during lookups
- **Scalable**: Performance remains consistent regardless of the number of routes

## API

### New()
Creates and initializes a new router instance.

```go
r := iprouter.New()
```

### Add(network string, layer interfaces.LayerInterface) error
Adds a new route entry for the given network and layer. The layer will be monitored for context termination and automatically removed when Done() closes.

```go
// Add a route with a layer
err := r.Add("192.168.1.0/24", myLayer)
err := r.Add("2001:db8::/32", myLayer)
```

### Delete(layer interfaces.LayerInterface)
Removes all route entries with the specified layer.

```go
r.Delete(myLayer) // Removes all routes with this layer
```

### DeleteByNetwork(cidr *net.IPNet)
Removes the route entry that exactly matches the given CIDR network.

```go
r.DeleteByNetwork(parseNetwork("192.168.1.0/24"))
```

### DeleteByIP(ip net.IP)
Removes all routes for layers that have a route containing the given IP address.

```go
ip := net.ParseIP("192.168.1.1")
r.DeleteByIP(ip)
```

### Lookup(ip string) (interfaces.LayerInterface, bool)
Finds the most specific route for the given IP address string.

```go
layer, found := r.Lookup("192.168.1.100")
if found {
    fmt.Printf("Route layer: %v\n", layer)
}
```

### LookupIP(ip net.IP) (interfaces.LayerInterface, bool)
Finds the most specific route for the given net.IP.

```go
ip := net.ParseIP("192.168.1.100")
layer, found := r.LookupIP(ip)
```

### Additional Methods

- `GetRoutes() []RouteEntry` - Returns a copy of all route entries
- `GetRoutesByLayer(layer interfaces.LayerInterface) []RouteEntry` - Returns all routes for a specific layer
- `Count() int` - Returns the total number of route entries
- `Clear()` - Removes all route entries

## Example Usage

### Basic IP Routing

```go
package main

import (
    "fmt"
    "net"
    "octovpn/internal/iprouter"
    "octovpn/internal/interfaces"
    "octovpn/internal/layers"
)

func main() {
    // Create a new router
    r := iprouter.New()

    // Create mock layers for different routes
    gateway1 := createMockLayer(1, "Gateway1")
    gateway2 := createMockLayer(2, "Gateway2")
    gateway3 := createMockLayer(3, "Gateway3")
    gateway4 := createMockLayer(4, "Gateway4")

    // Add routes with different specificity and layer values
    r.Add("0.0.0.0/0", gateway1)           // Default route
    r.Add("192.168.0.0/16", gateway2)      // Private network
    r.Add("192.168.1.0/24", gateway3)      // More specific
    r.Add("192.168.1.1/32", gateway4)      // Specific host

    // Lookup routes
    layer, found := r.Lookup("192.168.1.1")
    if found {
        fmt.Printf("192.168.1.1 -> Layer %s (ID: %d)\n", layer, layer.GetLayerID())
    }

    layer, found = r.Lookup("192.168.1.100")
    if found {
        fmt.Printf("192.168.1.100 -> Layer %s (ID: %d)\n", layer, layer.GetLayerID())
    }

    layer, found = r.Lookup("8.8.8.8")
    if found {
        fmt.Printf("8.8.8.8 -> Layer %s (ID: %d)\n", layer, layer.GetLayerID())
    }

    // Delete route by IP address
    ip := net.ParseIP("192.168.1.1")
    r.DeleteByIP(ip)
    fmt.Println("Deleted routes for 192.168.1.1")
    
    // Verify deletion
    _, found = r.Lookup("192.168.1.1")
    if !found {
        fmt.Println("Route successfully deleted")
    }

    // Clean up
    gateway1.Close()
    gateway2.Close()
    gateway3.Close()
    gateway4.Close()
}

func createMockLayer(id interfaces.LayerIDType, name string) interfaces.LayerInterface {
    parentChan := make(chan interfaces.MsgInterface)
    layer := layers.NewLayer(func() chan<- interfaces.MsgInterface { return parentChan }, interfaces.LayerLevelTest)
    
    return &mockLayer{
        LayerStruct: layer,
        id:          id,
        name:        name,
    }
}

type mockLayer struct {
    layers.LayerStruct
    id   interfaces.LayerIDType
    name string
}

func (m *mockLayer) GetLayerID() interfaces.LayerIDType { return m.id }
func (m *mockLayer) Done() <-chan struct{} { return m.Ctx().Done() }
func (m *mockLayer) String() string { return m.name }
```

### IPv6 Support

The router fully supports IPv6 addresses:

```go
r := iprouter.New()

// Create IPv6 layers
gateway1 := createMockLayer(1, "IPv6-Gateway1")
gateway2 := createMockLayer(2, "IPv6-Gateway2")
gateway3 := createMockLayer(3, "IPv6-Gateway3")

// Add IPv6 routes
r.Add("::/0", gateway1)                    // Default IPv6 route
r.Add("2001:db8::/32", gateway2)           // Documentation network
r.Add("2001:db8:1::/48", gateway3)         // More specific

// Lookup IPv6 addresses
layer, found := r.Lookup("2001:db8:1::1")
if found {
    fmt.Printf("IPv6 route layer: %v\n", layer)
}
```

## Automatic Route Cleanup

One of the key features of this router is automatic cleanup when layers terminate:

```go
r := iprouter.New()

// Add a route
layer := createMockLayer(1, "MyLayer")
r.Add("192.168.1.0/24", layer)

// Verify route exists
fmt.Printf("Routes before close: %d\n", r.Count()) // Output: 1

// Close the layer
layer.Close()

// Wait a moment for cleanup
time.Sleep(100 * time.Millisecond)

// Route is automatically removed
fmt.Printf("Routes after close: %d\n", r.Count()) // Output: 0
```

## Layer Integration Benefits

The router's integration with the layer system provides several advantages:

### Supported Layer Types

- Any type implementing `interfaces.LayerInterface`
- Automatic monitoring of layer lifecycle
- Context-aware route management

### Integration Advantages

- **Automatic Cleanup**: Routes are removed when layers terminate
- **Context Awareness**: Routes are tied to layer contexts
- **Lifecycle Management**: No manual route cleanup required
- **Thread Safety**: Integrated with layer system's concurrency model

### Use Cases

```go
// Route management for different layer types
r := iprouter.New()

// Add routes for different layer types
r.Add("192.168.1.0/24", tcpClientLayer)
r.Add("10.0.0.0/8", udpClientLayer)
r.Add("172.16.0.0/12", tunLayer)

// Routes are automatically cleaned up when layers close
tcpClientLayer.Close() // Removes associated routes
```

## Performance

The router uses a trie-based data structure that provides excellent performance characteristics:

- **Lookup Time**: O(prefix_length) - typically 32 bits for IPv4, 128 bits for IPv6
- **Memory Usage**: No allocations during lookups (0 B/op)
- **Scalability**: Performance remains consistent regardless of the number of routes
- **Concurrent Access**: Optimized for high-concurrency scenarios

### Benchmark Results

```
BenchmarkLookup/Size_10-8         1450857    818.7 ns/op    0 B/op    0 allocs/op
BenchmarkLookup/Size_100-8        1411020    852.2 ns/op    0 B/op    0 allocs/op
BenchmarkLookup/Size_1000-8       1344656    879.9 ns/op    0 B/op    0 allocs/op
BenchmarkLookup/Size_10000-8      1301106    929.4 ns/op    0 B/op    0 allocs/op
```

The consistent performance across different route table sizes demonstrates the O(log n) complexity of the trie-based implementation.

## Thread Safety

All operations are thread-safe and can be called concurrently from multiple goroutines. The router uses read-write mutexes to ensure data consistency while allowing multiple concurrent reads.

## Route Entry Structure

```go
type RouteEntry struct {
    Network *net.IPNet
    Layer   interfaces.LayerInterface
}
```

Each route entry contains:
- **Network**: The IP network (CIDR notation)
- **Layer**: The associated layer interface