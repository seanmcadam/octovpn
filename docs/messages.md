# Message catalog

Generated from `internal/msgcode/messages.json`, vendored from [octovpn-protocol](https://github.com/seanmcadam/octovpn-protocol) tag `v1.0.0-draft.24`. Do not edit by hand; run `go generate ./internal/msgcode`.

Codes are append-only. A code never changes number or meaning and is never reused.

| Code | Name | Severity | Subsystem | Message | Context | Introduced |
| --- | --- | --- | --- | --- | --- | --- |
| `OVPN-N1001` | `daemon-ready` | notice | core | daemon ready | version | v1.0.0-draft.1 |
| `OVPN-E1001` | `startup-failed` | error | core | startup failed | reason | v1.0.0-draft.1 |
| `OVPN-E1002` | `shutdown-error` | error | core | shutdown error | reason | v1.0.0-draft.1 |
| `OVPN-E1003` | `panic-recovered` | crit | core | panic recovered | reason | v1.0.0-draft.1 |
| `OVPN-E1004` | `startup-aborted` | error | core | startup aborted | reason | v1.0.0-draft.1 |
| `OVPN-E2001` | `invalid-config` | error | config | invalid config | reason, key | v1.0.0-draft.1 |
| `OVPN-E2002` | `unknown-config-field` | error | config | unknown config field | key | v1.0.0-draft.1 |
| `OVPN-E2003` | `history-window-and-memory-cap` | error | config | history window and memory cap both set | window, max_bytes | v1.0.0-draft.1 |
| `OVPN-E2004` | `invalid-address` | error | config | invalid address or prefix | value, family | v1.0.0-draft.1 |
| `OVPN-E2005` | `tls-cert-key-mismatch` | error | config | TLS cert and key must both be set or both empty | cert_file, key_file | v1.0.0-draft.1 |
| `OVPN-W3001` | `malformed-frame-dropped` | warning | wire | malformed frame dropped | path, reason | v1.0.0-draft.1 |
| `OVPN-W3002` | `unknown-frame-type-dropped` | warning | wire | unknown frame type dropped | path, type | v1.0.0-draft.1 |
| `OVPN-W3003` | `data-received-before-hello` | warning | wire | data received before hello | path | v1.0.0-draft.1 |
| `OVPN-E3004` | `unknown-critical-extension` | error | wire | unknown critical extension | path, extension | v1.0.0-draft.1 |
| `OVPN-N4001` | `path-up` | notice | path | path up | path, site, family | v1.0.0-draft.1 |
| `OVPN-W4001` | `path-loss` | warning | path | path loss | path, site | v1.0.0-draft.1 |
| `OVPN-E4001` | `path-down` | error | path | path down | path, site, reason | v1.0.0-draft.1 |
| `OVPN-E4002` | `underlay-dial-failed` | error | path | underlay dial failed | path, remote, family, reason | v1.0.0-draft.1 |
| `OVPN-W4003` | `tcp-fallback` | warning | path | falling back to tcp | path, family | v1.0.0-draft.1 |
| `OVPN-W4004` | `path-saturated` | warning | path | path saturated | path | v1.0.0-draft.1 |
| `OVPN-W5001` | `path-mtu-below-floor` | warning | mtu | path MTU below floor | path, site, payload_mtu, floor | v1.0.0-draft.1 |
| `OVPN-N5001` | `site-mtu-changed` | notice | mtu | site MTU changed | site, mtu, direction | v1.0.0-draft.1 |
| `OVPN-W5002` | `reassembly-timeout` | warning | frag | reassembly timeout | path, packet_id | v1.0.0-draft.1 |
| `OVPN-E5003` | `fragment-send-failed` | error | frag | fragment send failed | path, reason | v1.0.0-draft.1 |
| `OVPN-N5004` | `scheduler-failover` | notice | sched | scheduler failover | site, path | v1.0.0-draft.1 |
| `OVPN-W5005` | `redundancy-shortfall` | warning | sched | redundancy shortfall | site, wanted, usable | v1.0.0-draft.1 |
| `OVPN-E6001` | `missing-capabilities` | error | priv | missing capabilities | missing, endpoint | v1.0.0-draft.1 |
| `OVPN-E6002` | `capability-preflight-aborted` | error | priv | startup aborted | reason | v1.0.0-draft.1 |
| `OVPN-W6003` | `precreated-tun-degraded` | warning | priv | pre-created tun without capabilities | endpoint | v1.0.0-draft.1 |
| `OVPN-E7001` | `incompatible-peer-version` | error | hello | incompatible peer version | path, local_protocol, peer_protocol, reason | v1.0.0-draft.1 |
| `OVPN-E7002` | `unknown-required-feature-bit` | error | hello | unknown required feature bit | path, bit | v1.0.0-draft.1 |
| `OVPN-E7003` | `wire-version-unsupported` | error | hello | wire version unsupported | path, wire | v1.0.0-draft.1 |
| `OVPN-E7004` | `hello-timeout` | error | hello | hello timeout | path | v1.0.0-draft.1 |
| `OVPN-E7005` | `known-bad-build` | error | hello | known-bad build | path, implementation, software | v1.0.0-draft.1 |
| `OVPN-E7006` | `incompatible-protocol-release` | error | hello | incompatible protocol release | path, local_protocol, peer_protocol | v1.0.0-draft.1 |
| `OVPN-E7007` | `verdict-unadvertised-feature` | error | hello | verdict selected unadvertised feature | path, feature | v1.0.0-draft.1 |
| `OVPN-E8001` | `api-allowlist-denied` | error | api | client address is not on the API allowlist | client, family | v1.0.0-draft.1 |
| `OVPN-E8002` | `api-tls-handshake-failed` | error | api | tls handshake failed | listener, family, reason | v1.0.0-draft.1 |
| `OVPN-N8001` | `api-cert-generated` | notice | api | generated self-signed api certificate | state_dir | v1.0.0-draft.1 |
| `OVPN-W8002` | `history-disk-write-failed` | warning | api | history disk write failed | reason | v1.0.0-draft.1 |
| `OVPN-E8003` | `api-snapshot-failed` | error | api | metrics snapshot fetch failed | reason | v1.0.0-draft.1 |
| `OVPN-N8004` | `api-cert-reloaded` | notice | api | api certificate reloaded | listener | v1.0.0-draft.1 |
| `OVPN-N9001` | `endpoint-started` | notice | endpoint | endpoint started | endpoint, type | v1.0.0-draft.1 |
| `OVPN-E9001` | `tun-open-failed` | error | endpoint | tun open failed | endpoint, reason | v1.0.0-draft.1 |
| `OVPN-W9002` | `tun-mtu-change-failed` | warning | endpoint | tun MTU change failed | endpoint, mtu | v1.0.0-draft.1 |
| `OVPN-W9003` | `icmp-too-big-sent` | warning | endpoint | icmp packet too big sent | endpoint, family, mtu | v1.0.0-draft.1 |
| `OVPN-E2006` | `invalid-site-id` | error | config | invalid site id | id, site | v1.0.0-draft.5 |
| `OVPN-E2007` | `reserved-config-key` | error | config | reserved config key | key | v1.0.0-draft.5 |
| `OVPN-E2008` | `invalid-path-role` | error | config | invalid path role | path, role, key | v1.0.0-draft.5 |
| `OVPN-E2009` | `invalid-route-table` | error | config | invalid route table | endpoint, route_table | v1.0.0-draft.5 |
| `OVPN-W3005` | `unsupported-auth-ext-scheme` | warning | wire | unsupported auth/ext scheme | path, scheme | v1.0.0-draft.7 |
| `OVPN-E2010` | `invalid-generator-config` | error | config | invalid generator config | endpoint, key | v1.0.0-draft.7 |
| `OVPN-E7008` | `site-id-loop` | error | hello | site id loop | path, site_id | v1.0.0-draft.8 |
| `OVPN-E2011` | `local-site-id-conflict` | error | config | local site id conflict | site_id, site | v1.0.0-draft.9 |
| `OVPN-E2012` | `state-dir-required` | error | config | state_dir required | state_dir | v1.0.0-draft.10 |
| `OVPN-E2013` | `faux-script-order` | error | config | faux script order | path, index | v1.0.0-draft.11 |
| `OVPN-W9004` | `fauxtun-invalid-frame` | warning | endpoint | fauxtun invalid frame | endpoint, reason | v1.0.0-draft.11 |
| `OVPN-W9005` | `fauxtap-invalid-frame` | warning | endpoint | fauxtap invalid frame | endpoint, reason | v1.0.0-draft.11 |
| `OVPN-W5006` | `site-state-change` | warning | sched | site state change | site, from, to | v1.0.0-draft.19 |
| `OVPN-N5007` | `path-mtu-changed` | notice | mtu | path MTU changed | path, direction, mtu | v1.0.0-draft.21 |
| `OVPN-W5008` | `path-mtu-probe-failed` | warning | mtu | path MTU probe failed | path | v1.0.0-draft.21 |
| `OVPN-E4005` | `tcp-frame-invalid` | error | path | tcp frame invalid | path, family, reason | v1.0.0-draft.24 |
| `OVPN-N4006` | `udp-return` | notice | path | returned to udp | path, family | v1.0.0-draft.24 |

## `OVPN-N1001`

Startup completed and the process is ready.

## `OVPN-E1001`

Startup failed before the process became ready.

## `OVPN-E1002`

An error occurred during shutdown.

## `OVPN-E1003`

A panic was recovered at a worker boundary and logged with a stack.

## `OVPN-E1004`

Startup aborted. The plan example OVPN-E6002 is also used for capability preflight abort; see mapping notes.

## `OVPN-E2001`

Configuration failed schema or semantic validation.

## `OVPN-E2002`

Configuration contains a field that is not in the shared schema.

## `OVPN-E2003`

api.history.window and a nonzero api.history.max_bytes were both set.

## `OVPN-E2004`

An IPv4 or IPv6 address, prefix, or listen address is invalid.

## `OVPN-E2005`

Exactly one of api.tls.cert_file and api.tls.key_file was set.

## `OVPN-W3001`

Malformed frame dropped. Truncation, length mismatch, or other decode failure.

## `OVPN-W3002`

Unknown frame type dropped. The path MUST NOT be closed for this reason alone.

## `OVPN-W3003`

Non-Hello frame received before a completed Hello. Dropped and counted.

## `OVPN-E3004`

Unknown critical extension. The frame is rejected.

## `OVPN-N4001`

Path reached Up after Hello.

## `OVPN-W4001`

Path missed pongs and is considered lossy.

## `OVPN-E4001`

Path went Down.

## `OVPN-E4002`

Underlay dial or listen failed.

## `OVPN-W4003`

UDP path fell back to TCP.

## `OVPN-W4004`

Send rejected because the in-flight limiter was full.

## `OVPN-W5001`

Path send payload MTU is below the interface MTU floor. The path is unusable until a re-probe succeeds.

## `OVPN-N5001`

Site or interface MTU was applied.

## `OVPN-W5002`

Incomplete fragment copy expired.

## `OVPN-E5003`

A fragment could not be sent.

## `OVPN-N5004`

Scheduler selected a different lowest-latency path.

## `OVPN-W5005`

Fewer usable paths than the redundancy selection required.

## `OVPN-E6001`

Required Linux capabilities are missing. The process exits non-zero with fix instructions.

## `OVPN-E6002`

Startup aborted because capability preflight failed. Plan journal example uses this code with reason capability preflight failed.

## `OVPN-W6003`

TUN is pre-created and owned by the user; starting in degraded mode. Runtime MTU changes may fail.

## `OVPN-E7001`

Incompatible peer version. Used as a HelloAck reject when compatibility fails for a reason other than an unknown required feature bit or an unsupported wire version.

## `OVPN-E7002`

Unknown required feature bit. HelloAck reject.

## `OVPN-E7003`

Wire version unsupported. HelloAck reject.

## `OVPN-E7004`

Hello timeout. Local log. The path goes Down after the retry budget.

## `OVPN-E7005`

Peer's implementation id and software version match a compatibility-table deny-list row. HelloAck reject.

## `OVPN-E7006`

Declared protocol releases are absent from the table or below each other's minimum compatible protocol. HelloAck reject.

## `OVPN-E7007`

Accept verdict selected a feature the lower end did not advertise or does not implement. The lower end refuses the path.

## `OVPN-E8001`

API or web request denied. Empty allowlist permits loopback only.

## `OVPN-E8002`

TLS handshake failed on an API listener.

## `OVPN-N8001`

Self-signed API certificate written to the state directory on first start.

## `OVPN-W8002`

History persistence write failed. Serving continues.

## `OVPN-E8003`

API process could not read a daemon metrics snapshot.

## `OVPN-N8004`

API certificate reloaded, including on SIGHUP.

## `OVPN-N9001`

Local endpoint started.

## `OVPN-E9001`

TUN or TAP could not be opened.

## `OVPN-W9002`

Runtime TUN MTU change failed. Current MTU is kept.

## `OVPN-W9003`

Oversize packet reached the TUN and was answered with ICMP or ICMPv6 Packet Too Big.

## `OVPN-E2006`

A site id is missing, is 0, or is not unique across sites. Site id 0 is reserved.

## `OVPN-E2007`

Configuration contains a reserved key that a later release MAY accept. This Draft rejects demote_loss_ratio, recover_loss_ratio, adapt_hold, rank_hysteresis, and target_loss_ratio.

## `OVPN-E2008`

A path is missing role, a server path has no listen, a client path has no remote, or a path sets the address that its role does not use.

## `OVPN-E2009`

A route_table value is invalid, or a non-tun endpoint set route_table.

## `OVPN-W3005`

Unsupported auth/ext scheme. A nonzero Auth / ext value with no negotiated scheme is dropped and counted.

## `OVPN-E2010`

A generator key is out of range, names an unknown family, or is set on a non-generator endpoint.

## `OVPN-E7008`

Peer's site id equals the local site id. HelloAck reject.

## `OVPN-E2011`

A sites[].id equals the local site_id. The local site id and every remote site id MUST be distinct.

## `OVPN-E2012`

state_dir is unset while the process is running as a non-root user outside systemd.

## `OVPN-E2013`

A faux inject script has a t_us value that decreases.

## `OVPN-W9004`

fauxtun dropped an invalid injected frame. The drop is counted and is not fatal.

## `OVPN-W9005`

fauxtap dropped an invalid injected frame. The drop is counted and is not fatal.

## `OVPN-W5006`

Site state changed. Context from and to are OK, DEGRADED, or DOWN.

## `OVPN-N5007`

Confirmed path MTU changed. This is the MTUChanged event. Context direction is tx or rx. Context mtu is the new frame size in bytes.

## `OVPN-W5008`

The 1200-byte MTU base could not be confirmed. This is the MTUProbeFailed event. The path stays unselectable and retries the search every 30 s.

## `OVPN-E4005`

TCP length was 0, above the local frame cap, or the connection ended mid-frame. The connection is closed and retried.

## `OVPN-N4006`

Path returned from TCP fallback to UDP after UDP stayed Up and in the UP quality band.

