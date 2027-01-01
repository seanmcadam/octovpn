# Path quality vectors

Language-neutral vectors for path quality bands in
[`spec/octovpn-wire-v1.md`](../../spec/octovpn-wire-v1.md#88-path-quality).

`samples` is a sequence of completed pings: `0` received, `1` lost. The
checker keeps the last 1000 samples. `completed` and `lost` may be given
directly when the window contents do not matter.

A `trace` vector names a JSON file of completed-ping steps and optional
lifecycle Down/Up events. Coming Up resets the window, the 100-ping
minimum-sample count, and the 1000-ping rate count. Until 100 pings
have completed since the path last came Up, `L >= 0.020` reports
DEGRADED. Until 1000 pings have completed, the path pings at the usable
rate even when the reported band is MAJOR_LOSS or DOWN.

A `liveness` vector lists Pings with `sent_ms` and optional `pong_ms`,
plus `now_ms` and `rate` (`usable`, `major`, or `down`). The checker
applies the lifecycle Down rule in section 8.3.

## Running

```bash
python3 tools/check_quality.py
```
