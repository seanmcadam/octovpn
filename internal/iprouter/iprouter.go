package iprouter

import (
	"fmt"
	"net"
	"reflect"
	"sync"

	"octovpn/internal/interfaces"
)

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

// Router manages IP routing information for both IPv4 and IPv6 using separate trie roots
type Router struct {
	mu        sync.RWMutex
	root4     *TrieNode
	root6     *TrieNode
	monitored map[uintptr]struct{}
}

// New creates and initializes a new router
func New() *Router {
	return &Router{
		root4:     &TrieNode{},
		root6:     &TrieNode{},
		monitored: make(map[uintptr]struct{}),
	}
}

func (r *Router) trieRootForNet(ipNet *net.IPNet) (*TrieNode, []byte) {
	if ipBytes := ipNet.IP.To4(); ipBytes != nil {
		return r.root4, ipBytes
	}
	return r.root6, ipNet.IP.To16()
}

func (r *Router) trieRootForIP(ip net.IP) (*TrieNode, []byte) {
	if ipBytes := ip.To4(); ipBytes != nil {
		return r.root4, ipBytes
	}
	return r.root6, ip.To16()
}

// Add adds a new route entry for the given IP network and layer
// The network can be specified as CIDR notation (e.g., "192.168.1.0/24" or "2001:db8::/32")
// The layer will be monitored for context termination and automatically removed when Done() closes
func (r *Router) Add(ip *net.IPNet, layer interfaces.LayerInterface) error {
	if ip == nil {
		return fmt.Errorf("network cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	ipNet := normalizeIPNet(ip)

	// Add route to trie
	r.addToTrie(ipNet, layer)

	// Start one monitor goroutine per layer instance
	if key := layerPtr(layer); key != 0 {
		if _, ok := r.monitored[key]; !ok {
			r.monitored[key] = struct{}{}
			go r.monitorLayer(layer, key)
		}
	}

	return nil
}

func normalizeIPNet(ipNet *net.IPNet) *net.IPNet {
	ones, bits := ipNet.Mask.Size()
	if bits == 0 {
		return ipNet
	}
	return &net.IPNet{
		IP:   ipNet.IP.Mask(ipNet.Mask),
		Mask: net.CIDRMask(ones, bits),
	}
}

func layerPtr(layer interfaces.LayerInterface) uintptr {
	if layer == nil {
		return 0
	}
	v := reflect.ValueOf(layer)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return 0
	}
	return v.Pointer()
}

// addToTrie adds a route to the trie structure
func (r *Router) addToTrie(ipNet *net.IPNet, layer interfaces.LayerInterface) {
	prefixLen, _ := ipNet.Mask.Size()
	current, ipBytes := r.trieRootForNet(ipNet)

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
func (r *Router) monitorLayer(layer interfaces.LayerInterface, key uintptr) {
	<-layer.Done()

	r.mu.Lock()
	delete(r.monitored, key)
	r.mu.Unlock()

	// Layer has terminated, remove all routes associated with this layer
	go r.DeleteByLayer(layer)
}

// Delete removes all route entries with the specified layer
func (r *Router) Delete(layer interfaces.LayerInterface) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Remove routes with the specified layer from both tries
	r.deleteFromTrie(r.root4, layer)
	r.deleteFromTrie(r.root6, layer)
}

// DeleteByLayer is an alias for Delete for clarity
func (r *Router) DeleteByLayer(layer interfaces.LayerInterface) {
	r.Delete(layer)
}

// DeleteByIP removes all route entries for layers that have a route containing the IP address.
func (r *Router) DeleteByIP(ip net.IP) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if ip == nil {
		return
	}

	var layersToDelete []interfaces.LayerInterface
	r.collectLayersForIP(r.root4, ip, &layersToDelete)
	r.collectLayersForIP(r.root6, ip, &layersToDelete)

	for _, layer := range layersToDelete {
		r.deleteFromTrie(r.root4, layer)
		r.deleteFromTrie(r.root6, layer)
	}
}

// DeleteByNetwork removes the route entry that exactly matches the given CIDR network.
func (r *Router) DeleteByNetwork(ipNet *net.IPNet) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if ipNet == nil {
		return
	}

	r.deleteByNetwork(normalizeIPNet(ipNet))
}

// collectLayersForIP recursively collects layers for routes that contain the given IP
func (r *Router) collectLayersForIP(node *TrieNode, ip net.IP, layers *[]interfaces.LayerInterface) {
	if node == nil {
		return
	}

	if node.hasRoute && node.layer != nil && node.network != nil && node.network.Contains(ip) {
		r.appendLayerIfNew(layers, node.layer)
	}

	for i := 0; i < 2; i++ {
		if node.children[i] != nil {
			r.collectLayersForIP(node.children[i], ip, layers)
		}
	}
}

func (r *Router) appendLayerIfNew(layers *[]interfaces.LayerInterface, layer interfaces.LayerInterface) {
	for _, existing := range *layers {
		if r.layersEqual(existing, layer) {
			return
		}
	}
	*layers = append(*layers, layer)
}

