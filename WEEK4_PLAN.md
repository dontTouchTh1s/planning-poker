# Week 4 Launch Readiness Plan & Handoff

## Handoff prompt for a fresh session

Paste this into a new opencode session in `/Users/paliz/projects/planning-poker`:

> Continue the Week 4 launch-readiness plan in `WEEK4_PLAN.md` (Days 22–30, target v2.0.0). Read `ROADMAP.md` and `WEEK4_PLAN.md` first. Current state: commit `c8db550`, tag `v1.3.0`, `make verify` green. `node` is not installed locally, so Playwright tests can be written and wired into CI but cannot be run locally unless Node is installed. Do not push/commit/tag unless explicitly asked. Work through Day 22 first, then proceed day by day.

## Progress log

- **2026-12-22 — v1.4.0 / Day 22 delivered.** App-wide Beer CSS UI committed;
  Playwright suite in `tests/e2e/`, CI `e2e` job, `make e2e`, screenshots and
  docs added. Node is still not installed locally, so the suite was validated by
  static review and runs in CI. Next: Day 23 — accessibility audit.
- **2026-12-22 — Reprioritized per user request.** Added a higher-priority track
  before the remaining Week 4 days: (P1) localization with Persian first and a
  persisted language choice, then (P2) a directional dark-mode reveal animation.
  Both are delivered in this change; Days 23–30 follow afterwards.

## Reprioritized plan (2026-12-22)

The user asked to reorder the remaining work so product-facing polish lands
before the launch-readiness items. New priority order:

| Priority | Item | Status |
| --- | --- | --- |
| P1 | Multi-language UI: English + Persian (RTL), user-selectable, persisted, applied on load | done |
| P2 | Dark-mode toggle reveals the new theme from top-left to bottom-right | done |
| P3 | Remaining Week 4 Days 23–30 (a11y, caching, docs, observability, security, RC, launch) | pending |

### P1 — Localization (Persian first)

- New `web/static/i18n.js` holds `en`/`fa` dictionaries, `t()` interpolation,
  `setLang()`, DOM translation via `data-i18n`/`data-i18n-attr`, and the
  language switcher.
- Language is stored in `localStorage` under `pp_lang`; on first visit the
  browser language is used when supported, otherwise English.
- Persian sets `<html lang="fa" dir="rtl">` and gets RTL layout adjustments.
- Both pages expose a language selector; changing it re-renders dynamic room
  text and announcements without a reload.
- Dynamic strings in `room.js`/`landing.js` go through `t()`; dates use the
  active locale.

DoD: switching to فارسی persists across reloads, mirrors the layout, and leaves
no untranslated user-facing strings in the landing/room flows.

### P2 — Directional dark-mode reveal

- `ui.js` uses the View Transitions API when available and motion is allowed,
  and falls back to an instant swap otherwise.
- `style.css` animates `::view-transition-new(root)` with a `clip-path` circle
  growing from the top-left corner, producing a top-left → bottom-right sweep.
- `prefers-reduced-motion` disables the animation.

DoD: toggling the theme sweeps from the top-left; reduced-motion users get an
instant change; no CSP/inline-style violations.

## Current state (end of Week 3)

- Repo: `/Users/paliz/projects/planning-poker`
- Branch: main; last commit `c8db550` ("Add production hardening and team collaboration features")
- Tag: `v1.3.0` created locally (NOT pushed; no remote push requested)
- Tests: `make verify` green (gofmt, `go vet`, `go test -race ./...`, `go build ./...`)
- Local server: running pid `83348` at `http://localhost:8090`
  - Port 8080 is occupied by `rtk-proxy`; always pass `PORT=8090` (or another free port).
  - Start: `make up PORT=8090`; stop: `make stop`; logs: `.planning-poker.log`.
  - `make status` currently prints the default port (8080) — ignore the port in its output; check `.planning-poker.pid` and logs.
- Week 1, Week 2, and Week 3 deliverables are complete, including:
  - Correct routing/health/404, reliable SSE with IDs, graceful shutdown, config/logging/metrics, CSRF, security headers, Docker/systemd/backups, loadtest.
  - Facilitator transfer/recovery, leave/kick, lock/passcode/delete/extend, topic queue, round history + JSON/CSV export, timer/insights, QR sharing, PWA manifest/service worker/icons, dark mode, shortcuts, reduced motion, live-region announcements.
