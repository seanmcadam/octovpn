package lockmgr

import (
	"sync"

	"github.com/seanmcadam/loggy"
	"golang.org/x/exp/constraints"
)

// --
//
// --
type MapLockUint[K constraints.Unsigned, T any] struct {
	sync.RWMutex
	m map[K]T
}

func NewMapLockUint[K constraints.Unsigned, T any]() *MapLockUint[K, T] {
	return &MapLockUint[K, T]{
		m: make(map[K]T),
	}
}

func (mu *MapLockUint[K, T]) Range() (keys []K) {
	mu.checkmethodfornil()
	mu.RLock()
	defer mu.RUnlock()
	for key := range mu.m {
		keys = append(keys, key)
	}
	return keys
}

func (mu *MapLockUint[K, T]) RangePairs() []struct {
	Key   K
	Value T
} {
	mu.checkmethodfornil()
	mu.RLock()
	defer mu.RUnlock()
	var pairs []struct {
		Key   K
		Value T
	}
	for key, value := range mu.m {
		pairs = append(pairs, struct {
			Key   K
			Value T
		}{key, value})
	}
	return pairs
}

func (mu *MapLockUint[K, T]) Len() (count uint64) {
	mu.checkmethodfornil()
	mu.RLock()
	defer mu.RUnlock()
	count = uint64(len(mu.m))
	return count
}

func (mu *MapLockUint[K, T]) Get(i K) T {
	mu.checkmethodfornil()
	mu.RLock()
	defer mu.RUnlock()

	if v, ok := mu.m[i]; ok {
		return v
	}
	var zero T
	return zero
}

func (mu *MapLockUint[K, T]) Add(i K, new T) {
	mu.checkmethodfornil()
	mu.checkmapfornil()
	mu.Lock()
	defer mu.Unlock()
	mu.m[i] = new
}

func (mu *MapLockUint[K, T]) Delete(i K) T {
	mu.checkmethodfornil()
	mu.Lock()
	defer mu.Unlock()
	if pt, ok := mu.m[i]; ok {
		delete(mu.m, i)
		return pt
	}
	var zero T
	return zero
}

// --
//
// --
type MapLockString[T any] struct {
	sync.RWMutex
	m map[string]T
}

func NewMapLockString[T any]() *MapLockString[T] {
	return &MapLockString[T]{
		m: make(map[string]T),
	}
}

func (mu *MapLockString[T]) Get(i string) (t T) {
	mu.checkmethodfornil()
	mu.RLock()
	defer mu.RUnlock()
	ok := false

	if t, ok = mu.m[i]; ok {
		return t
	}
	return t
}

func (mu *MapLockString[T]) Add(i string, t T) {
	mu.checkmethodfornil()
	mu.Lock()
	defer mu.Unlock()
	mu.m[i] = t
}

func (mu *MapLockString[T]) Delete(i string) (t T) {
	mu.checkmethodfornil()
	mu.Lock()
	defer mu.Unlock()
	ok := false

	if t, ok = mu.m[i]; ok {
		delete(mu.m, i)
		return t
	}
	return t
}

func (mu *MapLockString[T]) checkmethodfornil() {
	if mu == nil {
		loggy.FatalStack("nil method")
	}
}

func (mu *MapLockUint[K, T]) checkmethodfornil() {
	if mu == nil {
		loggy.FatalStack("nil method")
	}
}

func (mu *MapLockString[T]) checkmapfornil() {
	if mu.m == nil {
		loggy.FatalStack("nil map")
	}
}

func (mu *MapLockUint[K, T]) checkmapfornil() {
	if mu.m == nil {
		loggy.FatalStack("nil map")
	}
}
