// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"sync"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/underlay"
	"github.com/seanmcadam/octovpn/internal/wire"
)

const (
	mtuBase           = 1200
	mtuProbeTimeout   = time.Second
	mtuTries          = 3
	mtuHeartbeatEvery = 30 * time.Second
	mtuRetryEvery     = 30 * time.Second
	defaultProbeEvery = 10 * time.Minute

	// MTU state values for path_mtu_state.
	MTUUnknown      = 0
	MTUProbing      = 1
	MTUConfirmed    = 2
	MTURevalidating = 3
	MTUFailed       = 4

	MetricRxMTU        = "path_rx_mtu_bytes"
	MetricTxPayloadMTU = "path_tx_payload_mtu_bytes"
	MetricRxPayloadMTU = "path_rx_payload_mtu_bytes"
	MetricMTUState     = "path_mtu_state"
	MetricMTUSent      = "path_mtu_probes_sent_total"
	MetricMTUAcked     = "path_mtu_probes_acked_total"
	MetricMTULost      = "path_mtu_probes_lost_total"
	MetricMTUChanges   = "path_mtu_changes_total"
)

// protectorOverhead is 0 until an auth or crypto plug-in is present.
const protectorOverhead = 0

type mtuEngine struct {
	p *Path

	mu         sync.Mutex
	txState    int
	rxState    int
	txMTU      int
	rxMTU      int
	confirmed  bool
	seq        uint32
	waitSeq    uint32
	waitCh     chan struct{}
	kick       chan struct{}
	probeEvery time.Duration
	upper      int
	linkSeen   int
	lastSearch time.Time

	rxG, txPay, rxPay, txStateG, rxStateG *metrics.Gauge
	sent, acked, lost, txChg, rxChg       *metrics.Counter
}

func (p *Path) prepareMTU(opt Options) error {
	if p.hs == nil {
		return nil
	}
	every := opt.ProbeInterval
	if every <= 0 {
		every = defaultProbeEvery
	}
	m := &mtuEngine{
		p:          p,
		kick:       make(chan struct{}, 1),
		probeEvery: every,
		upper:      p.TxMTU(),
		linkSeen:   p.LinkMTU(),
		rxState:    MTUUnknown,
	}
	p.mtu = m
	if p.reg == nil {
		return nil
	}
	fam := metrics.Labels{"path": p.name, "family": p.family}
	var err error
	if m.rxG, err = p.reg.Gauge(MetricRxMTU, fam); err != nil {
		return err
	}
	if m.txPay, err = p.reg.Gauge(MetricTxPayloadMTU, fam); err != nil {
		return err
	}
	if m.rxPay, err = p.reg.Gauge(MetricRxPayloadMTU, fam); err != nil {
		return err
	}
	if m.txStateG, err = p.reg.Gauge(MetricMTUState, metrics.Labels{"path": p.name, "direction": "tx"}); err != nil {
		return err
	}
	if m.rxStateG, err = p.reg.Gauge(MetricMTUState, metrics.Labels{"path": p.name, "direction": "rx"}); err != nil {
		return err
	}
	if m.sent, err = p.reg.Counter(MetricMTUSent, fam); err != nil {
		return err
	}
	if m.acked, err = p.reg.Counter(MetricMTUAcked, fam); err != nil {
		return err
	}
	if m.lost, err = p.reg.Counter(MetricMTULost, fam); err != nil {
		return err
	}
	if m.txChg, err = p.reg.Counter(MetricMTUChanges, metrics.Labels{"path": p.name, "direction": "tx"}); err != nil {
		return err
	}
	if m.rxChg, err = p.reg.Counter(MetricMTUChanges, metrics.Labels{"path": p.name, "direction": "rx"}); err != nil {
		return err
	}
	m.setTxState(MTUUnknown)
	m.setRxState(MTUUnknown)
	return nil
}

func (p *Path) startMTU() {
	if p.mtu == nil {
		return
	}
	if p.onTCP() {
		p.mtu.confirmTCP()
	}
	p.wg.Add(1)
	go p.mtu.loop()
}

