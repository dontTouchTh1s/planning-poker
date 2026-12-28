# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.6.0] - 2026-12-28

### Added

- Accessibility improvements across the landing and room pages: skip links with
  visible focus targets, labelled dialogs with focus restoration (including
  chained dialogs), labelled form fields with `aria-invalid` and `role="alert"`
  errors, and localized live announcements for room closure and participant
  removal.
- Dedicated removed-participant state for kicked users, with a focused heading
  and a skip-link target; closed and missing rooms retain their own messages.
- Accessible voting timer (`role="timer"`, `aria-live="off"`) with a localized
  `aria-label` updated once per second and a single expiry announcement.
- Content-hashed static asset URLs. Versioned assets are served with
  `Cache-Control: public, max-age=31536000, immutable`; unversioned or stale
  requests use `no-cache` with `ETag`/`304`, and the service worker cache name
  is derived from the aggregate asset version.
- `A11Y.md` accessibility statement, verification checklist, and Playwright
  accessibility regression tests.

### Changed

- Improved light-theme contrast for muted text, status colours, watcher chips,
  avatar initials, and icon buttons; dialog visibility is applied immediately
  while opacity/transform transitions retain the opening animation.
- Timer rendering deduplicates unchanged DOM writes on the 250 ms tick.
- `DEPLOYMENT.md` documents asset versioning, cache headers, and updated
  load-test measurements; `README.md` links the accessibility documentation.

### Fixed

- Dialog inputs now receive focus reliably instead of losing focus during the
  dialog's visibility transition.

## [1.5.0] - 2026-12-24

### Added

- Multi-language UI with English and Persian (`fa`) dictionaries in
  `web/static/i18n.js`. A language selector appears on the landing page and in
  the room top bar; the choice is stored in `localStorage` under `pp_lang` and
  restored on the next visit. Persian sets `lang="fa"` and `dir="rtl"` with
  right-to-left layout adjustments.
- Dynamic room text (results, history, toasts, confirmations, announcements,
  empty states) is localized and dates use the active locale.

### Changed

- Toggling dark mode now reveals the new theme with a clip-path sweep from the
  top-left corner to the bottom-right using the View Transitions API, with an
  instant fallback when the API is unavailable or reduced motion is requested.

## [1.4.1] - 2026-12-22

### Security

- Require Go 1.26.12 or newer so builds and releases include standard-library
  fixes for `net/http`, `mime/multipart`, `net/textproto`, and `crypto/x509`
  reported by `govulncheck` in CI (GO-2026-7052, GO-2026-7051, GO-2026-7049,
  GO-2026-7039, GO-2026-7037, GO-2026-6859, and earlier 1.26.x advisories).

## [1.4.0] - 2026-12-22

### Added

- Playwright end-to-end test suite (`tests/e2e/`) covering room creation,
  joining, voting, reveal/reset, queue and history export, vote weights, watcher
  roles, passcodes, room locks, invites, deletion, and facilitator
  transfer/reclaim.
- CI `e2e` job that installs Chromium, starts the Go server on a test port with
  a throwaway database, runs the Playwright suite, and uploads the report.
- `make e2e` target plus end-to-end test documentation in `README.md`,
  `CONTRIBUTING.md`, and `tests/e2e/README.md`.
- README screenshot gallery and `docs/SCREENSHOTS.md` with light/dark captures
  of the landing page and a revealed room.

### Changed

- Adopted Beer CSS (Material Design 3) app-wide for buttons, fields, selectors,
  dialogs, and dark mode, while keeping custom poker-table components and
  existing behavior intact.

## [1.3.0] - 2026-12-20

### Added

- Facilitator transfer, participant leave, and facilitator kick, with automatic
  moderator handoff to the next voter when the facilitator leaves or disconnects.
- One-time facilitator recovery code shown after room creation and stored in
  the browser; any remaining voter can reclaim facilitator access with it.
- Room lifecycle controls: lock/unlock joins, optional room passcode (`4–32`
  characters), extend TTL by 12 hours, and delete room for everyone.
- Topic queue (up to 50 topics) with add, reorder, remove, and “start next
  topic”; queue and current round survive reloads.
- Round history (up to 100 completed rounds) with topic, deck, votes, weights,
  stats, timestamp, and JSON/CSV export; CSV cells neutralize formula
  injection prefixes.
- Estimation insights: consensus label, standard deviation, confidence score,
  and a facilitator voting timer (`10–3600` seconds) with expiry announcement.
- Invite dialog with LAN URL picker, QR code image endpoint
  (`/api/rooms/{id}/qr`), copyable invite text, and message.
- Progressive web app support: web manifest, maskable and Apple touch icons,
  service worker at `/sw.js`, offline shell caching, and installable app icons.
- Dark mode toggle with system preference fallback, shared live-region
  announcements, keyboard shortcuts (`R`, `N`, `T`, `Q`, `I`, `?`), reconnect
  and offline banner, focus-visible styles, and reduced-motion support.
- Persistence schema upgraded to version 3 with validation and clamping of
  lifecycle fields on load; existing version 1/2 rooms remain readable.

### Fixed

- Rooms are no longer orphaned when the facilitator loses their session;
  facilitator access can be transferred or reclaimed.
- Full rooms can free seats through leave and kick.
- Room state now exposes queue, history, lock, passcode, and timer fields
  consistently across API, SSE, and storage.

### Security

