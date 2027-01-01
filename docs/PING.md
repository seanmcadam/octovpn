# Ping, stats, and path quality

`internal/path` runs liveness after a path reaches Up. Quality bands
follow protocol sections 8.3 and 8.8.

## Shapes

- `PathStats`: state, SRTT, HaveRTT, RTTVar, window loss ratio, quality
  band, completed-ping count, in-flight, cap, frames, bits/s.
- `PathEvent`: Up, Down, Loss, Saturated, RTT, Quality.
- `Limiter`: one shared cap for pings and data.

## Quality

Loss is `lost/completed` over the last 1000 completed pings. The window
stays across a reconnect, so `path_loss_ratio` is not recomputed from
only the pings completed since the path came back Up. In-flight pings
stay out of the window until a Pong or the Pong timeout. A ping still
in flight when the path leaves Up is dropped without entering the
window, and its limiter slot is released. A Pong at exactly 3 s is on
time. Until 1000 pings complete, classify on the pings completed so far.
Zero completed pings are unsampled and UP.

| Band | `path_quality` | Loss ratio | Usable |
| --- | --- | --- | --- |
| UP | 0 | `L <= 0.002` | yes |
| MINOR_LOSS | 1 | `0.002 < L < 0.007` | yes |
| DEGRADED | 2 | `0.007 <= L < 0.020` | yes |
| MAJOR_LOSS | 3 | `0.020 <= L < 0.050` | no |
| DOWN | 4 | `L >= 0.050` | no |

Quality applies only while lifecycle is Up or Probing. A path that is
not Up reports quality DOWN. Band transitions apply immediately.
`path_loss_ratio` is the window ratio. Transitions increment
`path_quality_changes_total{path,from,to}`.

## Ping rate and liveness

While Up, the ping rate is 10/s in a usable band, 20/s in MAJOR_LOSS,
and 1 every 5 s in quality DOWN. Unsampled paths use the usable rate.
After a reconnect the loss window is kept. If that window is already
full and still in quality DOWN, the path keeps the usable 10/s rate
until 1000 new pings complete, so the window can slide. After those
pings, quality DOWN uses the 5 s rate.
After a reconnect the loss window is kept. If that window is already
full and still in quality DOWN, the path keeps the usable 10/s rate
until 1000 new pings complete, so the window can slide. After those
pings, quality DOWN uses the 5 s rate.

A path goes lifecycle Down when every Ping in the fully timed-out last
3 s is lost, at least 3 such Pings were sent, and no Pong arrived in
the last 3 s. At the quality DOWN rate, 3 consecutive lost Pings take
the path Down. Consecutive means send order. A Pong for a later Ping
does not clear an earlier loss that has not timed out yet.

Pong timeout default is 3 s. In-flight cap default is 64, minimum 3.
The cap is 64 so a 20/s MAJOR_LOSS path can keep 3 s of Pings in
flight. SRTT uses RFC 6298. Bandwidth is a 1 s rate from byte counters.

A full limiter returns `ErrSaturated` and emits Saturated. Closing
lasts only long enough to enter Down. After ping Down the path
reconnects with the M8 backoff.

`Stats()` and `Events()` are the parent surface. The HTTP API is later.

Quality vectors live in `testdata/quality/`.
