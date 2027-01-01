# Changes

Newest tagged release first. The **Unreleased** section at the top collects
changes that will ship in the next tag. Documentation MUST be updated with
every tag. At release, the Unreleased notes move into a section for that
tag, and a fresh Unreleased section stays at the top.

## Unreleased

## v0.20.1 — 2027-01-01

This tag records the draft.27 and draft.28 loss window and the
draft.28 protocol pin.

- Reset the loss window when a path reconnects from Down to Up. The
  ratio then covers only pings completed since that Up. In-flight pings
  abandoned when the path leaves Up stay out of the window, and their
  limiter slots are released.
- Require at least 100 completed pings since the path last came Up
  before classifying MAJOR_LOSS or DOWN. Below that minimum, a ratio of
  0.020 or higher is reported as DEGRADED and stays usable. A short
  sample such as 5/91 is therefore not MAJOR_LOSS or DOWN.
- Keep the ping rate at the usable 10/s until 1000 pings have completed
  since the path last came Up, including when the band is already
  MAJOR_LOSS or DOWN. After the window is full, the rate follows the
  band table: 20/s in MAJOR_LOSS and 1 every 5 s in quality DOWN.
  Reconnect resets the completed count, so the usable rate starts again.
  A short DOWN sample such as 13/221 therefore keeps filling the window.
- The conformance reading `0.0588` is `1/17` from a short window, for
  example 13 lost of 221. It is not a double count of one Ping and its
  Pong. One-way 3% loss on the client egress measures about 3%. The same
  3% drop on both directions measures about 5.8%, because the Ping and
  the returning Pong are independent losses.
- Re-pin the protocol files to octovpn-protocol tag `v1.0.0-draft.28`
  at commit `d6dc3e1d06b3d7f7220f125855f176504c2f6ef9`. draft.27
  specifies the 100-ping minimum sample and the reconnect window reset.
  draft.28 keeps that classification minimum and holds the ping rate at
  10/s until 1000 pings have completed. Quality unit tests consume
  `min-sample-5-of-91`, `min-sample-100th-down`,
  `reconnect-reset-window`, `rate-window-13-of-221`,
  `rate-window-full-major`, and `rate-window-full-down`. Conformance
  workflows call the draft.28 commit.
- Keep sampling the netns MAJOR_LOSS check until the 1000-ping window
  is full. A short sample can enter quality DOWN and later return to
  MAJOR_LOSS before 1000 pings have been sent. DOWN-band netns settle
  no longer requires lifecycle Up. At 10% loss the path may go Down and
  reconnect; the pass condition is quality DOWN. After the qdisc is
  deleted, the path must return to Up, and a path that went Down must
  also report quality UP.
- Raise the coverage baseline to the CI measurement of 90.0%.
- Record the loss-window release. The next tag is `v0.20.1`. Next
  implementation work is M18, which ships as `v0.21.0`.

## v0.20.0 (M17) — 2027-01-01

M17 is complete. This tag records the TCP underlay, UDP-to-TCP
fallback, and the draft.25 protocol pin.

- Add a TCP underlay. Each frame is prefixed by a 2-byte big-endian
  length. A zero length, a length above the local frame cap, or EOF in
  the middle of a frame closes the connection, logs `OVPN-E4005`, and
  reconnects.
- A UDP path with `fallback: tcp` falls back after 3 unanswered UDP
  Hellos, or after an established path stays Down for 10 s. The path
  logs `OVPN-W4003` and increments `path_fallbacks_total`. While on TCP
  it retries UDP every 60 s and returns after UDP is Up and in the UP
  band for 30 s, logging `OVPN-N4006` and incrementing
  `path_udp_returns_total`.
- TCP paths use the same frame cap as UDP, skip MTU probing, and set
  `TCP_NODELAY`. `path_underlay_info{path,kind}` reports `udp` or `tcp`.
- `octovpn-peer` accepts `--underlay tcp` and `--fallback tcp`.
- Re-pin the protocol files to octovpn-protocol tag `v1.0.0-draft.25`.
  draft.24 specifies the TCP underlay and fallback rules. draft.25 fixes
  the harness UDP-block rule to `meta l4proto udp drop`. The conformance
  workflows call `conformance.yml@v1.0.0-draft.25` with `protocol_ref`
  `v1.0.0-draft.25`, so the harness TCP and UDP-block scenarios run in
  go-only mode. draft.24 also removes `art/` from the protocol
  repository. octovpn keeps its own logo art in `art/`.
- Raise the coverage baseline to the CI measurement of 89.9%.
- Record M17 completion. The next tag is `v0.20.0`. Next implementation
  work is M18, which ships as `v0.21.0`.

## v0.19.0 (C1) — 2026-12-31

C1 is complete. This tag records the draft.22 command line, the
protocol conformance gate, and the draft.23 protocol pin.

