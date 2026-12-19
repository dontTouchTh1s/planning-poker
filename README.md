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
- Anonymous sessions identified by a secure cookie token (no accounts)
- Room stats and participant management (up to 12 participants per room)
- Persistent storage in a single local bbolt database file
- Automatic cleanup of idle rooms after 12 hours (GC runs periodically)
- Works on localhost and over your local network

## Tech stack

- **Go** (standard library `net/http`, `embed`)
- **bbolt** for embedded key/value persistence
- **Vanilla JavaScript**, HTML, and CSS for the UI
- Scoped [Beer CSS](https://github.com/beercss/beercss) (Material Design 3) controls for participant settings
- Hexagonal (ports and adapters) architecture

## Getting started

### Prerequisites

- Go 1.26 or newer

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

Other targets: `make start` (start without opening a browser), `make open`, `make build`, `make run` (foreground with `go run .`), and `make test`. Override the port with `make up PORT=9090`.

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
go test ./...
```

## Configuration

| Environment variable | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | HTTP port the server listens on |
| `PP_DB_PATH` | `data/planning-poker.db` | Path to the bbolt database file |

The data directory is created automatically if it does not exist.

## API overview

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/` | Landing page (create or join a room) |
| `GET` | `/{id}` | Room page |
| `POST` | `/api/rooms` | Create a room |
| `GET` | `/api/network` | Local network addresses |
| `GET` | `/api/rooms/{id}` | Current room state for the viewer |
| `GET` | `/api/rooms/{id}/events` | SSE stream of room updates |
| `POST` | `/api/rooms/{id}/join` | Join a room as a `voter` or `watcher` |
| `POST` | `/api/rooms/{id}/vote` | Cast or update a vote |
| `POST` | `/api/rooms/{id}/participant` | Update a participant’s weight or role (facilitator only) |
| `POST` | `/api/rooms/{id}/reveal` | Reveal votes (moderator) |
| `POST` | `/api/rooms/{id}/reset` | Clear votes for a new round (moderator) |
| `POST` | `/api/rooms/{id}/topic` | Change the voting topic (moderator) |
| `POST` | `/api/rooms/{id}/rename` | Rename a participant |

## Project structure

```
main.go                       Entry point and server wiring
internal/
  domain/                     Pure room, participant, deck, and view models
  app/                        Application service (use cases, room lifecycle, GC)
  ports/                      Interfaces between the app and the outside world
  adapters/
    httpapi/                  HTTP handlers, SSE, sessions, middleware
    boltstore/                bbolt persistence adapter
    system/                   Clock and ID generator implementations
  platform/                   Hashing, tokens, randomness, and network helpers
web/                          Embedded frontend (HTML, CSS, JS, assets)
data/                         Local database directory (git-ignored)
```

Dependencies point inward: `domain` has no dependencies on other layers, `app` depends on `domain` and `ports`, and `adapters` implement the ports and are wired together in `main.go`.

## Releases and versioning

Releases use [Semantic Versioning](https://semver.org/) and are documented in [CHANGELOG.md](CHANGELOG.md). Pushing a `vMAJOR.MINOR.PATCH` tag runs the release workflow, which tests the code and publishes prebuilt binaries for Linux, macOS, and Windows.

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) before opening an issue or pull request.

## Third-party assets

- **Beer CSS 3.12.0** — MIT License, vendored as `web/static/vendor/beer-scoped.min.css` with its license in `web/static/vendor/beer.LICENSE`. The stylesheet is scoped to `.m3` so it does not affect the rest of the UI.

## License

This project is licensed under the MIT License — see [LICENSE](LICENSE) for details.
