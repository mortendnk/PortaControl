# PortaControl

**English** · [Deutsch](README.de.md)

PortaControl is a self-hosted controller for **Midea PortaSplit** air conditioners. It talks to the unit
directly on your home network using Midea's local protocol V3 ("8370", TCP 6444, AES), so day-to-day control
does not depend on the Midea cloud. It ships with a web UI (installable as an app), an Android app, weekly
schedules, climate rules, energy statistics and a Home Assistant integration. The server is a single small
Go binary that runs around the clock, for example in a Proxmox LXC container, so timers and schedules keep
working when no phone or computer is on.

**Supported devices:** Midea PortaSplit. Other Midea air conditioners that use protocol V3 may work, but are
untested; reports are welcome.

The protocol is ported to Go from [Klimacontrol](https://github.com/mlafx/Klimacontrol) and checked byte for
byte against its test vectors (generated with msmart-ng).

## Features

| Area | What you get |
|---|---|
| Control (like the Midea app) | On/off, cool, heat, dry, fan, auto; target 16–30 °C; fan speed 1–100 % plus silent/low/medium/high/max/auto; swing, eco, turbo, sleep, outdoor unit silent, iECO, ionizer, 8 °C frost protection, self-clean, display, beep, power limit; device on/off timer; filter and error notices; energy use |
| Like Klimacontrol | LAN control with cloud fallback ("Automatic", "Wi-Fi only", "Cloud only"); token/key via your Midea account (MSmartHome / NetHome Plus) or entered manually; scenes; on/off timers; history (temperatures, power, energy, cost per day/week/month/year); CSV export; diagnostics (compressor, refrigerant circuit, fans, sensors, EEV, condensate pump …); re-discover address; backup (Klimacontrol compatible); English and German |
| New | Server runs 24/7: timers and **weekly schedules** work without an open app · **climate rules** ("if indoor > 27 °C between 10:00 and 22:00 → cool to 24 °C", with hysteresis) · **multiple units** · **Home Assistant** via MQTT discovery (climate entity, sensors, switches, selects, buttons) · **webhooks** · **push** via ntfy (filter, error, offline, temperature alarm) · cost, CO₂, runtime · child lock (min/max target, guest lock) · household access without login on the home network, settings only with a password · REST API + live events (SSE) · CLI · demo mode with a simulated PortaSplit |
| Android | Pairing via QR code or mDNS discovery, live control with a thermostat dial, scenes, schedules/rules on/off, energy and temperature history, **home screen widget** (temperature, −/+, on/off) and **Quick Settings tile** |

## Quick start: Proxmox LXC

On the Proxmox VE host, as root:

```bash
bash -c "$(curl -fsSL https://raw.githubusercontent.com/mortendnk/PortaControl/main/deploy/proxmox/create-lxc.sh)"
```

The script creates an unprivileged Debian 12 container on `vmbr0`, installs PortaControl and prints the URL,
the web password and an API key. If there is no GitHub release yet, it builds PortaControl from source inside
the container. Then:

1. Open the URL, log in and go to **Settings › Devices › Add**. PortaControl finds the PortaSplit on the
   network, fetches token and key once with your MSmartHome / NetHome Plus account and verifies them against
   the unit. Without an account: enter token/key manually or import a Klimacontrol backup.
2. **Android**: install the app (see below) and scan the QR code under **Settings › Access**.
3. Give the container and the air conditioner fixed addresses in your router (DHCP reservation).

To update, run the same command again – see [Update](#update).

Options are set with environment variables, e.g.
`CTID=120 NET="ip=192.168.1.50/24,gw=192.168.1.1" PORT=8080 bash create-lxc.sh`.
All variables are listed at the top of the [script](deploy/proxmox/create-lxc.sh).

## Update

Run the install command again on the Proxmox host; data, configuration and the web login are kept. The script
finds the container by `CTID`, by its hostname or by an existing PortaControl installation, replaces only the
binaries and shows the old and new version:

```bash
CTID=110 bash -c "$(curl -fsSL https://raw.githubusercontent.com/mortendnk/PortaControl/main/deploy/proxmox/create-lxc.sh)"
```

`CTID` is your container's number. The same command can change settings of an existing installation:

```bash
# behind a reverse proxy: trust it and give the app the proxy address
CTID=110 TRUSTED_PROXIES=192.168.1.2 PUBLIC_URL=https://ac.example.com bash -c "$(curl -fsSL https://raw.githubusercontent.com/mortendnk/PortaControl/main/deploy/proxmox/create-lxc.sh)"
```

- A specific version: `PORTACONTROL_VERSION=v0.2.0` in front of `bash`.
- Inside the container: `portacontrol-cli update` (as root) installs the latest release.
- **Docker:** `docker compose -f deploy/docker/compose.yaml up -d --build`.
- **Android app:** install `portacontrol-android-<version>.apk` from the
  [latest release](https://github.com/mortendnk/PortaControl/releases/latest) over the installed app.

Changes are listed in the [changelog](CHANGELOG.md).

## Other ways to run it

- **Docker**: `docker compose -f deploy/docker/compose.yaml up -d --build`. Host networking is required for
  discovery on the LAN. Set a password with
  `docker compose -f deploy/docker/compose.yaml exec portacontrol portacontrol-cli -config /data/config.yaml password --generate`.
- **From source**: `make build` (Go ≥ 1.26, Node ≥ 20), then `bin/portacontrold -config config.yaml`.
  The systemd unit is in [deploy/systemd](deploy/systemd/portacontrold.service).
- **Try it without an air conditioner**: `make demo` starts the server with a simulated PortaSplit on
  http://127.0.0.1:8080.

## Android app

1. Download `portacontrol-android-<version>.apk` from the
   [latest release](https://github.com/mortendnk/PortaControl/releases/latest) and install it (allow
   installing from this source when Android asks).
2. In the web UI open **Settings › Access** and scan the QR code with the app. Alternatively the app finds the
   server via mDNS, or you enter the address and an API key by hand.

The app only talks to the PortaControl server, never directly to the air conditioner. Details:
[android/README.md](android/README.md).

## Configuration

`/etc/portacontrol/config.yaml` holds only what the server needs to start. Everything else (devices, scenes,
prices, MQTT, notifications …) is set in the web UI and stored in the data directory.

| Key | Default | Meaning |
|---|---|---|
| `listen` | `:8080` | Listen address |
| `public_url` | empty | Address handed to the Android app (QR code); empty = the server's LAN address |
| `data_dir` | `/var/lib/portacontrol` | Database with devices, tokens, history |
| `time_zone` | system time zone | Time zone for schedules, timers and statistics |
| `log.level` / `log.json` | `info` / `false` | Logging |
| `simulate` | `false` | Built-in simulated PortaSplit (demo) |
| `trusted_proxies` | empty | IPs or CIDRs of reverse proxies whose `X-Forwarded-*` headers are trusted |

Environment variables `PORTACONTROL_LISTEN`, `PORTACONTROL_DATA_DIR`, `PORTACONTROL_PUBLIC_URL`,
`PORTACONTROL_TZ`, `PORTACONTROL_TRUSTED_PROXIES` (comma separated) and `PORTACONTROL_SIMULATE=1` override the file.

## Operating notes

- **One connection at a time**: the PortaSplit accepts only one local connection. PortaControl disconnects
  after each poll (default 8 s idle) so the Midea app keeps working. "Device busy" usually means the Midea app
  or another program (e.g. Klimacontrol) is connected right now.
- **Network**: UDP 6445/20086 (discovery) and TCP 6444 (control) must be reachable between server and unit.
  That is why the container is bridged to `vmbr0` instead of sitting behind NAT.
- **Access**: anyone on the home network may operate the units (can be turned off); settings require the
  password or an API key. For access from outside use a VPN (WireGuard/Tailscale) or a reverse proxy with TLS.
- **Privacy**: token, key and history are stored only in `/var/lib/portacontrol`. PortaControl contacts Midea
  only if you set up a Midea account (token retrieval, cloud fallback).

## Reverse proxy

PortaControl decides between household access (no login) and admin access partly by the client's IP address.
Behind a reverse proxy every request arrives from the proxy, so you must tell PortaControl which proxies to
trust:

```yaml
# /etc/portacontrol/config.yaml
public_url: "https://ac.example.com"
trusted_proxies:
  - 192.168.1.10        # or a network, e.g. 10.0.0.0/24
```

Only requests from these addresses have their `X-Forwarded-For` / `X-Forwarded-Proto` headers honoured.
Without this setting every proxied request looks like it comes from the proxy's private IP, which would give
the whole internet household access. Always use TLS and set a password before exposing PortaControl; a VPN is
the safer choice. The proxy must not buffer `/api/v1/events` (Server-Sent Events). See [SECURITY.md](SECURITY.md).

## Development

```bash
make test        # Go tests (protocol vectors, simulator, API)
make web-dev     # web UI with hot reload against portacontrold on :8080
make demo        # server with a simulated PortaSplit
make fakeac      # simulated PortaSplit on the LAN (for Midea setup without hardware)
make bundle      # dist/ bundle for create-lxc.sh (PORTACONTROL_BUNDLE=…)
cd android && ./gradlew testDebugUnitTest assembleRelease
```

A release is created by pushing a `v*` tag (GitHub Actions: Linux bundles for amd64/arm64 with Sigstore
signature, APK, container image). For a stable APK signature set the secrets `ANDROID_KEYSTORE_BASE64` and
`ANDROID_KEYSTORE_PASSWORD` (alias `portacontrol`); without them the APK is signed with the debug key.

More: [CONTRIBUTING.md](CONTRIBUTING.md) · [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) ·
[docs/API.md](docs/API.md) · [CHANGELOG.md](CHANGELOG.md)

## Project status

Early (see the [changelog](CHANGELOG.md) for the current version). The protocol implementation is verified against test vectors and a simulator, but has
seen little real hardware so far. Feedback from PortaSplit owners (and owners of other Midea V3 units) is very
welcome: please [open an issue](https://github.com/mortendnk/PortaControl/issues) with your model and what
worked or didn't.

## Credits, licence and trademarks

MIT licence, see [LICENSE](LICENSE). The protocol implementation follows
[Klimacontrol](https://github.com/mlafx/Klimacontrol) (MIT), [msmart-ng](https://github.com/mill1000/midea-msmart),
[midea-beautiful-air](https://github.com/nbogojevic/midea-beautiful-air) and
[midea_ac_lan](https://github.com/georgezhao2010/midea_ac_lan); the test vectors come from Klimacontrol.

PortaControl is a private project and not a Midea product. Midea, MSmartHome, NetHome Plus and PortaSplit are
trademarks of their respective owners. Use at your own risk.
