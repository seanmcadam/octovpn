# Install notes

The sample systemd unit loads `/etc/octovpn/octovpn.json`. Write a
minimal file with `octovpncfg init` and check it with
`octovpn check-config -config FILE` before starting the service.

## User and directories

```bash
sudo systemd-sysusers packaging/systemd/octovpn.sysusers
sudo install -d -o octovpn -g octovpn /etc/octovpn /var/lib/octovpn /run/octovpn
sudo install -m 0755 octovpn /usr/local/bin/octovpn
sudo install -m 0644 packaging/systemd/octovpn.service /etc/systemd/system/octovpn.service
```

## Capabilities

TUN and TAP need `CAP_NET_ADMIN`. File capabilities are lost when the
binary is replaced, so reapply `setcap` after upgrades:

```bash
sudo setcap 'cap_net_admin+ep' /usr/local/bin/octovpn
getcap /usr/local/bin/octovpn
```

The sample unit uses ambient capabilities instead, which survive binary
replacement.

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
or endpoints need a restart. SIGTERM and SIGINT send `STOPPING=1` and
exit.
