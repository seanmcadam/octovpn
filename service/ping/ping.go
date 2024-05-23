package ping

import (
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

const maxInflightPings = 10

type pingTracker struct {
	dps       *data.DataPingStruct
	timeafter *time.Timer
}

type PingStruct struct {
	layers.LayerStruct
	counter     *counter.CounterStruct[uint64]
	pings       *lockmgr.MapLockUint[uint64, *pingTracker]
	pingtimeout time.Duration
	pingfreq    time.Duration
	pingtimer   *time.Timer
}

// func New(cx *ctx.Ctx, pingfreq time.Duration, pingtimeout time.Duration) (ping interfaces.LayerInterface) {
func New(cx *ctx.Ctx, config *settings.ConfigPingStruct) (ping interfaces.LayerInterface) {
	vpnerrors.CheckForNilFatal(cx)

	if config != nil {
		if config.Inactive != nil && *config.Inactive {
			loggy.FatalStack("Ping New() but inactive...")
		}
	} else {
		config, _ = settings.NewConfigPing(nil, nil, nil)
	}

	ps := &PingStruct{
		counter:     counter.New64(cx),
		pingfreq:    time.Millisecond * time.Duration(config.Freq()),
		pingtimeout: time.Millisecond * time.Duration(config.Timeout()),
	}

	ps.pings = lockmgr.NewMapLockUint[uint64, *pingTracker]()
	ps.LayerInit(cx, datatypes.PD_Local, "Ping")
	ps.AddDefault(ps.defaulthandle)
	ps.Start()
	return ps

}

func (ps *PingStruct) register() {
	vpnerrors.CheckForNilFatal(ps)
	ps.RegisterWithParent(datatypes.PD_Local, datatypes.PN_Ping)
	ps.RegisterWithParent(datatypes.PD_Local, datatypes.PN_Pong)
}

func (ps *PingStruct) Start() (err error) {
	vpnerrors.CheckForNilFatal(ps)
	loggy.Debugf("[%d]Ping Started", ps.S)
	ps.register()

	// Start pining one second
	ps.pingtimer = time.AfterFunc(time.Second, func() { ps.pingTimer() })

	return nil
}

func (ps *PingStruct) defaulthandle(l interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(ps); err == nil {
		return err
	}
	vpnerrors.CheckForNilFatal(l)
	vpnerrors.CheckForNilFatal(b)

	pname := b.GetName()
	switch pname {
	case datatypes.PN_Ping:
		ps.handleping(b)
	case datatypes.PN_Pong:
		ps.handlepong(b)
	default:
		return vpnerrors.NewErrPingBadArgs("GetName() returned %s", pname.String())
	}
	return nil
}

// --
// Send Pong back
// Recycle the buffer
// --
func (ps *PingStruct) handleping(b interfaces.BufferInterface) {
	vpnerrors.CheckForNilFatal(ps)
	vpnerrors.CheckForNilFatal(b)
	b.SetName(datatypes.PN_Pong)
	b.SetDest(datatypes.PD_Remote)
	ps.SendToParent(b)

	// c := b.PopCopy().GetCount()
	// loggy.Debugf("%s PING(%d) -> PONG", ps.Id(), c)
}

func (ps *PingStruct) handlepong(b interfaces.BufferInterface) {
	vpnerrors.CheckForNilFatal(ps)
	vpnerrors.CheckForNilFatal(b)
	defer bufpool.Pool.Return(b)
	pc, _ := b.PopCopy()
	if pong, ok := pc.(*data.DataPongStruct); ok {
		c := pong.GetCount()
		if pt := ps.pings.Delete(c); pt != nil {
			ps.pingtimer.Stop()
			//
			// Update stats @HERE
			//
		} else {
			loggy.Errorf("%s Ping[%c] already tracked", ps.Id(), c)
		}
		return
	}
	loggy.Errorf("ERROR bad data type for Pong: %t", pc)
}

// --
// Timeout Function, which puts the count on to the timeoutchan
func (ps *PingStruct) timeout(c uint64) {
	vpnerrors.CheckForNilFatal(ps)
	if pt := ps.pings.Delete(c); pt != nil {
		buf := bufpool.Pool.Get()
		buf.Push(data.NewStatus(datatypes.PD_Local, datatypes.PS_Loss))
		buf.GetDest() // Error @HERE
		ps.SendToParent(buf)
		// loggy.Debug("%s PING(%d) Timeout ", ps.Id(), c)
	} else {
		loggy.Warnf("ping count:%d does not exists", c)
	}
}

func (ps *PingStruct) newTimer(c uint64) *time.Timer {
	vpnerrors.CheckForNilFatal(ps)
	f := func() {
		ps.timeout(c)
	}
	return time.AfterFunc(ps.pingtimeout, f)
}

func (ps *PingStruct) pingTimer() {
	vpnerrors.CheckForNilFatal(ps)
	c := ps.C.Next().Uint()
	buf := bufpool.Pool.Get()
	buf.Push(data.NewPing(datatypes.PD_Remote, c))
	buf.GetDest() // Error @HERE
	ps.SendToParent(buf)
	ps.pingtimer.Reset(ps.pingfreq)
	// loggy.Debugf("%s PING(%d) -> ", ps.Id(), c)
}
