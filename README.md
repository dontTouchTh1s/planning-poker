# Planning Poker

A lightweight, self-hosted planning poker app for agile estimation. Create a room, share the link, and vote in real time — no sign-up, no install, no external services.

Backend is written in Go with an embedded [bbolt](https://go.etcd.io/bbolt) database and real-time updates over Server-Sent Events (SSE). The frontend is plain HTML/CSS/JS embedded into the binary via `go:embed`.

## Features

- Create and join rooms with a short room link or code
- Live updates for votes, topic changes, and reveals via SSE
- Five voting scales: Fibonacci, Modified Fibonacci, Powers of two, T-shirt sizes, and Hours
- Moderator controls: reveal votes, reset round, change topic
- Anonymous sessions identified by a secure cookie token (no accounts)
- Room stats and participant management (up to 12 participants per room)
- Persistent storage in a single local bbolt database file
- Automatic cleanup of idle rooms after 12 hours (GC runs periodically)
- Works on localhost and over your local network

## Tech stack

- **Go** (standard library `net/http`, `embed`)
- **bbolt** for embedded key/value persistence
- **Vanilla JavaScript**, HTML, and CSS for the UI
- Hexagonal (ports and adapters) architecture

## Getting started

### Prerequisites

- Go 1.26 or newer

### Run locally

```bash
go run .
```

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
| `POST` | `/api/rooms/{id}/join` | Join a room |
| `POST` | `/api/rooms/{id}/vote` | Cast or update a vote |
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

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) before opening an issue or pull request.

## License

This project is licensed under the MIT License — see [LICENSE](LICENSE) for details.
