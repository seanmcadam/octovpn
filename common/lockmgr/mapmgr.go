package lockmgr

import (
	"sync"
)

type MapUint[T any] struct {
	sync.RWMutex
	m map[uint64]*T
}

func (mu *MapUint[T]) InitMap() {
	mu.m = make(map[uint64]*T)
}

func (mu *MapUint[T]) Get(i uint64) *T {
	mu.RLock()
	defer mu.RUnlock()

	if v, ok := mu.m[i]; ok {
		return v
	}
	var u *T = nil
	return u
}

func (mu *MapUint[T]) Add(i uint64, new *T) {
	mu.Lock()
	defer mu.Unlock()
	mu.m[i] = new
}

func (mu *MapUint[T]) Delete(i uint64) *T {
	mu.Lock()
	defer mu.Unlock()

	if pt, ok := mu.m[i]; ok {
		delete(mu.m, i)
		return pt
	}
	return nil
}