- Persistence schema version is 3 with backward-compatible loading of v1/v2 rooms.
- Frontend JS validated via JavaScriptCore (`osascript -l JavaScript`) and DOM ID cross-check; no Node runtime is available locally.
- Known minor follow-up: `scripts/status.sh` displays the wrong port when not passing `PORT` (cosmetic).

## Existing files to read first

- `ROADMAP.md` — full 30-day plan and bug backlog (BUG-01..BUG-16).
- `README.md` — features, configuration, API table, operations.
- `DEPLOYMENT.md` — proxy/TLS/systemd/Docker/backups/metrics/PWA notes.
- `SECURITY.md` — threat model and accepted risks.
- `CHANGELOG.md` — release notes through `v1.3.0`.
- `Makefile` — build/start/stop/verify/docker targets.
- `web/` — embedded frontend (`index.html`, `room.html`, `static/`).
- `internal/adapters/httpapi/` — handlers, middleware, SSE, tests.
- `internal/app/service.go` — use cases and room lifecycle.
- `internal/domain/` — room/round/view/stats models.

## Week 4 — Launch readiness (Days 22–30, target v2.0.0)

Each day must end with a green `make verify`, regression tests for changes, and a CHANGELOG/doc update where behavior changes. Commit/tag/push only when the user explicitly asks.

### Day 22 — End-to-end tests

Status: done in `v1.4.0` — `tests/e2e/planning-poker.spec.js`, CI `e2e` job,
`make e2e`, and docs added. Local execution still requires Node 20+.

Goal: Playwright suite covering the main flow and a CI job.

1. Add `package.json` with `@playwright/test` (pin a version) and scripts (`test:e2e`), plus a minimal `playwright.config.js` that starts the Go binary on a test port (e.g. `PORT=18080` with a temp `PP_DB_PATH`) and waits for `/healthz`.
2. Add `tests/e2e/planning-poker.spec.js` covering:
   - Landing page creates a room with name/topic/deck (and optionally passcode); creator lands in room as facilitator with recovery saved.
   - Second browser context joins with name; voter sees room; both vote; facilitator reveals; results/consensus/avg appear.
   - Reset round; set new topic; set queue and start next topic; history panel/export links appear.
   - Participant dialog updates weight; watcher role; facilitator transfer/leave; reclaim recovery.
   - Lock/passcode join failure and success; delete room shows closed/not-found.
   - Invite dialog shows link + QR image; theme toggle switches `data-theme`.
3. Add an e2e job to `.github/workflows/ci.yml` (Node setup + `npx playwright install --with-deps chromium` + build/run binary + run tests). Keep existing Go jobs intact.
4. Add `tests/e2e` README or notes in `CONTRIBUTING.md`/`README.md` and a Makefile `e2e` target if useful.
5. Local blocker: `node` is not installed. Write tests + CI job, and validate what is possible without Node (static review). If the user installs Node or approves installing it, run the suite locally and fix flake.

DoD: e2e suite committed in CI config; main flow covered; local run documented (or executed if Node becomes available).

### Day 23 — Accessibility audit

1. Audit `web/index.html`, `web/room.html`, `web/static/style.css`, `web/static/room.js`.
2. Verify dialog focus management: `dialog.showModal()` provides native trap; ensure Escape/backdrop close works, focus returns sensibly, `aria-labelledby`/`aria-modal`/labels present, form errors linked. Add explicit `aria-label`/`aria-labelledby` where missing.
3. Keyboard-only flow: landing create/join, room join dialog, voting deck, queue/history controls, room menu, invite/QR, dialogs. Ensure visible focus (`:focus-visible`) and no keyboard traps.
4. Contrast check light + dark themes (text, buttons, badges, muted text, disabled states). Adjust CSS custom properties if needed.
5. Live-region announcements: reveal, topic change, timer expiry, lock, reconnect, kicked/closed. Ensure no excessive announcements.
6. Reduced motion, color-scheme, theme toggle labels, form labels and error association.
7. Document a short accessibility statement in `README.md` or `A11Y.md`; note automated axe cannot run locally without Node, so manual audit checklist + optional Playwright axe integration in CI.

DoD: no critical/serious a11y issues from manual review; keyboard flow documented; fixes tested via `make verify` and JS syntax/DOM checks.

### Day 24 — Performance and caching (BUG-11)

