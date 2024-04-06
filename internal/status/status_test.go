package status

import (
	"testing"

	"github.com/seanmcadam/ctx"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {

	status := New(ctx.New())

	_ = status
}
