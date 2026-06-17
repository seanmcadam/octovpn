# Ethernet Router Module

The ethernet router module provides a high-performance Ethernet routing table that uses MAC addresses for routing decisions. It uses a trie-based data structure for optimal lookup performance and integrates with the layer system for automatic route management.

## Features

- **MAC Address Routing**: Routes based on Ethernet MAC addresses
- **Exact Match**: Returns the exact layer for a given MAC address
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
r := ethrouter.New()
```

### Add(mac net.HardwareAddr, layer interfaces.LayerInterface) error
Adds a new route entry for the given MAC address and layer. The layer will be monitored for context termination and automatically removed when Done() closes.

```go
// Add a route with a layer
mac, _ := net.ParseMAC("00:11:22:33:44:55")
err := r.Add(mac, myLayer)
```

### AddMAC(mac net.HardwareAddr, layer interfaces.LayerInterface)
Adds a new route entry for the given net.HardwareAddr and layer.

```go
mac, _ := net.ParseMAC("00:11:22:33:44:55")
r.AddMAC(mac, myLayer)
```

### Delete(layer interfaces.LayerInterface)
Removes all route entries with the specified layer.

```go
r.Delete(myLayer) // Removes all routes with this layer
```

### DeleteByMAC(mac net.HardwareAddr)
Removes all route entries that match the specified MAC address and closes the associated monitorLayer.

```go
mac, _ := net.ParseMAC("00:11:22:33:44:55")
r.DeleteByMAC(mac) // Removes all routes with this MAC address
```

### Lookup(mac string) (interfaces.LayerInterface, bool)
Finds the route for the given MAC address string.

```go
layer, found := r.Lookup("00:11:22:33:44:55")
if found {
    fmt.Printf("Route layer: %v\n", layer)
}
```

### LookupMAC(mac net.HardwareAddr) (interfaces.LayerInterface, bool)
Finds the route for the given net.HardwareAddr.

```go
mac, _ := net.ParseMAC("00:11:22:33:44:55")
layer, found := r.LookupMAC(mac)
```

### Additional Methods

- `GetRoutes() []RouteEntry` - Returns a copy of all route entries
- `GetRoutesByLayer(layer interfaces.LayerInterface) []RouteEntry` - Returns all routes for a specific layer
- `Count() int` - Returns the total number of route entries
- `Clear()` - Removes all route entries

## Example Usage

### Basic Ethernet Routing

```go
package main

import (
    "fmt"
    "net"
    "octovpn/internal/ethrouter"
    "octovpn/internal/interfaces"
    "octovpn/internal/layers"
)

func main() {
    // Create a new router
    r := ethrouter.New()

    // Create mock layers for different switches
    switch1 := createMockLayer(1, "Core-Switch")
    switch2 := createMockLayer(2, "Access-Switch1")
    switch3 := createMockLayer(3, "Access-Switch2")
    switch4 := createMockLayer(4, "Access-Switch3")

    // Add routes with different MAC addresses and layer values
    mac1, _ := net.ParseMAC("00:11:22:33:44:55")
    mac2, _ := net.ParseMAC("aa:bb:cc:dd:ee:ff")
    mac3, _ := net.ParseMAC("01:23:45:67:89:ab")
    mac4, _ := net.ParseMAC("fe:dc:ba:98:76:54")
    r.Add(mac1, switch1) // Core switch
    r.Add(mac2, switch2) // Access switch 1
    r.Add(mac3, switch3) // Access switch 2
    r.Add(mac4, switch4) // Access switch 3

    // Lookup routes
    layer, found := r.Lookup("00:11:22:33:44:55")
    if found {
        fmt.Printf("00:11:22:33:44:55 -> Layer %s (ID: %d)\n", layer, layer.GetLayerID())
    }

    layer, found = r.Lookup("aa:bb:cc:dd:ee:ff")
    if found {
        fmt.Printf("aa:bb:cc:dd:ee:ff -> Layer %s (ID: %d)\n", layer, layer.GetLayerID())
    }

    layer, found = r.Lookup("01:23:45:67:89:ab")
    if found {
        fmt.Printf("01:23:45:67:89:ab -> Layer %s (ID: %d)\n", layer, layer.GetLayerID())
    }

    // Delete route by MAC address
    r.DeleteByMAC(mac1)
    fmt.Println("Deleted route for 00:11:22:33:44:55")
    
    // Verify deletion
    _, found = r.Lookup("00:11:22:33:44:55")
    if !found {
        fmt.Println("Route successfully deleted")
    }

    // Clean up
    switch1.Close()
    switch2.Close()
    switch3.Close()
    switch4.Close()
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
func (m *mockLayer) IsUp() bool { return m.LayerStruct.Up }
func (m *mockLayer) String() string { return m.name }
```

### Using net.HardwareAddr

The router also supports direct net.HardwareAddr usage:

```go
r := ethrouter.New()

// Create layers
switch1 := createMockLayer(1, "Switch1")
switch2 := createMockLayer(2, "Switch2")

// Parse MAC addresses
    mac1, _ := net.ParseMAC("00:11:22:33:44:55")
    mac2, _ := net.ParseMAC("aa:bb:cc:dd:ee:ff")
    
// Add routes using net.HardwareAddr
r.AddMAC(mac1, switch1)
r.AddMAC(mac2, switch2)

// Lookup using net.HardwareAddr
layer, found := r.LookupMAC(mac1)
    if found {
    fmt.Printf("MAC route layer: %v\n", layer)
}
```

## Automatic Route Cleanup

One of the key features of this router is automatic cleanup when layers terminate:

```go
r := ethrouter.New()

// Add a route
layer := createMockLayer(1, "MyLayer")
r.Add("00:11:22:33:44:55", layer)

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
r := ethrouter.New()

// Add routes for different layer types
r.Add("00:11:22:33:44:55", tapLayer)
r.Add("aa:bb:cc:dd:ee:ff", bridgeLayer)
r.Add("01:23:45:67:89:ab", switchLayer)

// Routes are automatically cleaned up when layers close
tapLayer.Close() // Removes associated routes
```

## Performance

The router uses a trie-based data structure that provides excellent performance characteristics:

- **Lookup Time**: O(prefix_length) - typically 48 bits for MAC addresses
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
    MAC   net.HardwareAddr
    Layer interfaces.LayerInterface
}
```

Each route entry contains:
- **MAC**: The MAC address (net.HardwareAddr)
- **Layer**: The associated layer interface

## Use Cases

### Layer 2 Switching
- Route Ethernet frames based on destination MAC addresses
- Integrate with TAP/TUN interfaces for virtual networking
- Bridge between different network segments

### Network Monitoring
- Track device connectivity through MAC address learning
- Monitor layer lifecycle for network health
- Automatic cleanup when devices disconnect

### Virtual Networking
- Route between virtual network interfaces
- Manage MAC address tables for virtual switches
- Integrate with container networking solutions