- Re-pin the protocol files to octovpn-protocol tag `v1.0.0-draft.23`.
  draft.23 keeps the draft.22 command line and fixes the harness
  loss-band settle. The conformance workflows call
  `conformance.yml@v1.0.0-draft.23` with `protocol_ref`
  `v1.0.0-draft.23`.
- Adopt the draft.22 command line. `run`, `check-config`, and
  `check-privileges` take `--config FILE` and read
  `/etc/octovpn/config.json` when the flag is omitted. A missing file
  exits 1 with `OVPN-E2001` and names the path. Single-dash long-flag
  aliases such as `-config` are accepted with a deprecation warning.
- `version --json` prints `implementation`, `version`, `protocol`, and
  `commit`. Metrics snapshots always include `labels`, using `{}` when a
  series has none.
- Add the protocol conformance workflow in go-only mode. The interop
  mode runs and does not gate this release.
- Raise the coverage baseline to 89.4%.
- Wait for IPv6 duplicate address detection before binding or dialing a
  UDP path. A socket opened while the address is tentative does not
  recover after detection finishes.
- Re-read the interface MTU on each `LinkMTU` call so a mid-run link MTU
  drop starts a new probe search.
- Record C1 completion. The next tag is `v0.19.0`. Next implementation
  work is M17, which ships as `v0.20.0`.

## v0.18.0 (M16) — 2026-12-31

M16 is complete. This tag records per-path MTU discovery, the draft.21
protocol pin, and the netns MTU checks.

- Re-pin the protocol files to octovpn-protocol tag `v1.0.0-draft.21`
  and vendor the MTU discovery vectors.
- Discover each UDP path send MTU with a binary search from a 1200-byte
  frame up to `min(mtu.max, link MTU)` minus the IPv4 or IPv6 underlay
  overhead. `mtu.max` is the underlay IP MTU. Receive MTU is the largest
  peer MTUProbe this side acknowledged.
- Keep a probing path at `path_state` 3 and exclude it from the scheduler
  and `site_state` until the first search confirms a send MTU. A failed
  1200-byte base logs `OVPN-W5008` and retries every 30 s. A confirmed
  change logs `OVPN-N5007`.
- Export the path MTU gauges and probe counters, and run the netns MTU
  checks for dual-stack, IPv4-only, and IPv6-only veth pairs.
- Raise the coverage baseline to the CI measurement of 89.1%.
- Record M16 completion. The next tag is `v0.18.0`. A conformance-harness
  milestone follows at `v0.19.0`, and every later milestone shifts up one
  minor version.

## v0.17.0 (M15) — 2026-12-31

M15 is complete. This tag records the remote netns harness, the required
netns CI job, the quality-DOWN liveness send-order fix, and the re-pin
to octovpn-protocol `v1.0.0-draft.20`.

- Add `internal/testkit/netns` and `test/integration` behind the
  `integration` build tag. Two namespaces joined by a veth run the M10
  baseline, 80 ms netem delay, 10% and 3% loss bands, and 100% loss
  restore. Assertions read the `-metrics` snapshot file.
- Add a required CI job that runs the netns suite with `sudo`. A local
  run skips when root, `ip`, or `tc` is missing. CI fails if those are
  missing.
- Count quality-DOWN consecutive ping losses in send order. A Pong for a
  later Ping no longer hides an earlier loss and then treats separated
  timeouts as a 3-loss streak.
- Re-pin the protocol files to octovpn-protocol tag `v1.0.0-draft.20`
  (tag object `8ce3d0f8ee047e527315809128617e46a3643094`, commit
  `e26358879fd79a75aee358dc839dd61745158c29`).
- Record M15 completion. The next tag is `v0.17.0`. Next implementation
  work is M16, which ships as `v0.18.0`.

## v0.16.0 (M14) — 2026-12-30

M14 is complete. This tag records path quality bands, adaptive ping
rates, the draft.19 liveness rule, quality-aware selection, and the
re-pin to octovpn-protocol `v1.0.0-draft.19`.

- Classify path loss from a sliding window of the last 1000 completed
  pings. Bands are UP, MINOR_LOSS, DEGRADED, MAJOR_LOSS, and DOWN.
  `path_loss_ratio` is the window ratio. Quality is DOWN while the path
  is not Up.
- Ping at 10/s while usable, 20/s in MAJOR_LOSS, and 1 every 5 s in
  quality DOWN. Lifecycle Down follows the draft.19 3 s silence rule.
- When `scheduler.adaptive` is true, select only usable bands and rank
  by band, then SRTT, then path id. When `adaptive` is false, keep
  draft.18 selection and still report bands.
- Export `path_quality{path}`, `path_quality_changes_total{path,from,to}`,
  and `site_state{site}`. Log `OVPN-W5006` on every site-state change.
  `site_state` counts quality-usable paths when `adaptive` is true and
  lifecycle-Up paths when `adaptive` is false.
- Raise the default in-flight cap from 32 to 64 so a 20/s path can keep
  3 s of Pings in flight.
