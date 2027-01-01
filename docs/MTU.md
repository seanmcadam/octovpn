# Path MTU discovery

`internal/path` discovers the send MTU of each UDP path after HelloAck.
The protocol pin is `v1.0.0-draft.24`. M16 ships as `v0.18.0`.

## Search

Probed size is the octovpn frame length. IP and UDP headers are excluded.
`mtu.max` is the underlay IP MTU, the value an operator gives `ip link`.
The default is 1500. The search upper bound is the minimum of `mtu.max`
and the local link MTU, minus 28 bytes on IPv4 plus UDP and 48 bytes on
IPv6 plus UDP.

The search starts at 1200 frame bytes. Each size has a 1 s timeout and
at most 3 tries. A size that fails all 3 tries is too big. The confirmed
send MTU is the largest size that returned an MTUProbeAck.

Receive MTU is the largest MTUProbe this side received from the peer and
acknowledged. There is no receive search. Direction 1 is ignored.

A probing path reports `path_state` 3 and stays unselectable until the
first search confirms a send MTU. The scheduler does not select it, and
`site_state` does not count it. A path stays selectable at the last
confirmed send MTU while a later search is revalidating.

Payload MTU is the confirmed frame MTU minus protector overhead, the
32-byte header, and extensions. Protector overhead is zero until an auth
or crypto plug-in is present. For the same link MTU and the same
`mtu.max`, an IPv6 path payload MTU is 20 bytes smaller than an IPv4
path payload MTU.

TCP paths do not run the UDP probe search.

## Timers

| Timer | Default | Role |
| --- | --- | --- |
| Probe timeout | 1 s | One MTUProbe try |
| Tries per size | 3 | A size that misses all 3 tries is too big |
| Base-failure retry | 30 s | Retry the search after the 1200-byte base fails |
| Heartbeat | 30 s | One probe at the confirmed send MTU |
| `mtu.probe_interval` | 10 min | Periodic re-probe after confirmation |

If the 1200-byte base cannot be confirmed, the path emits
`MTUProbeFailed`, logs `OVPN-W5008`, stays unselectable, and retries
every 30 s. Lost MTU probes do not count toward ping loss, `path_loss_ratio`,
or quality bands.

After confirmation, 3 consecutive missed heartbeats while Pings succeed
set send `path_mtu_state` to Revalidating and re-run the search. A local
`EMSGSIZE` send error or a local link MTU change re-runs the search at
once. `mtu.probe_interval` also re-runs it.

A confirmed send or receive MTU change emits `MTUChanged`, logs
`OVPN-N5007`, and increments `path_mtu_changes_total`.

`path_mtu_state{direction}` is Unknown=0, Probing=1, Confirmed=2,
Revalidating=3, Failed=4. The `direction` label is `tx` or `rx`.

## Metrics

- `path_tx_mtu_bytes{path,family}`
- `path_rx_mtu_bytes{path,family}`
- `path_tx_payload_mtu_bytes{path,family}`
- `path_rx_payload_mtu_bytes{path,family}`
- `path_mtu_state{path,direction}`
- `path_mtu_probes_sent_total{path,family}`
- `path_mtu_probes_acked_total{path,family}`
- `path_mtu_probes_lost_total{path,family}`
- `path_mtu_changes_total{path,direction}`

## Tests

Unit tests use the fake clock and a mem pair with per-direction limits.
They cover a cap below the link, a link below the cap, asymmetric
directions, probe loss versus a size limit, base failure and the 30 s
retry, heartbeat revalidation, and an `EMSGSIZE` re-probe.

Remote checks run in the netns job on dual-stack, IPv4-only, and
IPv6-only veth pairs:

```sh
go test -race ./internal/path -run MTU
sudo go test -tags integration ./test/integration -run MTU
```

A veth MTU of 1280 discovers send MTU 1252 on IPv4 and 1232 on IPv6.
An MTU lowered mid-run is detected within one heartbeat or re-probe, or
on the first send that fails with message too big.

Vectors live in `testdata/mtu`.
