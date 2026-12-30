# Scheduler selection vectors

Language-neutral vectors for the M12 scheduler selection rules in
[`spec/octovpn-wire-v1.md`](../../spec/octovpn-wire-v1.md#87-scheduler-selection).

## Layout

| Path | Contents |
| --- | --- |
| [`manifest.json`](manifest.json) | Vector list: redundancy, paths, steps, and expected selection |
| [`README.md`](README.md) | This file |

Each vector starts from a path set. `srtt_ms` `null` means the path is
unsampled. The initial `expect` is the first selection. Each step is
either an RTT `sample` or a path `state` change, followed by the expected
selected path ids, shortfall count, reselect count, and selected-path
count.

Selected ids in `expect.selected` are listed in rank order.

## Running

```bash
python3 tools/check_sched.py
```
