# Command line

The daemon, peer, and config tool follow protocol `docs/CLI.md` from
`v1.0.0-draft.28`.

`octovpn run`, `check-config`, and `check-privileges` take
`--config FILE`. When the flag is omitted they read
`/etc/octovpn/config.json`. A missing file exits 1 with `OVPN-E2001`
and names the path.

Long options accept `--flag value` and `--flag=value`. Single-dash
aliases such as `-config` are accepted in this release and print a
deprecation warning. `-h` and `--help` print help and exit 0.

Exit codes are 0 for success, 1 for a runtime or config failure, and 2
for a usage error.

`octovpn version --json` prints `implementation`, `version`,
`protocol`, and `commit`.

`octovpn-peer` uses the flag form, including `--metrics FILE`,
`--state-dir DIR`, `--underlay udp|tcp`, and `--fallback tcp`.

`octovpncfg init [--site-id N] [--out FILE]`,
`octovpncfg validate --config FILE`, `octovpncfg fmt --config FILE`,
and `octovpncfg cert --cert FILE --key FILE [--host HOST]...` are the
required config-tool commands.