- Re-pin the message catalog, config schema, metrics registry, and
  wire, inner, scheduler, dedup, quality, and faux vectors to
  octovpn-protocol tag `v1.0.0-draft.19` (tag object
  `a48a641aa962725c08714f1e71a1d4ed4a6dbc2f`, commit
  `f35a00aacb0223c36d8df24d3adda7e60fc25be9`).
- Raise the coverage baseline to 88.8%.
- Record M14 completion. The next tag is `v0.16.0`. Next implementation
  work is M15, which ships as `v0.17.0`.

## v0.15.0 (M13) — 2026-12-30

M13 is complete. This tag records multipath send, per-site Session and
Packet ID, wired dedup, and the re-pin to octovpn-protocol
`v1.0.0-draft.18`.

- Wire `internal/sched` and `internal/dedup` into the site loop. Each
  configured remote site owns one random nonzero Session, one Packet ID
  counter starting at 1, one scheduler, and one dedup window. Every path
  of that site shares the Session. Every copy of an inner packet carries
  the same Session and Packet ID.
- Send on the scheduler selection in rank order. Set Flags bit 2 when a
  packet goes out on more than one path. Skip a copy when the path
  returns `ErrSaturated` or `ErrNotReady`, count
  `site_drops_total{site,reason}`, and still send the other copies.
- Receive on every path of the site. Deliver only the first complete
  copy. Count later copies in `dedup_duplicates_total{site}` and
  `sched_wasted_copies_total{site}`.
- Label the five `dedup_*` counters, `sched_wasted_copies_total`,
  `sched_shortfall_total`, `sched_reselect_total`,
  `sched_selected_paths`, and `sched_failovers_total` with the config
  site name. `sched_failovers_total` increments when the rank-0 selected
  path changes after the first selection.
- Add `HaveRTT` to `PathStats` and emit an RTT path event on each Pong
  sample. A path with Session 0 now gets a random nonzero Session.
- Slide the dedup window by machine words so a one-ID advance stays
  cheap under the race detector and coverage instrumentation.
- Re-pin the message catalog, config schema, config fixtures,
  compatibility table, metrics registry, and wire, inner, scheduler,
  dedup, and faux vectors to octovpn-protocol tag `v1.0.0-draft.18`
  (tag object `e8db1f7d48e3050cf351fb0e01078fabf52e828e`, commit
  `52366a1a3f435741858c81710101779bae2de747`). Draft.18 makes the
  per-remote-site Session and Packet ID, the per-site dedup window, the
  `{site}` labels, the failover definition, and the saturated-copy skip
  normative.
- Add a test that compares emitted metric label sets with
  `registry/metrics.json`.
- Raise the coverage baseline to the measurement of 88.5%.
- Record M13 completion. The next tag is `v0.15.0`. Next implementation
  work is M14, which ships as `v0.16.0`.

## v0.14.0 (fauxtun) — 2026-12-30

Fauxtun is complete. This tag records the faux TUN stand-in and the
re-pin to octovpn-protocol `v1.0.0-draft.17`.

- Add `fauxtun` in `internal/endpoint`. A `tun` endpoint whose device
  type is `fauxtun` injects JSON-lines frames, captures site writes, and
  checks an optional expect file. Invalid inject frames are dropped,
  counted in `fauxtun_invalid_total{reason}`, and logged as
  `OVPN-W9004`. A decrease in inject `t_us` is `OVPN-E2013`. A missing
  inject file is `OVPN-E2001`. Relative faux paths resolve against the
  config file directory. The process working directory is not consulted.
  `ApplyDefaults` fills faux `mtu` 1500.
- Re-pin the message catalog, config schema, config fixtures,
  compatibility table, and wire, inner, scheduler, and faux vectors to
  octovpn-protocol tag `v1.0.0-draft.17` (tag object
  `b51083bd1e400a9103c4d666246dedf5d7d7a445`, commit
  `ef66c81077e555e63a820550df7683eb473dbd86`). Draft.16 and draft.17
  are included in this pin. Draft.17 makes config-directory resolution
  of faux script paths normative and rewrites `valid-fauxtun.json` and
  `valid-fauxtap.json` to fixture-directory-relative paths.
- Record fauxtun completion. The next tag is `v0.14.0`. Next
  implementation work is M13, which ships as `v0.15.0`.

## v0.13.0 (M12) — 2026-12-30

M12 is complete. This tag records the path scheduler and the re-pin to
octovpn-protocol `v1.0.0-draft.15`.

- Add `internal/sched`, the M12 path scheduler. It ranks Up and Probing
  paths by SRTT, selects `1+m_extra` paths, and replaces a sampled
  incumbent only after a challenger is faster by
  `max(10% of the incumbent SRTT, 2 ms)` for 3 consecutive samples. A
  sampled path replaces an unsampled incumbent immediately. The package
  is not wired into the site loop.
- Map `scheduler.redundancy` to `m_extra`: `n` is 0, `n+1` is 1, and
  `n+m` is `m`. Invalid combinations keep the existing `OVPN-E2001`
  errors.
