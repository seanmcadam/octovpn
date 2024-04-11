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
	b := <-ping.ParentChan()
	if b.GetDest() != datatypes.PD_Local {
		t.Errorf("Bad Dest:%s", b.GetDest().String())
	}
	if b.GetName() != datatypes.PN_Ping {
		t.Errorf("Bad Name:%s", b.GetName().String())
	}
	ping.Close()
}
