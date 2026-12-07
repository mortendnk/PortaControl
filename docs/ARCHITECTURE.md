# Architecture

```
Android app   ──┐
Web UI          ├── HTTP /api/v1 + SSE ──> portacontrold ──TCP 6444 (V3, AES)──> PortaSplit
Home Assistant ─┘   MQTT <────────────────┘      │  └─UDP 6445/20086 (discovery)
                                                 └─HTTPS (optional)──> Midea cloud (token, fallback)
```

`server/` (Go, one static binary with the web UI embedded):

| Package | Responsibility |
|---|---|
| `internal/midea` | Protocol: AES/MD5/SHA256, V2 packet (0x5A5A), V3 transport (0x8370, handshake, session key), command frames (0x40 set state, 0x41 query, 0xB0/B1 properties, groups 1–7), responses, discovery, cloud (MSmartHome and NetHome Plus: login, token, device lists, transparent send), `Device` with retries, "was it applied?" check, LAN→cloud fallback and disconnect after idle |
| `internal/fakeac` | Simulated PortaSplit (TCP + discovery) for tests, demo and development |
| `internal/app` | Device management, polling (faster while someone is watching), history, energy, timers, weekly schedules, rules, notifications, webhooks, setup, backup |
| `internal/store` | SQLite (pure Go): documents (devices, scenes, schedules, rules, timers), settings, data points, log, sessions |
| `internal/api` | REST, SSE, roles (admin/household), login |
| `internal/mqtt` | MQTT bridge with Home Assistant discovery |
| `internal/i18n` | Server-side translations (notifications, log, Home Assistant entity names) |
| `web/` | React + Vite + Tailwind |

Decisions:

- **One connection**: the unit accepts only one TCP connection. All requests run serially; after 8 s idle
  PortaControl disconnects so the Midea app and other clients are not locked out.
- **Confirmed commands**: after every set command the state is read back and only the changed fields are
  compared; up to three attempts (like Klimacontrol). If a command went out and the connection then dropped,
  it is not silently repeated via the cloud.
- **Features per mode**: eco only when cooling, turbo/outdoor silent when cooling or heating, frost protection
  only when heating. Requests that don't fit are removed before sending (the Midea app greys them out).
- **Energy**: from the unit's binary counter (group 4, 0.01 kWh), otherwise power × time.
- **Time zone**: weekly schedules and statistics use `time_zone` from the configuration.
- **Language**: English is the source language. The web UI, server texts and Android app carry German as a
  translation; see [CONTRIBUTING.md](../CONTRIBUTING.md#adding-or-improving-a-translation).
