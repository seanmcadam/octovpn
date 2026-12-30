# Dedup conformance vectors

Vendored from octovpn-protocol tag `v1.0.0-draft.18`
(commit `52366a1a3f435741858c81710101779bae2de747`, tag object
`e8db1f7d`). The rest of the octovpn protocol pin stays on
`v1.0.0-draft.17` until the M13 release re-pin.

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
