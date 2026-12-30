# Site loop

`internal/site` is the M10 L3 layer. It opens every configured path and
endpoint, waits until a path is Up, and moves inner packets between the
local endpoint and that path.

## Shapes

- `Runtime`: every site loop opened from one config document.
- `Site`: one remote site, its paths, and its endpoints.
- Scheduler stub: the first path whose state is Up.

## Packet ID

Each path keeps a per-Session counter that starts at 1. Every Data frame
from that path takes the next value, for every endpoint type. The counter
is never reused within the Session.

## Handshake identity

Hello and HelloAck carry the config `site_id`. A `sites[].id` equal to
that value is `OVPN-E2011`.

## Metrics

- `site_packets_routed_total{site}`
- `site_drops_total{site,reason}`

Drop reasons are `no_path`, `send`, `endpoint`, and `not_data`.

## Daemon and peer

`octovpn run` opens the site runtime from the config. `-metrics FILE`
writes the registry snapshot at ready, on `SIGUSR1`, and at shutdown.
The snapshot file is replaced atomically: a temp file in the same
directory is synced and renamed over `FILE`.

`octovpn-peer` joins a path when `--listen` or `--remote` is set. Path
mode also needs `--site-id` and `--peer-site-id`.
