package layermap

import (
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/pingtracker"
	"sync"
	"time"
)

const LatencySampleTime = pingtracker.PingDuration15s

type LayerToMap interface {
	GetLayerID() interfaces.LayerIDType
	IsUp() bool
	GetLatency(...pingtracker.TrackerDuration) (time.Duration, error)
}

type LayerMap[T LayerToMap] struct {
	mu sync.Mutex
	C  map[interfaces.LayerIDType]T
}

func NewLayerMap[T LayerToMap]() *LayerMap[T] {
	return &LayerMap[T]{
		C: make(map[interfaces.LayerIDType]T),
	}
}

func (z *LayerMap[T]) Add(conn T) {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.C[conn.GetLayerID()] = conn
}

func (z *LayerMap[T]) Remove(id interfaces.LayerIDType) {
	z.mu.Lock()
	defer z.mu.Unlock()
	delete(z.C, id)
}

func (z *LayerMap[T]) GetBestConnection() T {
	var bestConn T
	var bestLatency time.Duration
	found := false
	z.mu.Lock()
	defer z.mu.Unlock()

	for _, conn := range z.C {
		if conn.IsUp() {
			latency, err := conn.GetLatency(LatencySampleTime)
			if err != nil {
				fmt.Println("GetBestConnection: error getting latency", err)
				continue
			}
			if !found || !bestConn.IsUp() || latency < bestLatency {
				bestConn = conn
				found = true
				bestLatency = latency
			}
		}
	}
	return bestConn
}

func (z *LayerMap[T]) ForEach(fn func(T) bool) {
	z.mu.Lock()
	defer z.mu.Unlock()
	for _, item := range z.C {
		if !fn(item) {
			return
		}
	}
}
