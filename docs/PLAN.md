# octovpn Go implementation plan

This is the development plan for the from-scratch Go rebuild of
[octovpn](https://github.com/seanmcadam/octovpn). It covers the Go daemon,
CLI, config tool, test peer, API process, and the milestone order that
gets them to `v1.0.0`.

The language-neutral documents live in
[octovpn-protocol](https://github.com/seanmcadam/octovpn-protocol). If this
plan and that repository disagree on a shared rule, the protocol
repository wins.

| Shared document | Where it lives |
| --- | --- |
| Wire spec, encoding, frame layouts, handshake, state machines | [`spec/octovpn-wire-v1.md`](https://github.com/seanmcadam/octovpn-protocol/blob/main/spec/octovpn-wire-v1.md) |
| Protocol versioning and compatibility | [`docs/VERSIONING.md`](https://github.com/seanmcadam/octovpn-protocol/blob/main/docs/VERSIONING.md), [`docs/COMPATIBILITY.md`](https://github.com/seanmcadam/octovpn-protocol/blob/main/docs/COMPATIBILITY.md), [`registry/compatibility.json`](https://github.com/seanmcadam/octovpn-protocol/blob/main/registry/compatibility.json) |
| Frame, feature, extension, and error-code registries | [`registry/`](https://github.com/seanmcadam/octovpn-protocol/tree/main/registry) |
| Conformance vectors | [`testdata/wire/`](https://github.com/seanmcadam/octovpn-protocol/tree/main/testdata/wire) |
| Config schema, API schemas, metrics registry, message registry, logging semantics, cross-implementation testing rules | [octovpn-protocol](https://github.com/seanmcadam/octovpn-protocol) (being added there in parallel) |

octovpn consumes the protocol repository as a git submodule pinned to a
protocol tag. The Rust implementation octorsvpn consumes the same
repository.

## Contents

1. [Goals and principles](#1-goals-and-principles)
2. [Decided](#2-decided)
3. [Layer model](#3-layer-model)
4. [Go module layout and data shapes](#4-go-module-layout-and-data-shapes)
5. [Run modes](#5-run-modes)
6. [Linux capabilities and preflight](#6-linux-capabilities-and-preflight)
7. [Logging](#7-logging)
8. [Milestone plan](#8-milestone-plan)
9. [Test strategy](#9-test-strategy)
10. [Branching, versioning, and releases](#10-branching-versioning-and-releases)
11. [Open points](#11-open-points)

## 1. Goals and principles

- Layered: every layer is testable alone, glued to its neighbors, locally
  in process, and remotely across netns or hosts.
- Loop and sink endpoints make the data path measurable before any TUN
  exists. They exist both as daemon endpoint types and as the
  `octovpn-peer` test binary.
- Pretty-printed JSON config, maintained and validated by a separate tool
  that shares validation with the daemon. The schema itself is owned by
  octovpn-protocol; the Go config package embeds it.
- Plain frames first. Auth and crypto are plug-ins at the underlay
  boundary, developed in parallel. WireGuard or similar can encrypt under
  or over the paths.
- N+m redundant sending from the start. The first copy to land wins.
  Wasted duplicates are counted.
- Loss and performance are tracked from the start, and the scheduler
  adapts to loss.
- Each path finds and tracks its own MTU in each direction, capped by a
  config maximum. The local interface MTU follows the smallest payload
  MTU, and per-path fragmentation covers the gaps.
- Every counter is a reportable metric, including buffer and pool usage.
  A separate API serves metrics as JSON. A separate web UI displays them.
- Tests assert through the metrics wherever possible, which tests the
  system and the metrics reporting at once.
- Dual stack: every test runs on both IPv4 and IPv6, as a table or
  subtests over the two families. A missing family counts as a failure.
- Layers talk through small Go interfaces and channels. Packets cross
  without a control-bus rewrite.
- Errors are returned. The process does not panic or call `Fatalf` for
  ordinary failures. There are no global mutable pools. Every branch tip
  builds.
- Daemon and CLI share one code path. Logging, the message catalog, and
  version embedding exist from the first milestones.
- Every warning and error has a stable catalog code, and generic messages
  carry context.

Carry forward from the old implementation: the nouns TUN, router, site,
and path; site policy All / Duplicates / Single with dedup by counter;
Loss, Latency, Up, and Down notices; ping timeout reported to the parent
as loss; an in-flight ping cap; and the vpn9 LPM tests as ideas.

Avoid: control-bus rewrites before packets flow; integrity recomputed
inside layers; unbounded ping maps; auth that accepts anything; panic as
error handling; global pools; tests that assert nothing; shipping without
LICENSE or CI.

## 2. Decided

Sean's answers, 2026-12-29. Shared protocol decisions are recorded here
so the Go work has one table; the normative text for wire, schema, and
registry items is in octovpn-protocol.

### Decisions so far

| Item | Decision |
| --- | --- |
| A | Plain unauthenticated frames first; reserved header field and extension slot for later auth and crypto plug-ins |
| B | UDP primary, TCP fallback; QUIC later as an optional underlay behind the same Path interface |
| C | Fastest route to testing: in-process endpoints (loop, sink, generator) behind one Endpoint interface, then TUN, then TAP and proxy |
| D | N on the lowest-latency path, N+1 on the two lowest, N+m on the m+1 lowest; first copy to land wins |
| E | One read and one write goroutine per path; the site loop owns the scheduler |
| F | `sync.Pool` for scratch buffers plus an explicit in-flight limiter; buffer usage is a metric (closes #1) |
| G | Latest stable Go: go1.27.5 (go.dev/dl, checked 2026-12-29; go1.28rc1 is only a release candidate) |
| License | GPL-2.0-only |
| Base | Fresh start on `main`; every `vpn*` branch is reference material only |
| MTU | Per-path MTU, probed in each direction and re-probed, capped by a config maximum |
| Testing | Tests assert through metrics wherever possible, which also validates metrics reporting |
| Dual stack | Testing runs on IPv4 and IPv6 at every step: underlay, inner traffic, API and web listeners, config, MTU, and ICMP (added 2026-12-29) |
| Linux privileges | Run without root using file or ambient capabilities; startup preflight exits non-zero with fix instructions when caps are missing (added 2026-12-29) |
| Run modes | systemd daemon (`Type=notify`) and foreground CLI, one shared code path (added 2026-12-29) |
| Version | Annotated `v*` tags in SemVer format. M17 is complete; the next tag is `v0.20.0`. Untagged builds fall back to `v0.0.1-dev`. ldflags from `git describe`. Hello/HelloAck is the first exchange on each path |
| B note | QUIC is a post-1.0 optional underlay (P1) |
| Logging | `log/slog` with syslog levels set in config, context and source location on every record, stacks at ERR and above (added 2026-12-29) |
| Branching | Development on `dev`; numbered PR branches; standard merges after Sean's Merge (added 2026-12-29) |

QUIC, for when that track starts: it always encrypts and authenticates
with TLS 1.3, so it can supply in-flight protection without the crypto
plug-in. Unreliable datagrams (RFC 9221) carry VPN packets without TCP
head-of-line blocking. It handles connection migration, runs congestion
control in user space, and multiplexes streams for control traffic.
Costs: a larger dependency (`quic-go`), mandatory encryption that gets in
the way of plain-frame testing, and its own connection and path model,
which has to be mapped onto Path. QUIC also runs its own MTU discovery,
which the path would read instead of probing.

### Decided questions

| Question | Answer |
| --- | --- |
| Q1 API format | JSON |
| Q2 Dedup window | A: 4096 packet IDs |
| Q3 Packet ID width | A: 64-bit |
| Q4 Metrics access | Web and API over HTTP, HTTPS optional; configurable IP restrictions; API can bind an internal IP reachable across the VPN |
| Q5 Web UI stack | A+B: Go server-rendered pages plus JS where it helps, with a graphics home page |
| Q6 Schema sharing | A: JSON Schema embedded in the Go config package, used by tool and daemon |
| Q7 Loop and sink | C: both daemon endpoint types and a separate test peer binary |
| Q8 Adaptation | A: demote lossy paths and raise m automatically, with hold time |
| Q9 MTU across paths | Local interface MTU = lowest payload MTU (path MTU minus overhead) among the site's usable paths, so no path is skipped. In extreme cases each path fragments its own data independently |
| Q10 Interface MTU | B: smallest payload MTU among usable paths; runtime changes rate-limited |
| Q11 Too-big packets | C: fragmentation inside octovpn as the last resort. Recommendation: TUN still answers packets above the interface MTU with ICMP Packet Too Big |
| Q12 Probe scope | A: probe each direction separately |
| Q13 HTTPS certificates | Cert and key from config, or generated on the fly for self-signing; `octovpncfg` can also generate a pair; reload on SIGHUP |
| Q14 Metrics history | Depth configurable as a memory cap or a time window, default 1 hour; memory only by default, optional disk persistence with a configurable size limit |
| Q15 Default allowlist | A: empty allowlist means loopback only |
| Q16 Interface MTU floor | A: floor of 1280 for IPv6-capable TUNs and 576 for IPv4; a path whose send payload MTU is below the floor is marked unusable and counted |
| Q17 Generated cert lifetime | B: a generated self-signed cert is written to the state directory on first start and reused until removed |
| Q18 Pre-created TUN without caps | A: start in degraded mode with a warning when the TUN is pre-created and owned by the user; fail only if opening it fails |
| Q19 Handshake scope | A: Hello once per path |
| Q20 Pre-release builds | A: compare only MAJOR.MINOR.PATCH; `-dev` and `-rc` builds match their release version |
| Q21 Spec format | A: Markdown spec with byte tables, plus JSON manifest and hex vectors |
| QUIC | Post-1.0 track P1; main track ends at M22, then `v1.0.0` |
| Spec ownership | Normative wire spec, protocol versioning, registries, compatibility table, and conformance vectors live in [octovpn-protocol](https://github.com/seanmcadam/octovpn-protocol), consumed by octovpn as a git submodule pinned to a protocol tag, and by the Rust implementation octorsvpn |
| Compatibility | Hello carries wire version, protocol release, implementation id, software version, and feature bits; compatibility uses the wire version plus the maintained table of compatible releases; the higher end decides with its backward-looking table and sends the verdict in HelloAck; the lower end accepts it |
| Branching | All development on `dev`; PR branches `<NNNN>-<slug>` targeting `dev`; standard merges only, after Sean says Merge; old `vpn*` branches kept until M10 (first end-to-end loopback run), then tagged `archive/<branch>` and deleted after Sean confirms |
| Version numbering | Annotated `vX.Y.Z` tags, no GitHub Releases unless asked; while X=0, Y was the main-track milestone number and Z the iteration; Y+1 and Z=0 when a milestone completes; M17 is complete and the next tag is `v0.20.0`; a conformance-harness milestone inserted after M16 ships as `v0.19.0`, and every later milestone shifts up one minor (Sean, 2026-12-31); M18 ships as `v0.21.0`; main track ends at M22, then `v1.0.0`; X and O track work ships as Z bumps in the current Y |
| Release documentation | Every tag update MUST include the matching documentation updates. Each tag's changes are recorded in an accumulating root `CHANGES.md`, newest first, with an Unreleased section at the top that is moved into a tag section at release. Applies to octovpn and octovpn-protocol |
| Web UI content | Home page graphs network bandwidth, interface bandwidth, latency, loss; drill-down per local interface, per remote site, per network interface (path) |

## 3. Layer model

Drawn highest layer first. Dashed edges are side planes.

```mermaid
flowchart TB
  ep["L4 Local endpoint<br/>loop, sink, generator; later TUN, TAP, proxy"]
  site["L3 Site and route<br/>site loop, route table, site MTU"]
  sched["L2 Path set and scheduler<br/>N+m selection, reassembly, dedup"]
  path["L1 Path<br/>framing, ping, stats, limiter, MTU probe, fragmentation"]
  ul["L0 Underlay<br/>UDP, TCP fallback, later QUIC"]
  metrics["Metrics registry<br/>in daemon"]
  api["API and web process<br/>JSON API, history, web pages"]
  peer["Test peer<br/>octovpn-peer"]
  cfg["Config tool<br/>octovpncfg"]
  prot["Auth/crypto plug-in<br/>underlay boundary"]

  ep --> site
  site --> sched
  sched --> path
  path --> ul
  metrics -.-> api
  peer -.->|test traffic| ul
  cfg -.->|config| site
  prot -.->|seal/open| ul
```

| Layer | Interface | Owns | Counters |
| --- | --- | --- | --- |
| L0 Underlay | `underlay.Transport` | Sockets, dial/listen/accept, TCP length framing, reconnect, DF bit on UDP, local link MTU, ICMP too-big notices where the OS gives them | bytes and datagrams in/out, dial errors, reconnects, TCP fallbacks, send msg-too-big errors, link MTU |
| L1 Path | `path.Path` | Frame encode/decode at the socket, ping/pong, RTT and loss, in-flight limiter, up/down state, per-direction MTU probe and re-probe, per-path fragmentation on send, PathEvents | frames and bytes tx/rx, bits/s tx/rx, pings sent/lost, RTT, loss %, in-flight, limiter rejects, state changes, decode errors, tx and rx path MTU, payload MTU, probes sent/acked/lost, MTU changes, paths below MTU floor, fragments sent, packets fragmented, fragment send errors |
| L2 Path set and scheduler | `sched.Scheduler`, `dedup.Window`, `frag.Reassembler` | Latency ranking, N+m selection, redundancy level, loss adaptation, fragment reassembly per copy, receiver dedup of complete packets | copies sent per path, duplicates received, wasted copies, redundancy level, path rank, failovers, fragments received, packets reassembled, reassembly timeouts, duplicate fragments, reassembly memory |
| L3 Site and route | `site.Site`, `route.Table` | Owns paths and endpoints, runs the site loop, routes packets to a site, computes site MTU from the smallest send payload MTU of paths at or above the MTU floor, marks paths below the floor unusable, applies interface MTU changes with rate limits, later route advertisements | packets routed, no-route drops, endpoint drops, events handled, site MTU, interface MTU floor, paths unusable below floor, interface MTU changes, packets fragmented in transit window |
| L4 Local endpoint | `endpoint.Endpoint` | Packet source and sink on the local side: loop, sink, generator, later TUN, TAP, proxy; reports and sets its MTU; TUN answers oversize packets with ICMP Packet Too Big | packets and bytes read/written, bits/s, discards, loop bounces, generator sent/received/out-of-order, endpoint MTU, ICMP too-big sent |
| Side: metrics | `metrics.Registry` | Every counter, gauge, and histogram in the process; JSON encoding of snapshots | its own series count and snapshot duration |
| Side: API and web | `cmd/octovpn-api` | Separate process: reads daemon snapshots, keeps metrics history in memory with optional disk persistence, serves JSON API and server-rendered web pages with JS charts, HTTP or HTTPS with supplied certs or a generated self-signed cert kept in the state directory, IP allowlist, optional listener on the tunnel IP | requests, denied requests, TLS handshake errors, snapshot fetch errors, history samples, history bytes, history evictions, disk bytes, disk write errors |
| Side: test peer | `cmd/octovpn-peer` | Standalone loop, sink, or generator peer for remote tests without a second full daemon | same endpoint counters |
| Side: config tool | `cmd/octovpncfg`, `config` | Create, edit, format, validate pretty JSON; embedded JSON Schema shared with the daemon; can generate a self-signed cert and key | n/a |
| Side: auth/crypto hook | `protect.Protector` | Wraps frames at the underlay boundary only (#3); reports its overhead so payload MTU accounts for it | seal/open failures, auth failures, rekeys, overhead bytes |

Series names, labels, and the catalog of message codes are registered in
octovpn-protocol. The Go registry and `internal/msgcode` table implement
those registries.

### Layer interfaces

```go
// L0 underlay: one message per call. UDP is a datagram; TCP adds length framing.
type Transport interface {
    Send(ctx context.Context, b []byte) error // ErrMsgTooBig when the kernel refuses the size
    Recv(ctx context.Context) ([]byte, error)
    LinkMTU() int                            // MTU of the local egress interface
    LocalAddr() net.Addr
    RemoteAddr() net.Addr
    Close() error
}

// L1 path: one read goroutine, one write goroutine (E).
// Send fragments the frame itself when it exceeds the send payload MTU.
type Path interface {
    ID() PathID
    Send(ctx context.Context, f *Frame) error // ErrSaturated, ErrTooBig (below minimum fragment size)
    Recv() <-chan *Frame                     // decoded frames or fragments, protector already opened
    Stats() PathStats                        // includes per-direction MTU fields
    Events() <-chan PathEvent                // the only signal to the parent (#2)
    Close() error
}

// L2 scheduler and dedup.
type Scheduler interface {
    Pick(now time.Time) []PathID // m+1 lowest-latency usable paths; no size filter (Q9)
    OnEvent(ev PathEvent)
    SetRedundancy(m int)
}

// Reassembly sits in front of dedup on receive.
type Reassembler interface {
    Push(f *Frame) (pkt *Frame, complete bool) // returns the inner packet when this copy is complete
}

type Dedup interface {
    Accept(session uint32, id PacketID) Result // New, Duplicate, TooOld, SessionReset
}

// L4 endpoint: packets, not frames.
type Endpoint interface {
    ReadPacket(ctx context.Context) ([]byte, error)
    WritePacket(ctx context.Context, pkt []byte) error
    MTU() int
    SetMTU(mtu int) error // TUN applies it to the OS device; others store it
    Name() string
    Close() error
}

// Side: auth/crypto plug-in, called only by the path at socket read/write (#3).
type Protector interface {
    Seal(dst []byte, f *Frame) ([]byte, error)
    Open(dst []byte, datagram []byte) (*Frame, error)
    Overhead() int // bytes added on the wire; subtracted from payload MTU
}
```

The plain protector copies the encoded frame and checks only lengths and
version. Inner layers never compute or verify integrity, which is the
rule issue #3 asked for. Each fragment is sealed and opened on its own at
the boundary.

## 4. Go module layout and data shapes

Module path: `github.com/seanmcadam/octovpn`. `go 1.27.0` with toolchain
go1.27.5. License: GPL-2.0-only.

```text
octovpn/
  cmd/octovpn/          daemon and CLI
  cmd/octovpncfg/       config tool
  cmd/octovpn-api/      metrics API and web UI
  cmd/octovpn-peer/     standalone loop, sink, or generator peer
  internal/underlay/    L0 Transport
  internal/path/        L1 Path
  internal/wire/        codec implemented from the pinned protocol spec
  internal/hello/       Hello / HelloAck exchange
  internal/protect/     Protector hook
  internal/sched/       L2 scheduler
  internal/dedup/       dedup window
  internal/frag/        fragmentation and reassembly
  internal/site/        L3 site loop
  internal/route/       LPM route table
  internal/endpoint/    L4 endpoints
  internal/metrics/     registry and JSON snapshot
  internal/config/      types, validation, embedded JSON Schema
  internal/priv/        capability preflight
  internal/log/         slog handler
  internal/msgcode/     Go catalog table generated from the protocol registry
  internal/version/     ldflags version string
  internal/testkit/     fake clock, mem path, impairment, family, metrics, netns
  test/integration/     netns tests behind the integration build tag
  testdata/             config fixtures
  third_party/octovpn-protocol/   git submodule, pinned to a protocol tag
  docs/PLAN.md
  CHANGES.md
```

The codec in M4 is implemented from the pinned octovpn-protocol spec and
must pass its vectors. There are no Go-specific encodings: no gob, no
reflection-defined layouts, no native struct padding. Wire layouts,
encoding rules, and payload tables are in
[`spec/octovpn-wire-v1.md`](https://github.com/seanmcadam/octovpn-protocol/blob/main/spec/octovpn-wire-v1.md).

### Core Go types

```go
type (
    NodeID   [16]byte
    SiteID   uint32
    PathID   uint16
    PacketID uint64
)

type Frame struct {
    Version   uint8
    Type      FrameType
    Flags     uint16
    Path      PathID
    ID        PacketID
    Timestamp uint64 // sender monotonic microseconds
    Session   uint32
    AuthExt   uint16 // 0 = plain
    Ext       []byte // extension TLVs, nil when none
    Frag      *FragHeader // set for Type Fragment
    Payload   []byte
}

type FragHeader struct {
    Offset  uint16 // bytes into the original inner packet
    OrigLen uint16
    More    bool
}

type PathState uint8 // Down, Connecting, Up, Degraded

type MTUState uint8 // Unknown, Probing, Confirmed, Revalidating

type DirMTU struct {
    PathMTU    int // largest confirmed underlay datagram in this direction, IP headers excluded; capped by config max
    PayloadMTU int // PathMTU - protector overhead - header - extensions
    State      MTUState
    ProbedAt   time.Time
}

type PathStats struct {
    ID          PathID
    State       PathState
    SRTT        time.Duration // EWMA
    RTTVar      time.Duration
    LossPct     float64 // EWMA over ping window
    InFlight    int
    InFlightCap int
    TxFrames    uint64
    RxFrames    uint64
    TxBitsPerS  float64
    RxBitsPerS  float64

    LinkMTU int    // local egress interface MTU
    Tx      DirMTU // what this side can send on the path
    Rx      DirMTU // what this side can receive on the path
    Updated time.Time
}

type PathEventKind uint8 // Up, Down, Degraded, Recovered, Loss, Latency, Saturated, MTUChanged, MTUProbeFailed

type PathEvent struct {
    Path  PathID
    Kind  PathEventKind
    Stats PathStats
    At    time.Time
}

type Scheduler struct {
    m        int // redundancy: send on m+1 paths
    adaptive bool // Q8: A
    ranked   []PathID // usable paths by SRTT, with hysteresis
    paths    map[PathID]PathStats
}

type SiteMTU struct {
    Endpoint  int // = min Tx.PayloadMTU over usable paths (Q9, Q10 B)
    Pending   int // target not yet applied because of rate limiting
    AppliedAt time.Time
}

// Dedup: sliding bitmap of 4096 Packet IDs from one origin session.
type Window struct {
    session uint32
    highest PacketID
    bits    [64]uint64
}

func (w *Window) Accept(session uint32, id PacketID) Result // New, Duplicate, TooOld, SessionReset

// Reassembly: one entry per (Session, PacketID, PathID) copy.
type Reassembler struct {
    copies   map[CopyKey]*partial
    bytes    int
    maxBytes int
    timeout  time.Duration
}

type CopyKey struct {
    Session uint32
    ID      PacketID
    Path    PathID
}

type partial struct {
    buf     []byte
    holes   []span // missing byte ranges
    origLen int
    expires time.Time
}

type Limiter struct { // issue #1: caps in-flight pings and data; never fatal
    slots chan struct{}
}

func (l *Limiter) TryAcquire() bool
func (l *Limiter) Release()

type Registry struct { /* mutex-guarded map of named series */ }

func (r *Registry) Counter(name string, labels Labels) *Counter
func (r *Registry) Gauge(name string, labels Labels) *Gauge
func (r *Registry) Histogram(name string, labels Labels, buckets []float64) *Histogram
func (r *Registry) Snapshot() Snapshot
func (s Snapshot) WriteJSON(w io.Writer) error // the API format (Q1)

// History store in the API process.
type HistoryConfig struct {
    Interval     time.Duration // sample period, default 1s
    Window       time.Duration // time-based depth, default 1h
    MaxBytes     int64         // memory cap; 0 = use Window
    Persist      bool          // default false: memory only
    DiskDir      string
    DiskMaxBytes int64 // default 256 MiB
}
```

Each duplicate copy carries the same Packet ID and Session and its own
Path ID. The receiver accepts the first complete packet and counts later
complete copies as duplicates. Pool metrics come from wrappers around
each `sync.Pool`: gets, puts, allocations, and bytes in use.

There is no per-path sequence number: with N+m a path carries a subset of
Packet IDs, so gaps there are not loss. Per-path loss comes from
ping/pong; end-to-end loss comes from generator sequence numbers.

### MTU behavior in the Go daemon

Wire probe frames and the normative probe procedure are in the protocol
spec. The Go daemon applies these local rules:

- Config `mtu.max` caps the underlay datagram size a path may use. Each
  path validates it by probing and settles at `min(probed MTU, mtu.max)`.
  `mtu.probe_interval` sets re-probe timing.
- Each side probes what it can send, and the peer reports what it
  received, so send and receive MTU are tracked separately (Q12 A).
  Fragmentation uses the send payload MTU.
- After a path comes Up, it binary-searches with padded MTUProbe
  datagrams from a base size (1200 bytes) up to the cap. A size is
  confirmed when its MTUProbeAck returns; a size that fails repeatedly
  while small pings succeed is too big.
- Re-probe periodically, and at once on a local send error of message too
  big, on black-hole signs (large packets lost while pings succeed), or
  when the local link MTU changes.
- Payload MTU per path = PathMTU minus protector overhead, 32-byte
  header, and extensions; a Fragment adds the fragment extension. A later
  auth or crypto plug-in lowers payload MTU without changing PathMTU.
- TCP fallback: the stream has no datagram size, so the path uses
  `min(mtu.max, link MTU)` and relies on TCP segmentation.
- Site MTU: the smallest send payload MTU among the site's usable paths,
  passed to the local interface and set there (Q9, Q10 B). Normally every
  selected path carries every packet whole, so no path is skipped.
- Floor (Q16 A): the interface MTU never goes below 1280 for an
  IPv6-capable TUN, or 576 for IPv4 only. A path whose send payload MTU
  is below the floor is marked unusable, excluded from site MTU and
  scheduling, and counted. It becomes usable again when a re-probe shows
  it at or above the floor.
- The search starts at a 1200-byte datagram, below the 1280 floor, so a
  path under the floor is still measured and reported.
- Interface MTU changes are rate-limited: a decrease is applied promptly
  but not more often than once per `mtu.change_min_interval`; an increase
  waits for a hold time so a flapping path does not bounce the interface
  MTU.
- A new path joins as usable only after its MTU probe finishes. If its
  send payload MTU is below the interface MTU, the site lowers the
  interface MTU; until the endpoint has applied it, packets larger than
  the new path's payload MTU are fragmented on that path.
- A path MTU drop below the interface MTU uses the same rule. The path
  fragments until the interface MTU is lowered.

### Fragmentation and reassembly in the Go daemon

- Last resort (Q9, Q11 C): a path fragments an inner packet only when the
  packet is larger than its own send payload MTU.
- Send: the path splits the inner packet into fragments that fit its
  payload MTU including the fragment extension, each a Type 11 frame with
  the same Session and Packet ID and this path's Path ID. Fragment
  offsets are multiples of 8.
- Receive: fragments are collected per copy, keyed by Session, Packet ID,
  and Path ID, because different paths may split the same packet
  differently. A copy is complete when its byte ranges cover Original
  length.
- Dedup: a completed copy, whole or reassembled, goes to the dedup
  window. The first complete copy wins; later complete copies of the same
  Packet ID are duplicates. Fragments of a packet already delivered are
  dropped and counted.
- Loss: if any fragment of a copy is lost, that copy never completes;
  another path's copy can still win. Incomplete copies expire after
  `frag.reassembly_timeout`.
- Limits: reassembly memory is capped by `frag.reassembly_max_bytes`;
  over the cap, the oldest incomplete copies are dropped. Fragment count
  per packet is bounded by the minimum payload MTU.
- TUN and ICMP (Q11 recommendation): a local host packet larger than the
  TUN MTU is normally rejected by the kernel before it reaches TUN. If an
  oversize packet does reach octovpn, TUN writes an ICMP Packet Too Big
  back to the local sender, and the packet is dropped and counted.
  Fragmentation is not used to carry packets above the interface MTU, so
  host PMTUD keeps working.

### Metrics access, history, and web UI

API request and response schemas live in octovpn-protocol. The Go
processes do the following:

- The daemon keeps the registry and exports snapshots on a local Unix
  socket. The separate API process reads it and serves clients.
- The API serves JSON only (Q1). The web UI is served by the same API
  process: Go templates for pages, JS for charts and live refresh (Q5).
- Listeners are HTTP, with HTTPS optional per listener. A listener uses
  the configured cert and key, or, when none is configured, uses the
  generated self-signed cert in the state directory (Q13). If none exists
  there, it generates one on first start and writes it with key mode
  0600, then reuses it across restarts until the files are removed
  (Q17 B). `octovpncfg cert` can also write a self-signed pair. SIGHUP
  reloads certs.
- An IP allowlist of CIDRs applies to API and web alike. An empty
  allowlist permits loopback only (Q15 A).
- One listener can bind the tunnel-internal IP, so a remote system
  reaches the API across the VPN.
- Home page: graphs of network bandwidth (underlay paths), interface
  bandwidth (local endpoints), latency, and loss. Drill-downs: per local
  interface, per remote site, per network interface (path).
- History (Q14): sampled in memory. Depth is a time window (default 1
  hour) or a memory cap; setting both is a config error. Memory only by
  default; with persistence on, samples are appended to disk up to a size
  limit, oldest first dropped. Disk persistence writes metric samples
  only, never packet data.

Config field names, defaults, and the JSON Schema are owned by
octovpn-protocol. `internal/config` embeds that schema (Q6 A).
`octovpncfg` writes pretty JSON with a 2-space indent.

### Version embedding and handshake in Go

Software versioning for this repository is in
[section 10](#10-branching-versioning-and-releases). Protocol releases,
the compatibility table, and the Hello/HelloAck procedure are in
octovpn-protocol.

- `internal/version` injects the software version with `-ldflags -X` from
  `git describe --tags --dirty`. The fallback constant in source is
  `v0.0.1-dev`. The same string is used by `version`, logs, API metadata,
  metrics `octovpn_build_info`, and the handshake.
- Pre-release suffixes (`-dev`, `-rc`) compare as their numeric
  MAJOR.MINOR.PATCH core (Q20 A). The full string is logged.
- On each path, Hello and HelloAck are the first frames, before any data
  or ping, and before auth when auth exists (Q19 A). A path that receives
  data before a completed Hello drops it and counts it.
- The Go handshake loads the compatibility table from the pinned
  submodule. The protocol release declared in Hello is the release of
  that pin. Software version is informational for compatibility, except
  where the table's implementation row or deny list uses it.
- `internal/hello` implements the decision and verdict rules from the
  pinned spec. A mismatch logs a coded error with both versions and the
  reason, increments `hello_rejected_total{reason}`, and refuses the
  path. The path stays Down and retries with backoff.

## 5. Run modes

Daemon and CLI share one startup path: parse flags, load config, apply
flag overrides, validate, set up logging, preflight, then run the same
engine. Only signal handling and log destination differ.

| Command | Purpose |
| --- | --- |
| `octovpn run [--config FILE] [--foreground]` | Run from a config file. Omitted `--config` reads `/etc/octovpn/config.json`. Foreground by default; under systemd it notifies readiness |
| `octovpn connect --peer ADDR [--endpoint loop, sink, generator, or tun] [--config FILE] [flags]` | One-off connection for user testing; flags override config values |
| `octovpn check-privileges [--config FILE]` | Run only the capability preflight; exit 0 or non-zero |
| `octovpn check-config [--config FILE]` | Load and validate config without starting |
| `octovpn debug-dump [--config FILE] [--out FILE]` | Write a debug bundle: version, redacted config, metrics snapshot, recent log ring |
| `octovpn version [--json]` | Print the embedded version, commit, and build info |
| `octovpn help [COMMAND]` | Usage |

```mermaid
flowchart LR
  flags[Parse flags]
  load[Load config]
  override[Apply flag overrides]
  validate[Validate]
  logging[Set up logging]
  preflight[Capability preflight]
  engine[Run engine]
  flags --> load --> override --> validate --> logging --> preflight --> engine
```

- systemd: `Type=notify`. The daemon sends `READY=1` after startup,
  `STOPPING=1` on shutdown, and `WATCHDOG=1` at half of `WatchdogSec`.
  Implemented with the sd_notify protocol over `NOTIFY_SOCKET`, no cgo.
- Signals: SIGHUP reloads config fields marked reloadable and reopens
  logs; SIGTERM and SIGINT shut down gracefully, closing paths with Close
  frames and endpoints.
- State directory: `/run/octovpn` for the pid file and runtime sockets,
  `/var/lib/octovpn` for persistent state such as the generated cert. CLI
  runs use a per-user directory under `$XDG_RUNTIME_DIR` or the temp dir.
- Install notes ship a unit file, a sysusers entry for user `octovpn`,
  directory creation, and the setcap step, with a reminder to reapply
  setcap after upgrades.

```ini
[Unit]
Description=octovpn multi-path VPN
After=network-online.target
Wants=network-online.target

[Service]
Type=notify
User=octovpn
ExecStart=/usr/local/bin/octovpn run --config /etc/octovpn/config.json
ExecReload=/bin/kill -HUP $MAINPID
Restart=on-failure
WatchdogSec=30
RuntimeDirectory=octovpn
StateDirectory=octovpn
AmbientCapabilities=CAP_NET_ADMIN
CapabilityBoundingSet=CAP_NET_ADMIN
NoNewPrivileges=yes

[Install]
WantedBy=multi-user.target
```

### Missing capabilities: CLI and systemd output

In CLI mode the error is printed to stderr in plain text with the exact
fix. Under systemd, errors go to the journal: detected when
`JOURNAL_STREAM` or `INVOCATION_ID` is set, written to stderr with syslog
priority prefixes such as `<3>`, which journald parses. Otherwise stderr
gets plain text.

```text
$ octovpn connect --peer 192.0.2.10:4500 --endpoint tun
octovpn: OVPN-E6001 missing capabilities: cap_net_admin
  required by: endpoint tun0 (tun)
  fix: sudo setcap 'cap_net_admin+ep' /home/sean/bin/octovpn
  then check: getcap /home/sean/bin/octovpn
  or run as a service with AmbientCapabilities=CAP_NET_ADMIN
```

```text
$ journalctl -u octovpn -n 2
Dec 29 12:20:01 host octovpn[812]: <3>level=ERR code=OVPN-E6001 msg="missing capabilities" missing=cap_net_admin endpoint=tun0 subsystem=priv version=v0.1.0 src=priv/preflight.go:88 func=priv.Preflight
Dec 29 12:20:01 host octovpn[812]: <3>level=ERR code=OVPN-E6002 msg="startup aborted" reason="capability preflight failed" subsystem=main version=v0.1.0
```

## 6. Linux capabilities and preflight

| Capability | When | Used for |
| --- | --- | --- |
| `CAP_NET_ADMIN` | Required for TUN or TAP endpoints | Create and configure TUN/TAP, set address, MTU, and routes, set `SO_MARK` |
| `CAP_NET_BIND_SERVICE` | Only when the API or web binds a port below 1024 | Bind privileged ports |
| `CAP_NET_RAW` | Optional | Only to change an existing `SO_BINDTODEVICE` binding |
| None | Loop, sink, and generator endpoints only | Userspace endpoints and UDP/TCP sockets on unprivileged ports |

### Granting capabilities

```bash
sudo setcap 'cap_net_admin,cap_net_bind_service+ep' /usr/local/bin/octovpn
getcap /usr/local/bin/octovpn
# expected: /usr/local/bin/octovpn cap_net_admin,cap_net_bind_service=ep
```

Drop `cap_net_bind_service` from the command when no listener uses a port
below 1024. The API process is a separate binary, so it gets its own
`setcap` only if it binds a privileged port. File capabilities are lost
whenever the binary is replaced, so packaging or install steps must
reapply them. They are ignored on `nosuid` mounts and on filesystems
without extended attributes. Capabilities belong to the binary, not the
user running it.

Ambient capabilities in the systemd unit do not depend on file
capabilities, so replacing the binary does not lose them. Add
`CAP_NET_BIND_SERVICE` to both capability lines when a listener uses a
port below 1024.

### Degraded alternative: pre-created TUN

```bash
sudo ip tuntap add dev octo0 mode tun user octovpn
```

The daemon opens the existing device without `CAP_NET_ADMIN`. Address,
routes, and MTU must be set in advance by an administrator. Runtime MTU
changes then fail: the daemon detects the failure, keeps the current MTU,
logs it, and sets `tun_mtu_change_failed_total`. Per-path fragmentation
still covers packets that exceed a path's payload MTU. Config marks this
mode per endpoint, with a `precreated` flag on the TUN endpoint (Q18 A).

### Startup preflight

- Compute required caps from the config: TUN/TAP endpoints need
  `CAP_NET_ADMIN` unless pre-created; a listener below port 1024 needs
  `CAP_NET_BIND_SERVICE`; loop, sink, and generator need none.
- Read the effective set with `unix.Capget` from `golang.org/x/sys/unix`.
  Root has all caps and passes.
- If any required cap is missing, exit non-zero before opening devices or
  sockets. The message lists the missing caps, the exact `setcap` command
  with the path from `os.Executable()`, and the systemd
  `AmbientCapabilities` alternative.
- `octovpn check-privileges --config FILE` runs only the preflight and
  exits 0 or non-zero. `octovpncfg check-privileges FILE` reports the
  caps the config requires and, on the local host, whether the installed
  binary has them.
- Result is logged as structured fields and exposed as metrics:
  `preflight_ok`, `preflight_required_caps` and
  `preflight_effective_caps` as info series labeled by capability, and
  `preflight_missing_caps`.

```go
type Cap uint // unix.CAP_NET_ADMIN, unix.CAP_NET_BIND_SERVICE, unix.CAP_NET_RAW

func RequiredCaps(cfg *config.Config) []Cap
func EffectiveCaps() ([]Cap, error) // capget
func Preflight(cfg *config.Config) error // ErrMissingCaps with fix text

type MissingCapsError struct {
    Missing []Cap
    Exe     string // os.Executable()
}

func (e *MissingCapsError) Error() string
```

```text
octovpn: missing capabilities: cap_net_admin
  required by: endpoint tun0 (tun)
  fix: sudo setcap 'cap_net_admin+ep' /usr/local/bin/octovpn
  or in systemd: AmbientCapabilities=CAP_NET_ADMIN and CapabilityBoundingSet=CAP_NET_ADMIN
  or use a pre-created TUN: sudo ip tuntap add dev octo0 mode tun user $USER
```

### Privilege tests

- Unit: config-to-caps mapping for loop/sink/generator, TUN, TAP,
  pre-created TUN, and privileged and unprivileged API ports; error text
  includes missing caps, the executable path, and both fixes.
- Integration: run as an unprivileged user and expect non-zero exit with
  the message; apply `setcap` and expect success; run with ambient caps
  via `systemd-run --property=AmbientCapabilities=CAP_NET_ADMIN` or a
  `unshare` variant where available.
- Pre-created TUN: open it unprivileged, trigger a site MTU change, and
  check `tun_mtu_change_failed_total` and the log.
- Both families: configs with v4 and v6 endpoints, paths, and listeners,
  with the family coverage check.

## 7. Logging

Logging semantics (levels, required fields, redaction, and catalog use)
are owned by octovpn-protocol. The Go implementation is:

- `log/slog` with a custom level mapping to the syslog levels: EMERG,
  ALERT, CRIT, ERR, WARNING, NOTICE, INFO, DEBUG. Each level includes
  everything above it; DEBUG is very verbose and includes per-packet
  events only when enabled.
- Level is set in config under `log.level`, default INFO. Per-subsystem
  overrides are recommended, for example `log.subsystems.path = DEBUG`,
  so one path can be traced without flooding the log. SIGHUP applies
  level changes.
- Every record carries: level, message code, message, subsystem, site,
  path, and peer IDs where relevant, reason, version, source file:line,
  and function.
- Records at ERR and above include a stack trace. Panics are recovered at
  goroutine boundaries, logged at CRIT with the stack, and then handled;
  the process exits only when recovery is impossible.
- Output: text on a terminal, JSON when not a terminal or when
  configured, journal format with priority prefixes under systemd. A
  bounded in-memory ring keeps recent records for `debug-dump`.
- `octovpn debug-dump` writes version and build info, config with secrets
  redacted, metrics snapshot, recent log ring, capability preflight
  result, and path and site state. Users can attach it to a bug report.
- Metrics: `log_messages_total{level}` and `log_messages_total{code}`.

The Go catalog lives in `internal/msgcode` as a type-checked source
table. Docs (`docs/messages.md`) are generated from it by `go generate`.
The shared message registry is in octovpn-protocol; the Go table is the
implementation of that registry. Codes are append-only: a code never
changes number or meaning and is never reused. CI compares the table with
the snapshot from the previous release tag, stored in
`internal/msgcode/released/`.

Logs, CLI errors, API error responses, and handshake reject codes all use
catalog codes.

## 8. Milestone plan

M is the main track, X the auth/crypto track, O the API and web track, P
the post-1.0 track. Each milestone is one PR that builds and passes CI on
its own. Every milestone's acceptance includes passing on both IPv4 and
IPv6, with the family coverage check green. The main track is numbered in
build order, so milestone number = MINOR (Y). The Version column gives
the tag series for main-track milestones and the earliest Y under which
an X or O milestone can land. The main track ends at M22, and `v1.0.0`
follows M22.

| ID | Milestone | Depends on | Version |
| --- | --- | --- | --- |
| M0 | Skeleton: module, LICENSE, CI, metrics registry with JSON snapshot | none | v0.0.x |
| M1 | Foundations: message code catalog, structured logging, version embedding, CLI and daemon skeleton | M0 | v0.1.x |
| M2 | Config schema, validation package, octovpncfg; MTU, API listeners, allowlist, TLS, history, log fields; cert generation | M1 | v0.2.x |
| M3 | Linux privilege preflight: config-to-caps mapping, capget, error with fixes, check-privileges commands, CLI and journal error output | M2, M1 | v0.3.x |
| M4 | Wire codec implemented from octovpn-protocol spec, submodule pinned, vectors from the protocol repo, fuzz | M1 | v0.4.x |
| M5 | Test kit: fake clock, mem pair with MTU limit, impairment shim, metrics asserter, log capture | M1, M4 | v0.5.x |
| M6 | Endpoints: loop, sink, generator, in daemon and as octovpn-peer | M0 | v0.6.x |
| M7 | UDP underlay and single path framing; DF bit, link MTU, oversize send error | M4, M5 | v0.7.x |
| M8 | Version handshake: Hello/HelloAck first on each path, wire version plus compatibility table, higher end decides | M7, M1 | v0.8.x |
| M9 | Ping, RTT, loss, PathEvents, in-flight limiter, bandwidth rates | M7 | v0.9.x |
| M10 | Loopback end to end: generator to path to loop and back to sink | M2, M6, M9, M8 | v0.10.x |
| M11 | Dedup window (4096, 64-bit IDs) | M4 | v0.11.x |
| M12 | Scheduler N / N+1 / N+m | M9 | v0.12.x |
| Faux | Fauxtun device stand-in | M12 | v0.14.0 |
| M13 | Multi-path in process with redundancy and dedup | M10, M11, M12, Faux | v0.15.x |
| M14 | Path quality bands, ping rates, and site state | M13 | v0.16.x |
| M15 | Remote netns harness with netem | M10 | v0.17.x |
| M16 | Per-path MTU discovery in each direction, validation against config max, re-probe | M9 | v0.18.x |
| C1 | Conformance harness | M16 | v0.19.x |
| M17 | TCP underlay and fallback | M7, M15 | v0.20.x |
| M18 | Site and route table, multiple sites | M13 | v0.21.x |
| M19 | Site MTU = smallest send payload MTU, interface MTU updates with rate limits | M13, M16 | v0.22.x |
| M20 | Per-path fragmentation and reassembly, joined with dedup | M4, M11, M19 | v0.23.x |
| M21 | TUN endpoint, TUN MTU from site MTU, ICMP too-big, capability check and pre-created TUN | M15, M18, M19, M3 | v0.24.x |
| M22 | TAP and userspace proxy endpoints | M21 | v0.25.x |
| P1 | QUIC underlay (post-1.0) | M17 | after v1.0.0 |
| X1 | Protector hook at the underlay boundary | M7 | v0.7.x or later |
| X2 | Auth plug-in | X1 | v0.7.x or later |
| X3 | Crypto plug-in (AEAD) | X2 | v0.7.x or later |
| X4 | WireGuard under or over paths | X1, M15, M16 | v0.16.x or later |
| O1 | Daemon metrics export on a Unix socket | M0 | v0.1.x or later |
| O2 | API process: JSON over HTTP, HTTPS with supplied or generated cert, SIGHUP reload, loopback-only default allowlist, privileged-port check | O1, M2, M9, M3 | v0.9.x or later |
| O3 | Web UI: graphics home page and drill-downs | O2, O5 | v0.9.x or later |
| O4 | API listener on the tunnel IP, reachable across the VPN | O2, M21 | v0.21.x or later |
| O5 | Metrics history: memory cap or time window, optional disk store with size limit | O2 | v0.9.x or later |

```mermaid
flowchart LR
  subgraph main [Main track]
    M0 --> M1 --> M2 --> M3
    M1 --> M4 --> M5
    M0 --> M6
    M4 --> M7
    M5 --> M7
    M7 --> M8
    M1 --> M8
    M7 --> M9
    M2 --> M10
    M6 --> M10
    M9 --> M10
    M8 --> M10
    M4 --> M11
    M9 --> M12
    M10 --> M13
    M11 --> M13
    M12 --> M13
    M13 --> M14
    M10 --> M15
    M9 --> M16
    M7 --> M17
    M15 --> M17
    M13 --> M18
    M13 --> M19
    M16 --> M19
    M4 --> M20
    M11 --> M20
    M19 --> M20
    M15 --> M21
    M18 --> M21
    M19 --> M21
    M3 --> M21
    M21 --> M22
  end
  M17 --> P1
  M7 --> X1 --> X2 --> X3
  X1 --> X4
  M15 --> X4
  M16 --> X4
  M0 --> O1 --> O2
  M2 --> O2
  M9 --> O2
  M3 --> O2
  O2 --> O5 --> O3
  O2 --> O3
  O2 --> O4
  M21 --> O4
```

### Old to new milestone numbers

Numbers used in drafts 1–7 map to the new numbers here. M0, M19, and M20
keep their numbers.

| Old | New | Milestone |
| --- | --- | --- |
| M0 | M0 | Skeleton |
| M22 | M1 | Foundations |
| M1 | M2 | Config schema, validation package, octovpncfg |
| M21 | M3 | Linux privilege preflight |
| M2 | M4 | Wire codec from octovpn-protocol spec |
| M3 | M5 | Test kit |
| M4 | M6 | Endpoints |
| M5 | M7 | UDP underlay and single path framing |
| M23 | M8 | Version handshake |
| M6 | M9 | Ping, RTT, loss, PathEvents, in-flight limiter, bandwidth rates |
| M7 | M10 | Loopback end to end |
| M8 | M11 | Dedup window (4096, 64-bit IDs) |
| M9 | M12 | Scheduler N / N+1 / N+m |
| M10 | M13 | Multi-path in process with redundancy and dedup |
| M11 | M14 | Loss adaptation |
| M12 | M15 | Remote netns harness with netem |
| M18 | M16 | Per-path MTU discovery in each direction, validation against config max, re-probe |
| M13 | M17 | TCP underlay and fallback |
| M14 | M18 | Site and route table, multiple sites |
| M19 | M19 | Site MTU = smallest send payload MTU, interface MTU updates with rate limits |
| M20 | M20 | Per-path fragmentation and reassembly, joined with dedup |
| M15 | M21 | TUN endpoint, TUN MTU from site MTU, ICMP too-big, capability check and pre-created TUN |
| M16 | M22 | TAP and userspace proxy endpoints |
| M17 | P1 | QUIC underlay (post-1.0) |

### Old issues

| Issue | Closed by |
| --- | --- |
| [#1](https://github.com/seanmcadam/octovpn/issues/1) pool manager to cap in-flight pings | M9 ping, stats, events, limiter |
| [#2](https://github.com/seanmcadam/octovpn/issues/2) pinger signals loss, latency, down to parent | M9 ping, stats, events, limiter |
| [#3](https://github.com/seanmcadam/octovpn/issues/3) hash/MAC checked only at the network boundary | X1 protector hook |

### M0 Skeleton, CI, metrics registry

- Scope: module `github.com/seanmcadam/octovpn`, `go 1.27.0` with
  toolchain go1.27.5, GPL-2.0-only LICENSE, README for the new daemon,
  `cmd/octovpn` that prints version, `internal/metrics` registry with
  JSON snapshot; root `CHANGES.md` with an Unreleased section; CI check
  that PRs update Unreleased.
- Tests: registry counter, gauge, label, and concurrent-update tests
  under `-race`, asserted through the JSON snapshot.
- Accept: `go build ./... && go vet ./... && go test -race ./...` pass;
  CI green; LICENSE present; CI runs both families and the
  `testkit/family` coverage check is in place. Docs and `CHANGES.md`
  updated before tagging.
- Metrics: `octovpn_build_info`, `octovpn_start_time_seconds`,
  `octovpn_metrics_series`.
- Status: complete.

### M1 Foundations: catalog, logging, version, CLI and daemon skeleton

- Scope: `internal/msgcode` Go catalog table, docs generator, release
  snapshot and immutability test; `internal/log` slog handler with syslog
  levels, required fields, stacks at ERR and above, panic recovery
  logging, journal detection, log ring; `internal/version` with ldflags
  injection and `v0.0.1-dev` fallback; `cmd/octovpn` subcommands `run`,
  `connect` (stub), `check-config`, `debug-dump`, `version`, `help`;
  sd_notify READY/STOPPING/WATCHDOG; SIGHUP and SIGTERM handling; sample
  systemd unit and install notes.
- Tests: catalog uniqueness and immutability; level filtering and
  subsystem overrides; required log fields; stack on ERR; panic recovered
  and logged; journal detection via `JOURNAL_STREAM` and `INVOCATION_ID`;
  version string in version output; CLI exit codes; notify messages to a
  fake `NOTIFY_SOCKET`.
- Accept: `go test -race ./internal/msgcode ./internal/log ./internal/version ./cmd/octovpn`;
  `octovpn version` prints the tag or `v0.0.1-dev`;
  `go generate ./internal/msgcode` regenerates `docs/messages.md` with no
  diff; CI runs the catalog immutability test. Docs and `CHANGES.md`
  updated before tagging.
- Metrics: `log_messages_total{level}`, `log_messages_total{code}`,
  `octovpn_build_info{version,commit}`.
- Status: complete.

### M2 Config schema and octovpncfg

- Scope: `internal/config` types and validation, embedded JSON Schema
  from octovpn-protocol (Q6 A), `cmd/octovpncfg` with `init`, `validate`,
  `fmt`, `set`, `cert`. Output is pretty-printed with 2-space indent.
  Endpoint types loop, sink, generator; paths with role, underlay, listen, and remote;
  redundancy m; MTU fields; frag limits; TLS `state_dir`; API listeners,
  allowlist CIDRs, TLS files; history limits.
- Tests: valid and invalid fixtures, unknown fields rejected, bad CIDR
  rejected, history window plus memory cap rejected, `fmt` idempotent.
  `octovpncfg cert` writes a valid self-signed pair. Daemon loads a
  tool-written file.
- Accept: `octovpncfg init > c.json && octovpncfg validate --config c.json`;
  `octovpncfg fmt --config c.json | diff c.json -` empty; CI runs
  `octovpncfg validate --config` on `testdata/*.json`; v4 and v6 address, prefix,
  and listener fixtures accepted, invalid ones in each family rejected.
  Docs and `CHANGES.md` updated before tagging.
- Status: complete.

### M3 Linux privilege preflight

- Scope: `internal/priv`: `RequiredCaps` from config, `EffectiveCaps` via
  `unix.Capget`, `Preflight` with `MissingCapsError`;
  `octovpn check-privileges`; `octovpncfg check-privileges`; preflight
  log fields and metrics; README section with setcap, systemd, and
  pre-created TUN instructions; CLI prints the plain error with the
  setcap example, systemd sends it to the journal with a priority prefix.
- Tests: mapping and error text. Integration: unprivileged run fails with
  the message; with setcap it passes; ambient caps via `systemd-run` or
  `unshare` where available.
- Accept: `go test -race ./internal/priv`; as an unprivileged user,
  `octovpn check-privileges --config tun.json` exits non-zero and prints
  the setcap command for its own path; after
  `sudo setcap 'cap_net_admin+ep'` it exits 0; `getcap` shows the caps.
  Docs and `CHANGES.md` updated before tagging.
- Metrics: `preflight_ok`, `preflight_required_caps{cap}`,
  `preflight_effective_caps{cap}`, `preflight_missing_caps`.
- Status: complete.

### M4 Wire codec from octovpn-protocol spec

- Scope: add the octovpn-protocol submodule pinned to a protocol tag
  (spec writing happens in that repo). Then `internal/wire` implemented
  from the pinned spec: encode/decode of the header, extensions, and
  payload; version and length checks; MTUProbe and MTUProbeAck;
  Fragment with the fragment extension; Hello and HelloAck; run the
  protocol repo's conformance vectors; CI check that submodule, manifest,
  and code versions match.
- Tests: every manifest vector decodes or is rejected as listed; round
  trip per type, including Fragment; truncated, bad version, bad length
  rejected; unknown non-critical extension skipped; unknown critical
  extension rejected; reserved flag bits ignored; fuzz decoder with the
  committed corpus.
- Accept: `go test -race ./internal/wire && go test -fuzz=FuzzDecode -fuzztime=30s ./internal/wire`;
  submodule, manifest, and code versions match in CI. Family-independent
  logic is listed as such in the coverage check; any network-facing part
  runs on both families. Docs and `CHANGES.md` updated before tagging.
- Metrics: `octovpn_wire_decode_errors_total{reason}`,
  `wire_reserved_nonzero_total{field}`.
- Status: complete.

### M5 Test kit

- Scope: fakeclock, mempath pair with optional per-direction MTU limit,
  impairment shim, metrics asserter over snapshot and JSON.
- Tests: shim produces the configured loss rate within tolerance for a
  seed; delay and reorder observed; datagrams above the MTU limit dropped
  per direction; same seed gives same result.
- Accept: `go test -race ./internal/testkit/...`; family helper fails a
  deliberately single-family test. Docs and `CHANGES.md` updated before
  tagging.
- Status: complete.

### M6 Loop, sink, generator endpoints and test peer

- Scope: `internal/endpoint`: Endpoint interface with MTU; loop bounces
  packets with a reply marker; sink counts and discards; generator emits
  sequenced, timestamped packets of chosen sizes and checks replies for
  loss, RTT, order, duplicates. Same endpoints selectable in the daemon
  config and run by `cmd/octovpn-peer` (Q7 C).
- Tests: standalone per endpoint. Generator to loop to generator over
  in-process pipes. Peer binary answers a generator over loopback UDP
  frames.
- Accept: `go test -race ./internal/endpoint`; 10,000 packets through
  loop, all returned in order; `octovpn-peer --mode loop` runs and its
  counters appear in its snapshot; generator sends v4 and v6 packets and
  endpoint counters carry the family label. Docs and `CHANGES.md` updated
  before tagging.
- Metrics: `endpoint_packets_read_total`, `endpoint_packets_written_total`,
  `endpoint_bytes_read_total`, `endpoint_bytes_written_total`,
  `sink_discarded_total`, `loop_bounced_total`, `gen_sent_total`,
  `gen_received_total`, `gen_out_of_order_total`, `gen_rtt_seconds`,
  `endpoint_mtu_bytes`.
- Status: complete.

### M7 UDP underlay and single path

- Scope: `internal/underlay` UDP with DF bit set, link MTU read,
  message-too-big send errors returned; `internal/path` with read and
  write goroutines, plain Protector at the boundary, `sync.Pool` scratch
  buffers; initial PathMTU = `min(config max, link MTU minus IP/UDP overhead)`.
- Tests: path over mem pair. UDP loopback. Frames delivered to a fake
  site. Oversize send returns `ErrMsgTooBig`.
- Accept: `go test -race ./internal/underlay ./internal/path`;
  assertions through the registry JSON on 127.0.0.1 and ::1. Docs and
  `CHANGES.md` updated before tagging.
- Metrics: `path_tx_frames_total`, `path_rx_frames_total`,
  `path_tx_bytes_total`, `path_rx_bytes_total`, `path_link_mtu_bytes`,
  `path_tx_mtu_bytes`, `underlay_msg_too_big_total`,
  `buffer_pool_gets_total`, `buffer_pool_allocs_total`,
  `buffer_pool_inuse_bytes`.
- Status: complete. The next tag is `v0.8.1`.

### M8 Version handshake

- Scope: Hello and HelloAck as the first exchange on each path, before
  data, ping, and auth; wire version plus compatibility table from the
  pinned octovpn-protocol release; higher protocol release decides and
  sends the verdict in HelloAck; lower end accepts it; feature bitmap;
  reject codes from the catalog; retry with backoff.
- Tests: accept compatible protocol releases; reject wire version
  mismatch or releases not in the table; lower side adopts the higher
  side's verdict, both accept and reject; tie-break on equal protocol
  releases; unknown optional feature bit ignored; unknown required
  feature bit refused; data before Hello dropped; Hello loss retried on
  the fake clock. Future conformance: Go-to-Rust (octorsvpn)
  cross-implementation handshake, using the protocol repo's
  cross-implementation testing rules.
- Accept: `go test -race ./internal/hello ./internal/path`; netns run
  with an incompatible protocol release refuses the path and both sides
  log `OVPN-E7001`; `hello_rejected_total{reason}` increments. Docs and
  `CHANGES.md` updated before tagging.
- Metrics: `hello_sent_total`, `hello_received_total`,
  `hello_accepted_total`, `hello_rejected_total{reason}`,
  `hello_timeouts_total`, `path_peer_info{path,version,wire}`,
  `path_data_before_hello_total`.
- Status: complete. The next tag is `v0.9.0`.

### M9 Ping, stats, events, limiter

- Scope: ping/pong on the fake clock, SRTT and loss EWMA, state machine,
  PathEvents, Limiter shared or split between pings and data, bandwidth
  rates from byte counters.
- Tests: timeout emits Loss then Down; recovery emits Up; in-flight never
  exceeds cap; Send returns `ErrSaturated` instead of growing.
- Accept: `go test -race ./internal/path`; impairment shim at 100% loss
  drives Down within the timeout budget; events and state checked through
  metrics; path metrics carry the underlay family label. Docs and
  `CHANGES.md` updated before tagging.
- Metrics: `path_rtt_seconds`, `path_loss_ratio`, `path_state`,
  `path_tx_bits_per_second`, `path_rx_bits_per_second`,
  `path_pings_sent_total`, `path_pings_lost_total`, `path_inflight`,
  `path_limiter_rejects_total`, `path_events_total{kind}`.
- Issues: closes #1 and #2.
- Status: complete. The next tag is `v0.10.0`.

### M10 Loopback end to end

- Scope: minimal site loop joining one endpoint, one path, and config;
  two daemon instances on loopback, or one daemon and one `octovpn-peer`,
  generator side and loop or sink side.
- Tests: glue across L4 to L0. Loopback UDP, run once with a daemon far
  side and once with the peer. Remote part comes in M15.
- Accept: start both processes with test configs; generator reports 0
  lost of 10,000 and RTT near 0; sink count equals sent; daemon snapshot
  shows matching counters; clean shutdown with no goroutine leak; run
  over v4 and v6 underlay with v4 and v6 inner packets. Docs and
  `CHANGES.md` updated before tagging.
- Metrics: `site_packets_routed_total`, `site_drops_total{reason}`.
- Status: complete. The next tag is `v0.11.2`.

### M11 Dedup window

- Scope: `internal/dedup` sliding bitmap of 4096 entries keyed by Session
  and 64-bit Packet ID.
- Tests: first copy new, repeats duplicate, older than window too old,
  reorder inside window handled, session change resets.
- Accept: `go test -race ./internal/dedup`. Family-independent logic.
  Docs and `CHANGES.md` updated before tagging.
- Metrics: `dedup_accepted_total`, `dedup_duplicates_total`,
  `dedup_too_old_total`, `dedup_session_resets_total`,
  `dedup_invalid_total`.
- Status: complete. The next tag is `v0.12.0`.

### M12 Scheduler N / N+1 / N+m

- Scope: `internal/sched`: rank usable paths by SRTT with hysteresis,
  pick m+1, handle fewer usable paths than m+1.
- Tests: scripted PathStats: m=0 picks one, m=1 picks two; Down removes a
  path; ties are stable; no flapping under close RTTs.
- Accept: `go test -race ./internal/sched`. Family-independent logic.
  Docs and `CHANGES.md` updated before tagging.
- Metrics: `sched_shortfall_total`, `sched_reselect_total`,
  `sched_selected_paths`. Unlabeled until M13.
- Status: complete. The next tag is `v0.13.0`.

### Fauxtun

- Scope: unprivileged `fauxtun` device, config-directory script paths,
  and the draft.17 protocol pin.
- Status: complete. The next tag is `v0.14.0`.

### M13 Multi-path in process

- Scope: site sends copies on the chosen paths; receiver dedups; wasted
  duplicates counted.
- Tests: three mem paths with impairment: N+1 loses nothing when one path
  drops 50%; each packet delivered once.
- Accept: `go test -race ./internal/site`; killing the best path fails
  over within the ping timeout budget; duplicates and failovers checked
  in metrics; a site with mixed v4 and v6 paths passes. Docs and
  `CHANGES.md` updated before tagging.
- Metrics: `sched_wasted_copies_total`, `sched_failovers_total`.
- Status: complete. The next tag is `v0.15.0`.

### M14 Path quality

- Scope: sliding-window loss bands, adaptive ping rates, the 3 s
  liveness rule, quality-aware ranking when `adaptive` is true, and
  `site_state`. Adaptive raise and lower of `m` stays deferred.
- Tests: fake clock window and liveness boundaries, quality vectors,
  ranking with mixed bands, `site_state` transitions, `adaptive=false`,
  and a 3-path UDP case that excludes then readmits a MAJOR_LOSS path.
- Accept: `go test -race ./internal/path ./internal/sched ./internal/site`;
  quality vectors pass; docs and `CHANGES.md` updated before tagging.
- Metrics: `path_quality{path}`, `path_quality_changes_total{path,from,to}`,
  `site_state{site}`.
- Status: complete. `v0.16.0` is tagged.

### M15 Remote netns harness

- Scope: `testkit/netns`, integration build tag, two namespaces joined by
  veth; far side can be a daemon or `octovpn-peer`.
- Tests: M10 scenario across netns; netem delay 80 ms one way; netem
  10% loss for `path_quality` DOWN and 3% loss for MAJOR_LOSS after the
  loss window settles; 100% loss on the client veth egress, then delete
  the qdisc. The 5% loss case is not used.
- Accept: `sudo go test -tags integration ./test/integration -run Netns`;
  `path_rtt_seconds` is within `[0.060, 0.150]`; `path_state` goes Down
  then Up; dual-stack veth links, plus v4-only and v6-only variants.
  Assertions read the `--metrics` snapshot file. Docs and `CHANGES.md`
  updated before tagging.
- Status: complete. The next tag is `v0.17.0`.

### M16 Per-path MTU discovery

- Scope: MTUProbe search per path and per direction (Q12 A), validation
  against `mtu.max`, periodic re-probe, immediate re-probe on too-big
  send errors and black-hole signs, payload MTU from protector overhead,
  MTUChanged and MTUProbeFailed events.
- Tests: fake clock and mem pair with per-direction MTU limits; config
  max lower than real MTU; probe loss vs size limit. Events reach the
  site. Remote: netns veth MTU 1280 discovered; MTU lowered mid-run
  detected within one re-probe or on the first too-big send.
- Accept: `go test -race ./internal/path -run MTU`;
  `sudo go test -tags integration ./test/integration -run MTU`;
  `path_tx_mtu_bytes` and `path_rx_mtu_bytes` equal the expected values
  in the metrics output; on v6 the payload MTU is 20 bytes smaller than
  on v4 for the same link MTU. Docs and `CHANGES.md` updated before
  tagging.
- Metrics: `path_tx_mtu_bytes`, `path_rx_mtu_bytes`,
  `path_tx_payload_mtu_bytes`, `path_rx_payload_mtu_bytes`,
  `path_mtu_state{direction}`, `path_mtu_probes_sent_total`,
  `path_mtu_probes_acked_total`, `path_mtu_probes_lost_total`,
  `path_mtu_changes_total{direction}`.
- Status: complete. The next tag is `v0.18.0`.

### C1 Conformance harness

- Inserted right after M16. Sean's decision, 2026-12-31.
- Ships as `v0.19.0`. Every later milestone shifts up one minor version.
- Status: complete. The next tag is `v0.19.0`.
- Scope: draft.22 CLI, `version --json`, snapshot `labels`, and the
  protocol go-only conformance workflow pinned at `v1.0.0-draft.23`.
  Interop stays non-gating until octorsvpn adopts the draft.22 CLI.

### M17 TCP underlay and fallback

- Scope: length-framed TCP transport; path falls back from UDP to TCP per
  config; TCP path MTU = `min(config max, link MTU)`.
- Tests: split and merged reads; M10 scenario over TCP; fallback when UDP
  is blocked.
- Accept: `go test -race ./internal/underlay`; netns run with UDP
  blocked falls back, on v4 and v6. Docs and `CHANGES.md` updated before
  tagging.
- Metrics: `path_underlay_info{kind}`, `path_fallbacks_total`.
- Status: complete. The protocol pin is `v1.0.0-draft.25`. The next
  release tag is `v0.20.0`.

### M18 Site and route table

- Scope: `internal/route` LPM table; several sites, each with its own
  path set.
- Tests: LPM lookups (port vpn9 iprouter tests as ideas); three-site
  in-process routing.
- Accept: `go test -race ./internal/route ./internal/site`; LPM lookups
  for v4 and v6 prefixes. Docs and `CHANGES.md` updated before tagging.
- Metrics: `route_entries`, `route_no_route_total`.

### M19 Site MTU and interface MTU

- Scope: site MTU = smallest send payload MTU among usable paths (Q9,
  Q10 B), applied to the endpoint; rate-limited changes; new path with
  smaller MTU lowers the interface MTU.
- Tests: site MTU with mixed path MTUs; decrease and increase timing on
  the fake clock; floor of 1280 for IPv6-capable and 576 for IPv4, path
  just below the floor marked unusable and counted, recovery after
  re-probe. Endpoint MTU follows site MTU; a below-floor path is excluded
  from site MTU and scheduling. Remote: netns with veth pairs at 1500 and
  1280; endpoint MTU matches the smaller path; a veth at MTU 1200 is
  marked unusable while traffic continues on the other path.
- Accept: `go test -race ./internal/site -run MTU`; netns run shows
  per-path MTU and `site_mtu_bytes` equal to the smallest usable path in
  the metrics output; with a veth at MTU 1200, `path_below_mtu_floor` is
  1 for that path and `site_paths_below_floor_total` increases; floor
  1280 checked with IPv6 inner traffic and 576 with IPv4-only. Docs and
  `CHANGES.md` updated before tagging.
- Metrics: `site_mtu_bytes`, `site_mtu_floor_bytes`,
  `site_mtu_changes_total{direction}`, `endpoint_mtu_bytes`,
  `path_below_mtu_floor{path}`, `site_paths_below_floor_total`.

### M20 Per-path fragmentation and reassembly

- Scope: `internal/frag`: path splits packets above its send payload MTU;
  receiver reassembles per copy (Session, Packet ID, Path ID); completed
  copies go to dedup; timeout and memory cap.
- Tests: split/join, reorder, duplicates, overlap, missing fragment,
  timeout, cap. Fragments of several copies interleaved with N+m dedup,
  first complete copy wins. Remote: netns lowers one path MTU below the
  interface MTU mid-run.
- Accept: `go test -race ./internal/frag ./internal/site -run Frag`;
  `sudo go test -tags integration ./test/integration -run Frag`;
  generator reports 0 lost; `path_packets_fragmented_total` rises during
  the gap and stops after the interface MTU drops; inner v4 and v6
  packets both fragmented and reassembled. Docs and `CHANGES.md` updated
  before tagging.
- Metrics: `path_packets_fragmented_total{path}`,
  `path_fragments_sent_total{path}`, `frag_fragments_received_total`,
  `frag_reassembled_total`, `frag_duplicate_fragments_total`,
  `frag_reassembly_timeouts_total`, `frag_reassembly_evicted_total`,
  `frag_reassembly_bytes`, `frag_late_fragments_total`.

### M21 TUN endpoint

- Scope: Linux TUN behind Endpoint; OS address and route setup; TUN MTU
  set from site MTU; ICMP Packet Too Big for packets above the TUN MTU
  (Q11 recommendation); preflight requires `CAP_NET_ADMIN` for TUN;
  pre-created TUN mode without `CAP_NET_ADMIN`, detecting failed runtime
  MTU changes.
- Tests: netns: ping and iperf3 across TUNs, one path then N+1;
  `ping -M do -s` around the MTU.
- Accept: `ping -c 20` across TUNs succeeds; failover under netem loss
  100% on the primary; TUN MTU matches `site_mtu_bytes`; oversize DF ping
  fails locally with message too big; `ping -6` cases return ICMPv6
  Packet Too Big. Docs and `CHANGES.md` updated before tagging.
- Metrics: `tun_read_errors_total`, `tun_write_errors_total`,
  `tun_icmp_too_big_sent_total`, `tun_mtu_change_failed_total`.

### M22 TAP and proxy

- Scope: TAP for L2, userspace proxy endpoint.
- Accept: same netns checks as M21 over TAP, with v4 and v6 inner
  traffic. Docs and `CHANGES.md` updated before tagging.

### P1 QUIC underlay (post-1.0)

- Scope: QUIC datagrams behind Transport; path MTU read from QUIC;
  post-1.0.
- Accept: M15 scenario passes over QUIC; path MTU reported. Docs and
  `CHANGES.md` updated before tagging.

### X1 to X4 Auth and crypto track

- X1: Protector interface and plain implementation wired at the path
  boundary; Overhead reported. Test: inner layers never call Seal or
  Open. Closes #3. Depends on M7.
- X2: Auth plug-in: handshake frames (type 7), peer identity, reject on
  failure. Tested alone and across netns. Depends on X1.
- X3: AEAD plug-in using the extension slot; tamper and replay tests;
  payload MTU drops by its overhead; fragments sealed individually.
  Depends on X2.
- X4: WireGuard under the paths (underlay over a wg interface) or over
  them; MTU probing sees the wg overhead when it is underneath. Depends
  on X1, M15, M16.
- Accept: X1 to X4 tests pass alone and across netns. Docs and
  `CHANGES.md` updated before tagging.
- Metrics: `protect_open_failures_total`, `auth_failures_total`,
  `protect_rekeys_total`, `protect_overhead_bytes`.

### O1 to O5 API and web track

- O1: Daemon serves Registry snapshots on a local Unix socket. Depends on
  M0.
- O2: `cmd/octovpn-api` serves the JSON API over HTTP; HTTPS with
  configured cert and key or a self-signed cert generated into
  `state_dir` on first start and reused across restarts until removed
  (Q17 B); SIGHUP reloads certs; IP allowlist, empty means loopback only.
  Preflight in the API process requires `CAP_NET_BIND_SERVICE` only when
  a listener port is below 1024, with the same error and fixes. Depends
  on O1, M2, M9, M3.
- O3: Web UI in the API process, Go templates plus JS charts: home page
  with network bandwidth, interface bandwidth, latency, loss; drill-downs
  per local interface, remote site, network interface; graphs read
  history from O5. Depends on O2, O5.
- O4: Listener on the tunnel-internal IP, started after the TUN address
  exists and retried until then; queried from the far netns across the
  tunnel. Depends on O2, M21.
- O5: Metrics history in the API process: time window (default 1h) or
  memory cap, memory only by default, optional disk persistence with size
  limit (default 256 MiB); JSON history endpoint. Depends on O2.
- Accept: `curl -s localhost:PORT/api/v1/metrics` lists every registered
  series; a non-loopback client with empty allowlist gets 403; HTTPS
  works with supplied and generated certs and after SIGHUP; a generated
  cert has the same fingerprint after an API restart, the key file is
  mode 0600, and removing it makes the next start generate a new one; O5
  history tests pass; O4: `curl http://10.77.0.1:9100/api/v1/metrics`
  from the far namespace succeeds; listeners, allowlist entries, and
  tunnel addresses tested on v4 and v6; API metrics carry the listener
  family label. Docs and `CHANGES.md` updated before tagging.
- Metrics: `api_requests_total`, `api_denied_total`, `api_tls_errors_total`,
  `api_cert_reloads_total`, `api_cert_generated_total`,
  `api_snapshot_errors_total`, `history_samples`, `history_bytes`,
  `history_evicted_total`, `history_disk_bytes`,
  `history_disk_write_errors_total`.

## 9. Test strategy

Cross-implementation testing rules and the conformance corpus live in
octovpn-protocol. The Go tests below consume those vectors and add the
Go-specific harnesses.

| Layer | Standalone | Glue | Local | Remote |
| --- | --- | --- | --- | --- |
| L0 Underlay | Socket tests on loopback; TCP split and merged reads; DF bit set (`IPV6_MTU_DISCOVER` on v6); msg-too-big reported as error | Below: OS sockets. Above: path sees whole datagrams | 127.0.0.1 and ::1, UDP and TCP | Two netns over dual-stack veth, plus v4-only and v6-only links |
| L1 Path | Fake clock drives ping timeout, EWMA, limiter, per-direction MTU probe search, re-probe, black-hole check; fragment split at payload MTU | Below: mem pair with MTU limit or UDP. Above: MTU events reach the site loop | Two paths over loopback UDP on v4 and v6, asymmetric MTU limits per direction | netns, netem delay and loss; veth MTU 1500 and 1280; MTU lowered mid-run; ICMPv4 and ICMPv6 too-big handled |
| Fragmentation and reassembly | Split and join; out-of-order, duplicate, overlapping, missing fragments; timeout; limits | Reassembly then dedup: fragments of several copies interleaved, first complete copy wins | Multi-path in process with per-path MTU limits and impairment | netns: lower a path MTU below the interface MTU mid-run; fragments counted, no packet lost; inner v4 and v6 packets |
| L2 Scheduler and dedup | Ranking with ties and hysteresis; dedup table tests (dup, old, session change) | Below: scripted PathStats with MTU. Above: site hands it packets | Multi-path in process with impairment shim and per-path MTU limits | Two or three veth pairs with different MTUs; a site with mixed v4 and v6 paths |
| L3 Site and route | Route lookup, site MTU = smallest send payload MTU, rate-limited interface MTU changes, new path with smaller MTU | Below: fake paths. Above: fake endpoints | Generator to loop to sink in one process, inner v4 and v6 packets | Two daemons, or daemon and octovpn-peer, in netns, both families |
| L4 Endpoint | Loop bounce, sink counts, generator sequence and size checks, MTU set | Below: site delivers packets. Above: OS (TUN) later | Pipes and in-process endpoints; test peer binary; v4 and v6 packets | TUN across netns with `ping -M do` and `ping -6`; `iperf3 -4` and `-6`; ICMP and ICMPv6 too-big above TUN MTU |
| Config | Schema and semantic validation including MTU, listeners, allowlist, TLS, history limits; v4 and v6 addresses and prefixes, including bracketed `[v6]:port`; pretty-print round trip | Daemon and API load the tool's output | CLI on fixture files | n/a |
| Metrics, API, web | Registry concurrency, JSON snapshot, allowlist matching; history memory cap, time window, disk limit and rotation | API reads daemon socket; web pages read the JSON API | HTTP and HTTPS on 127.0.0.1 and ::1, supplied and generated certs, generated cert reused across restarts, SIGHUP reload; denied client IP in each family; v4 and v6 allowlist entries | API on the tunnel IP queried from the far netns, v4 and v6 tunnel addresses |
| CLI and daemon | Subcommand parsing, flag overrides, exit codes, CLI capability error text | CLI loads config through the same path as the daemon | Foreground run, SIGHUP reload, SIGTERM shutdown | `systemd-run` with `Type=notify`; journal output and priority prefixes; READY and WATCHDOG |
| Logging | Level filtering per syslog level, subsystem overrides, required fields present, stack at ERR and above, panic recovery logged | Log records carry codes from the catalog | Text, JSON, and journal formats; debug-dump contents and redaction | journald capture in a netns run |
| Message catalog | Unique codes, valid format, docs generation | Errors from each subsystem map to catalog codes | Immutability test against previous release snapshot | n/a |
| Handshake | Hello encode/decode; compatibility table lookup | Path refuses data before Hello; auth starts only after Hello when present | Accept, reject, lower side adopts the verdict, tie-break on equal protocol release, unknown optional and required feature bits, future Go-to-Rust cross-implementation case | Same cases across netns on v4 and v6 |
| Wire spec and conformance | Manifest vectors from the pinned octovpn-protocol submodule decode or reject as listed; submodule, manifest, and code versions match | Codec implemented from the protocol spec; wire changes land in octovpn-protocol first, then the submodule is bumped | Golden files and fuzz corpus | Conformance peer over v4 and v6 against a foreign implementation |
| Protector | Seal/open round trip, tamper rejection, overhead reported | Only the underlay boundary calls it; payload MTU shrinks by overhead; fragments sealed individually | Plain and test protector | Auth plug-in across netns |

### Dual-stack rule

- Every test that touches the network, addresses, MTU, or ICMP runs as a
  table or subtests named `ipv4` and `ipv6`. Tests with no family, such
  as pure codec or dedup logic, are marked family-independent in the
  coverage list.
- Underlay: path sockets over v4 and v6 addresses, UDP and TCP, including
  a site whose paths mix v4 and v6.
- Inner traffic: v4 and v6 packets through loop, sink, generator, and
  later TUN, including v6 inner packets over a v4 underlay and the
  reverse.
- API and web: listeners bound on v4 and v6, allowlist entries in both
  families, default loopback-only allowlist covering 127.0.0.0/8 and ::1.
- Config: v4 and v6 addresses, prefixes, and `[v6]:port` listeners
  validated; invalid forms in either family rejected.
- MTU: floor 1280 when IPv6 is carried and 576 for IPv4 only; underlay
  overhead 28 bytes for IPv4 plus UDP and 48 for IPv6 plus UDP; IPv6
  routers never fragment, so an oversize v6 datagram is dropped and may
  return ICMPv6 Packet Too Big.
- Too big: ICMP Fragmentation Needed on v4 and ICMPv6 Packet Too Big on
  v6, both from TUN to the local sender and both as underlay feedback to
  MTU discovery.
- Metrics carry a family label where relevant, for example
  `path_tx_frames_total{path,family}` for the underlay and
  `endpoint_packets_read_total{endpoint,family}` for inner packets.
- Coverage check: `testkit/family` records which family subtests ran for
  each test listed as dual-stack, and fails the run when ipv4 or ipv6 is
  missing. CI runs the check on unit and netns jobs.
- A TUN that carries IPv6 uses the 1280 floor even when the underlay path
  is IPv4, and the reverse. The floor follows the inner traffic, not the
  underlay family.
- IPv6 link-local addresses on veth links are enough for a v6-only path;
  global v6 addresses are added where routing across namespaces needs
  them.

### Metrics-driven assertions

- Unit tests read the Registry snapshot, or its JSON encoding, instead of
  internal fields wherever the value is a metric.
- Process-level tests (loopback, netns, peer) query the JSON API over
  HTTP and assert on the returned series.
- Each milestone lists the metrics it adds; its acceptance checks those
  series by name, so a missing or misnamed metric fails the test.
- A coverage test compares the set of registered series with a checked-in
  list, so every counter stays reportable. The normative series list is
  the metrics registry in octovpn-protocol.
- Internal state is still checked where no metric exists, such as decoded
  frame contents.

### MTU validation

- Unit: probe search on the fake clock with a mem pair that drops
  datagrams above a set size, separately per direction; config max caps
  the result; lost probes retried; re-probe timer; black-hole detection.
- Glue: path MTU change emits MTUChanged to the site; site MTU becomes
  the smallest send payload MTU; endpoint MTU updated; protector overhead
  lowers payload MTU.
- Local: loopback UDP with the generator sweeping packet sizes.
- Remote: netns with two veth pairs at MTU 1500 and 1280; each path and
  direction reports its own MTU; asymmetric MTU by setting the two ends
  of a veth differently where the kernel allows, otherwise by a
  directional impairment shim.
- Interface MTU: a new path with a smaller MTU lowers the endpoint MTU;
  rate limits observed with the fake clock.
- Floor: unit tests put a path just below and just at 1280 (IPv6-capable)
  and 576 (IPv4 only); below-floor paths are unusable and counted, and
  recover after a re-probe. Glue: site MTU ignores a below-floor path.
  Remote: netns with one veth at MTU 1200 and another at 1500; the 1200
  path is unusable, the interface MTU stays at the 1500 path's payload
  MTU, and traffic continues on the other path.

### Fragmentation and reassembly validation

- Unit: split and join round trip at several payload MTUs; fragments out
  of order, duplicated, overlapping, and missing; reassembly timeout;
  memory cap eviction; malformed fragment extension rejected.
- Glue: reassembly in front of dedup. Fragments from two or three copies
  interleaved; one copy missing a fragment while another completes; first
  complete copy delivered once; late fragments of a delivered packet
  dropped.
- Local: in-process multi-path where one path's MTU is below the packet
  size; that path's fragments counted; packet delivered.
- Remote: netns, lower one veth MTU below the interface MTU mid-run;
  fragments appear in metrics, generator reports no loss; after the
  interface MTU is lowered, fragmentation stops.

### Metrics history validation

- Time window: with the fake clock, samples older than the window are
  evicted; default window is 1 hour.
- Memory cap: stored bytes never exceed the cap; oldest samples evicted
  first.
- Disk: with persistence on, restart keeps history; files never exceed
  `disk_max_bytes`; write failure is counted and serving continues.
- Config: window and memory cap together rejected by `octovpncfg validate`.

### Fakes and harnesses

- `testkit/fakeclock`: manual clock for ping intervals, timeouts, EWMA,
  MTU re-probe, MTU change limits, reassembly timeout, and history
  eviction; no sleeps in unit tests.
- `testkit/mempath`: in-memory Transport pair with optional per-direction
  MTU limits, and a fake Path that emits scripted frames and events.
- `testkit/impair`: shim between two Transports for loss, delay, jitter,
  reorder, duplication, rate limits, and per-direction MTU limits, driven
  by a seed.
- `internal/endpoint` and `cmd/octovpn-peer`: loop, sink, and generator,
  in the daemon and as a separate peer (Q7 C).
- `testkit/netns`: creates namespaces and dual-stack veth pairs with v4
  and v6 addresses on each end, plus v4-only and v6-only variants; netem
  qdiscs and per-link MTUs; skipped when unprivileged.
- `testkit/family`: runs a test over ipv4 and ipv6 and checks that both
  family subtests ran.
- `testkit/metrics`: asserts series from a Registry snapshot, its JSON,
  or the HTTP JSON API.

A test that sleeps and checks nothing does not count. Unit tests run
under `-race` in CI. Netns tests run in a separate required CI job with
`sudo`, and locally with
`sudo go test -tags integration ./test/integration -run 'Netns|MTU'`.
A local run skips when root, `ip`, or `tc` is missing. The CI job fails
if those are missing. Both CI jobs run IPv4 and IPv6, and the family
coverage check fails the job if either is missing.

Conformance: Go tests load the protocol repo's `manifest.json` through
the submodule. A later Go-to-Rust run uses the cross-implementation
testing rules in octovpn-protocol. Optional conformance peer:
`octovpn-peer --conformance` answers Hello, Ping, MTUProbe, and loop
traffic as the spec requires.

## 10. Branching, versioning, and releases

- All development happens on `dev`. Each change gets a PR branch named
  `<NNNN>-<slug>`, where NNNN is the next GitHub issue or PR number,
  zero-padded, and the PR targets `dev`.
- Merges are standard merges only, never squash or rebase, and happen
  only after Sean says Merge.
- Versions are annotated `vX.Y.Z` tags. No GitHub Releases unless Sean
  asks.
- While X=0, Y increases by 1 when a milestone completes and Z resets
  to 0. Through M16, Y matched the milestone number. M17 is complete.
  The next tag is `v0.20.0`.
  A conformance-harness milestone inserted right after M16 ships as
  `v0.19.0`. Every later milestone shifts up one minor. That decision
  is Sean's, 2026-12-31. After this release, the next tag is `v0.21.0`.
- X and O track work does not get its own Y; it ships as Z bumps within
  the current main-track Y.
- The main track ends at M22. When M22 is complete, the version goes to
  `v1.0.0`. QUIC (P1) comes after 1.0.
- The old `vpn*` branches are kept until M10, the first end-to-end
  loopback run, is done. Then each is tagged `archive/<branch>` and
  deleted after Sean confirms.
- Every tag update MUST include the matching documentation updates. Each
  tag's changes are recorded in an accumulating root `CHANGES.md`, newest
  first, with an Unreleased section at the top that is moved into a tag
  section at release.
- The release rule applies to octovpn and to octovpn-protocol.
- Protocol versioning (protocol release, wire version, compatibility
  table) is independent of this software version and is defined in
  octovpn-protocol. A wire change lands in octovpn-protocol first, then
  the submodule is bumped in the octovpn PR.

## 11. Open points

These items are still open for the Go implementation. Protocol open
questions, including Hello layout confirmation and fragment-extension
encoding, are listed in
[spec section 13](https://github.com/seanmcadam/octovpn-protocol/blob/main/spec/octovpn-wire-v1.md#13-open-questions).

- Handshake tie-break, proposed: when both ends implement the same
  protocol release, each checks the shared table and a reject from either
  side stands. The current protocol Draft also describes a nonce and Node
  ID tie-break. Sean's confirmation is pending; the Go handshake follows
  the pinned spec once that point is closed.
- Unknown protocol release, proposed: the deciding end rejects a peer
  release that is not in its table.
- Hello layout grows to carry the protocol release and implementation id;
  the final offsets are fixed in octovpn-protocol.
- Catalog examples keep Introduced `v0.1.0`, which is the M1 series where
  the catalog lands.
- Fragments and dedup: copies on different paths can be split
  differently, so reassembly is keyed per copy by Path ID, and dedup runs
  only on complete packets. This is the planned Go behavior; the wire
  encoding of the fragment extension is still an open protocol question.
- Loss-adaptation thresholds are fixed in M14.
- Timer defaults in the protocol spec are starting values; the milestone
  that implements each machine confirms or changes them and updates the
  spec in the same change set, landing the spec change in
  octovpn-protocol first.
- Config schema, API schemas, metrics registry, message registry, logging
  semantics, and cross-implementation testing rules are being added to
  octovpn-protocol in parallel. Until those documents exist, Go work uses
  the decisions in this plan and switches to the protocol documents when
  they land.
- M17 is complete. The next tag is `v0.20.0`. Next implementation work
  is M18, which ships as `v0.21.0`. Later milestones keep the one-minor
  shift recorded after M16. The current vendored protocol pin is
  `v1.0.0-draft.25`.
