package ping

import (
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {
	ping := New(ctx.New(), time.Second, time.Second)
	_ = ping
	time.Sleep(5 * time.Second)
}
