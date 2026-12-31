# Site loop

`internal/site` is the L3 layer. It opens every configured path and
endpoint, waits until the scheduler has a selected path, and moves inner
packets between the local endpoints and that remote site.

## Shapes

- `Runtime`: every site loop opened from one config document.
- `Site`: one remote site, its paths, and its endpoints.
- One scheduler, one dedup window, one Session, and one Packet ID
  counter per configured remote site.

## Session and Packet ID

Each site chooses one random nonzero Session at Open. Every path of that
site uses that Session. The Packet ID counter starts at 1 and increases
by 1 for each new inner packet sent to the site. Every copy of an inner
packet carries the same Session and Packet ID. A process restart chooses
a new Session.

## Send

The site observes path state, RTT, and quality, then sends on the
scheduler's current `1+m_extra` selection in rank order. When
`adaptive` is true, MAJOR_LOSS and quality DOWN paths are not eligible.
Flags bit 2 is set on every
copy when the packet is sent on more than one path, and clear when it is
sent on one path. If a selected path returns `ErrSaturated` or
`ErrNotReady`, that copy is skipped and counted. The remaining copies
still go out. The endpoint reader is not blocked on a full path queue.

## Receive

Every path of the site is received. After `Path.Recv` delivers a decoded
Data frame, the site window checks Session and Packet ID. Only `New` and
`SessionReset` are delivered. A duplicate increments
`dedup_duplicates_total{site}` and `sched_wasted_copies_total{site}`.

## Handshake identity

Hello and HelloAck carry the config `site_id`. A `sites[].id` equal to
that value is `OVPN-E2011`.

## Metrics

- `site_packets_routed_total{site}`
- `site_drops_total{site,reason}`
- `dedup_accepted_total{site}`
- `dedup_duplicates_total{site}`
- `dedup_too_old_total{site}`
- `dedup_session_resets_total{site}`
- `dedup_invalid_total{site}`
- `sched_shortfall_total{site}`
- `sched_reselect_total{site}`
- `sched_selected_paths{site}`
- `sched_failovers_total{site}`
- `sched_wasted_copies_total{site}`
- `site_state{site}`
- `path_quality{path}`
- `path_quality_changes_total{path,from,to}`

Drop reasons are `no_path`, `send`, `endpoint`, `not_data`, `saturated`,
and `not_ready`.

`sched_failovers_total{site}` increments when the rank-0 selected path
changes after the first selection.

`site_state{site}` is OK=0, DEGRADED=1, or DOWN=2. When `adaptive` is
true the count is quality-usable paths. When `adaptive` is false the
count is lifecycle-Up paths. Each transition logs `OVPN-W5006` with
`site`, `from`, and `to`.

## Daemon and peer

`octovpn run` opens the site runtime from the config. `--metrics FILE`
writes the registry snapshot at ready, on `SIGUSR1`, and at shutdown.
The snapshot file is replaced atomically: a temp file in the same
directory is synced and renamed over `FILE`.

`octovpn-peer` joins a path when `--listen` or `--remote` is set. Path
mode also needs `--site-id` and `--peer-site-id`.
