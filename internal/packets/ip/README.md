# IP Packet Module

The IP packet module provides a simple interface for working with raw IP packets read directly from TUN interfaces. It supports both IPv4 and IPv6 packets and provides methods to extract key information from the packet headers.

## Features

- **IPv4 and IPv6 Support**: Handles both IP versions
- **Raw Packet Access**: Direct access to the `[]uint8` data from TUN interface
- **Source/Destination IPs**: Extract source and destination addresses
- **Protocol Information**: Get the protocol/next header value
- **Header Analysis**: Parse header lengths and total packet lengths
- **Payload Access**: Extract payload data after the IP header
- **Validation**: Basic validation of packet structure

## API

### New(data []uint8) (*Packet, error)
Creates a new IP packet from raw data read from a TUN interface.

```go
packet, err := ip.New(rawData)
if err != nil {
    log.Fatal(err)
}
```

### Packet Methods

#### Bytes() []uint8
Returns the raw `[]uint8` data of the IP packet.

```go
rawData := packet.Bytes()
```

#### Src() (net.IP, error)
Returns the source IP address from the packet.

```go
srcIP, err := packet.Src()
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Source: %s\n", srcIP)
```

#### Dest() (net.IP, error)
Returns the destination IP address from the packet.

```go
destIP, err := packet.Dest()
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Destination: %s\n", destIP)
```

#### Additional Methods

- `Version() uint8` - Returns the IP version (4 or 6)
- `Protocol() (uint8, error)` - Returns the protocol number
- `HeaderLength() (int, error)` - Returns the IP header length in bytes
- `TotalLength() (int, error)` - Returns the total packet length
- `Payload() ([]uint8, error)` - Returns the payload data
- `IsIPv4() bool` - Returns true if this is an IPv4 packet
- `IsIPv6() bool` - Returns true if this is an IPv6 packet
- `String() string` - Returns a string representation of the packet

## Example Usage

### Basic Packet Analysis

```go
package main

import (
    "fmt"
    "log"
    "octovpn/internal/packets/ip"
)

func main() {
    // Raw packet data from TUN interface
    rawData := []uint8{
        0x45, 0x00, 0x00, 0x3c, // IPv4 header
        0x1c, 0x46, 0x40, 0x00,
        0x40, 0x01, 0x00, 0x00,
        0xc0, 0xa8, 0x01, 0x01, // Source: 192.168.1.1
        0xc0, 0xa8, 0x01, 0x02, // Destination: 192.168.1.2
        // ... payload data
    }

    // Create packet
    packet, err := ip.New(rawData)
    if err != nil {
        log.Fatal(err)
    }

    // Get source and destination
    src, err := packet.Src()
    if err != nil {
        log.Fatal(err)
    }

    dest, err := packet.Dest()
    if err != nil {
        log.Fatal(err)
    }

    // Get protocol
    protocol, err := packet.Protocol()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Packet: %s -> %s (protocol: %d)\n", src, dest, protocol)
    fmt.Printf("Version: IPv%d\n", packet.Version())
    fmt.Printf("Total length: %d bytes\n", len(packet.Bytes()))
}
```

### Processing Packets from TUN Interface

```go
package main

import (
    "fmt"
    "log"
    "octovpn/internal/packets/ip"
)

func processPacket(rawData []uint8) {
    packet, err := ip.New(rawData)
    if err != nil {
        log.Printf("Invalid packet: %v", err)
        return
    }

    src, _ := packet.Src()
    dest, _ := packet.Dest()
    protocol, _ := packet.Protocol()

    switch protocol {
    case 1: // ICMP
        fmt.Printf("ICMP packet: %s -> %s\n", src, dest)
    case 6: // TCP
        fmt.Printf("TCP packet: %s -> %s\n", src, dest)
    case 17: // UDP
        fmt.Printf("UDP packet: %s -> %s\n", src, dest)
    case 58: // ICMPv6
        fmt.Printf("ICMPv6 packet: %s -> %s\n", src, dest)
    default:
        fmt.Printf("Unknown protocol %d: %s -> %s\n", protocol, src, dest)
    }
}
```

### IPv6 Packet Handling

```go
package main

import (
    "fmt"
    "log"
    "octovpn/internal/packets/ip"
)

func handleIPv6Packet(rawData []uint8) {
    packet, err := ip.New(rawData)
    if err != nil {
        log.Fatal(err)
    }

    if !packet.IsIPv6() {
        fmt.Println("Not an IPv6 packet")
        return
    }

    src, _ := packet.Src()
    dest, _ := packet.Dest()
    nextHeader, _ := packet.Protocol()

    fmt.Printf("IPv6 packet: %s -> %s (next header: %d)\n", src, dest, nextHeader)

    // Get payload
    payload, err := packet.Payload()
    if err != nil {
        log.Printf("Error getting payload: %v", err)
        return
    }

    fmt.Printf("Payload length: %d bytes\n", len(payload))
}
```

## Packet Structure

