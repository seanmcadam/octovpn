package tracker

import (
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {

	cx := ctx.New()
	pst := New(cx, 3, time.Millisecond*200)
	pst.Close()

}
