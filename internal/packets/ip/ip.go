package ip

import (
	"errors"
	"fmt"
	"net"
	"sync"

	"octovpn/internal/interfaces"
)

// Packet represents an IP packet read directly from a TUN interface
type Packet struct {
	data []uint8
}

// RouteEntry represents a single routing entry
type RouteEntry struct {
	Network *net.IPNet
	Layer   interfaces.LayerInterface // Layer associated with this route
}

// TrieNode represents a node in the routing trie
type TrieNode struct {
	children [2]*TrieNode              // 0 and 1 for bit values
	layer    interfaces.LayerInterface // Layer if this is a terminal node
	network  *net.IPNet                // Network associated with this route
	hasRoute bool                      // True if this node represents a complete route
}

// Router manages IP routing information for both IPv4 and IPv6 using a trie structure
type Router struct {
	mu   sync.RWMutex
	root *TrieNode
}

// New creates a new IP packet from raw data read from a TUN interface
func New(data []uint8) (*Packet, error) {
	if len(data) < 20 {
		return nil, errors.New("IP packet too short: minimum 20 bytes required for IPv4 header")
	}

	// Validate IP version
	version := (data[0] >> 4) & 0x0F
	if version != 4 && version != 6 {
		return nil, errors.New("invalid IP version: only IPv4 and IPv6 are supported")
	}

	// For IPv4, validate minimum header length
	if version == 4 {
		headerLen := (data[0] & 0x0F) * 4
		if headerLen < 20 || len(data) < int(headerLen) {
			return nil, errors.New("invalid IPv4 header length")
		}
	}

	// For IPv6, validate minimum header length
	if version == 6 {
		if len(data) < 40 {
			return nil, errors.New("invalid IPv6 header length: minimum 40 bytes required")
		}
	}

	return &Packet{
		data: data,
	}, nil
}

// Bytes returns the raw []uint8 data of the IP packet
func (p *Packet) Bytes() []uint8 {
	return p.data
}

// Version returns the IP version (4 or 6)
func (p *Packet) Version() uint8 {
	if len(p.data) == 0 {
		return 0
	}
	return (p.data[0] >> 4) & 0x0F
}

// Src returns the source IP address from the packet
func (p *Packet) Src() (net.IP, error) {
	if len(p.data) == 0 {
		return nil, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 20 {
			return nil, errors.New("IPv4 packet too short")
		}
		// IPv4 source address is at bytes 12-15
		return net.IP(p.data[12:16]), nil

	case 6:
		if len(p.data) < 40 {
			return nil, errors.New("IPv6 packet too short")
		}
		// IPv6 source address is at bytes 8-23
		return net.IP(p.data[8:24]), nil

	default:
		return nil, errors.New("unsupported IP version")
	}
}

// Dest returns the destination IP address from the packet
func (p *Packet) Dest() (net.IP, error) {
	if len(p.data) == 0 {
		return nil, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 20 {
			return nil, errors.New("IPv4 packet too short")
		}
		// IPv4 destination address is at bytes 16-19
		return net.IP(p.data[16:20]), nil

	case 6:
		if len(p.data) < 40 {
			return nil, errors.New("IPv6 packet too short")
		}
		// IPv6 destination address is at bytes 24-39
		return net.IP(p.data[24:40]), nil

	default:
		return nil, errors.New("unsupported IP version")
	}
}

// Protocol returns the protocol number from the IP header
func (p *Packet) Protocol() (uint8, error) {
	if len(p.data) == 0 {
		return 0, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 9 {
			return 0, errors.New("IPv4 packet too short")
		}
		// IPv4 protocol is at byte 9
		return p.data[9], nil

	case 6:
		if len(p.data) < 6 {
			return 0, errors.New("IPv6 packet too short")
		}
		// IPv6 next header is at byte 6
		return p.data[6], nil

	default:
		return 0, errors.New("unsupported IP version")
	}
}

// HeaderLength returns the length of the IP header in bytes
func (p *Packet) HeaderLength() (int, error) {
	if len(p.data) == 0 {
		return 0, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 1 {
			return 0, errors.New("IPv4 packet too short")
		}
		// IPv4 header length is in the lower 4 bits of the first byte, multiplied by 4
		return int((p.data[0] & 0x0F) * 4), nil

	case 6:
		// IPv6 header is always 40 bytes
		return 40, nil

	default:
		return 0, errors.New("unsupported IP version")
	}
}

