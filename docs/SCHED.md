# Path scheduler

`internal/sched` is the scheduler from protocol section 8.7. It is
family-independent. The site loop owns one scheduler per remote site
and sends copies on the current selection.

## Config

`scheduler.adaptive` defaults to true. Quality thresholds, the 1000-ping
window, and ping rates are fixed spec constants. The reserved keys
`demote_loss_ratio`, `recover_loss_ratio`, `target_loss_ratio`,
`adapt_hold`, and `rank_hysteresis` stay rejected (`OVPN-E2007`).
Adaptive raise and lower of `m` is deferred.

## Redundancy

`scheduler.redundancy` maps to `m_extra`:

| `redundancy` | `m_extra` | Paths selected |
| --- | --- | --- |
| `n` | 0 | 1 |
| `n+1` | 1 | 2 |
| `n+m` | `m` | `1+m` |

`n` is the default. `m` is allowed only with `n+m`, where it is required
and must be at least 2. Supplying `m` with `n` or `n+1`, omitting `m`
with `n+m`, or setting `m` below 2 is `OVPN-E2001`. `m` stays fixed.

## Selection

One `Scheduler` owns one site. `New(m_extra, reg)` selects `1+m_extra`
paths. Adaptive ranking is the default.

When `adaptive` is true, a path is eligible when lifecycle is Up or
Probing and the quality band is usable: UP, MINOR_LOSS, or DEGRADED.
Ranking is usable band, then sampled before unsampled, then lower SRTT,
then lower path id. A better band replaces a worse band immediately.
SRTT hysteresis applies within a band only.

When `adaptive` is false, bands are still measured and reported.
Eligibility is lifecycle Up or Probing, and ranking is the draft.18
SRTT order: sampled before unsampled, then lower SRTT, then lower path
id.

Down, Connecting, Hello, and Closing are never selected.

The first selection, and every vacancy, fill immediately from the current
rank. `Observe` records one sample and re-ranks. A state or quality
change also re-ranks. There is no timer.

## Hysteresis

The challenger is the best eligible path that is not selected. The
incumbent is the worst currently selected path.

A sampled challenger replaces a sampled incumbent only when both are in
the same quality band (when adaptive) and the challenger is faster by
at least `max(10% of the incumbent SRTT, 2 ms)` on 3 consecutive
re-ranks. A difference equal to that margin counts. Two consecutive
samples that meet the margin do not replace. A sample that misses the
margin resets the count.

A sampled path replaces an unsampled incumbent immediately.

## Shortfall

If fewer eligible paths exist than `1+m_extra`, the scheduler selects
every eligible path and increments `sched_shortfall_total`.

## Site state

`site_state{site}` counts the paths that are eligible under the active
selection rule. When `adaptive` is true, that is quality-usable paths.
When `adaptive` is false, bands are report-only and the count is
lifecycle-Up paths. OK=0 when that count is at least `1+m_extra`,
DEGRADED=1 when the count is at least one but fewer than `1+m_extra`,
and DOWN=2 when the count is zero. Each transition logs `OVPN-W5006`
with `site`, `from`, and `to`.

## Metrics

Site wiring labels each series with the config site name:

- `sched_shortfall_total{site}`
- `sched_reselect_total{site}` — the selected set changed after the first selection
- `sched_selected_paths{site}` — gauge of the current selection size
- `sched_failovers_total{site}` — the rank-0 selected path changed after the first selection
- `sched_wasted_copies_total{site}` — counted by the site receive path
- `site_state{site}`

`sched_redundancy_level` and `sched_redundancy_changes_total` stay
defined. Adaptive raise and lower of `m` is deferred. The `direction`
label is `raise` or `lower`.

Selection vectors live in `testdata/sched/`. Quality ranking vectors
live in `testdata/quality/`.

## API

```go
package sched

func New(m int, reg *metrics.Registry) (*Scheduler, error)
func NewLabels(m int, reg *metrics.Registry, labels metrics.Labels) (*Scheduler, error)
func (s *Scheduler) SetAdaptive(v bool)
func (s *Scheduler) Observe(sample Sample) []uint32
func (s *Scheduler) ObserveAll(samples []Sample) []uint32
func (s *Scheduler) Selected() []uint32
func (s *Scheduler) Want() int
```
