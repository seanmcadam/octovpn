# Dedup conformance vectors

Language-neutral vectors for the dedup window in
[`spec/octovpn-wire-v1.md`](../../spec/octovpn-wire-v1.md#86-dedup-window).

Each step is one completed copy for one configured remote site. `path`
records the arriving path. Dedup keys on Session plus Packet ID, not on
path. The first complete copy is `New`. A later copy of the same Session
and Packet ID is `Duplicate`, including a copy that arrives on another
path.

## Running

```bash
python3 tools/check_dedup.py
```
