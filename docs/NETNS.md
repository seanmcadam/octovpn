# Network namespace harness

`internal/testkit/netns` creates two namespaces joined by one veth.
`test/integration` runs behind the `integration` build tag.

The harness needs root plus the `ip` and `tc` commands. Install them
with `iproute2` when they are missing.

## Local run

A local run skips the harness when root, `ip`, or `tc` is missing.
With those present, run:

```sh
sudo go test -tags integration ./test/integration -run 'Netns|MTU'
```

Set `OCTOVPN_NETNS_REQUIRED=1` to fail instead of skip when a
prerequisite is missing.

## CI

Public CI runs a separate required job on Ubuntu. That job installs
`iproute2`, checks that `ip netns` works, and runs:

```sh
sudo env PATH="$PATH" OCTOVPN_NETNS_REQUIRED=1 go test -tags integration ./test/integration -run 'Netns|MTU'
```

The job fails if root, `ip`, or `tc` is missing. It does not skip.

## Topology

Variants: dual-stack, IPv4-only, and IPv6-only. The far side is a daemon
or `octovpn-peer`. Assertions read the daemon `--metrics` snapshot after
`SIGUSR1`.

| Scenario | Check |
| --- | --- |
| Baseline | 10,000 generator packets, 0 lost, snapshot counters match |
| Delay | `tc netem` 80 ms one way; `path_rtt_seconds` in `[0.060, 0.150]` |
| Loss DOWN | 10% loss on client veth egress; `path_quality` 4. Lifecycle may go Down. While Up, `path_loss_ratio >= 0.050`. After the qdisc is deleted, `path_state` returns to Up; if the path went Down, quality is also UP |
| Loss MAJOR | 3% loss on client veth egress; `path_loss_ratio` in `[0.020, 0.050)` and `path_quality` 3 |
| Restore | 100% loss on client veth egress, then delete the qdisc; `path_state` Down then Up |
| MTU 1280 | Veth MTU 1280; IPv4 send MTU 1252 and IPv6 send MTU 1232 |
| MTU family gap | Same link MTU; IPv6 payload MTU is 20 bytes smaller than IPv4 |
| MTU drop | Lower the veth MTU mid-run; the new send MTU is detected within one heartbeat or re-probe, or on the first too-big send |
| TCP path | `underlay: tcp` handshake and data on IPv4 and IPv6 |
| UDP blocked fallback | Drop UDP with nftables; the path falls back to TCP, then returns to UDP after UDP is unblocked |

Loss band checks wait at least 100 s, then keep sampling until 180 s.
MAJOR_LOSS requires `path_state` to stay Up. DOWN-band settle may see
lifecycle Down and reconnect; the pass condition is `path_quality` 4.
While the path stays Up, DOWN also requires `path_loss_ratio >= 0.050`.
Until 1000 pings have completed since the path last came Up, the ping
rate stays 10/s even if quality is already DOWN. After the window is
full, quality DOWN lowers the rate to 1 per 5 s.
