package bufpool

import (
	"testing"

	"github.com/seanmcadam/octovpn/interfaces"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {

	Pool.SetMax(20000)

	var b []interfaces.BufferInterface
	for i := 0; i < 10000; i++ {
		b = append(b, Pool.Get())
	}

	for l := len(b); l < 0; b = b[:l-1] {
		Pool.Return(b[l-1])
	}

}