- Re-pin the message catalog, config schema, config fixtures,
  compatibility table, and wire, inner, and scheduler vectors to
  octovpn-protocol tag `v1.0.0-draft.15` (tag object
  `00d336a50d20939c37d7fa82490f0bbcb3022ec5`, commit
  `71a18e6829cba8ce495f2fdc4625d00fca66de1e`).
- Raise the coverage baseline to the CI measurement of 88.2%.
- Make the impair shim read loss, duplicate, and MTU under its lock.
  `SetLoss` could race `Send` on the path write loop.
- Cover impair corner cases: invalid config, close, delay wake, and
  address accessors.
- Raise the coverage baseline to the CI measurement of 87.9%.
- Record M12 completion. The next tag is `v0.13.0`. Next implementation
  work is M13.

## v0.12.0 (M11) — 2026-12-30

M11 is complete. This tag records the dedup window.

- Add `internal/dedup`, the M11 sliding window of 4096 Packet IDs for one
  Session. `Check` returns new, duplicate, too old, invalid, or session
  reset. Packet ID 0 is invalid and counts `dedup_invalid_total`. A
  Session change resets the window and counts
  `dedup_session_resets_total`. A Packet ID more than 4096 ahead of the
  highest accepted ID clears the window and is accepted. The window has
  no internal lock; the site loop owns it. The package is not wired into
  the site receive path. Metrics are the unlabeled series in
  `registry/metrics.json`.
- Set the coverage baseline to the CI measurement of 87.4%.
- Record M11 completion. The next tag is `v0.12.0`. Next implementation
  work is M12.

## v0.11.2 — 2026-12-30

This tag records the re-pin to octovpn-protocol `v1.0.0-draft.13`, atomic
file writes, and Close code 0 on graceful shutdown.

- Write metrics snapshots, debug dumps, `octovpncfg set` output, generated
  TLS certificates and keys, and `node.id` by creating a temp file in the
  same directory, syncing it, and renaming it over the destination. A
  reader never sees a truncated or empty file from an in-progress write.
- Re-pin the vendored message catalog, config schema, config fixtures,
  invalid-fixture catalog codes, wire vectors, inner packet vectors, and
  compatibility table to octovpn-protocol tag `v1.0.0-draft.13` (tag object
  `ff50a69ccc33b1d9e80b14329ec9419859ed2cd0`, commit
  `21405e2eb95620864c55635ba038071c5fbb1193`). Catalog codes `OVPN-E2013`,
  `OVPN-W9004`, and `OVPN-W9005` are appended. Config accepts and
  validates `fauxtun` and `fauxtap` device objects. The devices
  themselves are later milestones. `path_state` stays Down=0,
  Connecting=1, Hello=2, Up=3, Closing=4. The registry adds
  `dedup_invalid_total`. `OVPN-E2012` remains a startup check, not a
  load or schema error. Draft.13 adds `art/` and `docs/WEB.md`: the
  branding artwork is for the HTML statistics pages only, and the JSON
  API MUST NOT serve, embed, or reference it. This change pins the
  protocol tag and does not add a web UI.
- On local graceful shutdown, send Close with catalog code 0 once,
  best-effort, on every path that is Up, Hello, or Connecting, before
  closing the transport. A received Close code 0 takes the path Down
  immediately, including during the handshake. A nonzero Close code
  keeps the previous semantics. A lost Close still falls back to the
  Pong timeout.
- Close the handshake down channel under the handshake lock so a local
  graceful Close and a received Close code 0 cannot close it twice.
- Raise the coverage baseline to the CI measurement of 87.1%.
- Record the protocol re-pin. The next tag is `v0.11.2`.

## v0.11.1 — 2026-12-30

This tag records the re-pin to octovpn-protocol `v1.0.0-draft.10`.

- Re-pin the vendored message catalog, config schema, config fixtures,
  invalid-fixture catalog codes, wire vectors, inner packet vectors, and
  compatibility table to octovpn-protocol tag `v1.0.0-draft.10` (tag object
  `fab2aa46791e0f3ca7dd1b79dead84661c25707a`, commit
  `7a06a9f50c5fa4a6888da8f3a22acc03c4b71ed1`). Catalog code `OVPN-E2012`
  is appended. Config accepts top-level `state_dir`. An empty `state_dir`
  is `OVPN-E2001`. A non-root process outside systemd with no `state_dir`
  fails at startup with `OVPN-E2012`. `api.tls.state_dir` defaults to the
  top-level `state_dir`. `octovpncfg init --site-id` writes that site id;
  if the flag is omitted, init generates a random non-zero u32. Data and
  Fragment frames with Packet ID 0 are malformed (`OVPN-W3001`).
- Raise unit-test coverage in the lowest packages with deterministic
  tests for CLI error paths, catalog lookup and format fallbacks,
  underlay helpers including `isMsgTooBig`, node ID persistence
  failures, endpoint corner cases, logger helpers, fake clock edges,
  and path bandwidth sampling on the fake clock. `nodeid` reads
  randomness through a replaceable `randRead` hook so a failed or
  all-zero draw can be tested. Path bandwidth sampling now updates
  the rate fields under the same lock `Stats()` uses.
