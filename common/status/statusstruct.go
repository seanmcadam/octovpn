package status

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
)


//
//
//

type StatusStruct struct {
	cx     *ctx.Ctx
	status Status
	ch     chan *Status
}

func New(cx *ctx.Ctx) (ls *StatusStruct) {
	ls = &StatusStruct{
		cx:     cx,
		status: StatusInit,
		ch:     make(chan *Status, 1),
	}

	go ls.goRun()

	return ls
}

func (lss *StatusStruct) goRun() {
	select {
	case <-lss.cx.DoneChan():
		close(lss.ch)
	}
}

func (lss *StatusStruct) GetCh() chan *Status {
	if lss == nil {
		loggy.FatalfStack("nil pointer")
	}

	return lss.ch
}

func (lss *StatusStruct) Get() Status {
	if lss == nil {
		loggy.FatalfStack("nil pointer")
	}

	if !lss.cx.Done() {
		return lss.status
	}
	return StatusClosed
}

func (lss *StatusStruct) Set(s Status) {
	if lss == nil {
		loggy.FatalfStack("nil pointer")
	}

	if !lss.cx.Done() {
		if s != lss.status {
			lss.status = s
			ls := s
			select {
			case lss.ch <- &ls:
			default:
				loggy.Warnf("Status Chan is backed up, waiting...")
				go func() {
					lss.ch <- &ls
				}()
			}
		}
	}
}
