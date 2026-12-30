// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"sync"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/wire"
)

const (
	MetricRTT         = "path_rtt_seconds"
	MetricLossRatio   = "path_loss_ratio"
	MetricTxBits      = "path_tx_bits_per_second"
	MetricRxBits      = "path_rx_bits_per_second"
	MetricPingsSent   = "path_pings_sent_total"
	MetricPingsLost   = "path_pings_lost_total"
	MetricInFlight    = "path_inflight"
	MetricInFlightCap = "path_inflight_cap"
	MetricLimiterRej  = "path_limiter_rejects_total"
	MetricEvents      = "path_events_total"

	defaultPingInterval = time.Second
	defaultPongTimeout  = 3 * time.Second
	defaultLostLimit    = 3
	bandwidthWindow     = time.Second

	rttAlpha  = 0.125
	rttBeta   = 0.25
	lossAlpha = 0.125
)

type pendingPing struct {
	seq      uint32
	ts       uint64
	deadline time.Time
}

type liveness struct {
	p         *Path
	mu        sync.Mutex
	seq       uint32
	pending   map[uint32]pendingPing
	srtt      time.Duration
	rttvar    time.Duration
	haveRTT   bool
	loss      float64
	haveLoss  bool
	consec    int
	interval  time.Duration
	timeout   time.Duration
	lostLimit int
	up        chan struct{}
	txBits    float64
	rxBits    float64
	lastTx    uint64
	lastRx    uint64
	lastRate  time.Time

	rttG   *metrics.Gauge
	lossG  *metrics.Gauge
	txBitG *metrics.Gauge
	rxBitG *metrics.Gauge
	sentC  *metrics.Counter
	lostC  *metrics.Counter
	inG    *metrics.Gauge
	capG   *metrics.Gauge
	rejC   *metrics.Counter
}

func (p *Path) prepareLiveness(opt Options) error {
	cap := opt.InFlightCap
	if cap == 0 {
		cap = defaultInFlightCap
	}
	if cap < minInFlightCap {
		return errCapTooSmall
	}
	interval := opt.PingInterval
	if interval <= 0 {
		interval = defaultPingInterval
	}
	timeout := opt.PongTimeout
	if timeout <= 0 {
		timeout = defaultPongTimeout
	}
	lost := opt.LostLimit
	if lost <= 0 {
		lost = defaultLostLimit
	}
	clock := opt.Clock
	if clock == nil {
		clock = realClock{}
	}
	p.clock = clock
	p.origin = clock.Now()
	p.lim = newLimiter(cap)
	p.events = make(chan PathEvent, 64)
	live := &liveness{
		p:         p,
		pending:   make(map[uint32]pendingPing),
		interval:  interval,
		timeout:   timeout,
		lostLimit: lost,
		up:        make(chan struct{}, 1),
		lastRate:  clock.Now(),
	}
	if err := live.register(opt.Registry, p.name, p.family, cap); err != nil {
		return err
	}
	p.live = live
	return nil
}

func (l *liveness) register(r *metrics.Registry, path, family string, cap int) error {
	if r == nil {
		return nil
	}
	fam := metrics.Labels{"path": path, "family": family}
	plain := metrics.Labels{"path": path}
	var err error
	if l.rttG, err = r.Gauge(MetricRTT, fam); err != nil {
		return err
	}
	if l.lossG, err = r.Gauge(MetricLossRatio, fam); err != nil {
		return err
	}
	if l.txBitG, err = r.Gauge(MetricTxBits, fam); err != nil {
		return err
	}
	if l.rxBitG, err = r.Gauge(MetricRxBits, fam); err != nil {
		return err
	}
	if l.sentC, err = r.Counter(MetricPingsSent, fam); err != nil {
		return err
	}
	if l.lostC, err = r.Counter(MetricPingsLost, fam); err != nil {
		return err
	}
	if l.inG, err = r.Gauge(MetricInFlight, plain); err != nil {
		return err
	}
	if l.capG, err = r.Gauge(MetricInFlightCap, plain); err != nil {
		return err
	}
	if l.rejC, err = r.Counter(MetricLimiterRej, plain); err != nil {
		return err
	}
	l.capG.Set(float64(cap))
	return nil
}

func (p *Path) liveLoop() {
	defer p.wg.Done()
	if p.logger != nil {
		defer p.logger.Recover()
	}
	for {
		select {
		case <-p.closed:
			return
		case <-p.live.up:
			p.live.session()
		}
	}
}

func (l *liveness) noteUp() {
	select {
	case l.up <- struct{}{}:
	default:
	}
	l.p.emit(EventUp)
}

