# Deployment guide

This guide covers running Planning Poker in production: binary or container
deployment, TLS behind a reverse proxy, systemd, logging, metrics, backups,
and capacity planning.

## Configuration

All settings are read from the environment and validated at startup; invalid
values stop the process with a clear error.

| Variable | Default | Description |
| --- | --- | --- |
| `PP_ADDR` | `:8080` | Listen address (`HOST:PORT`). `PORT` is still accepted as a fallback. |
| `PP_DB_PATH` | `data/planning-poker.db` | bbolt database file. Parent directories are created automatically. |
| `PP_BASE_URL` | *(empty)* | Public URL shown at startup, e.g. `https://poker.example.com`. |
| `PP_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error`. Logs are JSON lines on stdout. |
| `PP_TRUST_PROXY` | `false` | Trust `X-Forwarded-For` / `X-Real-IP` for client IPs. Enable only behind a proxy you control. |
| `PP_SECURE_COOKIES` | `false` | Force `Secure` on session and CSRF cookies. Automatically enabled on TLS listeners. |
| `PP_MAX_ROOMS` | `10000` | Maximum rooms kept in memory and on disk. Oldest idle rooms are evicted on load. |
| `PP_MAX_SUBSCRIBERS` | `64` | Maximum SSE subscribers per room. |
| `PP_MAX_SSE_PER_IP` | `16` | Maximum concurrent SSE streams per client IP. |
| `PP_ROOM_TTL` | `12h` | Idle rooms are removed after this duration. |
| `PP_TLS_CERT` / `PP_TLS_KEY` | *(empty)* | PEM certificate and key. Set both to serve HTTPS directly. |
| `PP_ENABLE_PPROF` | `false` | Expose `/debug/pprof/` on the same listener (do not expose publicly). |

## TLS behind a reverse proxy (recommended)

Terminate TLS at a proxy and run the server on loopback:

```bash
PP_ADDR=127.0.0.1:8080 \
PP_DB_PATH=/var/lib/planning-poker/planning-poker.db \
PP_TRUST_PROXY=true \
PP_BASE_URL=https://poker.example.com \
/opt/planning-poker/planning-poker
```

### Caddy

Caddy obtains and renews certificates automatically. `flush_interval -1`
disables response buffering so SSE events are delivered immediately.

```caddyfile
poker.example.com {
    encode zstd gzip
    reverse_proxy 127.0.0.1:8080 {
        flush_interval -1
    }
}
```

Caddy sets `X-Forwarded-For` and `X-Forwarded-Proto` by default, so set
`PP_TRUST_PROXY=true`.

### nginx

```nginx
server {
    listen 443 ssl http2;
    server_name poker.example.com;

    ssl_certificate     /etc/letsencrypt/live/poker.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/poker.example.com/privkey.pem;

    client_max_body_size 64k;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Required for Server-Sent Events.
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 1h;
    }
}

server {
    listen 80;
    server_name poker.example.com;
    return 301 https://$host$request_uri;
}
```

The server sends `X-Accel-Buffering: no` on SSE responses and pings every 20
seconds, which keeps the stream alive through proxies and load balancers.

### Direct TLS

For a single binary without a proxy:

```bash
PP_ADDR=:8443 \
PP_TLS_CERT=/etc/planning-poker/tls.crt \
PP_TLS_KEY=/etc/planning-poker/tls.key \
PP_DB_PATH=/var/lib/planning-poker/planning-poker.db \
/opt/planning-poker/planning-poker
```

Cookies are marked `Secure` and HSTS is sent automatically on TLS listeners.
Note that direct TLS binds all interfaces; firewall accordingly.

## systemd

1. Install the binary and unit file:

   ```bash
   sudo useradd --system --home /opt/planning-poker --shell /usr/sbin/nologin planning-poker
   sudo mkdir -p /opt/planning-poker
   sudo install -m 0755 planning-poker /opt/planning-poker/planning-poker
   sudo install -m 0644 scripts/planning-poker.service /etc/systemd/system/planning-poker.service
   ```

2. Adjust `/etc/systemd/system/planning-poker.service` (listen address, TLS,
   proxy settings) and the public URL if needed.
3. Reload and start:

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now planning-poker
   sudo systemctl status planning-poker
   ```

The sample unit creates `/var/lib/planning-poker` via `StateDirectory=`,
stores the database there, runs as the unprivileged `planning-poker` user, and
hardens the filesystem (`ProtectSystem=strict`, `ProtectHome=true`,
`PrivateTmp=true`). The server handles `SIGTERM` with a graceful shutdown.

## Docker / Docker Compose

```bash
make docker-run          # build image and start detached
docker compose logs -f   # JSON logs
make docker-stop         # stop and remove the container
```

The image is a static, non-root distroless build with a built-in
`healthcheck` subcommand. The database lives in the `pp-data` volume mounted at
`/data`. To run without Compose:

```bash
docker build -t planning-poker:local .
docker run -d --name planning-poker \
  -p 8080:8080 \
  -v pp-data:/data \
  --restart unless-stopped \
  planning-poker:local
