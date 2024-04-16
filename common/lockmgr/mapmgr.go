package lockmgr

import (
	"reflect"
	"sync"

	"golang.org/x/exp/constraints"
)

var NilInterface interface{}

// --
//
// --
type MapUint[K constraints.Unsigned, T any] struct {
	sync.RWMutex
	m map[K]T
}

func (mu *MapUint[K, T]) InitMap() {
	mu.m = make(map[K]T)
}

func (mu *MapUint[K, T]) Range() (keys []K) {
	mu.RLock()
	defer mu.RUnlock()
	for key := range mu.m {
		keys = append(keys, key)
	}
	return keys
}

func (mu *MapUint[K, T]) Len() (count uint64) {
	mu.RLock()
	defer mu.RUnlock()
	count = uint64(len(mu.m))
	return count
}

func (mu *MapUint[K, T]) Get(i K) (any, bool) {
	mu.RLock()
	defer mu.RUnlock()

	if v, ok := mu.m[i]; ok {
		return v, true
	}
	return nil, false
}

func (mu *MapUint[K, T]) Add(i K, new T) {
	mu.Lock()
	defer mu.Unlock()
	mu.m[i] = new
}

func (mu *MapUint[K, T]) Delete(i K) (ret any) {
	mu.Lock()
	defer mu.Unlock()

	if pt, ok := mu.m[i]; ok {
		delete(mu.m, i)
		return pt
	}
	return nil
}

// --
//
// --

type MapString[K string, T any] struct {
	sync.RWMutex
	m map[K]T
	e T
}

func (mu *MapString[K, T]) InitMap() {
	mu.m = make(map[K]T)
}

func (mu *MapString[K, T]) Get(i K) (t T) {
	mu.RLock()
	defer mu.RUnlock()
	ok := false

	if t, ok = mu.m[i]; ok {
		return t
	}
	return t
}

func (mu *MapString[K, T]) Add(i K, t T) {
	mu.Lock()
	defer mu.Unlock()
	mu.m[i] = t
}

func (mu *MapString[K, T]) Delete(i K) (t T) {
	mu.Lock()
	defer mu.Unlock()
	ok := false

	if t, ok = mu.m[i]; ok {
		delete(mu.m, i)
		return t
	}
	return t
}

func (mu *MapString[K, T]) Empty(t T) bool {
	return reflect.TypeOf(t) == reflect.TypeOf(interface{}(nil))
}