- Cover handshake, write, and ping branches that previously depended on
  timing, so repeated CI coverage runs stay stable.
- Raise the coverage baseline to the CI measurement of 86.6%.
- Record the protocol re-pin. The next tag is `v0.11.1`.

## v0.11.0 (M10) — 2026-12-30

M10 is complete. This tag records the loopback end-to-end site loop.

- Re-pin the vendored message catalog, config schema, config fixtures,
  invalid-fixture catalog codes, wire vectors, inner packet vectors, and
  compatibility table to octovpn-protocol tag `v1.0.0-draft.9` (tag object
  `da4ca8f72cb9a5ab30a62b2f6b3e539ba99e2473`, commit
  `a09897d0e9bdd824be98e97ba0a841126ffb5bb6`). Catalog code `OVPN-E2011`
  is appended. Config requires top-level `site_id`. Hello and HelloAck
  send that value. A `sites[].id` equal to `site_id` is `OVPN-E2011`.
- Add the M10 site loop. `internal/site` opens every configured path and
  endpoint. The scheduler stub picks the first path that is Up. Data
  Packet ID comes from a per-Session counter starting at 1.
- `octovpn run` opens the configured paths and endpoints and runs the
  site loop. `-metrics FILE` writes the snapshot at ready, on `SIGUSR1`,
  and at shutdown.
- `octovpn-peer` accepts `--listen`, `--remote`, `--path-role`,
  `--site-id`, and `--peer-site-id` so it can join a path exchange.
- Metrics: `site_packets_routed_total{site}`,
  `site_drops_total{site,reason}`.
- Loopback accept covers IPv4 and IPv6 underlay with IPv4 and IPv6 inner
  packets, daemon-to-daemon and daemon-to-peer.
- Raise `coverage-baseline.json` to the CI measurement of 77.5%.
- Report total test coverage on every CI run, comment the numbers on
  pull requests, and fail a pull request when coverage falls more than
  0.2 percentage points below the committed baseline or rises by more
  than 0.2 without raising that baseline. The 0.2-point tolerance is
  there because identical trees measured 75.1% and 75.2% on separate CI
  runs, from timing-dependent paths.
- Fix the coverage raise check so a raised baseline only has to stay
  within the 0.2-point tolerance of the measured total. An exact match
  chased ±0.1 CI noise and failed later runs of the same tree.
- Keep a held early HelloAck for the whole handshake attempt. Hello
  retries do not discard it. It is dropped when the peer Hello arrives
  and the ack is replayed, when retries are exhausted, or on reconnect.
- Record M10 completion. The next tag is `v0.11.0`. Next implementation
  work is M11.

## v0.10.0 (M9) — 2026-12-29

M9 is complete. This tag records ping, stats, events, and the in-flight limiter.

- Add M9 ping, stats, events, and the in-flight limiter. After Up, a path
  sends Ping every 1 s, echoes Pong sequence and Timestamp, and computes
  RTT from the echoed send time. Pong timeout is 3 s. Each missed Pong
  emits Loss. Three consecutive losses move the path Closing then Down,
  then reconnect with the M8 backoff.
- SRTT and RTTVAR use RFC 6298. Loss ratio is an EWMA of ping hit/miss.
  Bandwidth is a 1 s rate from byte counters. Late or unknown Pongs are
  dropped.
- One shared in-flight cap defaults to 32 and must be at least 3. A send
  that cannot get a slot returns `ErrSaturated` and emits Saturated.
  Down still waits for 3 lost pings.
- `Stats()` and `Events()` expose path state. Metrics:
  `path_rtt_seconds{path,family}`, `path_loss_ratio{path,family}`,
  `path_tx_bits_per_second{path,family}`,
  `path_rx_bits_per_second{path,family}`,
  `path_pings_sent_total{path,family}`,
  `path_pings_lost_total{path,family}`, `path_inflight{path}`,
  `path_inflight_cap{path}`, `path_limiter_rejects_total{path}`,
  `path_state{path}`, `path_events_total{path,kind}`.
- A HelloAck that arrives before the peer Hello is held and applied when
  the Hello arrives.
- Record M9 completion. The next tag is `v0.10.0`. Next implementation
  work is M10.

## v0.9.0 (M8) — 2026-12-29

M8 is complete. This tag records the version handshake.

- Re-pin the vendored message catalog, config schema, config fixtures,
  invalid-fixture catalog codes, wire vectors, inner packet vectors, and
  compatibility table to octovpn-protocol tag `v1.0.0-draft.8` (tag object
  `801361f66f849c4744a5f037625a8dd6864187e8`, commit
  `01ecee186cf7c49f43eab9027fcd7574a82aa384`). Catalog code `OVPN-E7008`
  is appended. Hello offset 12 and HelloAck offset 20 carry the site id.
