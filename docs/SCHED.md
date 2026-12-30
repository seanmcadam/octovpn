# Path scheduler

`internal/sched` is the M12 scheduler. It is family-independent. M13
wires it into the site loop. Until then the site loop does not call it.

## Selection

One `Scheduler` owns one site. `New(m, reg)` selects `1+m` paths. `m`
must be >= 0.

A path is eligible only in state Up. Probing is reported as Up.
Down, Connecting, Hello, and Closing are never selected.

Ranking uses SRTT only:

1. A path with an RTT sample ranks before a path with none.
2. Among sampled paths, lower SRTT ranks first.
3. Equal SRTT, or two paths with no sample, ranks the lower path ID first.

`Observe` records one sample and re-ranks. There is no timer.

## Hysteresis

The first selection, and a vacancy left by a path that is no longer
eligible, fill immediately from the current rank.

A sampled challenger replaces a sampled incumbent only when it is faster
by `max(10% of the incumbent SRTT, 2 ms)` for 3 consecutive `Observe`
calls. A difference equal to that margin counts. A missing sample does
not use that margin: a sampled path replaces an unsampled incumbent on
the same call, and two unsampled paths use the lower path ID on the same
call.

## Shortfall

If fewer eligible paths exist than `1+m`, the scheduler selects every
eligible path and increments `sched_shortfall_total` on that `Observe`.

## Metrics

The series are unlabeled until M13:

- `sched_shortfall_total`
- `sched_reselect_total` — the selected set changed
- `sched_selected_paths` — gauge of the current selection size

## API

```go
package sched

func New(m int, reg *metrics.Registry) (*Scheduler, error)
func (s *Scheduler) Observe(sample Sample) []uint32
func (s *Scheduler) Selected() []uint32
func (s *Scheduler) Want() int
```

`Scheduler` has no internal lock. `Observe` is not safe for concurrent use.