func (l *liveness) session() {
	l.mu.Lock()
	l.pending = make(map[uint32]pendingPing)
	l.consec = 0
	l.mu.Unlock()
	nextPing := l.p.clock.Now()
	nextRate := l.p.clock.Now().Add(bandwidthWindow)
	for {
		if l.p.isClosed() || l.p.State() != StateUp {
			return
		}
		now := l.p.clock.Now()
		l.expire(now)
		if l.p.State() != StateUp {
			return
		}
		if !now.Before(nextPing) {
			l.sendPing()
			nextPing = now.Add(l.interval)
		}
		if !now.Before(nextRate) {
			l.sampleRate(now)
			nextRate = now.Add(bandwidthWindow)
		}
		wait := l.interval
		if d := nextPing.Sub(now); d > 0 && d < wait {
			wait = d
		}
		if d := nextRate.Sub(now); d > 0 && d < wait {
			wait = d
		}
		if wait <= 0 {
			wait = time.Millisecond
		}
		select {
		case <-l.p.closed:
			return
		case <-l.p.clock.After(wait):
		}
	}
}

func (l *liveness) sendPing() {
	if !l.p.lim.TryAcquire() {
		l.p.noteSaturated()
		return
	}
	l.mu.Lock()
	l.seq++
	seq := l.seq
	ts := l.p.timestamp()
	l.pending[seq] = pendingPing{seq: seq, ts: ts, deadline: l.p.clock.Now().Add(l.timeout)}
	l.mu.Unlock()
	f := &wire.Frame{
		Header: wire.Header{
			Version:   wire.Version1,
			Type:      wire.TypePing,
			PathID:    uint16(l.p.id),
			Session:   l.p.session,
			Timestamp: ts,
		},
		Ping: wire.Ping{Sequence: seq},
	}
	select {
	case <-l.p.closed:
		l.p.lim.Release()
	case l.p.sendCh <- f:
		if l.sentC != nil {
			l.sentC.Inc()
		}
		l.noteInflight()
	default:
		l.mu.Lock()
		delete(l.pending, seq)
		l.mu.Unlock()
		l.p.lim.Release()
		l.p.noteSaturated()
	}
}

func (l *liveness) handle(f *wire.Frame) bool {
	switch f.Type {
	case wire.TypePing:
		if l.p.State() == StateUp {
			l.reply(f)
		}
		return true
	case wire.TypePong:
		l.onPong(f)
		return true
	default:
		return false
	}
}

func (l *liveness) reply(f *wire.Frame) {
	pong := &wire.Frame{
		Header: wire.Header{
			Version:   wire.Version1,
			Type:      wire.TypePong,
			PathID:    uint16(l.p.id),
			Session:   l.p.session,
			Timestamp: f.Timestamp,
		},
		Ping: wire.Ping{Sequence: f.Ping.Sequence},
	}
	select {
	case <-l.p.closed:
	case l.p.sendCh <- pong:
	default:
	}
}

func (l *liveness) onPong(f *wire.Frame) {
	l.mu.Lock()
	pend, ok := l.pending[f.Ping.Sequence]
	if !ok || pend.ts != f.Timestamp {
		l.mu.Unlock()
		return
	}
	delete(l.pending, f.Ping.Sequence)
	l.consec = 0
	l.mu.Unlock()
	l.p.lim.Release()
	l.noteInflight()
	rtt := time.Duration(l.p.timestamp()-f.Timestamp) * time.Microsecond
	if rtt < 0 {
		rtt = 0
	}
	l.noteRTT(rtt)
	l.noteLoss(0)
}

func (l *liveness) expire(now time.Time) {
	l.mu.Lock()
	var lost []pendingPing
	for seq, pend := range l.pending {
		if !now.Before(pend.deadline) {
			lost = append(lost, pend)
			delete(l.pending, seq)
		}
	}
	l.mu.Unlock()
	for range lost {
		l.p.lim.Release()
		l.noteInflight()
		if l.lostC != nil {
			l.lostC.Inc()
		}
		l.noteLoss(1)
		l.mu.Lock()
		l.consec++
		consec := l.consec
		limit := l.lostLimit
		l.mu.Unlock()
		l.p.emit(EventLoss)
		if l.p.logger != nil {
			l.p.logger.Warning(msgcode.PathLoss, "path", "loss", "", "path", l.p.name)
		}
		if consec >= limit {
			l.p.goDown("ping timeout")
			return
		}
	}
}