func (m *mtuEngine) confirmTCP() {
	cap := pathMTU(m.p.maxMTU, m.p.LinkMTU(), m.p.family)
	m.p.txMTU.Store(int32(cap))
	m.p.linkMTU.Store(int32(m.p.LinkMTU()))
	m.mu.Lock()
	m.confirmed = true
	m.txMTU = cap
	m.rxMTU = cap
	m.mu.Unlock()
	m.setTxState(MTUConfirmed)
	m.setRxState(MTUConfirmed)
	m.p.stats.setMTU(m.p.LinkMTU(), cap)
	if m.rxG != nil {
		m.rxG.Set(float64(cap))
	}
	if m.txPay != nil {
		m.txPay.Set(float64(payloadMTU(cap)))
	}
	if m.rxPay != nil {
		m.rxPay.Set(float64(payloadMTU(cap)))
	}
	if tcp, ok := m.p.tcp.(*underlay.TCP); ok {
		tcp.SetFrameCap(cap)
	}
}

// Selectable reports whether the scheduler may use this path.
// A handshake path stays unselectable until the first MTU search confirms
// a send MTU. Revalidating paths stay selectable. Failed paths do not.
func (p *Path) Selectable() bool {
	if p == nil || p.Closed() {
		return false
	}
	if p.State() != StateUp {
		return false
	}
	if p.mtu == nil {
		return true
	}
	p.mtu.mu.Lock()
	defer p.mtu.mu.Unlock()
	return p.mtu.confirmed && p.mtu.txState != MTUFailed
}

func (m *mtuEngine) loop() {
	defer m.p.wg.Done()
	if m.p.logger != nil {
		defer m.p.logger.Recover()
	}
	for {
		if m.p.isClosed() {
			return
		}
		if m.p.State() != StateUp {
			// Do not arm the path clock before Up. Handshake tests wait
			// for a single clock timer. Hello completion kicks this wait.
			select {
			case <-m.p.closed:
				return
			case <-m.kick:
			}
			continue
		}
		if m.p.onTCP() {
			m.confirmTCP()
			select {
			case <-m.p.closed:
				return
			case <-m.kick:
			}
			continue
		}
		m.mu.Lock()
		again := m.confirmed
		m.mu.Unlock()
		m.runSearch(again)
		if m.p.isClosed() {
			return
		}
		m.mu.Lock()
		failed := m.txState == MTUFailed
		m.mu.Unlock()
		if failed {
			if !m.sleep(mtuRetryEvery) {
				return
			}
			continue
		}
		if !m.hold() {
			return
		}
	}
}

func (m *mtuEngine) runSearch(revalidate bool) {
	m.refreshUpper()
	m.mu.Lock()
	if revalidate && m.confirmed {
		m.setTxStateLocked(MTURevalidating)
	} else {
		m.setTxStateLocked(MTUProbing)
	}
	upper := m.upper
	m.mu.Unlock()

	if upper < mtuBase {
		m.failBase()
		return
	}
	if !m.probeSize(mtuBase) {
		m.failBase()
		return
	}
	low, high := mtuBase, upper
	for low < high {
		if m.p.isClosed() || m.p.State() != StateUp {
			return
		}
		if m.p.active().LinkMTU() != m.p.LinkMTU() {
			m.runSearch(revalidate)
			return
		}
		mid := (low + high + 1) / 2
		if m.probeSize(mid) {
			low = mid
		} else {
			high = mid - 1
		}
	}
	m.confirmTx(low)
}

func (m *mtuEngine) heartbeat(size int) bool {
	if m.p.isClosed() {
		return false
	}
	if m.sendProbe(size) && m.waitAck() {
		return true
	}
	m.noteLost()
	return false
}

func (m *mtuEngine) probeSize(size int) bool {
	for try := 0; try < mtuTries; try++ {
		if m.p.isClosed() {
			return false
		}
		if m.sendProbe(size) && m.waitAck() {
			return true
		}
		m.noteLost()
	}
	return false
}