- Hello and HelloAck reject site id 0, an all-zero Node ID, software
  version `+` build metadata, and a header Version that disagrees with
  the payload Wire version (`OVPN-W3001`). Senders strip software-version
  build metadata.
- Persist a 16-byte Node ID in the state directory on first start
  (`node.id`, mode 0600, atomic write) and reuse it across restarts.
- Run the M8 handshake on a path: Connecting, Hello, Up, Down. The higher
  protocol release decides; equal releases tie-break on nonce then Node
  ID. Decision order is wire version, site-id loop, deny list,
  implementation row, protocol releases, required features. Local
  `compat.deny` rows add to the embedded table. Hello timeout is 1 s with
  5 retries (`OVPN-E7004`). Connect backoff starts at 1 s and doubles to
  30 s. Non-Hello frames before Up are dropped (`OVPN-W3003`).
- Handshake metrics from the registry: `hello_sent_total{path}`,
  `hello_received_total{path}`, `hello_accepted_total{path}`,
  `hello_rejected_total{reason}`, `hello_timeouts_total{path}`,
  `path_state{path}`, `path_peer_info{path,version,wire}`,
  `path_data_before_hello_total{path}`. Proposed names not in the
  registry: `hello_retries_total{path}` and
  `path_agreed_info{path,protocol}`.
- `path.Open` and `path.OpenConfig` run the handshake and the
  `OVPN-W3003` gate by default. `Options.Raw` keeps raw-frame delivery
  for tests.
- Record M8 completion. The next tag is `v0.9.0`. Next implementation
  work is M9.

## v0.8.1 — 2026-12-29

This tag records the re-pin to octovpn-protocol `v1.0.0-draft.7`.

- Re-pin the vendored message catalog, config schema, config fixtures,
  invalid-fixture catalog codes, wire vectors, and inner packet vectors
  to octovpn-protocol tag `v1.0.0-draft.7` (tag object
  `7b1140c1eb1f2a17005365c500c5cff058459d99`, commit
  `5b68ed13bd8dc1c30c471e9d7b833d32f4911ddd`). Catalog codes
  `OVPN-W3005` and `OVPN-E2010` are appended. A loop swaps inner source
  and destination, recomputes the IPv4 header checksum, and leaves every
  other byte unchanged. A generator writes a 20-byte `OVG1` header with
  sequence and send timestamp and zero padding. Config keys
  `packet_size`, `rate_pps`, `family`, and `count` are accepted on
  generator endpoints and rejected with `OVPN-E2010` otherwise. Nonzero
  Auth / ext with no scheme is `OVPN-W3005`. Types 7 and 8 are unknown
  types (`OVPN-W3002`) and increment `wire_unknown_type_total{type}`.
  Decode errors increment `wire_decode_errors_total{reason}` and the
  deprecated `octovpn_wire_decode_errors_total{reason}`.
  `wire_reserved_nonzero_total` is unchanged.
- Record the protocol re-pin. The next tag is `v0.8.1`.

## v0.8.0 (M7) — 2026-12-29

M7 is complete. This tag records the UDP underlay and single-path framing.

- M7 UDP underlay and single path: `internal/underlay` opens real UDP
  sockets. Role `server` binds `listen` and accepts the first peer only.
  Role `client` dials `remote` only. Each datagram is one frame. Don't
  Fragment is set so an oversize send fails locally with `ErrMsgTooBig`.
  Link MTU is read from the local interface. `internal/path` runs one
  read goroutine and one write goroutine per path, encodes and decodes
  with `internal/wire`, drops decode failures by catalog code, and uses
  a `sync.Pool` for scratch buffers. Initial send PathMTU is
  `min(config max, link MTU minus IP/UDP overhead)`. M7 carries decoded
  frames without a Hello gate; that drop lands in M8. Tests cover a mem
  pair, UDP loopback, a fake site, oversize send, decode errors, clean
  shutdown, and generator-to-loop traffic over `127.0.0.1` and `::1`,
  with counters asserted from registry JSON. Metrics:
  `underlay_tx_bytes_total{path,family}`,
  `underlay_rx_bytes_total{path,family}`,
  `underlay_tx_datagrams_total{path,family}`,
  `underlay_rx_datagrams_total{path,family}`,
  `underlay_dial_errors_total{family}`,
  `underlay_msg_too_big_total{path,family}`,
  `path_tx_frames_total{path,family}`,
  `path_rx_frames_total{path,family}`,
  `path_tx_bytes_total{path,family}`,
  `path_rx_bytes_total{path,family}`,
  `path_link_mtu_bytes{path,family}`,
  `path_tx_mtu_bytes{path,family}`,
  `buffer_pool_gets_total`, `buffer_pool_puts_total`,
  `buffer_pool_allocs_total`, `buffer_pool_inuse_bytes`. The package API
  is in `docs/PATH.md`.
- Record M7 as complete. The next tag is `v0.8.0`.

## v0.7.0 (M6) — 2026-12-29

