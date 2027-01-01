# octovpn

Go daemon that routes network traffic over multiple simultaneous paths.

This repository is a from-scratch rebuild. Development happens on the `dev`
branch. The Go implementation plan is in [`docs/PLAN.md`](docs/PLAN.md).

M17 is complete. The next tag is `v0.20.0`. Next implementation work is
M18 (site and route table), which ships as `v0.21.0`. The protocol pin is
`v1.0.0-draft.28`.
`octovpn run --config FILE` reads `/etc/octovpn/config.json` when
`--config` is omitted. The command line is in [`docs/CLI.md`](docs/CLI.md).
The netns harness is in [`docs/NETNS.md`](docs/NETNS.md). Run it locally
with `sudo go test -tags integration ./test/integration -run 'Netns|MTU'`.
That run includes the TCP path and the UDP-block fallback checks.
Path MTU discovery is in [`docs/MTU.md`](docs/MTU.md).
The test kit API is in [`docs/TESTKIT.md`](docs/TESTKIT.md).
The endpoint API is in [`docs/ENDPOINT.md`](docs/ENDPOINT.md).
The UDP and TCP underlay and path API is in [`docs/PATH.md`](docs/PATH.md).
The handshake API is in [`docs/HELLO.md`](docs/HELLO.md).
The ping, quality, and limiter API is in [`docs/PING.md`](docs/PING.md).
The site loop API is in [`docs/SITE.md`](docs/SITE.md).
`octovpn-peer --mode loop` runs a standalone loop endpoint.
`octovpn run` opens every configured path and endpoint.

The language-neutral wire protocol, versioning rules, registries, and
conformance vectors live in
[octovpn-protocol](https://github.com/seanmcadam/octovpn-protocol). That
repository is also the home of the config schema, API schemas, metrics and
message registries, logging semantics, and cross-implementation testing
rules. This tree vendors `registry/messages.json`,
`schema/config.schema.json`, and the config fixtures from protocol tag
`v1.0.0-draft.28`, `registry/metrics.json`, and the wire, inner,
scheduler, dedup, quality, MTU, and faux vectors and manifests from that tag.
The codec API is in [`docs/WIRE.md`](docs/WIRE.md).
The dedup window is in [`docs/DEDUP.md`](docs/DEDUP.md).
The path scheduler is in [`docs/SCHED.md`](docs/SCHED.md).
Faux TUN behavior is in [`docs/ENDPOINT.md`](docs/ENDPOINT.md).

Validate a config with `octovpn check-config --config FILE` or
`octovpncfg validate --config FILE`. `octovpncfg init [--site-id N] [--out FILE]`
writes a minimal valid document. If `--site-id` is omitted, init generates a
random non-zero site id.

## Privileges

octovpn runs without root using Linux capabilities. TUN or TAP endpoints
need `CAP_NET_ADMIN`. A listener port below 1024 also needs
`CAP_NET_BIND_SERVICE`. Grant only the capabilities the config requires:

```bash
sudo setcap 'cap_net_admin+ep' /usr/local/bin/octovpn
```

The sample systemd unit uses `AmbientCapabilities=CAP_NET_ADMIN`,
`CapabilityBoundingSet=CAP_NET_ADMIN`, and `NoNewPrivileges=yes`.
`octovpn check-privileges --config FILE` runs the startup check without
starting the daemon. A pre-created TUN (`precreated: true`) can start
without `CAP_NET_ADMIN` when the device already exists and is accessible:

```bash
sudo ip tuntap add dev octo0 mode tun user "$USER"
```

Install notes for the sample systemd unit are in [`docs/INSTALL.md`](docs/INSTALL.md).
The generated message catalog is [`docs/messages.md`](docs/messages.md).

The old `vpn*` branches (`vpn3`, `vpn4`, `vpn8`, `vpn9`, `vpndev`) are
reference material only. They are not the implementation.

Logo art is in [`art/`](art/).

CI records total statement coverage on every run and comments the
numbers on each pull request. A pull request fails when coverage falls
more than `tolerance_pct` (0.2) below `coverage-baseline.json` on the
base branch; a dip of 0.2 or less passes and is flagged as within noise
tolerance. When coverage rises by more than 0.2, the pull request must
raise that baseline above the base value, and the raised baseline must
stay within 0.2 of the measured total. The raised baseline does not
have to equal the measurement. The band is 0.2 because identical trees
measured 75.1% and 75.2% on separate CI runs, from timing-dependent
paths.

Release notes accumulate in [`CHANGES.md`](CHANGES.md).