func (m *mtuEngine) sendProbe(size int) bool {
	if size < wire.HeaderSize+8 {
		return false
	}
	pad := size - wire.HeaderSize - 8
	m.mu.Lock()
	m.seq++
	seq := m.seq
	m.waitSeq = seq
	m.waitCh = make(chan struct{})
	m.mu.Unlock()
	frame := &wire.Frame{
		Header: wire.Header{
			Version:   wire.Version1,
			Type:      wire.TypeMTUProbe,
			Session:   m.p.session,
			PathID:    uint16(m.p.id),
			Timestamp: m.p.timestamp(),
		},
		MTUProbe: wire.MTUProbe{
			Sequence:   seq,
			Direction:  0,
			ProbedSize: uint16(size),
			Padding:    make([]byte, pad),
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := m.p.Send(ctx, frame); err != nil {
		return false
	}
	if m.sent != nil {
		m.sent.Inc()
	}
	return true
}

func (m *mtuEngine) waitAck() bool {
	m.mu.Lock()
	ch := m.waitCh
	m.mu.Unlock()
	if ch == nil {
		return false
	}
	timer := m.p.clock.After(mtuProbeTimeout)
	select {
	case <-m.p.closed:
		return false
	case <-ch:
		return true
	case <-timer:
		return false
	}
}

func (m *mtuEngine) handle(frame *wire.Frame, rawLen int) bool {
	if frame == nil {
		return false
	}
	switch frame.Type {
	case wire.TypeMTUProbe:
		m.onProbe(frame, rawLen)
		return true
	case wire.TypeMTUProbeAck:
		m.onAck(frame)
		return true
	default:
		return false
	}
}

func (m *mtuEngine) onProbe(frame *wire.Frame, rawLen int) {
	if frame.MTUProbe.Direction != 0 {
		return
	}
	if rawLen != int(frame.MTUProbe.ProbedSize) {
		return
	}
	ack := &wire.Frame{
		Header: wire.Header{
			Version:   wire.Version1,
			Type:      wire.TypeMTUProbeAck,
			Session:   m.p.session,
			PathID:    uint16(m.p.id),
			Timestamp: frame.Timestamp,
		},
		MTUProbe: wire.MTUProbe{
			Sequence:   frame.MTUProbe.Sequence,
			Direction:  0,
			ProbedSize: frame.MTUProbe.ProbedSize,
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = m.p.Send(ctx, ack)
	m.noteRx(rawLen)
}

func (m *mtuEngine) onAck(frame *wire.Frame) {
	if frame.MTUProbe.Direction != 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if frame.MTUProbe.Sequence != m.waitSeq || m.waitCh == nil {
		return
	}
	select {
	case <-m.waitCh:
	default:
		close(m.waitCh)
	}
	if m.acked != nil {
		m.acked.Inc()
	}
}

func (m *mtuEngine) noteRx(size int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	changed := size > m.rxMTU
	if !changed && m.rxState == MTUConfirmed {
		return
	}
	if changed {
		m.rxMTU = size
		if m.rxG != nil {
			m.rxG.Set(float64(size))
		}
		if m.rxPay != nil {
			m.rxPay.Set(float64(payloadMTU(size)))
		}
		if m.rxChg != nil {
			m.rxChg.Inc()
		}
		m.logChanged("rx", size)
		m.p.emit(EventMTUChanged)
	}
	m.setRxStateLocked(MTUConfirmed)
}

func (m *mtuEngine) confirmTx(size int) {
	m.mu.Lock()
	prev := m.txMTU
	had := m.confirmed
	m.txMTU = size
	m.confirmed = true
	m.lastSearch = m.p.clock.Now()
	m.setTxStateLocked(MTUConfirmed)
	m.mu.Unlock()
	m.p.txMTU.Store(int32(size))
	if m.p.stats != nil && m.p.stats.txMTU != nil {
		m.p.stats.txMTU.Set(float64(size))
	}
	if m.txPay != nil {
		m.txPay.Set(float64(payloadMTU(size)))
	}
	if !had || prev != size {
		if had && m.txChg != nil {
			m.txChg.Inc()
		} else if !had && m.txChg != nil {
			m.txChg.Inc()
		}
		m.logChanged("tx", size)
		m.p.emit(EventMTUChanged)
	}
}

func (m *mtuEngine) failBase() {
	m.mu.Lock()
	m.confirmed = false
	m.setTxStateLocked(MTUFailed)
	m.mu.Unlock()
	if m.p.logger != nil {
		m.p.logger.Warning(msgcode.PathMtuProbeFailed, "path", "MTUProbeFailed", "", "path", m.p.name)
	}
	m.p.emit(EventMTUProbeFailed)
}

func (m *mtuEngine) hold() bool {
	misses := 0
	nextBeat := m.p.clock.Now().Add(mtuHeartbeatEvery)
	for {
		if m.p.isClosed() {
			return false
		}
		if m.p.State() != StateUp {
			return true
		}
		if m.linkChanged() || m.takeKick() {
			m.runSearch(true)
			misses = 0
			nextBeat = m.p.clock.Now().Add(mtuHeartbeatEvery)
			continue
		}
		m.mu.Lock()
		due := m.lastSearch.Add(m.probeEvery)
		m.mu.Unlock()
		now := m.p.clock.Now()
		if !now.Before(due) {
			m.runSearch(true)
			misses = 0
			nextBeat = m.p.clock.Now().Add(mtuHeartbeatEvery)
			continue
		}
		wait := nextBeat.Sub(now)
		if wait < 0 {
			wait = 0
		}
		if wait > 200*time.Millisecond {
			wait = 200 * time.Millisecond
		}
		if !m.sleepOrKick(wait) {
			if m.p.isClosed() {
				return false
			}
			continue
		}
		if m.p.clock.Now().Before(nextBeat) {
			continue
		}
		m.mu.Lock()
		size := m.txMTU
		m.mu.Unlock()
		if size <= 0 {
			return true
		}
		if m.heartbeat(size) {
			misses = 0
		} else if m.p.State() == StateUp {
			misses++
			if misses >= 3 {
				m.runSearch(true)
				misses = 0
			}
		}
		nextBeat = m.p.clock.Now().Add(mtuHeartbeatEvery)
	}
}

func (m *mtuEngine) linkChanged() bool {
	link := m.p.active().LinkMTU()
	m.mu.Lock()
	defer m.mu.Unlock()
	if link == m.linkSeen {
		return false
	}
	m.linkSeen = link
	m.p.linkMTU.Store(int32(link))
	if m.p.stats != nil {
		m.p.stats.setMTU(link, m.txMTU)
	}
	return true
}

func (m *mtuEngine) refreshUpper() {
	link := m.p.active().LinkMTU()
	upper := pathMTU(m.p.maxMTU, link, m.p.family)
	m.mu.Lock()
	m.upper = upper
	m.linkSeen = link
	m.mu.Unlock()
	m.p.linkMTU.Store(int32(link))
	// During search the write path may send probes up to the upper bound.
	m.mu.Lock()
	confirmed := m.confirmed
	tx := m.txMTU
	m.mu.Unlock()
	if !confirmed {
		m.p.txMTU.Store(int32(upper))
	} else if tx > 0 {
		m.p.txMTU.Store(int32(tx))
	}
}

func (m *mtuEngine) noteTooBig() {
	m.kickSearch()
}

func (m *mtuEngine) kickSearch() {
	select {
	case m.kick <- struct{}{}:
	default:
	}
}

func (m *mtuEngine) takeKick() bool {
	select {
	case <-m.kick:
		return true
	default:
		return false
	}
}

func (m *mtuEngine) noteLost() {
	if m.lost != nil {
		m.lost.Inc()
	}
}

func (m *mtuEngine) sleep(d time.Duration) bool {
	timer := m.p.clock.After(d)
	select {
	case <-m.p.closed:
		return false
	case <-timer:
		return true
	}
}

func (m *mtuEngine) sleepOrKick(d time.Duration) bool {
	timer := m.p.clock.After(d)
	select {
	case <-m.p.closed:
		return false
	case <-m.kick:
		return false
	case <-timer:
		return true
	}
}

func (m *mtuEngine) setTxState(v int) {
	m.mu.Lock()
	m.setTxStateLocked(v)
	m.mu.Unlock()
}

func (m *mtuEngine) setRxState(v int) {
	m.mu.Lock()
	m.setRxStateLocked(v)
	m.mu.Unlock()
}

func (m *mtuEngine) setTxStateLocked(v int) {
	m.txState = v
	if m.txStateG != nil {
		m.txStateG.Set(float64(v))
	}
}

func (m *mtuEngine) setRxStateLocked(v int) {
	m.rxState = v
	if m.rxStateG != nil {
		m.rxStateG.Set(float64(v))
	}
}

func (m *mtuEngine) logChanged(dir string, size int) {
	if m.p.logger != nil {
		m.p.logger.Info(msgcode.PathMtuChanged, "path", "MTUChanged", "", "path", m.p.name, "direction", dir, "mtu", size)
	}
}

func payloadMTU(frame int) int {
	n := frame - protectorOverhead - wire.HeaderSize
	if n < 0 {
		return 0
	}
	return n
}

// TxPayloadMTU is the confirmed send payload MTU, or 0 before confirmation.
func (p *Path) TxPayloadMTU() int {
	if p.mtu == nil {
		return payloadMTU(p.TxMTU())
	}
	p.mtu.mu.Lock()
	defer p.mtu.mu.Unlock()
	if !p.mtu.confirmed {
		return 0
	}
	return payloadMTU(p.mtu.txMTU)
}
