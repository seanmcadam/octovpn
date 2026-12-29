# Ping, stats, and limiter

`internal/path` runs M9 liveness after a path reaches Up.

## Shapes

- `PathStats`: state, SRTT, RTTVar, loss ratio, in-flight, cap, frames,
  bits/s.
- `PathEvent`: Up, Down, Loss, Saturated. Latency events wait for M12.
- `Limiter`: one shared cap for pings and data.

## Defaults

Ping interval 1 s, Pong timeout 3 s, Down after 3 lost pings. In-flight
cap 32, minimum 3. SRTT uses RFC 6298. Loss is an EWMA of hit/miss.
Bandwidth is a 1 s rate from byte counters.

A full limiter returns `ErrSaturated` and emits Saturated. Down still
waits for 3 lost pings. Closing lasts only long enough to enter Down.
After ping Down the path reconnects with the M8 backoff.

`Stats()` and `Events()` are the parent surface. The HTTP API is later.
