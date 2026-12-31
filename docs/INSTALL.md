# Install notes

The sample systemd unit loads `/etc/octovpn/config.json`. Write a
minimal file with `octovpncfg init --out FILE` and check it with
`octovpn check-config --config FILE` before starting the service.

## User and directories

```bash
sudo systemd-sysusers packaging/systemd/octovpn.sysusers
sudo install -d -o octovpn -g octovpn /etc/octovpn /var/lib/octovpn /run/octovpn
sudo install -m 0755 octovpn /usr/local/bin/octovpn
sudo install -m 0644 packaging/systemd/octovpn.service /etc/systemd/system/octovpn.service
```

## Capabilities

octovpn runs without root by using Linux capabilities. The required set
comes from the loaded config:

- `CAP_NET_ADMIN` for TUN or TAP endpoints that octovpn creates
- `CAP_NET_BIND_SERVICE` only when a configured listener port is below 1024
- `CAP_NET_RAW` is optional and only warned about if a configured feature needs it

File capabilities are lost when the binary is replaced, so reapply
`setcap` after upgrades. Include only the capabilities the config needs:

```bash
sudo setcap 'cap_net_admin+ep' /usr/local/bin/octovpn
getcap /usr/local/bin/octovpn
# add bind-service when a listener port is below 1024:
# sudo setcap 'cap_net_admin,cap_net_bind_service+ep' /usr/local/bin/octovpn
```

Check a config without starting the daemon:

```bash
octovpn check-privileges --config /etc/octovpn/config.json
octovpncfg check-privileges /etc/octovpn/config.json
```

The sample unit uses ambient capabilities instead, which survive binary
replacement:

```ini
AmbientCapabilities=CAP_NET_ADMIN
CapabilityBoundingSet=CAP_NET_ADMIN
NoNewPrivileges=yes
```

Add `CAP_NET_BIND_SERVICE` to both capability lines when a listener uses
a port below 1024. Running as root also passes the preflight.

## Pre-created TUN

If the process lacks `CAP_NET_ADMIN`, a TUN or TAP with `precreated: true`
and a named `device` can still start in degraded mode when that device
exists and is accessible to the running user. Create it first, and set
the address, routes, and MTU as administrator:

```bash
sudo ip tuntap add dev octo0 mode tun user octovpn
```

Runtime MTU or address changes then log a warning and keep the current
values.

## Service

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now octovpn.service
journalctl -u octovpn -n 20
```

Under systemd the process detects `INVOCATION_ID` or `JOURNAL_STREAM` and
writes journal lines with syslog priority prefixes such as `<3>`. CLI runs
write readable text to stderr.

SIGHUP reloads log settings. API TLS certificate and allowlist reload
hooks are present; the API process lands later. Changes to paths, sites,
or endpoints need a restart. Each load increments
`config_loads_total{result}`; each SIGHUP increments
`config_reloads_total{result}`. SIGTERM and SIGINT send `STOPPING=1` and
exit.
