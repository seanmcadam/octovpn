package lockmgr

import (
	"sync"
)

type Lifo[T any] struct {
	sync.Mutex
	arr []*T
}

func (mu *Lifo[T]) Pop() (pop *T) {
	mu.Lock()
	defer mu.Unlock()

	l := len(mu.arr)
	if l > 0 {
		pop = mu.arr[l-1]
		mu.arr = mu.arr[:l-1]
		return pop
	}
	return nil
}

func (mu *Lifo[T]) Push(new *T) {
	mu.Lock()
	defer mu.Unlock()
	mu.arr = append(mu.arr, new)
}
