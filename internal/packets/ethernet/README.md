# Ethernet Frame Module

The Ethernet frame module provides a simple interface for working with raw Ethernet frames read directly from TAP interfaces. It supports standard Ethernet frames, VLAN-tagged frames, and provides methods to extract key information from the frame headers.

## Features

- **Standard Ethernet Support**: Handles standard 14-byte Ethernet headers
- **VLAN Support**: Detects and parses VLAN-tagged frames
- **Raw Frame Access**: Direct access to the `[]uint8` data from TAP interface
- **Source/Destination MACs**: Extract source and destination MAC addresses
- **EtherType Detection**: Get the EtherType field and payload type
- **Payload Access**: Extract payload data after the Ethernet header
- **Validation**: Basic validation of frame structure
- **Protocol Detection**: Identify IPv4, IPv6, ARP, and other protocols

## API

### New(data []uint8) (*Packet, error)
Creates a new Ethernet frame from raw data read from a TAP interface.

```go
frame, err := ethernet.New(rawData)
if err != nil {
    log.Fatal(err)
}
```

### Packet Methods

#### Bytes() []uint8
Returns the raw `[]uint8` data of the Ethernet frame.

```go
rawData := frame.Bytes()
```

#### Src() (net.HardwareAddr, error)
Returns the source MAC address from the frame.

```go
srcMAC, err := frame.Src()
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Source: %s\n", srcMAC)
```

#### Dest() (net.HardwareAddr, error)
Returns the destination MAC address from the frame.

```go
destMAC, err := frame.Dest()
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Destination: %s\n", destMAC)
```

#### Additional Methods

- `EtherType() (uint16, error)` - Returns the EtherType field
- `Payload() ([]uint8, error)` - Returns the payload data
- `IsVLAN() bool` - Returns true if this is a VLAN-tagged frame
- `VLANID() (uint16, error)` - Returns the VLAN ID for VLAN frames
- `VLANPayload() ([]uint8, error)` - Returns payload for VLAN frames
- `IsIPv4() bool` - Returns true if payload is IPv4
- `IsIPv6() bool` - Returns true if payload is IPv6
- `IsARP() bool` - Returns true if payload is ARP
- `Length() int` - Returns the total frame length
- `HasFCS() bool` - Returns true if frame includes FCS
- `String() string` - Returns a string representation of the frame

## Example Usage

### Basic Frame Analysis

```go
package main

import (
    "fmt"
    "log"
    "octovpn/internal/packets/ethernet"
)

func main() {
    // Raw frame data from TAP interface
    rawData := []uint8{
        0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, // Destination MAC
        0x00, 0x11, 0x22, 0x33, 0x44, 0x55, // Source MAC
        0x08, 0x00, // EtherType: IPv4
        // ... payload data
    }

    // Create frame
    frame, err := ethernet.New(rawData)
    if err != nil {
        log.Fatal(err)
    }

    // Get source and destination MACs
    src, err := frame.Src()
    if err != nil {
        log.Fatal(err)
    }

    dest, err := frame.Dest()
    if err != nil {
        log.Fatal(err)
    }

    // Get EtherType
    etherType, err := frame.EtherType()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Frame: %s -> %s (EtherType: 0x%04X)\n", dest, src, etherType)
    
    // Check payload type
    if frame.IsIPv4() {
        fmt.Println("Payload: IPv4")
    } else if frame.IsIPv6() {
        fmt.Println("Payload: IPv6")
    } else if frame.IsARP() {
        fmt.Println("Payload: ARP")
    }
}
```

### Processing Frames from TAP Interface

```go
package main

import (
    "fmt"
    "log"
    "octovpn/internal/packets/ethernet"
)

func processFrame(rawData []uint8) {
    frame, err := ethernet.New(rawData)
    if err != nil {
        log.Printf("Invalid frame: %v", err)
        return
    }

    src, _ := frame.Src()
    dest, _ := frame.Dest()
    etherType, _ := frame.EtherType()

    fmt.Printf("Frame: %s -> %s (EtherType: 0x%04X)\n", dest, src, etherType)

    // Check for VLAN
    if frame.IsVLAN() {
        vlanID, _ := frame.VLANID()
        fmt.Printf("VLAN ID: %d\n", vlanID)
    }

    // Check payload type
    switch {
    case frame.IsIPv4():
        fmt.Println("Payload: IPv4")
    case frame.IsIPv6():
        fmt.Println("Payload: IPv6")
    case frame.IsARP():
        fmt.Println("Payload: ARP")
    default:
        fmt.Printf("Payload: Unknown (0x%04X)\n", etherType)
    }
}
```