M6 is complete. This tag records the loop, sink, and generator endpoints.

- M6 endpoints: `internal/endpoint` adds the L4 `Endpoint` interface with
  MTU, a loop that bounces far-side packets with a reply marker, a sink
  that counts and discards, and a generator that emits sequenced,
  timestamped IPv4 and IPv6 packets and checks replies for loss, RTT,
  order, and duplicates. The daemon opens loop, sink, and generator
  endpoints from config. `octovpn-peer --mode loop|sink|generator` runs
  the same endpoints. Tests glue generator to loop over `mempath` with
  `impair`, assert counters from registry JSON, and run as `ipv4` and
  `ipv6` subtests. No real sockets. Generator packet size, interval, and
  family stay Go and CLI options because protocol tag `v1.0.0-draft.6`
  does not allow those config keys. Metrics:
  `endpoint_packets_read_total{endpoint,family}`,
  `endpoint_packets_written_total{endpoint,family}`,
  `endpoint_bytes_read_total{endpoint,family}`,
  `endpoint_bytes_written_total{endpoint,family}`,
  `endpoint_discards_total{endpoint}`, `endpoint_mtu_bytes{endpoint}`,
  `sink_discarded_total{endpoint}`, `loop_bounced_total{endpoint}`,
  `gen_sent_total{endpoint,family}`, `gen_received_total{endpoint,family}`,
  `gen_out_of_order_total{endpoint}`, `gen_rtt_seconds{endpoint}`. The
  package API is in `docs/ENDPOINT.md`.
- Fix a race in the impairment delay pump: `After` is registered against
  the absolute due time and rechecked, so a fake-clock Advance between
  `Now` and `After` still delivers the datagram. `TestDelayObserved`
  stays on the fake clock.
- Record M6 as complete. The next tag is `v0.7.0`.

## v0.6.0 (M5) — 2026-12-29

M5 is complete. This tag records the test kit.

- M5 test kit: `internal/testkit` adds a shared `Transport` shape,
  `fakeclock`, an in-memory `mempath` pair with per-direction MTU drop,
  a seeded `impair` shim (loss, delay, jitter, duplication, reorder, MTU),
  `family` dual-stack helpers with loopback addresses and a coverage
  check, metrics snapshot/JSON asserters, and `logcap` over the existing
  logger. Kit counters are asserted from registry JSON. No real sockets.
  The package API is in `docs/TESTKIT.md`.
- Record M5 as complete. The next tag is `v0.6.0`.

## v0.5.0 (M4) — 2026-12-29

M4 is complete. This tag records the wire codec from octovpn-protocol
`v1.0.0-draft.6`.

- Re-pin the vendored message catalog, config schema, config fixtures,
  invalid-fixture catalog codes, and wire vectors plus manifest to
  octovpn-protocol tag `v1.0.0-draft.6` (commit
  `0ef8cfa1600458ad924357809896d4af26a49c23`). Catalog codes are
  unchanged. The new invalid fixture `invalid-route-table-name.json`
  is rejected with `OVPN-E2009`.
- M4 wire codec: `internal/wire` encodes and decodes the 32-byte
  header, Flags, Data, Ping, Pong, Close, MTUProbe, MTUProbeAck,
  Fragment, LoopProbe, LoopReply, Hello, HelloAck, and the TLV
  extension area, including the type 1 fragment TLV. TCP framing uses
  a 2-byte big-endian length of the frame bytes, with a 65535-byte
  maximum. Receiver rules return catalog codes `OVPN-W3001`,
  `OVPN-W3002`, and `OVPN-E3004`. Reserved fields are ignored and
  reported. Metrics: `octovpn_wire_decode_errors_total{reason}`,
  `wire_reserved_nonzero_total{field}`. The package API is in
  `docs/WIRE.md`. Codec tests are family-independent.
- Record M4 as complete. The next tag is `v0.5.0`.

## v0.4.1 — 2026-12-29

This tag re-pins the vendored protocol files to octovpn-protocol
`v1.0.0-draft.5` and aligns M2 config with that Draft.

- Re-pin the vendored message catalog, config schema, config fixtures,
  and invalid-fixture catalog codes to octovpn-protocol tag
  `v1.0.0-draft.5` (commit `867ab36344e9787103c2642ba567883d3ea14bdc`).
  Catalog codes `OVPN-E2006` through `OVPN-E2009` are appended. Site
  `id` is required, unique, and in `1..4294967295`. Path `role` is
  required: `server` needs `listen` and accepts only; `client` needs
  `remote` and dials only. TUN `route_table` defaults to `main`; TAP
  adds no IP routes. Reserved adaptive keys are rejected with
  `OVPN-E2007`. Config metrics: `config_loads_total{result}`,
  `config_validation_errors_total{code}`, `config_reloads_total{result}`,
  `config_reload_restart_required_total`,
  `config_last_reload_success_timestamp_seconds`.
- Record the protocol re-pin and config alignment. The next tag is
  `v0.4.1`.