```

SSE works through the container because the server writes events directly to
the HTTP response and Compose does not buffer port mappings. If you put a
proxy in front of the container, use the Caddy/nginx snippets above.

## PWA and static assets

The web app ships a service worker at `/sw.js` (root scope, `no-cache`) and a
manifest at `/manifest.webmanifest`. Both are served by the Go binary itself, so
reverse-proxy rules only need to forward them alongside `/static/` and `/api/`.

At startup the server hashes every file under `/static/` and rewrites references
in HTML, `/sw.js`, and the manifest to `/static/<path>?v=<hash>`. Requests whose
version matches an immutable static asset receive
`Cache-Control: public, max-age=31536000, immutable`; unversioned or stale
requests receive `Cache-Control: no-cache` with an `ETag` and `304` revalidation.
HTML responses remain `no-store`. The service worker and manifest keep
`no-cache` and an `ETag`, and `/sw.js` keeps `Service-Worker-Allowed: /`. The
service worker cache name includes an aggregate asset version, so clients pick
up new shells promptly when assets change. API responses and SSE streams are
never cached.

Preserve the origin `Cache-Control`/`ETag` headers and query strings when adding
a reverse proxy or CDN in front of the app. Keep `/sw.js`,
`/manifest.webmanifest`, and `/api/` out of long-lived CDN caching, and do not
configure a blanket immutable rule for unversioned `/static/` paths.

## Health checks

| Endpoint | Purpose |
| --- | --- |
| `GET /healthz` | Liveness. Always `200` while the process is running. |
| `GET /readyz` | Readiness. `200` when the database answers `Ping`; `503` otherwise. |
| `GET /version` | JSON `version`, `commit`, and build `date`. |

The binary also provides `planning-poker healthcheck` (used by the container
`HEALTHCHECK`), which calls `/healthz` on the configured address and exits
non-zero on failure. Respect `PP_ADDR`, `PP_TLS_CERT` and `PP_TLS_KEY` when
running it outside the container; the container defaults to `:8080` over HTTP.

## Logs

Logs are JSON lines on stdout:

```json
{"time":"...","level":"INFO","msg":"http request","request_id":"...","method":"GET","path":"/api/rooms/abc123/events","status":200,"duration_ms":0.42,"remote_ip":"203.0.113.10"}
```

Every request carries an `X-Request-ID` response header; a caller-supplied
16-character alphanumeric `X-Request-ID` is preserved. 5xx responses log at
`ERROR`, 4xx at `WARN`. Panics are recovered, logged with a stack trace, and
return `500` without taking the process down.

With systemd: `journalctl -u planning-poker -f` or `journalctl -u planning-poker -o cat`.

## Metrics and SLOs

`GET /metrics` exposes Prometheus text format:

| Metric | Type | Meaning |
| --- | --- | --- |
| `pp_rooms_loaded` | gauge | Rooms currently held in memory |
| `pp_room_subscribers` | gauge | Active SSE subscribers |
| `pp_votes_total` | counter | Votes accepted |
| `pp_reveals_total` | counter | Reveals performed |
| `pp_gc_runs_total` | counter | Idle-room collection runs |
| `pp_gc_evictions_total` | counter | Rooms evicted as idle |
| `pp_http_requests_total` | counter | HTTP requests served |
| `pp_http_errors_total` | counter | HTTP 5xx responses |
| `pp_http_request_duration_seconds_sum` | counter | Sum of request durations |
| `pp_http_request_duration_seconds_count` | counter | Timed requests (average = sum / count) |
| `pp_sse_connections` | gauge | Open SSE streams |
| `pp_sse_events_total` | counter | SSE events written |

Suggested starting SLOs and alerts:

- **Availability**: 99.9% of `/healthz` probes succeed over 5 minutes.
- **Error rate**: `pp_http_errors_total / pp_http_requests_total < 0.5%` over 5 minutes.
- **Latency**: mean request duration `< 100ms` for non-SSE endpoints; investigate p95 in logs.
- **Capacity**: `pp_rooms_loaded < PP_MAX_ROOMS` and `pp_sse_connections` well below
  `PP_MAX_ROOMS × PP_MAX_SUBSCRIBERS`.

Scrape `/metrics` from a local Prometheus only; it is not authenticated.

`PP_ENABLE_PPROF=true` additionally serves Go pprof profiles under
`/debug/pprof/`. Keep it disabled on internet-facing listeners or restrict it
at the proxy.

## Backups and restore

bbolt stores all state in one file. `planning-poker backup <file>` takes a
consistent snapshot while the server is running (the source is opened
read-only). The resulting file is also **compacted**: deleted pages left behind
by room expiry are not copied, so a backup/restore cycle shrinks a database
that has seen many short-lived rooms.

### Local binary / systemd

```bash
# Writes backups/planning-poker-<UTC timestamp>.db
./scripts/backup.sh backups