### VLAN Frame Handling

```go
package main

import (
    "fmt"
    "log"
    "octovpn/internal/packets/ethernet"
)

func handleVLANFrame(rawData []uint8) {
    frame, err := ethernet.New(rawData)
    if err != nil {
        log.Fatal(err)
    }

    if !frame.IsVLAN() {
        fmt.Println("Not a VLAN frame")
        return
    }

    vlanID, err := frame.VLANID()
    if err != nil {
        log.Printf("Error getting VLAN ID: %v", err)
        return
    }

    fmt.Printf("VLAN ID: %d\n", vlanID)

    // Get VLAN payload
    payload, err := frame.VLANPayload()
    if err != nil {
        log.Printf("Error getting VLAN payload: %v", err)
        return
    }

    fmt.Printf("VLAN payload length: %d bytes\n", len(payload))

    // Check inner EtherType
    if frame.IsIPv4() {
        fmt.Println("Inner payload: IPv4")
    } else if frame.IsIPv6() {
        fmt.Println("Inner payload: IPv6")
    }
}
```

## Frame Structure

### Standard Ethernet Header (14 bytes)
```
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                    Destination Address                        |
|                               +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                      Source Address                           |
|                               +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|          EtherType            |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

### VLAN-Tagged Ethernet Header (18 bytes)
```
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                    Destination Address                        |
|                               +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                      Source Address                           |
|                               +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|          EtherType            |  Priority |C|    VLAN ID      |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|          Inner EtherType      |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

## EtherType Constants

The module provides constants for common EtherTypes:

```go
const (
    EtherTypeIPv4    = 0x0800  // IPv4
    EtherTypeIPv6    = 0x86DD  // IPv6
    EtherTypeARP     = 0x0806  // ARP
    EtherTypeVLAN    = 0x8100  // VLAN
    EtherTypeLLDP    = 0x88CC  // LLDP
    EtherTypeMPLS    = 0x8847  // MPLS
    EtherTypeMPLSMC  = 0x8848  // MPLS Multicast
)
```

## Error Handling

The module provides comprehensive error handling for various edge cases:

- **Empty frames**: Returns error for zero-length data
- **Short frames**: Validates minimum frame length (64 bytes)
- **Malformed headers**: Checks for valid frame structure
- **VLAN errors**: Handles VLAN-specific errors

## Performance

The module is designed for high-performance frame processing:

- **No allocations**: Methods return slices that reference the original data
- **Minimal validation**: Only essential checks are performed
- **Direct access**: Raw data access without copying
- **Efficient parsing**: Bit operations for header field extraction

## Thread Safety

The `Packet` struct is not thread-safe. If you need to access a frame from multiple goroutines, you should either:

1. Use synchronization primitives (mutex, etc.)
2. Create separate `Packet` instances for each goroutine
3. Copy the underlying data if needed

## Integration with TAP Interfaces

This module is designed to work seamlessly with TAP interface data:

```go
// Read from TAP interface
buffer := make([]uint8, 1518) // Standard Ethernet MTU
n, err := tapFile.Read(buffer)
if err != nil {
    log.Fatal(err)
}

// Create frame from raw data
frame, err := ethernet.New(buffer[:n])
if err != nil {
    log.Printf("Invalid frame: %v", err)
    continue
}

// Process frame
src, _ := frame.Src()
dest, _ := frame.Dest()
fmt.Printf("Frame: %s -> %s\n", dest, src)
```

## VLAN Support

The module provides comprehensive VLAN support:

- **VLAN Detection**: Automatically detects VLAN-tagged frames
- **VLAN ID Extraction**: Gets the VLAN ID from the tag
- **VLAN Payload**: Accesses payload after VLAN header
- **Inner EtherType**: Detects protocol in VLAN payload

## Protocol Detection

The module can identify common protocols in the payload:

- **IPv4**: EtherType 0x0800
- **IPv6**: EtherType 0x86DD
- **ARP**: EtherType 0x0806
- **VLAN**: EtherType 0x8100
- **MPLS**: EtherType 0x8847/0x8848
- **LLDP**: EtherType 0x88CC