func (r *Router) deleteByNetwork(ipNet *net.IPNet) {
	prefixLen, bits := ipNet.Mask.Size()
	if bits == 0 {
		return
	}

	current, ipBytes := r.trieRootForNet(ipNet)
	path := []*TrieNode{current}

	for i := 0; i < prefixLen; i++ {
		byteIndex := i / 8
		bitIndex := 7 - (i % 8)

		if byteIndex >= len(ipBytes) {
			break
		}

		bit := (ipBytes[byteIndex] >> bitIndex) & 1
		if current.children[bit] == nil {
			return
		}
		current = current.children[bit]
		path = append(path, current)
	}

	if !current.hasRoute || !networksEqual(current.network, ipNet) {
		return
	}

	current.hasRoute = false
	current.layer = nil
	current.network = nil

	for i := len(path) - 1; i > 0; i-- {
		child := path[i]
		parent := path[i-1]
		if child.hasRoute || child.children[0] != nil || child.children[1] != nil {
			break
		}
		for bit := 0; bit < 2; bit++ {
			if parent.children[bit] == child {
				parent.children[bit] = nil
				break
			}
		}
	}
}

func networksEqual(a, b *net.IPNet) bool {
	if a == nil || b == nil {
		return a == b
	}
	aOnes, aBits := a.Mask.Size()
	bOnes, bBits := b.Mask.Size()
	if aBits != bBits || aOnes != bOnes {
		return false
	}
	return a.IP.Equal(b.IP.Mask(b.Mask))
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
	av := reflect.ValueOf(a)
	bv := reflect.ValueOf(b)
	if av.Kind() == reflect.Pointer && bv.Kind() == reflect.Pointer && !av.IsNil() && !bv.IsNil() {
		return av.Pointer() == bv.Pointer()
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
	current, ipBytes := r.trieRootForIP(ip)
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

// GetRoutes returns a copy of all route entries
func (r *Router) GetRoutes() []RouteEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var routes []RouteEntry
	r.collectRoutes(r.root4, nil, 0, &routes)
	r.collectRoutes(r.root6, nil, 0, &routes)
	return routes
}

// collectRoutes recursively collects all routes from the trie
func (r *Router) collectRoutes(node *TrieNode, prefix []byte, depth int, routes *[]RouteEntry) {
	if node == nil {
		return
	}

	// If this node has a route, add it to the result
	if node.hasRoute {
		// Reconstruct the network from the prefix
		var ip net.IP
		if len(prefix) == 4 {
			ip = net.IPv4(prefix[0], prefix[1], prefix[2], prefix[3])
		} else {
			ip = net.IP(prefix)
		}

		// Create a /32 or /128 mask for the specific prefix length
		var mask net.IPMask
		if len(prefix) == 4 {
			mask = net.CIDRMask(depth, 32)
		} else {
			mask = net.CIDRMask(depth, 128)
		}

		network := &net.IPNet{
			IP:   ip,
			Mask: mask,
		}

		*routes = append(*routes, RouteEntry{
			Network: network,
			Layer:   node.layer,
		})
	}

	// Recursively process children
	for i := 0; i < 2; i++ {
		if node.children[i] != nil {
			newPrefix := make([]byte, len(prefix))
			copy(newPrefix, prefix)

			// Add the current bit to the prefix
			byteIndex := depth / 8
			bitIndex := 7 - (depth % 8)

			if byteIndex >= len(newPrefix) {
				newPrefix = append(newPrefix, 0)
			}

			if i == 1 {
				newPrefix[byteIndex] |= (1 << bitIndex)
			}

			r.collectRoutes(node.children[i], newPrefix, depth+1, routes)
		}
	}
}

// GetRoutesByLayer returns all route entries for a specific layer
func (r *Router) GetRoutesByLayer(layer interfaces.LayerInterface) []RouteEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []RouteEntry
	r.collectRoutesByLayer(r.root4, nil, 0, layer, &result)
	r.collectRoutesByLayer(r.root6, nil, 0, layer, &result)
	return result
}

// collectRoutesByLayer recursively collects routes with a specific layer
func (r *Router) collectRoutesByLayer(node *TrieNode, prefix []byte, depth int, targetLayer interfaces.LayerInterface, routes *[]RouteEntry) {
	if node == nil {
		return
	}

	// If this node has a route with the target layer, add it
	if node.hasRoute && r.layersEqual(node.layer, targetLayer) {
		var ip net.IP
		if len(prefix) == 4 {
			ip = net.IPv4(prefix[0], prefix[1], prefix[2], prefix[3])
		} else {
			ip = net.IP(prefix)
		}

		var mask net.IPMask
		if len(prefix) == 4 {
			mask = net.CIDRMask(depth, 32)
		} else {
			mask = net.CIDRMask(depth, 128)
		}

		network := &net.IPNet{
			IP:   ip,
			Mask: mask,
		}

		*routes = append(*routes, RouteEntry{
			Network: network,
			Layer:   node.layer,
		})
	}

	// Recursively process children
	for i := 0; i < 2; i++ {
		if node.children[i] != nil {
			newPrefix := make([]byte, len(prefix))
			copy(newPrefix, prefix)

			byteIndex := depth / 8
			bitIndex := 7 - (depth % 8)

			if byteIndex >= len(newPrefix) {
				newPrefix = append(newPrefix, 0)
			}

			if i == 1 {
				newPrefix[byteIndex] |= (1 << bitIndex)
			}

			r.collectRoutesByLayer(node.children[i], newPrefix, depth+1, targetLayer, routes)
		}
	}
}

// Count returns the total number of route entries
func (r *Router) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.countRoutes(r.root4) + r.countRoutes(r.root6)
}

// countRoutes recursively counts all routes in the trie
func (r *Router) countRoutes(node *TrieNode) int {
	if node == nil {
		return 0
	}

	count := 0
	if node.hasRoute {
		count = 1
	}

	for i := 0; i < 2; i++ {
		count += r.countRoutes(node.children[i])
	}

	return count
}

// Clear removes all route entries
func (r *Router) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.root4 = &TrieNode{}
	r.root6 = &TrieNode{}
}
