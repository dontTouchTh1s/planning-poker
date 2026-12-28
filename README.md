# Planning Poker

A lightweight, self-hosted planning poker app for agile estimation. Create a room, share the link, and vote in real time — no sign-up, no install, no external services.

Backend is written in Go with an embedded [bbolt](https://go.etcd.io/bbolt) database and real-time updates over Server-Sent Events (SSE). The frontend is plain HTML/CSS/JS embedded into the binary via `go:embed`.

## Features

- Create and join rooms with a short room link or code
- Live updates for votes, topic changes, and reveals via SSE
- Five voting scales: Fibonacci, Modified Fibonacci, Powers of two, T-shirt sizes, and Hours
- Facilitator controls: reveal votes, reset round, change topic, and adjust each voter’s weight
- Per-participant vote weights (0.1×–10×) with a weighted average in the results; weights reset for each new topic
- Voter and watcher roles: watchers follow the room without casting a vote
- Facilitator transfer, leave/kick, lock joins, optional room passcode, TTL extension, room deletion, and a one-time recovery code to reclaim facilitator access
- Topic queue for running a full backlog without recreating topics
- Round history with topic, deck, votes, weights, stats, and JSON/CSV export
- Estimation insights: consensus indicator, standard deviation, confidence score, and facilitator voting timer
- Invite dialog with LAN URL picker, QR code, and copyable invite message
- Installable PWA shell with offline caching, content-hashed immutable assets, dark mode (with a top-left to bottom-right reveal transition), keyboard shortcuts, and screen-reader announcements
- Accessibility support: keyboard-operable dialogs with focus restoration, skip links, labelled forms, live announcements, and high-contrast light/dark themes
- Localized UI with English and Persian (RTL); the selected language is remembered per browser
- Anonymous sessions identified by a secure cookie token (no accounts)
- Room stats and participant management (up to 12 participants per room)
- Persistent storage in a single local bbolt database file
- Automatic cleanup of idle rooms after 12 hours (GC runs periodically)
- Works on localhost and over your local network

## Screenshots

| Landing (light) | Landing (dark) |
| --- | --- |
| ![Landing page in light mode](docs/screenshots/landing-light.png) | ![Landing page in dark mode](docs/screenshots/landing-dark.png) |

| Room (light) | Room (dark) |
| --- | --- |
| ![Room with revealed votes in light mode](docs/screenshots/room.png) | ![Room with revealed votes in dark mode](docs/screenshots/room-dark.png) |

The room screenshots show a revealed round with three voters, weighted results, and the estimation insights. See [docs/SCREENSHOTS.md](docs/SCREENSHOTS.md) for how they were captured.

## Tech stack

- **Go** (standard library `net/http`, `embed`)
- **bbolt** for embedded key/value persistence
- **Vanilla JavaScript**, HTML, and CSS for the UI
- [Beer CSS](https://github.com/beercss/beercss) (Material Design 3) as the app-wide UI foundation, vendored and scoped to `.m3`
- **Playwright** with Chromium for end-to-end browser tests
- Hexagonal (ports and adapters) architecture

## Getting started

### Prerequisites

- Go 1.26 or newer
- Node.js 20+ (only for the Playwright end-to-end tests)

### Run locally

```bash
go run .
```

### Start and stop easily (Makefile)

For everyday use, run the server in the background with PID and log files:

```bash
make up       # build if needed, start the server, and open it in your browser
make status   # show whether it is running and the URL
make stop     # stop the server
make restart  # stop and start again
make logs     # follow the server log
```

Other targets: `make start` (start without opening a browser), `make open`, `make build`, `make run` (foreground with `go run .`), `make test`, and `make e2e` (Playwright browser tests). Override the port with `make up PORT=9090`.

The server starts on port `8080` and prints the local and LAN URLs:

```
  Planning Poker is running
  Local:   http://localhost:8080
  Network: http://192.168.1.20:8080
  Data:    /path/to/project/data/planning-poker.db (0 room(s) loaded)
```

Open the Local URL in your browser to create a room. Share the Network URL with people on the same network.

### Build a binary

```bash
go build -o planning-poker .
./planning-poker
```

### Run tests

```bash
make verify            # gofmt check, go vet, race tests, build
go test -race ./...    # Go test suite
go run ./loadtest      # optional: load scenarios against a running server
```

End-to-end browser tests use Playwright and require Node.js 20+:

```bash
make e2e               # installs dependencies and Chromium, then runs the suite
# or:
npm install
npx playwright install chromium
npm run test:e2e
```

The suite starts its own server on `127.0.0.1:18080` with a temporary database
under `.e2e/`, so it never touches your local `data/` or a running server. Run a
single test with `npx playwright test -g "passcode"`. See
[tests/e2e/README.md](tests/e2e/README.md) for the coverage list and debugging
tips.

### Docker

```bash
make docker-run        # build the distroless image and start with Compose
make docker-stop
```

The database is persisted in the `pp-data` volume. See
[DEPLOYMENT.md](DEPLOYMENT.md) for TLS, systemd, backups, and monitoring.

## Configuration

Settings are read from the environment and validated at startup. Invalid
values fail fast with a clear error. Legacy `PORT` and `SECURE_COOKIES=1` are
still honored.

| Environment variable | Default | Description |
| --- | --- | --- |
| `PP_ADDR` | `:8080` | Listen address (`HOST:PORT`) |
| `PP_DB_PATH` | `data/planning-poker.db` | Path to the bbolt database file |
| `PP_BASE_URL` | *(empty)* | Public URL shown at startup (e.g. `https://poker.example.com`) |
| `PP_LOG_LEVEL` | `info` | JSON log level: `debug`, `info`, `warn`, or `error` |
| `PP_TRUST_PROXY` | `false` | Trust `X-Forwarded-For` / `X-Real-IP` from a reverse proxy |
| `PP_SECURE_COOKIES` | `false` | Force `Secure` cookies (automatic on TLS listeners) |
| `PP_MAX_ROOMS` | `10000` | Maximum rooms kept in memory and on disk |
| `PP_MAX_SUBSCRIBERS` | `64` | Maximum SSE subscribers per room |
| `PP_MAX_SSE_PER_IP` | `16` | Maximum concurrent SSE streams per client IP |
| `PP_ROOM_TTL` | `12h` | Idle rooms are removed after this duration |
| `PP_TLS_CERT` / `PP_TLS_KEY` | *(empty)* | PEM certificate and key for direct HTTPS |
| `PP_ENABLE_PPROF` | `false` | Expose `/debug/pprof/` (local debugging only) |

The data directory is created automatically if it does not exist.

## API overview

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/` | Landing page (create or join a room) |
| `GET` | `/{id}` | Room page (`404` for unknown rooms) |
| `GET` | `/healthz` | Liveness probe |
| `GET` | `/readyz` | Readiness probe (checks database) |
| `GET` | `/version` | Build metadata (`version`, `commit`, `date`) |
| `GET` | `/metrics` | Prometheus metrics |
| `GET` | `/robots.txt` | Disallows crawling |
| `GET` | `/sw.js` | Service worker for the offline shell |
| `GET` | `/manifest.webmanifest` | Web app manifest |
| `POST` | `/api/rooms` | Create a room (optional `passcode`); returns `id` and `recoveryCode` |
| `GET` | `/api/network` | Local network addresses |
| `GET` | `/api/rooms/{id}` | Current room state for the viewer |
| `GET` | `/api/rooms/{id}/events` | SSE stream of room updates |
| `GET` | `/api/rooms/{id}/qr` | PNG QR code for the room link (`base` optional) |
| `GET` | `/api/rooms/{id}/history` | Round history (`format=json` or `csv`) |
| `POST` | `/api/rooms/{id}/join` | Join a room as a `voter` or `watcher` (`passcode` when required) |
| `POST` | `/api/rooms/{id}/vote` | Cast or update a vote |
| `POST` | `/api/rooms/{id}/participant` | Update a participant’s weight or role (facilitator only) |
| `POST` | `/api/rooms/{id}/reveal` | Reveal votes (moderator) |
| `POST` | `/api/rooms/{id}/reset` | Clear votes for a new round (moderator) |
| `POST` | `/api/rooms/{id}/topic` | Change the voting topic (moderator) |
| `POST` | `/api/rooms/{id}/rename` | Rename a participant |
| `POST` | `/api/rooms/{id}/leave` | Leave the room and free the seat |
| `POST` | `/api/rooms/{id}/kick` | Remove a participant (facilitator only) |
| `POST` | `/api/rooms/{id}/transfer` | Transfer facilitator role to a voter (facilitator only) |
| `POST` | `/api/rooms/{id}/reclaim` | Reclaim facilitator with the recovery code (voters only) |
| `POST` | `/api/rooms/{id}/lock` | Lock or unlock joins (facilitator only) |
| `POST` | `/api/rooms/{id}/passcode` | Set or clear the room passcode (facilitator only) |
| `POST` | `/api/rooms/{id}/extend` | Extend room TTL by 12 hours (facilitator only) |
| `POST` | `/api/rooms/{id}/delete` | Delete the room for everyone (facilitator only) |
| `POST` | `/api/rooms/{id}/queue` | Replace the topic queue (facilitator only) |
| `POST` | `/api/rooms/{id}/topic/next` | Archive a revealed round and start the next queued topic (facilitator only) |
| `POST` | `/api/rooms/{id}/timer` | Start or clear the voting timer (facilitator only) |

State-changing requests (`POST`) require an `X-CSRF-Token` header matching the
readable `pp_csrf` cookie, which is issued on page loads.

## Operations

- **Logs**: JSON lines on stdout with `request_id`, method, path, status,
  latency, and remote IP; `X-Request-ID` is echoed on responses.
- **Metrics**: `pp_rooms_loaded`, `pp_room_subscribers`, `pp_votes_total`,
  `pp_reveals_total`, `pp_gc_runs_total`, `pp_gc_evictions_total`,
  `pp_http_requests_total`, `pp_http_errors_total`,
  `pp_http_request_duration_seconds_sum`/`_count`, `pp_sse_connections`, and
  `pp_sse_events_total`.
- **Backups**: `scripts/backup.sh [dir]` takes a consistent online snapshot
  (`planning-poker backup <file>`); `scripts/restore.sh <file>` restores it with
  the server stopped. Snapshots are compacted.
- **Deployment**: see [DEPLOYMENT.md](DEPLOYMENT.md) for Caddy/nginx SSE
  settings, systemd, Docker, health checks, and capacity notes.
- **Security**: see [SECURITY.md](SECURITY.md) for the threat model and
  hardening checklist.
- **Accessibility**: see [A11Y.md](A11Y.md) for implemented WCAG 2.2 AA support,
  the verification checklist, and known limitations.

## Project structure

```
main.go                       Entry point, subcommands (healthcheck, version, backup), wiring
internal/
  config/                     Environment configuration loading and validation
  domain/                     Pure room, participant, deck, and view models
  app/                        Application service (use cases, room lifecycle, GC, metrics)
  ports/                      Interfaces between the app and the outside world
  adapters/
    httpapi/                  HTTP handlers, SSE, sessions, CSRF, metrics, logging
    boltstore/                bbolt persistence adapter and online backup
    system/                   Clock and ID generator implementations
  platform/                   Hashing, tokens, randomness, and network helpers
web/                          Embedded frontend (HTML, CSS, JS, assets)
loadtest/                     Self-contained load generator (SSE fan-out, reconnect storm)
tests/e2e/                    Playwright end-to-end tests and test-server launcher
docs/screenshots/             Screenshots used in the README
scripts/                      Lifecycle, backup/restore, systemd unit
data/                         Local database directory (git-ignored)
playwright.config.js          Playwright configuration (starts its own server)
package.json                  End-to-end test dependencies and scripts
A11Y.md                       Accessibility support and verification checklist
```

Dependencies point inward: `domain` has no dependencies on other layers, `app` depends on `domain` and `ports`, and `adapters` implement the ports and are wired together in `main.go`.

## Releases and versioning

Releases use [Semantic Versioning](https://semver.org/) and are documented in [CHANGELOG.md](CHANGELOG.md). Pushing a `vMAJOR.MINOR.PATCH` tag runs the release workflow, which tests the code and publishes prebuilt binaries for Linux, macOS, and Windows.

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) before opening an issue or pull request.

## Third-party assets

- **Beer CSS 3.12.0** — MIT License, vendored as `web/static/vendor/beer-scoped.min.css` with its license in `web/static/vendor/beer.LICENSE`. The stylesheet is scoped to `.m3` and provides the app-wide Material Design 3 component foundation.

## License

This project is licensed under the MIT License — see [LICENSE](LICENSE) for details.
