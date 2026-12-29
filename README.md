# octovpn

Go daemon that routes network traffic over multiple simultaneous paths.

This repository is a from-scratch rebuild. Development happens on the `dev`
branch. The Go implementation plan is in [`docs/PLAN.md`](docs/PLAN.md).

M2 is complete. The next tag is `v0.3.0`. Next implementation work is M3
(Linux privilege preflight).

The language-neutral wire protocol, versioning rules, registries, and
conformance vectors live in
[octovpn-protocol](https://github.com/seanmcadam/octovpn-protocol). That
repository is also the home of the config schema, API schemas, metrics and
message registries, logging semantics, and cross-implementation testing
rules. This tree vendors `registry/messages.json`,
`schema/config.schema.json`, and the config fixtures from protocol tag
`v1.0.0-draft.4`. The git submodule pin lands with the wire codec in M4.

Validate a config with `octovpn check-config -config FILE` or
`octovpncfg validate FILE`. `octovpncfg init` writes a minimal valid
document.

Install notes for the sample systemd unit are in [`docs/INSTALL.md`](docs/INSTALL.md).
The generated message catalog is [`docs/messages.md`](docs/messages.md).

The old `vpn*` branches (`vpn3`, `vpn4`, `vpn8`, `vpn9`, `vpndev`) are
reference material only. They are not the implementation.

Logo art is in [`art/`](art/).

Release notes accumulate in [`CHANGES.md`](CHANGES.md).