func (p *Path) goDown(reason string) {
	if p.hs != nil {
		p.hs.setState(StateClosing)
		p.hs.setState(StateDown)
		p.hs.signalDown()
	}
	p.emit(EventDown)
	if p.logger != nil {
		p.logger.Error(msgcode.PathDown, "path", reason, "", "path", p.name, "reason", reason)
	}
}

func (l *liveness) noteRTT(sample time.Duration) {
	l.mu.Lock()
	if !l.haveRTT {
		l.srtt = sample
		l.rttvar = sample / 2
		l.haveRTT = true
	} else {
		delta := l.srtt - sample
		if delta < 0 {
			delta = -delta
		}
		l.rttvar = time.Duration((1-rttBeta)*float64(l.rttvar) + rttBeta*float64(delta))
		l.srtt = time.Duration((1-rttAlpha)*float64(l.srtt) + rttAlpha*float64(sample))
	}
	srtt := l.srtt
	l.mu.Unlock()
	if l.rttG != nil {
		l.rttG.Set(srtt.Seconds())
	}
	l.p.emit(EventRTT)
}

func (l *liveness) noteLoss(sample float64) {
	l.mu.Lock()
	if !l.haveLoss {
		l.loss = sample
		l.haveLoss = true
	} else {
		l.loss = (1-lossAlpha)*l.loss + lossAlpha*sample
	}
	loss := l.loss
	l.mu.Unlock()
	if l.lossG != nil {
		l.lossG.Set(loss)
	}
}

func (l *liveness) sampleRate(now time.Time) {
	l.p.byteMu.Lock()
	tx := l.p.txBytes
	rx := l.p.rxBytes
	l.p.byteMu.Unlock()

	l.mu.Lock()
	elapsed := now.Sub(l.lastRate).Seconds()
	if elapsed <= 0 {
		l.mu.Unlock()
		return
	}
	l.txBits = float64(tx-l.lastTx) * 8 / elapsed
	l.rxBits = float64(rx-l.lastRx) * 8 / elapsed
	txBits, rxBits := l.txBits, l.rxBits
	l.lastTx, l.lastRx, l.lastRate = tx, rx, now
	l.mu.Unlock()
	if l.txBitG != nil {
		l.txBitG.Set(txBits)
	}
	if l.rxBitG != nil {
		l.rxBitG.Set(rxBits)
	}
}

func (l *liveness) noteInflight() {
	if l.inG != nil {
		l.inG.Set(float64(l.p.lim.inflight()))
	}
}

func (p *Path) timestamp() uint64 {
	if p.clock == nil {
		return 0
	}
	d := p.clock.Now().Sub(p.origin)
	if d < 0 {
		return 0
	}
	return uint64(d.Microseconds())
}

func (p *Path) emit(kind PathEventKind) {
	if p.events == nil {
		return
	}
	ev := PathEvent{Path: p.id, Kind: kind, Stats: p.Stats(), At: p.clock.Now()}
	if p.reg != nil {
		c, err := p.reg.Counter(MetricEvents, metrics.Labels{"path": p.name, "kind": kind.String()})
		if err == nil {
			c.Inc()
		}
	}
	select {
	case p.events <- ev:
	default:
	}
}

func (p *Path) noteSaturated() {
	if p.live != nil && p.live.rejC != nil {
		p.live.rejC.Inc()
	}
	p.emit(EventSaturated)
	if p.logger != nil {
		p.logger.Warning(msgcode.PathSaturated, "path", "saturated", "", "path", p.name)
	}
}

// Stats returns a snapshot of path liveness and rates.
func (p *Path) Stats() PathStats {
	st := PathStats{
		ID:      p.id,
		State:   PathState(p.State()),
		Updated: time.Now(),
	}
	if p.clock != nil {
		st.Updated = p.clock.Now()
	}
	if p.lim != nil {
		st.InFlight = p.lim.inflight()
		st.InFlightCap = p.lim.capacity()
	}
	p.byteMu.Lock()
	st.TxFrames = p.txFrames
	st.RxFrames = p.rxFrames
	p.byteMu.Unlock()
	if p.live != nil {
		p.live.mu.Lock()
		st.SRTT = p.live.srtt
		st.HaveRTT = p.live.haveRTT
		st.RTTVar = p.live.rttvar
		st.LossRatio = p.live.loss
		st.TxBitsPerS = p.live.txBits
		st.RxBitsPerS = p.live.rxBits
		p.live.mu.Unlock()
	}
	return st
}

// Events is the parent signal channel.
func (p *Path) Events() <-chan PathEvent {
	if p.events == nil {
		return nil
	}
	return p.events
}