// TotalLength returns the total length of the IP packet
func (p *Packet) TotalLength() (int, error) {
	if len(p.data) == 0 {
		return 0, errors.New("empty packet")
	}

	version := p.Version()

	switch version {
	case 4:
		if len(p.data) < 4 {
			return 0, errors.New("IPv4 packet too short")
		}
		// IPv4 total length is at bytes 2-3 (big endian)
		return int(p.data[2])<<8 | int(p.data[3]), nil

	case 6:
		if len(p.data) < 6 {
			return 0, errors.New("IPv6 packet too short")
		}
		// IPv6 payload length is at bytes 4-5 (big endian), plus 40 bytes for header
		payloadLen := int(p.data[4])<<8 | int(p.data[5])
		return 40 + payloadLen, nil

	default:
		return 0, errors.New("unsupported IP version")
	}
}

// Payload returns the payload data (everything after the IP header)
func (p *Packet) Payload() ([]uint8, error) {
	headerLen, err := p.HeaderLength()
	if err != nil {
		return nil, err
	}

	if len(p.data) < headerLen {
		return nil, errors.New("packet shorter than header length")
	}

	return p.data[headerLen:], nil
}

// IsIPv4 returns true if this is an IPv4 packet
func (p *Packet) IsIPv4() bool {
	return p.Version() == 4
}

// IsIPv6 returns true if this is an IPv6 packet
func (p *Packet) IsIPv6() bool {
	return p.Version() == 6
}

// String returns a string representation of the packet
func (p *Packet) String() string {
	if len(p.data) == 0 {
		return "Empty IP packet"
	}

	version := p.Version()
	src, _ := p.Src()
	dest, _ := p.Dest()
	protocol, _ := p.Protocol()

	return fmt.Sprintf("IP%d packet: %s -> %s (protocol: %d, length: %d)",
		version, src, dest, protocol, len(p.data))
}

// NewRouter creates and initializes a new router
func NewRouter() *Router {
	return &Router{
		root: &TrieNode{},
	}
}

// Add adds a new route entry for the given IP network and layer
// The network can be specified as CIDR notation (e.g., "192.168.1.0/24" or "2001:db8::/32")
// The layer will be monitored for context termination and automatically removed when Done() closes
func (r *Router) Add(network string, layer interfaces.LayerInterface) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ipNet, err := net.ParseCIDR(network)
	if err != nil {
		return err
	}

	// Add route to trie
	r.addToTrie(ipNet, layer)

	// Start monitoring the layer's context for automatic deletion
	go r.monitorLayer(layer)

	return nil
}

// addToTrie adds a route to the trie structure
func (r *Router) addToTrie(ipNet *net.IPNet, layer interfaces.LayerInterface) {
	prefixLen, _ := ipNet.Mask.Size()
	ip := ipNet.IP

	// Convert IP to bytes for bit traversal
	ipBytes := ip.To4()
	if ipBytes == nil {
		ipBytes = ip.To16()
	}

	current := r.root

	// Traverse the trie based on the network prefix
	for i := 0; i < prefixLen; i++ {
		byteIndex := i / 8
		bitIndex := 7 - (i % 8) // Most significant bit first

		if byteIndex >= len(ipBytes) {
			break
		}

		bit := (ipBytes[byteIndex] >> bitIndex) & 1

		if current.children[bit] == nil {
			current.children[bit] = &TrieNode{}
		}
		current = current.children[bit]
	}

	// Mark this node as having a route
	current.hasRoute = true
	current.layer = layer
	current.network = ipNet
}

// monitorLayer monitors a layer's Done() channel and removes the route when the layer terminates
func (r *Router) monitorLayer(layer interfaces.LayerInterface) {
	<-layer.Done()

	// Layer has terminated, remove all routes associated with this layer
	// Use a goroutine to avoid potential deadlocks
	go r.DeleteByLayer(layer)
}

// Delete removes all route entries with the specified layer
func (r *Router) Delete(layer interfaces.LayerInterface) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Remove routes with the specified layer from trie
	r.deleteFromTrie(r.root, layer)
}

// DeleteByLayer is an alias for Delete for clarity
func (r *Router) DeleteByLayer(layer interfaces.LayerInterface) {
	r.Delete(layer)
}

// DeleteByIP removes all route entries that match the specified IP address
// This method uses net.IP as the index to delete routes and closes the associated monitorLayer
func (r *Router) DeleteByIP(ip net.IP) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if ip == nil {
		return
	}

	// Find all routes that match this IP and collect their layers
	var layersToDelete []interfaces.LayerInterface
	r.collectLayersForIP(r.root, ip, &layersToDelete)

	// Delete routes for each layer found
	for _, layer := range layersToDelete {
		r.deleteFromTrie(r.root, layer)
	}
}

