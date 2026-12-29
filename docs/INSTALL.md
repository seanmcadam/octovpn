# Install notes

M1 ships a sample systemd unit. Config loading lands in M2; until then
`octovpn run` starts the process skeleton, logs the software version, and
notifies systemd.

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

SIGHUP is accepted; config reload lands in M2. SIGTERM and SIGINT send
`STOPPING=1` and exit.
