package ping

import (
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/datatypes"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {
	ping := New(ctx.New(), time.Second, time.Second)
	b := <-ping.RecvCh()
	if b.GetDest() != datatypes.PD_Protocol {
		t.Errorf("Bad Dest")
	}
	if b.GetName() != datatypes.PN_Count {
		t.Errorf("Bad Name")
	}
	ping.Close()
}
