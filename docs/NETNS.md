# Network namespace harness

`internal/testkit/netns` creates two namespaces joined by one veth.
`test/integration` runs behind the `integration` build tag.

The harness needs root plus `ip` and `tc`. A local run skips when any of
those is missing. CI runs `sudo go test -tags integration ./test/integration -run Netns`
in a separate job and fails if the prerequisites are missing.

Variants: dual-stack, IPv4-only, and IPv6-only. The far side is a daemon
or `octovpn-peer`.

Assertions read the daemon `-metrics` snapshot after `SIGUSR1`.

| Scenario | Check |
| --- | --- |
| Baseline | 10,000 generator packets, 0 lost, snapshot counters match |
| Delay | `tc netem` 80 ms one way; `path_rtt_seconds` in `[0.060, 0.150]` |
| Loss DOWN | 10% loss on client veth egress; `path_loss_ratio >= 0.050` and `path_quality` 4 |
| Loss MAJOR | 3% loss on client veth egress; `path_loss_ratio` in `[0.020, 0.050)` and `path_quality` 3 |
| Restore | 100% loss on client veth egress, then delete the qdisc; `path_state` Down then Up |

Loss band checks sample for up to 180 s and accept the band once the
path is Up and the ratio is in range. Quality DOWN lowers the ping rate
to 1 per 5 s, and 10% loss can trip the 3 s liveness rule before a fixed
100 s wait ends.