1. Add content-hashed static asset handling OR ETag + conditional GET; target `Cache-Control: public, max-age=31536000, immutable` for hashed assets and safe revalidation for HTML/SW/manifest.
2. Keep `/sw.js`, `/manifest.webmanifest`, and HTML `no-cache`/`no-store` as required for updates.
3. Ensure CSP still allows only self assets and SW registration still works with hashed filenames (update HTML/JS references or generate manifest at build/embed time).
4. Verify SSE payload size/fan-out at 12 voters with `go run ./loadtest`; record results in `DEPLOYMENT.md`.
5. Frontend render budget: avoid full re-renders on every timer tick (`updateTimer` interval is 250ms; ensure only timer text updates, which it does). Check seat rendering allocations if needed.
6. DoD: immutable caching active for hashed assets, loadtest recorded, README/DEPLOYMENT updated.

### Day 25 — Documentation

1. Update README quick start, deploy pointers, config, full API table (verify all routes), PWA/browser support, troubleshooting/FAQ.
2. Add OpenAPI spec (e.g. `docs/openapi.yaml` or `api/openapi.yaml`) covering all `/api/*` endpoints, request/response shapes, auth/session/CSRF notes, error model. Keep it consistent with handlers/tests.
3. Add `CODE_OF_CONDUCT.md` if missing; review `CONTRIBUTING.md`.
4. Add troubleshooting/FAQ to README or `docs/TROUBLESHOOTING.md` (port in use, proxy SSE buffering, passcode/recovery, room expiry, backups, dark mode).
5. DoD: every env var and endpoint documented; links verified; docs reviewed.

### Day 26 — Observability and failure drills

1. Add/verify metrics for Week 3 features if useful (e.g. rooms locked/passcode) only if cheap; keep existing metric names stable.
2. Add Prometheus alert examples (5xx rate, SSE drops/connections, GC failures, DB errors, disk) in `DEPLOYMENT.md`.
3. Run failure drills and document results/runbook steps:
   - `kill -9` server and restart (data persists, rooms load).
   - Disk full / read-only data dir (startup fails clearly or health degraded).
   - DB permission loss.
   - Clock skew behavior for room TTL/timers.
4. DoD: alerts documented; runbook steps verified and recorded.

### Day 27 — Security review

1. Threat-model review against `SECURITY.md`; verify passcode/recovery handling, CSRF, cookie flags, CSP, QR URL validation, CSV injection, history privacy, file permissions, rate limits, input caps.
2. Dependency audit: `go vet`, `govulncheck ./...`, `gitleaks`/secret scan; check `go-qrcode` license/notice; document in README third-party assets.
3. Release artifact checksums (and optional cosign signing) in `.github/workflows/release.yml`; verify release notes extraction from CHANGELOG.
4. Penetration checklist: common headers, method handling, path traversal, ID validation, JSON strictness, SSE caps, error leakage.
5. DoD: no open high/critical findings; security docs updated; release checksums documented.

### Day 28 — Release candidate v2.0.0-rc1

1. Full regression: `make verify`, loadtest, Docker build/run (may need network; previous build used `--build-arg GO_VERSION=1.27.5` if golang:1.26 pull fails).
2. Migration test from a v1/v2 database: generate/open old schema, start new binary, verify rooms load and lifecycle fields sanitize.
3. Update `CHANGELOG.md` with v2.0.0-rc1 / v2.0.0 entries and create local tag only if user asks.
4. Rollback plan documented (backup/restore, previous binary, schema note).
5. Bug bash / known-issues list in `ROADMAP.md` or release notes.
6. DoD: RC ready; known issues documented; verify green.

### Days 29–30 — Buffer and launch

- Day 29: fix RC findings, final load test, publish/launch checklist, final docs pass.
- Day 30: release `v2.0.0`, monitor for 24h, review metrics, retro, seed next-quarter backlog.
- Stop local test server and clean temp files only after launch testing completes.

## Constraints and conventions

- Do NOT git push/commit/tag unless the user explicitly asks.
- Do not add dependencies without justification and license check.
- No inline scripts/styles due to strict CSP; UI text via `textContent` (no `innerHTML`).
- Run `make verify` before finishing any code change.
- Update CHANGELOG for user-visible changes; update README/API docs when behavior changes.
- Server may be running on port 8090 (8080 occupied by `rtk-proxy`). Use `MAKE`/`PORT` carefully.
- If modifying docs only, still ensure no accidental working-tree changes outside scope.