- Room passcodes and recovery codes are stored as domain-separated SHA-256
  hashes and compared in constant time; recovery codes are displayed once.
- QR share URLs accept only bare `http`/`https` origins with no path, query,
  fragment, or userinfo.
- CSV exports neutralize spreadsheet formula injection.
- History only archives revealed rounds with at least one vote.

## [1.2.0] - 2026-12-20

### Added

- Environment-based configuration package (`PP_ADDR`, `PP_DB_PATH`, `PP_BASE_URL`, `PP_LOG_LEVEL`, `PP_TRUST_PROXY`, `PP_SECURE_COOKIES`, `PP_MAX_ROOMS`, `PP_MAX_SUBSCRIBERS`, `PP_MAX_SSE_PER_IP`, `PP_ROOM_TTL`, `PP_TLS_CERT`, `PP_TLS_KEY`, `PP_ENABLE_PPROF`) with fail-fast validation and legacy `PORT`/`SECURE_COOKIES` fallback.
- JSON structured logging with request IDs, latency, status, remote IP, and panic-recovery middleware.
- `/version` endpoint and build metadata injected via `-ldflags` in local and release builds.
- Prometheus `/metrics` endpoint and optional pprof behind `PP_ENABLE_PPROF`.
- Double-submit CSRF protection (`pp_csrf` cookie + `X-CSRF-Token` header) for state-changing API requests.
- Secure cookies on TLS listeners, HSTS on TLS, per-IP SSE connection cap, and tighter API rate limits.
- `healthcheck`, `version`, and online `backup` subcommands; `scripts/backup.sh`, `scripts/restore.sh`, and a hardened systemd unit.
- Multi-stage distroless `Dockerfile`, `.dockerignore`, `docker-compose.yml`, and Makefile `docker-build`/`docker-run`/`docker-stop` targets.
- [DEPLOYMENT.md](DEPLOYMENT.md) covering Caddy/nginx SSE settings, systemd, Docker, metrics, backups, and capacity, and [SECURITY.md](SECURITY.md) with the threat model.
- Self-contained load generator in `loadtest/` covering room creation, 12 voters, SSE fan-out, and reconnect storms.
- CI now runs `-race` tests, `govulncheck`, and secret scanning; Dependabot watches Go modules and Actions.

### Fixed

- Unknown room URLs now return HTTP `404`; invalid room IDs never render a room page.
- SSE subscribers receive coalesced latest-state notifications instead of dropped updates, with monotonic event IDs and per-IP stream accounting.
- Graceful shutdown drains the HTTP server before closing the database.
- Revealing with no votes is rejected instead of broadcasting an empty reveal.
- Idle-room GC closes open subscribers and removes rooms even while streams are connected.
- Startup trims rooms beyond the configured cap instead of loading all records into memory.
- Rejoining with an empty name keeps the existing participant name.
- Numeric votes reject exponents, hex, signs, and excess precision.

## [1.1.0] - 2026-12-20

### Added

- Health and readiness endpoints (`/healthz`, `/readyz`), `/robots.txt`, and repository `Ping`.
- Fuzz tests for vote validation and text sanitization.
- Additional HTTP, SSE, GC, and service tests; CI runs tests with the race detector.
- `make verify` target and Dependabot configuration.

### Fixed

- Room-page routing validates room IDs and existence.
- SSE subscriptions coalesce updates without losing the final state and clean up on every close path.
- Graceful shutdown waits for the server to stop before closing storage.
- Unknown room page returns `404`.
- Idle rooms with active subscribers are collected after the TTL.

## [1.0.0] - 2026-12-19

### Added

- Facilitator-controlled vote weights per participant, adjustable from the participant settings dialog (0.1×–10×).
- Weighted average results with per-choice vote counts and weight totals; weights reset when a new topic starts.
- Voter and watcher roles. Watchers are listed in the room but cannot cast or change votes.
- Material Design 3-inspired participant controls using vendored, `.m3`-scoped Beer CSS.
- `Makefile` and lifecycle scripts for building, starting, stopping, and checking the local server.
- GitHub Actions CI and tag-driven release workflow with Linux, macOS, and Windows archives.

### Changed

- Room persistence schema upgraded to version 2 with backward-compatible decoding of version 1 rooms.
- Joining a room accepts a `role`, and the new facilitator-only participant endpoint updates vote weight and role.
- Room views and statistics expose role, weight, voter count, and watcher count.

### Documentation

- Expanded README with feature, API, release, and third-party asset documentation.
- Added contribution and release guidance.

[1.6.0]: https://github.com/dontTouchTh1s/planning-poker/releases/tag/v1.6.0
[1.5.0]: https://github.com/dontTouchTh1s/planning-poker/releases/tag/v1.5.0
[1.4.1]: https://github.com/dontTouchTh1s/planning-poker/releases/tag/v1.4.1
[1.4.0]: https://github.com/dontTouchTh1s/planning-poker/releases/tag/v1.4.0
[1.3.0]: https://github.com/dontTouchTh1s/planning-poker/releases/tag/v1.3.0
[1.2.0]: https://github.com/dontTouchTh1s/planning-poker/releases/tag/v1.2.0
[1.1.0]: https://github.com/dontTouchTh1s/planning-poker/releases/tag/v1.1.0
[1.0.0]: https://github.com/dontTouchTh1s/planning-poker/releases/tag/v1.0.0
