package ethrouter

import (
	"net"
	"reflect"
	"sync"

	"octovpn/internal/interfaces"
)

// RouteEntry represents a single routing entry
type RouteEntry struct {
	MAC   net.HardwareAddr          // MAC address associated with this route
	Layer interfaces.LayerInterface // Layer associated with this route
}

// TrieNode represents a node in the routing trie
type TrieNode struct {
	children [2]*TrieNode              // 0 and 1 for bit values
	layer    interfaces.LayerInterface // Layer if this is a terminal node
	mac      net.HardwareAddr          // MAC address associated with this route
	hasRoute bool                      // True if this node represents a complete route
}

// Router manages Ethernet routing information using MAC addresses with a trie structure
type Router struct {
	mu        sync.RWMutex
	root      *TrieNode
	monitored map[uintptr]struct{}
}

// New creates and initializes a new router
func New() *Router {
	return &Router{
		root:      &TrieNode{},
		monitored: make(map[uintptr]struct{}),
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

func (r *Router) startMonitor(layer interfaces.LayerInterface) {
	if key := layerPtr(layer); key != 0 {
		if _, ok := r.monitored[key]; !ok {
			r.monitored[key] = struct{}{}
			go r.monitorLayer(layer, key)
		}
	}
}

// Add adds a new route entry for the given MAC address and layer
// The MAC address can be specified as a string (e.g., "00:11:22:33:44:55")
// The layer will be monitored for context termination and automatically removed when Done() closes
func (r *Router) Add(mac net.HardwareAddr, layer interfaces.LayerInterface) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Add route to trie
	r.addToTrie(mac, layer)
	r.startMonitor(layer)

	return nil
}

// AddMAC adds a new route entry for the given net.HardwareAddr and layer
func (r *Router) AddMAC(mac net.HardwareAddr, layer interfaces.LayerInterface) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.addToTrie(mac, layer)
	r.startMonitor(layer)
}

// addToTrie adds a route to the trie structure
func (r *Router) addToTrie(mac net.HardwareAddr, layer interfaces.LayerInterface) {
	macBytes := []byte(mac)
	current := r.root

	// Traverse the trie based on the MAC address bits
	for i := 0; i < len(macBytes)*8; i++ {
		byteIndex := i / 8
		bitIndex := 7 - (i % 8) // Most significant bit first

		if byteIndex >= len(macBytes) {
			break
		}

		bit := (macBytes[byteIndex] >> bitIndex) & 1

		if current.children[bit] == nil {
			current.children[bit] = &TrieNode{}
		}
		current = current.children[bit]
	}

	// Mark this node as having a route
	current.hasRoute = true
	current.layer = layer
	current.mac = mac
}

// monitorLayer monitors a layer's Done() channel and removes the route when the layer terminates
func (r *Router) monitorLayer(layer interfaces.LayerInterface, key uintptr) {
	<-layer.Done()

	r.mu.Lock()
	delete(r.monitored, key)
	r.mu.Unlock()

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

// DeleteByMAC removes all route entries that match the specified MAC address
// This method uses net.HardwareAddr as the index to delete routes and closes the associated monitorLayer
func (r *Router) DeleteByMAC(mac net.HardwareAddr) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if mac == nil {
		return
	}

	// Find all routes that match this MAC and collect their layers
	var layersToDelete []interfaces.LayerInterface
	r.collectLayersForMAC(r.root, mac, &layersToDelete)

	// Delete routes for each layer found
	for _, layer := range layersToDelete {
		r.deleteFromTrie(r.root, layer)
	}
}

// collectLayersForMAC recursively collects layers for routes that match the given MAC
func (r *Router) collectLayersForMAC(node *TrieNode, mac net.HardwareAddr, layers *[]interfaces.LayerInterface) {
	if node == nil {
		return
	}

	// If this node has a route, check if the MAC matches
	if node.hasRoute && node.layer != nil {
		// Check if the MAC matches this route's MAC
		if r.macMatchesRoute(mac, node.layer) {
			*layers = append(*layers, node.layer)
		}
	}

	// Recursively process children
	for i := 0; i < 2; i++ {
		if node.children[i] != nil {
			r.collectLayersForMAC(node.children[i], mac, layers)
		}
	}
}

