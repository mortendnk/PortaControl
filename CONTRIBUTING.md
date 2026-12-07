# Contributing to PortaControl

Thanks for your interest! Bug reports, hardware feedback, translations and code are all welcome. For larger
changes please open an issue first so we can agree on the approach.

Security problems: please do **not** open a public issue, see [SECURITY.md](SECURITY.md).

## Development setup

You need:

- **Go ≥ 1.26** (server)
- **Node.js ≥ 20** with npm (web UI)
- **JDK 17+** and the **Android SDK 36** (only for the Android app; point `android/local.properties` at the
  SDK with `sdk.dir=…` or set `ANDROID_HOME`)
- `make` (on Windows use Git Bash or WSL)

```bash
git clone https://github.com/mortendnk/PortaControl.git
cd PortaControl
make build      # web UI + server binaries in bin/
```

### Useful targets

| Command | What it does |
|---|---|
| `make test` | Go tests (protocol test vectors, simulator, API) |
| `make vet` | `go vet ./...` |
| `make fmt` | `gofmt -w .` |
| `make demo` | Builds and starts the server with a simulated PortaSplit on http://127.0.0.1:8080 (data in `tmp-demo-data/`) |
| `make web-dev` | Vite dev server with hot reload, proxying `/api` to a portacontrold on :8080 (run `make demo` in a second terminal) |
| `make fakeac` | A simulated PortaSplit on the LAN (TCP 6444, discovery UDP 6445/20086) to test the add-device flow without hardware |
| `make bundle` | Release bundle in `dist/` for `create-lxc.sh` |
| `cd android && ./gradlew testDebugUnitTest assembleDebug` | Android unit tests and debug APK |

No air conditioner? `make demo` and `make fakeac` cover almost everything. If you do own a PortaSplit (or
another Midea V3 unit), testing against real hardware is the most valuable contribution right now.

## Code style

- **Go**: code must be `gofmt`-formatted and pass `go vet` (`make fmt vet`). Keep the server a single static
  binary without cgo. Add tests for protocol changes; byte-level changes should come with test vectors.
- **Web UI** (`server/web`, React + TypeScript + Tailwind): `npm run build` must succeed, which includes the
  TypeScript type check.
- **Android** (Kotlin + Jetpack Compose): `./gradlew testDebugUnitTest assembleDebug` must succeed.
- Write user-visible text in English and wrap it for translation (see below).
- Code comments and identifiers in English.

CI runs the Go tests, the web build and the Android build for every pull request.

## Commits and pull requests

- One topic per pull request; keep unrelated refactoring out.
- Commit messages: a short summary line in the imperative ("Add swing mode to MQTT", not "Added …"), then a
  blank line and details if needed. Reference issues with `Fixes #123`.
- Update [CHANGELOG.md](CHANGELOG.md) under `[Unreleased]` for user-visible changes.
- Update the docs (README, docs/) when behaviour, configuration or the API changes.
- Never commit secrets: Midea tokens/keys, API keys, keystores, `keystore.properties`, `local.properties`.
  Remove tokens, keys and IP addresses from logs you paste into issues.
- Fill in the pull request template; mention how you tested (demo, fakeac, real unit and model).

## Adding or improving a translation

English is the source language everywhere. Translations map English source strings to the target language;
a missing translation falls back to English.

**Web UI**

- The catalog for German is [`server/web/src/locales/de.ts`](server/web/src/locales/de.ts). It maps each
  English source string (as written in the code, e.g. `t("Settings")`) to its translation.
- To add a language, create another file next to it (e.g. `fr.ts`) with the same structure and register it in
  [`server/web/src/i18n.ts`](server/web/src/i18n.ts).
- Check the result with `make demo` + `make web-dev` and switch the language in Settings.

**Server texts** (notifications, log messages, Home Assistant entity names)

- Live in [`server/internal/i18n/`](server/internal/i18n/); `de.go` is the German catalog. Add a new language
  as another catalog file in that package and register it there.

**Android app**

- English default strings are in `android/app/src/main/res/values/strings.xml`.
- Translations go into `android/app/src/main/res/values-<lang>/strings.xml` (e.g. `values-de/`,
  `values-fr/`). Keep the same string names; format placeholders (`%1$s`, `%d`) must stay intact.

When improving existing translations, small pull requests are fine. Please use the terms the Midea app uses
in your language for modes and functions where possible.

## Licence

By contributing you agree that your contribution is licensed under the [MIT licence](LICENSE) of this project.
