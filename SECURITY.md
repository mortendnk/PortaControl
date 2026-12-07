# Security policy

## Reporting a vulnerability

Please report security problems **privately** via GitHub's private vulnerability reporting: open the
[Security tab of mortendnk/PortaControl](https://github.com/mortendnk/PortaControl/security) and choose
"Report a vulnerability" (this creates a draft security advisory). Do not open a public issue.

Please include the version (`portacontrol-cli version` or `GET /api/v1/health`), the install method and steps
to reproduce. You will get an answer within a week. Fixes are published as a new release together with a
security advisory; reporters are credited unless they prefer otherwise.

## Supported versions

Only the latest release receives security fixes. Please update before reporting
(`portacontrol-cli update`, or run the Proxmox script again).

## Security model

PortaControl is designed for a home network.

- **Household role**: clients from private network addresses may read and operate the units without logging
  in (role `guest`). This can be disabled with the guest control setting ("Control without login" in
  Settings › Access).
- **Admin role**: settings, devices, backups and the API key require the web password or an API key
  (`X-API-Key` or `Authorization: Bearer`). As long as no password is set, clients from the home network are
  admin; the Proxmox installer sets a password right away, for Docker and source installs set one with
  `portacontrol-cli password --generate`.
- **Secrets and data**: the Midea token/key, the Midea account credentials (if set up), the MQTT password,
  the API key, sessions and the history are stored only in the data directory (`/var/lib/portacontrol` by
  default). Protect that directory and its backups. A backup exported from the web UI contains token and key.
- **Midea cloud**: PortaControl only contacts Midea when you set up a Midea account (token retrieval, cloud
  fallback). The Midea cloud client constants in
  [`server/internal/midea/cloud.go`](server/internal/midea/cloud.go) (app key, app ID etc.) are the public
  constants of the official apps, also used by msmart-ng and similar projects. They are not secrets.
- **Device protocol**: the local connection to the air conditioner uses Midea's V3 protocol (AES with a
  per-session key derived from token/key). Anyone with token and key can control the unit.

### Reverse proxy and internet exposure

Because the household role is granted by client IP address, a reverse proxy must be declared as trusted:

```yaml
# /etc/portacontrol/config.yaml
trusted_proxies:
  - 192.168.1.10      # IP or CIDR of the proxy, e.g. 10.0.0.0/24
```

Only requests coming from an address in `trusted_proxies` (a list of IPs or CIDRs, default empty) have their
`X-Forwarded-For` and `X-Forwarded-Proto` headers honoured. **Without it, every proxied request looks like it
comes from the proxy's private IP** and therefore gets household access (or admin access if no password is
set), no matter where on the internet it originates.

Do not expose PortaControl to the internet without TLS and a password. A VPN (WireGuard, Tailscale) is the
recommended way to reach it from outside.
