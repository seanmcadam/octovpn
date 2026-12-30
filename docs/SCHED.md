# Path scheduler

`internal/sched` is the scheduler from protocol section 8.7. It is
family-independent. The site loop owns one scheduler per remote site
and sends copies on the current selection.

## Redundancy

`scheduler.redundancy` maps to `m_extra`:

| `redundancy` | `m_extra` | Paths selected |
| --- | --- | --- |
| `n` | 0 | 1 |
| `n+1` | 1 | 2 |
| `n+m` | `m` | `1+m` |

`n` is the default. `m` is allowed only with `n+m`, where it is required
and must be at least 2. Supplying `m` with `n` or `n+1`, omitting `m`
with `n+m`, or setting `m` below 2 is `OVPN-E2001`.

## Selection

One `Scheduler` owns one site. `New(m_extra, reg)` selects `1+m_extra`
paths.

A path is eligible in state Up or Probing. Down, Connecting, Hello, and
Closing are never selected.

Ranking uses SRTT only:

1. A path with an RTT sample ranks before a path with none.
2. Among sampled paths, lower SRTT ranks first.
3. Equal SRTT, or two paths with no sample, ranks the lower path ID first.

The first selection, and every vacancy, fill immediately from the current
rank. `Observe` records one sample and re-ranks. A state change also
re-ranks. There is no timer.

## Hysteresis

The challenger is the best eligible path that is not selected. The
incumbent is the worst currently selected path.

A sampled challenger replaces a sampled incumbent only when it is faster
by at least `max(10% of the incumbent SRTT, 2 ms)` on 3 consecutive
re-ranks. A difference equal to that margin counts. Two consecutive
samples that meet the margin do not replace. A sample that misses the
margin resets the count.

A sampled path replaces an unsampled incumbent immediately.

## Shortfall

If fewer eligible paths exist than `1+m_extra`, the scheduler selects
every eligible path and increments `sched_shortfall_total`.

## Metrics

Site wiring labels each series with the config site name:

- `sched_shortfall_total{site}`
- `sched_reselect_total{site}` — the selected set changed after the first selection
- `sched_selected_paths{site}` — gauge of the current selection size
- `sched_failovers_total{site}` — the rank-0 selected path changed after the first selection
- `sched_wasted_copies_total{site}` — counted by the site receive path

Selection vectors live in `testdata/sched/`.

## API

```go
package sched

func New(m int, reg *metrics.Registry) (*Scheduler, error)
func NewLabels(m int, reg *metrics.Registry, labels metrics.Labels) (*Scheduler, error)
func (s *Scheduler) Observe(sample Sample) []uint32
func (s *Scheduler) ObserveAll(samples []Sample) []uint32
func (s *Scheduler) Selected() []uint32
func (s *Scheduler) Want() int
```

`Scheduler` has no internal lock. `Observe` is not safe for concurrent use.