## v0.4.0 (M3) — 2026-12-29

M3 is complete. This tag records Linux privilege preflight.

- M3 Linux privilege preflight: `internal/priv` maps the loaded config to
  required capabilities, reads effective, permitted, and ambient sets
  with `capget`/`prctl`, and exits non-zero with `setcap` and systemd fix
  instructions when a required cap is missing. `octovpn check-privileges`
  and `octovpncfg check-privileges` run the check without starting the
  daemon. Pre-created TUN/TAP devices can start in degraded mode without
  `CAP_NET_ADMIN` when the device exists and is accessible. Metrics:
  `preflight_ok`, `preflight_required_caps{cap}`,
  `preflight_effective_caps{cap}`, `preflight_missing_caps`.
- Record M3 as complete. The next tag is `v0.4.0`.

## v0.3.0 (M2) — 2026-12-29

M2 is complete. This tag records the config schema, validation package,
and `octovpncfg`.

- M2 config: `internal/config` loads pretty-printed JSON, validates it
  against the vendored octovpn-protocol schema and every `docs/CONFIG.md`
  semantic check, and applies the same defaults. `cmd/octovpncfg`
  provides `init`, `validate`, `fmt`, `show`, `set`, and `cert`.
  `octovpn check-config` uses the same validator. `log.level` and
  `log.format` come from config; `-log-level` overrides the config.
  SIGHUP reloads log settings and calls hooks for the API TLS cert and
  allowlist; other changes are reported as needing a restart.
- Re-pin the vendored message catalog, config schema, and config
  fixtures to octovpn-protocol tag `v1.0.0-draft.4` (commit
  `3de88fed65be3946f6402a003af3ed556f84de8d`). CI checks that those
  vendored files match the tag.
- Record M2 as complete. The next tag is `v0.3.0`.

## v0.2.1 — 2026-12-29

This tag re-pins the message catalog to octovpn-protocol
`v1.0.0-draft.3` and logs recovered panics at CRIT.

- Re-pin the vendored message catalog to octovpn-protocol tag
  `v1.0.0-draft.3`. `OVPN-E1003` (`panic-recovered`) catalog severity is
  `crit`, and every `introduced_in` label is `v1.0.0-draft.1`. Catalog
  severity `crit` maps to syslog `CRIT`. Recovered panics log at `CRIT`
  with code `OVPN-E1003`. Codes are unchanged, so the append-only check
  still holds.
- Record the protocol catalog re-pin. The next tag is `v0.2.1`.

## v0.2.0 (M1) — 2026-12-29

M1 is complete. This tag records the message catalog, structured logging,
and the CLI and daemon skeleton.

- M1 foundations: append-only message catalog in `internal/msgcode`,
  generated from octovpn-protocol `registry/messages.json` at tag
  `v1.0.0-draft.2`; `log/slog` handler with syslog levels, required
  fields, stacks at ERR and above, panic recovery, journal detection,
  and a debug-dump log ring; CLI and daemon skeleton (`run`, `connect`
  stub, `check-config` stub, `debug-dump`, `version`, `help`);
  sd_notify READY/STOPPING/WATCHDOG; SIGHUP and SIGTERM handling;
  sample systemd unit and install notes. Log level comes from
  `-log-level` until config lands in M2. Metrics:
  `log_messages_total{level,code}`.
- Pin the message catalog to protocol tag `v1.0.0-draft.2` with a
  vendored `messages.json` and a CI check that the vendored file matches
  that tag. Codes are append-only: a test fails if a code is removed or
  renumbered relative to the vendored file or the v0.1.0 snapshot.
- Bump GitHub Actions `actions/checkout` to v7 and `actions/setup-go` to
  v7 so CI no longer uses the Node 20 action runtimes.
- Record M1 as complete. The next tag is `v0.2.0`.

## v0.1.0 (M0) — 2026-12-29

M0 is complete. This tag records the skeleton, CI, and metrics registry.

- M0 skeleton: Go module `github.com/seanmcadam/octovpn` (`go 1.27.0`, toolchain `go1.27.5`), GPL-2.0-only LICENSE, `cmd/octovpn version` with ldflags version (`git describe --tags --dirty`, fallback `v0.0.1-dev`), in-process metrics registry with pretty JSON snapshots, and GitHub Actions CI. Dual-stack testing begins with the first network milestone.
- Add `docs/PLAN.md`, the Go implementation development plan for the
  rebuild (goals, decisions, layers, module layout, run modes, privileges,
  logging, milestones, tests, and release rules).
- Replace the README: it now describes the rebuild, links `docs/PLAN.md`,
  [octovpn-protocol](https://github.com/seanmcadam/octovpn-protocol), and
  [`art/`](art/), and states that the old `vpn*` branches are
  reference-only.
- Add logo art in `art/`: wordmark logo, logo without text, and round favicon.
- Start this accumulating `CHANGES.md`.
- Record M0 as complete. The next tag is `v0.1.0`.