// collectLayersForIP recursively collects layers for routes that match the given IP
func (r *Router) collectLayersForIP(node *TrieNode, ip net.IP, layers *[]interfaces.LayerInterface) {
	if node == nil {
		return
	}

	// Convert IP to bytes for bit traversal
	ipBytes := ip.To4()
	if ipBytes == nil {
		ipBytes = ip.To16()
	}

	// If this node has a route, check if the IP matches
	if node.hasRoute && node.layer != nil {
		// Check if the IP matches this route's network
		if r.ipMatchesRoute(ip, node.layer) {
			*layers = append(*layers, node.layer)
		}
	}

	// Recursively process children
	for i := 0; i < 2; i++ {
		if node.children[i] != nil {
			r.collectLayersForIP(node.children[i], ip, layers)
		}
	}
}

// ipMatchesRoute checks if an IP matches a route's network
func (r *Router) ipMatchesRoute(ip net.IP, layer interfaces.LayerInterface) bool {
	// Find the route entry for this layer and check if the IP matches its network
	return r.findRouteForLayer(r.root, layer, ip)
}

// findRouteForLayer recursively finds a route for the given layer and checks if IP matches
func (r *Router) findRouteForLayer(node *TrieNode, targetLayer interfaces.LayerInterface, ip net.IP) bool {
	if node == nil {
		return false
	}

	// If this node has the target layer, check if the IP matches its network
	if node.hasRoute && r.layersEqual(node.layer, targetLayer) && node.network != nil {
		return node.network.Contains(ip)
	}

	// Recursively search children
	for i := 0; i < 2; i++ {
		if node.children[i] != nil {
			if r.findRouteForLayer(node.children[i], targetLayer, ip) {
				return true
			}
		}
	}

	return false
}

// deleteFromTrie recursively removes routes with the specified layer
func (r *Router) deleteFromTrie(node *TrieNode, layer interfaces.LayerInterface) {
	if node == nil {
		return
	}

	// If this node has the route we want to delete, remove it
	if node.hasRoute && r.layersEqual(node.layer, layer) {
		node.hasRoute = false
		node.layer = nil
		node.network = nil
	}

	// Recursively process children
	for i := 0; i < 2; i++ {
		if node.children[i] != nil {
			r.deleteFromTrie(node.children[i], layer)

			// Clean up empty leaf nodes
			if !node.children[i].hasRoute &&
				node.children[i].children[0] == nil &&
				node.children[i].children[1] == nil {
				node.children[i] = nil
			}
		}
	}
}

// layersEqual compares two layers for equality by comparing their IDs
func (r *Router) layersEqual(a, b interfaces.LayerInterface) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.GetLayerID() == b.GetLayerID()
}

// Lookup finds the most specific route for the given IP address
// Returns the layer of the matching route and a boolean indicating if a route was found
func (r *Router) Lookup(ip string) (interfaces.LayerInterface, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return nil, false
	}

	return r.lookupInTrie(parsedIP)
}

// LookupIP finds the most specific route for the given net.IP
// Returns the layer of the matching route and a boolean indicating if a route was found
func (r *Router) LookupIP(ip net.IP) (interfaces.LayerInterface, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if ip == nil {
		return nil, false
	}

	return r.lookupInTrie(ip)
}

// lookupInTrie performs the actual trie lookup
func (r *Router) lookupInTrie(ip net.IP) (interfaces.LayerInterface, bool) {
	// Convert IP to bytes for bit traversal
	ipBytes := ip.To4()
	if ipBytes == nil {
		ipBytes = ip.To16()
	}

	current := r.root
	lastMatch := -1
	var lastMatchLayer interfaces.LayerInterface

	// Traverse the trie bit by bit
	for i := 0; i < len(ipBytes)*8; i++ {
		byteIndex := i / 8
		bitIndex := 7 - (i % 8) // Most significant bit first

		if byteIndex >= len(ipBytes) {
			break
		}

		bit := (ipBytes[byteIndex] >> bitIndex) & 1

		// If current node has a route, remember it as a potential match
		if current.hasRoute {
			lastMatch = i
			lastMatchLayer = current.layer
		}

		// Move to next node
		if current.children[bit] == nil {
			break
		}
		current = current.children[bit]
	}

	// Check if the final node has a route
	if current.hasRoute {
		return current.layer, true
	}

	// Return the last match found during traversal
	if lastMatch >= 0 {
		return lastMatchLayer, true
	}

	return nil, false
}