# Stop the service, then restore (keeps a .pre-restore copy)
sudo systemctl stop planning-poker
./scripts/restore.sh backups/planning-poker-20260101T120000Z.db
sudo systemctl start planning-poker
```

Set `PP_DB_PATH` for both scripts if the database is not at `data/planning-poker.db`.

Recommended cron:

```cron
15 2 * * * cd /opt/planning-poker && PP_DB_PATH=/var/lib/planning-poker/planning-poker.db ./scripts/backup.sh /var/backups/planning-poker >>/var/log/planning-poker-backup.log 2>&1
```

### Docker

```bash
docker compose exec planning-poker /app/planning-poker backup /data/backup.db
docker compose cp planning-poker:/data/backup.db ./planning-poker-backup.db
docker compose exec planning-poker rm /data/backup.db
```

To restore, stop the container, copy the backup into the volume as
`/data/planning-poker.db`, and start it again:

```bash
docker compose stop planning-poker
docker run --rm -v planning-poker_pp-data:/data -v "$PWD":/src \
  busybox sh -c 'cp /src/planning-poker-backup.db /data/planning-poker.db && chown 65532:65532 /data/planning-poker.db'
docker compose start planning-poker
```

Adjust the volume name (`docker volume ls`) if your Compose project name differs.

### Compaction without restoring

Run a backup, stop the server, swap the backup into place with
`scripts/restore.sh`, and start the server again. The backup file contains only
live data, so the database shrinks.

## Capacity limits and load testing

Built-in guards:

- `PP_MAX_ROOMS` bounds memory and disk; on startup the newest rooms by
  `LastActivity` are kept and the rest deleted.
- `PP_MAX_SUBSCRIBERS` bounds SSE subscribers per room (default 64).
- `PP_MAX_SSE_PER_IP` bounds concurrent SSE streams per IP (default 16).
- Per-IP API rate limit: burst 30, sustained 10 requests/second.
- Request bodies are capped at 64 KiB; `ReadHeaderTimeout` is 10s.

A self-contained load generator exercises the four production scenarios:

```bash
go run ./loadtest -base http://127.0.0.1:8080 -voters 11 -rooms 5 -rounds 10
```

Scenarios:

1. **Room creation** — `-rooms` rooms created sequentially from one client.
2. **12-person room** — the facilitator plus `-voters` (default 11) voters each join with their own session and cast `-rounds` votes; `12` is the per-room participant limit.
3. **SSE fan-out** — every voter holds an SSE stream while votes, a reveal, and
   a reset are broadcast; the tool reports events received and fan-out latency.
4. **Reconnect storm** — `-reconnects` rapid connect/disconnect cycles per
   voter against the room stream, checking for errors and `429` limits.

Run it against a staging instance with the same limits you plan to use in
production, then raise `PP_MAX_SUBSCRIBERS`/`PP_MAX_SSE_PER_IP` only as far as
your host can sustain. Planning Poker is CPU-bound on JSON encoding and SSE
fan-out; each room with 12 voters plus watchers typically uses well under 10 MB
of heap. Record results in your operations notes when you change limits or
upgrade Go.

Reference run on a development laptop (loopback, default limits, single client
IP, `-voters 11 -rooms 5 -rounds 10 -reconnects 5`):

| Scenario | Result |
| --- | --- |
| Room creation | 5 rooms in ~75 ms |
| Join | 11 voters + facilitator (12 participants) in ~155 ms |
| SSE fan-out | 10 rounds of 11 votes + reveal + reset; 1,441 events delivered; average slowest-subscriber reveal latency 67 µs, max 235 µs |
| Reconnect storm | 55 streams in ~5.4 s, 0 failures (paced by the 10 req/s per-IP API limit; the tool retries 429s) |

These numbers are a baseline for a small team instance, not a hardware limit;
re-measure on your own host and network before raising limits.

A rerun of the same workload after the content-hashed asset and accessibility
changes (2026-12-28) produced 5 rooms in 84 ms, 12 participants in 171 ms,
1,441 SSE events with 285 µs average slowest-subscriber reveal latency, and 55
reconnect streams in 5.5 s with 0 failures. Client-side timer rendering now
deduplicates unchanged DOM writes, so the 250 ms timer tick does not churn the
DOM while the displayed value is unchanged.

## Security checklist

- Terminate TLS at the proxy or configure `PP_TLS_CERT`/`PP_TLS_KEY`; never
  expose plain HTTP to untrusted networks with real cookies.
- Set `PP_TRUST_PROXY=true` only when a trusted proxy sets `X-Forwarded-For`.
- Keep `/metrics` and `/debug/pprof/` off the public internet.
- Run as a non-root user with a writable data directory only.
- Back up `/var/lib/planning-poker` (or `/data`) regularly and test restores.
- See [SECURITY.md](SECURITY.md) for the threat model and reporting process.