### IPv4 Header (20+ bytes)
```
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|Version|  IHL  |Type of Service|          Total Length         |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|         Identification        |Flags|      Fragment Offset    |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|  Time to Live |    Protocol   |         Header Checksum       |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                       Source Address                          |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                    Destination Address                        |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

### IPv6 Header (40 bytes)
```
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|Version| Traffic Class |           Flow Label                  |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|         Payload Length        |  Next Header  |   Hop Limit   |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                                                               |
+                         Source Address                        +
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                                                               |
+                      Destination Address                      +
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

## Error Handling

The module provides comprehensive error handling for various edge cases:

- **Empty packets**: Returns error for zero-length data
- **Invalid versions**: Rejects unsupported IP versions
- **Short packets**: Validates minimum header lengths
- **Malformed headers**: Checks header length fields

## Performance

The module is designed for high-performance packet processing:

- **No allocations**: Methods return slices that reference the original data
- **Minimal validation**: Only essential checks are performed
- **Direct access**: Raw data access without copying
- **Efficient parsing**: Bit operations for header field extraction

## Thread Safety

The `Packet` struct is not thread-safe. If you need to access a packet from multiple goroutines, you should either:

1. Use synchronization primitives (mutex, etc.)
2. Create separate `Packet` instances for each goroutine
3. Copy the underlying data if needed

## Integration with TUN Interfaces

This module is designed to work seamlessly with TUN interface data:

```go
// Read from TUN interface
buffer := make([]uint8, 1500) // Standard MTU
n, err := tunFile.Read(buffer)
if err != nil {
    log.Fatal(err)
}

// Create packet from raw data
packet, err := ip.New(buffer[:n])
if err != nil {
    log.Printf("Invalid packet: %v", err)
    continue
}

// Process packet
src, _ := packet.Src()
dest, _ := packet.Dest()
fmt.Printf("Packet: %s -> %s\n", src, dest)
```

## IP Routing Functionality

The IP module also includes routing capabilities for managing IP routes with layer associations:

### Router API

#### NewRouter() *Router
Creates a new IP router instance.

```go
router := ip.NewRouter()
```

#### Add(network string, layer interfaces.LayerInterface) error
Adds a new route entry for the given IP network and layer.

```go
layer := createMyLayer()
err := router.Add("192.168.1.0/24", layer)
if err != nil {
    log.Fatal(err)
}
```

#### Lookup(ip string) (interfaces.LayerInterface, bool)
Finds the most specific route for the given IP address.

```go
layer, found := router.Lookup("192.168.1.100")
if found {
    fmt.Printf("Route found for layer: %s\n", layer.String())
}
```

#### LookupIP(ip net.IP) (interfaces.LayerInterface, bool)
Finds the most specific route for the given net.IP.

```go
ip := net.ParseIP("192.168.1.100")
layer, found := router.LookupIP(ip)
if found {
    fmt.Printf("Route found for layer: %s\n", layer.String())
}
```

#### DeleteByIP(ip net.IP)
Removes all route entries that match the specified IP address and closes the associated monitorLayer.

```go
ip := net.ParseIP("192.168.1.100")
router.DeleteByIP(ip)
```

#### DeleteByLayer(layer interfaces.LayerInterface)
Removes all route entries with the specified layer.

```go
router.DeleteByLayer(layer)
```

### Routing Example

```go
package main

import (
    "fmt"
    "log"
    "net"
    "octovpn/internal/packets/ip"
    "octovpn/internal/interfaces"
)

func main() {
    // Create router
    router := ip.NewRouter()
    
    // Create layers
    layer1 := createLayer("layer1")
    layer2 := createLayer("layer2")
    
    // Add routes
    err := router.Add("192.168.1.0/24", layer1)
    if err != nil {
        log.Fatal(err)
    }
    
    err = router.Add("10.0.0.0/8", layer2)
    if err != nil {
        log.Fatal(err)
    }
    
    // Lookup routes
    layer, found := router.Lookup("192.168.1.100")
    if found {
        fmt.Printf("192.168.1.100 routes to: %s\n", layer.String())
    }
    
    layer, found = router.Lookup("10.0.0.1")
    if found {
        fmt.Printf("10.0.0.1 routes to: %s\n", layer.String())
    }
    
    // Delete route by IP
    ip := net.ParseIP("192.168.1.100")
    router.DeleteByIP(ip)
    
    // Verify deletion
    _, found = router.Lookup("192.168.1.100")
    if !found {
        fmt.Println("Route successfully deleted")
    }
}
```

### Automatic Route Cleanup

Routes are automatically monitored and cleaned up when their associated layers terminate:

- Each route entry monitors its layer's `Done()` channel
- When a layer terminates, all associated routes are automatically removed
- The `DeleteByIP()` method provides manual cleanup using net.IP as the index
- Both IPv4 and IPv6 routes are supported

### Thread Safety

The router is thread-safe and supports concurrent access:
- Read operations use read locks for optimal performance
- Write operations use write locks for consistency
- Multiple goroutines can safely perform lookups simultaneously