// macMatchesRoute checks if a MAC matches a route's MAC
func (r *Router) macMatchesRoute(mac net.HardwareAddr, layer interfaces.LayerInterface) bool {
	// Find the route entry for this layer and check if the MAC matches its MAC
	return r.findRouteForLayer(r.root, layer, mac)
}

// findRouteForLayer recursively finds a route for the given layer and checks if MAC matches
func (r *Router) findRouteForLayer(node *TrieNode, targetLayer interfaces.LayerInterface, mac net.HardwareAddr) bool {
	if node == nil {
		return false
	}

	// If this node has the target layer, check if the MAC matches its route
	if node.hasRoute && r.layersEqual(node.layer, targetLayer) && node.mac != nil {
		return node.mac.String() == mac.String()
	}

	// Recursively search children
	for i := 0; i < 2; i++ {
		if node.children[i] != nil {
			if r.findRouteForLayer(node.children[i], targetLayer, mac) {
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
		node.mac = nil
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

// Lookup finds the most specific route for the given MAC address string
// Returns the layer of the matching route and a boolean indicating if a route was found
func (r *Router) Lookup(mac string) (interfaces.LayerInterface, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	parsedMAC, err := net.ParseMAC(mac)
	if err != nil {
		return nil, false
	}

	return r.lookupInTrie(parsedMAC)
}

// LookupMAC finds the most specific route for the given net.HardwareAddr
// Returns the layer of the matching route and a boolean indicating if a route was found
func (r *Router) LookupMAC(mac net.HardwareAddr) (interfaces.LayerInterface, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if mac == nil {
		return nil, false
	}

	return r.lookupInTrie(mac)
}

// lookupInTrie performs the actual trie lookup
func (r *Router) lookupInTrie(mac net.HardwareAddr) (interfaces.LayerInterface, bool) {
	macBytes := []byte(mac)
	current := r.root
	lastMatch := -1
	var lastMatchLayer interfaces.LayerInterface

	// Traverse the trie bit by bit
	for i := 0; i < len(macBytes)*8; i++ {
		byteIndex := i / 8
		bitIndex := 7 - (i % 8) // Most significant bit first

		if byteIndex >= len(macBytes) {
			break
		}

		bit := (macBytes[byteIndex] >> bitIndex) & 1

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
	r.collectRoutes(r.root, nil, 0, &routes)
	return routes
}

// collectRoutes recursively collects all routes from the trie
func (r *Router) collectRoutes(node *TrieNode, prefix []byte, depth int, routes *[]RouteEntry) {
	if node == nil {
		return
	}

	// If this node has a route, add it to the result
	if node.hasRoute {
		// Reconstruct the MAC address from the prefix
		mac := net.HardwareAddr(prefix)

		*routes = append(*routes, RouteEntry{
			MAC:   mac,
			Layer: node.layer,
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
	r.collectRoutesByLayer(r.root, nil, 0, layer, &result)
	return result
}

// collectRoutesByLayer recursively collects routes with a specific layer
func (r *Router) collectRoutesByLayer(node *TrieNode, prefix []byte, depth int, targetLayer interfaces.LayerInterface, routes *[]RouteEntry) {
	if node == nil {
		return
	}

	// If this node has a route with the target layer, add it
	if node.hasRoute && r.layersEqual(node.layer, targetLayer) {
		mac := net.HardwareAddr(prefix)

		*routes = append(*routes, RouteEntry{
			MAC:   mac,
			Layer: node.layer,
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
	return r.countRoutes(r.root)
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
	r.root = &TrieNode{}
}
