# API

REST under `/api/v1`, JSON. Live updates as Server-Sent Events under `/api/v1/events`.

## Access

| Role | Who | May |
|---|---|---|
| admin | Header `X-API-Key: <key>` (or `Authorization: Bearer <key>`), login cookie, or the home network as long as no password is set | everything |
| guest | Home network (private addresses) when "Control without login" is on | read, control, apply scenes, timers |

API key: web UI › Settings › Access, or `portacontrol-cli apikey`.

Behind a reverse proxy, the client address is taken from `X-Forwarded-For` only if the request comes from an
address listed in `trusted_proxies` (config.yaml); see [SECURITY.md](../SECURITY.md).

## Main endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/health` | `{ok, version, public_url}` (no login required) |
| GET | `/devices` | all units with state, energy today, available features |
| POST | `/devices/{id}/control` | change, e.g. `{"power":true,"mode":"cool","target_temperature":23,"fan_speed":102}` |
| POST | `/devices/{id}/refresh` | read now |
| GET | `/devices/{id}/diagnostics` | diagnostic values (groups 1–7) |
| GET | `/devices/{id}/history?hours=24` | data points |
| GET | `/devices/{id}/history.csv?days=30&comma=1` | CSV |
| GET | `/devices/{id}/energy?period=day\|week\|month\|year&offset=0` | energy/cost per hour/day/month |
| GET/PUT | `/devices/{id}/timers` | server timers `{on_at, on_scene_id, off_at}` (RFC 3339) |
| GET/POST/PUT/DELETE | `/scenes`, `/schedules`, `/rules` | scenes, weekly schedules, rules |
| POST | `/scenes/{id}/apply?device={id}` | apply a scene |
| POST | `/setup/discover` | LAN discovery `{target?, subnet?}` |
| POST | `/setup/cloud/login` | log in to a Midea account, list the account's units |
| POST | `/devices` | add a unit `{device_id, ip, port, from_cloud \| token+key \| cloud_only, name, room}` |
| GET | `/backup` · POST `/setup/import` | backup (Klimacontrol compatible) |
| GET/PUT | `/settings` | electricity price, intervals, MQTT, webhooks, notifications |
| GET | `/events` | SSE: `snapshot`, `device`, `devices`, `notice`, `log`, `scenes`, `automation`, `timers`, `settings` |

### Control fields (`Control`)

`power`, `mode` (auto, cool, dry, heat, fan), `target_temperature` (16–30), `fan_speed` (1–100, 102 = auto),
`swing`, `eco`, `turbo`, `sleep`, `purifier` (ionizer), `freeze_protection` (8 °C, heat only),
`on_timer_minutes` / `off_timer_minutes` (device timer, 0 = clear), `outdoor_silent`, `self_clean`, `ieco`,
`sound`, `rate_percent` (50, 75, 100), `display_on`.

Changes that are not applied (the unit still reports a different state after three attempts) return HTTP 409
with `{"error", "state"}`.

## MQTT

Prefix `portacontrol` (configurable):

- `portacontrol/<id>/state` – JSON state (retained)
- `portacontrol/<id>/availability` – `online`/`offline`
- `portacontrol/<id>/set/<field>` – `power`, `mode` (including `off`, `fan_only`), `target_temperature`,
  `fan_mode`, `swing_mode`, `preset_mode` (eco, boost, sleep, none), `outdoor_silent`, `ieco`, `purifier`,
  `display_on`, `freeze_protection`, `sound`, `self_clean`, `rate_percent`, `scene` (scene ID)
- `portacontrol/<id>/set` – JSON like `Control`
- Home Assistant discovery under `homeassistant/…`
