# Changelog

All notable changes to this project are documented in this file.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Proxmox installer: an update finds the existing container also by an installed PortaControl (any hostname),
  shows old and new version, adds new config keys to older installations and can set `PUBLIC_URL` and
  `TRUSTED_PROXIES` on an existing container. README has an Update section.

## [0.2.0] - 2026-12-07

### Added

- English is now the primary language, with German as a translation, across the web UI, server
  notifications/log/Home Assistant entity names and the Android app.
- `trusted_proxies` configuration option (list of IPs or CIDRs): `X-Forwarded-For` / `X-Forwarded-Proto` are
  honoured only for requests from these reverse proxies.
- Contributor documentation and templates: CONTRIBUTING.md, SECURITY.md, this changelog, issue and pull
  request templates.

### Changed

- Documentation (README, docs/, Android README) is now in English; the German README is kept as README.de.md.
- New "Server language" setting for notifications, log and Home Assistant names (default English; existing
  installations keep their stored language).
- The default time zone is the system time zone instead of Europe/Berlin.
- Login cookies get the Secure flag behind an HTTPS reverse proxy listed in `trusted_proxies`.

### Fixed

- Empty label shown as "00a0" in the rule editor.

## [0.1.0] - 2026-11-08

Initial release.

- `portacontrold` server (Go, single static binary) controlling Midea PortaSplit air conditioners locally via
  Midea protocol V3 (TCP 6444, AES), with discovery and optional Midea cloud fallback (MSmartHome / NetHome
  Plus) and token/key retrieval from the Midea account. Protocol verified against Klimacontrol/msmart-ng test
  vectors and a built-in simulator.
- Embedded web UI (installable as an app): full control like the Midea app, scenes, timers, weekly schedules,
  climate rules, history and energy/cost statistics with CSV export, diagnostics, Klimacontrol-compatible
  backup and import.
- Household access without login on the home network, settings protected by password or API key.
- Home Assistant via MQTT discovery, webhooks, push notifications via ntfy.
- REST API with Server-Sent Events, `portacontrol-cli`, demo mode with a simulated PortaSplit.
- Android app: pairing via QR code or mDNS, live control, scenes, history, home screen widget and Quick
  Settings tile.
- Deployment: Proxmox LXC one-line installer (also used for updates), Docker image and compose file, systemd
  unit; release bundles for linux amd64/arm64 with Sigstore signatures.

[Unreleased]: https://github.com/mortendnk/PortaControl/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/mortendnk/PortaControl/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/mortendnk/PortaControl/releases/tag/v0.1.0
