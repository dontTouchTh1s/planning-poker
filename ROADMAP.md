# Planning Poker — Production Roadmap & Daily Improvement Plan

Owner: Product / Engineering
Status: Draft v1
Horizon: 30 working days (~6 weeks at part-time pace, ~4 weeks full-time)
Goal: Turn a working self-hosted planning poker app into a production-ready,
operable product with a reliable real-time core, hardened deployment, and a
small set of high-value team features.

---

## 1. Where we are today

**Strengths**
- Clean hexagonal architecture; domain is pure and testable.
- Real-time updates over SSE, embedded bbolt persistence, single binary.
- Security basics already present: CSP, nosniff, frame deny, same-origin guard,
  rate limiting, body size limit, sanitized text, hashed session tokens.
- CI + tag-driven release workflow for 5 platform targets.
- 12 tests pass; `go vet` and `gofmt` are clean.

**Baseline verification (run before starting)**
```bash
go test ./...
go vet ./...
gofmt -l .
go test -race ./...
```

**Known uncommitted work**
- `.github/workflows/release.yml` has a CHANGELOG-driven release-notes change
  that is not committed. Land it on Day 1.

---

## 2. Bug backlog (fix first)

Severity: P0 = production blocker, P1 = serious, P2 = quality, P3 = polish.

| ID | Sev | Location | Problem | Fix |
| --- | --- | --- | --- | --- |
| BUG-01 | P0 | `internal/adapters/httpapi/server.go:47` | `GET /{id}` is a catch-all: `/healthz`, `/robots.txt`, and any unknown single-segment path return **200** with `room.html`. Health checks can never fail; 404s are wrong. | Register explicit `/healthz`, `/readyz`, `/robots.txt`; validate room IDs server-side; return 404 status for unknown rooms. |
| BUG-02 | P0 | `internal/app/service.go:427` (`broadcast`) | SSE events are dropped silently when a subscriber's 32-slot buffer is full (`default:`). A slow/reconnecting client can stay stale until the next event or reconnect. | Coalesce to a "latest state" slot per subscriber, add monotonic `id:` sequence, and disconnect clients that fall too far behind. Client reconnects with `Last-Event-ID`. |
| BUG-03 | P1 | `main.go:97`, `handleEvents` | Graceful shutdown does not terminate SSE streams. `srv.Shutdown` waits for open connections, times out after 5s, then closes the DB while SSE goroutines are still writing. | Use `srv.BaseContext` + `RegisterOnShutdown` to cancel stream contexts; stop GC; close DB only after handlers return. |
| BUG-04 | P1 | `internal/app/service.go:161`, `internal/domain/text.go` | Re-joining with an empty name renames the participant to "Anonymous" because `CleanName` never returns `""`. | Distinguish empty input from the default; only rename when the caller supplied a non-empty name. |
| BUG-05 | P2 | `internal/app/service.go:235` | `Reveal` succeeds with zero votes, producing a "Results" view with no stats. The UI disables the button, but the API does not guard it. | Reject reveal when `VotedCount() == 0` with a clear message; add test. |
| BUG-06 | P2 | `internal/app/service.go:461` | Idle rooms with an open SSE subscriber are never collected (`len(rs.subs) == 0` required). A forgotten tab keeps a room alive forever. Also `LastActivity` is not refreshed on read/connect. | Refresh activity on connect/read; allow eviction of idle rooms with subscribers by closing their streams; add idle-stream timeout. |
| BUG-07 | P2 | `internal/app/service.go:60` (`Load`) | Loading ignores `maxRooms`; a DB with >10k rooms loads them all and then blocks all new rooms. | Enforce capacity during load (keep newest, log skipped) and surface the count. |
| BUG-08 | P2 | `internal/app/service.go:414` (`Subscribe`) | Subscriber channel is added to the map before marshal; on marshal error the channel leaks. | Remove the channel from `subs` on any post-registration error. |
| BUG-09 | P2 | `internal/domain/deck.go` (`ValidateVote`) | Numeric deck accepts exponent/hex float forms via `ParseFloat` and non-canonical strings; inconsistent stats/display. | Canonicalize decimals, reject exponent/hex/leading `+`, cap precision and digits; fuzz test. |
| BUG-10 | P3 | `internal/adapters/httpapi/static.go` | `handleRoomPage` serves `room.html` for any ID with HTTP 200; invalid/expired rooms are only handled client-side. | Server-side ID validation + 404 status while still rendering the not-found page. |
| BUG-11 | P3 | `internal/adapters/httpapi/static.go` | Static assets are `no-cache` with no ETag/hash; no long-term caching. | Add content-hash filenames or ETag + `Cache-Control: public, max-age=31536000, immutable` for hashed assets. |
| BUG-12 | P3 | session model | Facilitator is identified only by cookie; clearing cookies orphans the room with no way to transfer host. | Ship facilitator transfer + recovery code (see Day 15). |
| BUG-13 | P3 | room model | No leave/kick; a full room (12) cannot free a seat. | Add leave/kick (Day 15). |
| BUG-14 | P3 | `middleware.go` (`sameOrigin`) | Requests with no `Origin` and no `Referer` are allowed; CSRF relies on browser behavior only. | Add double-submit CSRF token for state-changing calls; keep same-origin check. |
| BUG-15 | P3 | ops | No request logging, request IDs, metrics, or version endpoint. | Days 8–10. |
| BUG-16 | P3 | `boltstore` | bbolt file grows and is never compacted. | Add offline/online compaction command + docs (Day 13). |

---

## 3. Production readiness checklist

| Area | Today | Target |
| --- | --- | --- |
| Correct routing / health / 404 | No | `/healthz`, `/readyz`, `/version`, proper 404 |
| Real-time reliability | Best-effort, drops events | Sequence IDs, resume, slow-client handling |
| Graceful shutdown | Partial | Drain SSE, stop GC, close DB cleanly |
| Structured logging + request IDs | No | JSON logs, levels, access log |
| Metrics + dashboards | No | Prometheus `/metrics`, key SLOs |
| Configuration | 2 env vars | Full validated config + build info |
| Deployment | `go build` only | Docker, compose, systemd, proxy/TLS docs |
| Data safety | bbolt | Backup/restore, compaction, migration tests |
| Security | Good basics | CSRF, HSTS, per-room caps, `govulncheck`, signed releases |
| Testing | Unit only | Handler + SSE + e2e + race + fuzz + load |
| Accessibility | Unknown | axe audit, keyboard, contrast, focus management |
| Docs | Good README | Deploy guide, API/OpenAPI, runbook, SECURITY.md |

---

## 4. Principles and success metrics

**Engineering principles**
- Every bug fix ships with a regression test.
- One shippable change per day; keep `main` green.
- Small PRs (< 400 lines), conventional commits, CHANGELOG entry per release.
- No feature before the real-time core and shutdown path are trustworthy.

**Product metrics (track from Day 10)**
- Room creation success rate > 99.5%.
- SSE reconnect rate and dropped-event rate (target 0 dropped).
- p95 API latency < 100 ms on LAN; SSE event fan-out < 20 ms.
- Error rate (5xx) < 0.1%.
- Median time-to-first-vote < 60 s after room creation.
- Rooms with >= 2 voters that reach a reveal (activation).
- Weekly active rooms (self-hosted telemetry is opt-in; otherwise use logs).

---

## 5. Daily plan

Each day is ~4–6 focused hours and ends with a green `make verify` and a
commit. "DoD" = definition of done for that day.

### Week 1 — Stabilize the core (correctness, tests, CI)

**Day 1 — Baseline, tracker, and pending release fix**
- Commit the pending `release.yml` notes change.
- Add `make verify` (gofmt check, vet, `go test -race`, build) and wire it into CI.
- Create `ROADMAP.md` (this file) and a GitHub issue per bug above.
- Record baseline test count, coverage, binary size, and cold-start time.
- DoD: `make verify` green locally and in CI; issues created.

**Day 2 — Routing, health, and 404 (BUG-01, BUG-10)**
- Add `/healthz` (liveness), `/readyz` (DB + load state), `/robots.txt`.
- Validate room IDs on page/API routes; return 404 status for unknown rooms.
- Keep the client-side "Room not found" experience for valid-looking IDs.
- Tests: unknown path is 404, `/healthz` is 200 and not HTML, valid room page 200.
- DoD: health checks are meaningful; no catch-all 200s.

**Day 3 — Reliable SSE (BUG-02)**
- Replace drop-on-full with per-subscriber latest-state coalescing.
- Add monotonic event `id:`; support `Last-Event-ID` on reconnect.
- Disconnect clients that fall behind beyond a threshold (force resync).
- Test: slow consumer receives final state; reconnect resumes; no stale UI.
- DoD: no silent drops; documented resume behavior.

**Day 4 — Graceful shutdown (BUG-03)**
- Add `srv.BaseContext` and `RegisterOnShutdown` to cancel SSE contexts.
- Stop GC before closing the store; close DB only after handlers drain.
- Test: shutdown with open SSE returns promptly; no writes after close.
- DoD: clean shutdown under load, no `database not open` errors.

**Day 5 — Small correctness fixes (BUG-04, BUG-05, BUG-06, BUG-08)**
- Fix empty-name rename, guard zero-vote reveal, refresh activity, evict idle
  rooms with streams, remove leaked subscriber on error.
- Tests for each.
- DoD: four regression tests; no behavior regressions.

**Day 6 — HTTP adapter test suite**
- `httptest` coverage for create/join/vote/reveal/reset/topic/participant/rename.
- Assert status mapping, JSON content type, origin guard, rate limiting, body cap.
- DoD: `internal/adapters/httpapi` coverage >= 70%.

**Day 7 — Hardening gate and v1.1.0**
- Add fuzz tests for `SanitizeText` and `ValidateVote` (BUG-09 fix).
- Enable Dependabot; add coverage reporting; enforce `-race` in CI.
- Cut `v1.1.0` with CHANGELOG.
- DoD: CI matrix green; release published.

### Week 2 — Operate it like production

**Day 8 — Structured logging and request IDs**
- JSON logs with level, request ID, route, status, latency, remote IP.
- Panic-recovery middleware returning 500 and logging the stack.
- DoD: every request has a correlatable log line; panics are contained.

**Day 9 — Configuration and version**
- Introduce a config struct: `PP_ADDR`, `PP_DB_PATH`, `PP_BASE_URL`,
  `PP_LOG_LEVEL`, `PP_TRUST_PROXY`, `PP_MAX_ROOMS`, `PP_ROOM_TTL`,
  `PP_SECURE_COOKIES`, `PP_TLS_CERT`, `PP_TLS_KEY`.
- Validate at startup with clear errors; add `/version` (version, commit, build date via ldflags).
- DoD: bad config fails fast; `/version` reports build metadata.

**Day 10 — Metrics and SLOs**
- Add `/metrics` (Prometheus): rooms loaded, active SSE connections, votes,
  reveals, GC runs/evictions, 5xx count, request latency histogram.
- Guard optional `pprof` behind an env flag.
- DoD: dashboards possible; metrics documented in README.

**Day 11 — Security hardening**
- Secure cookies when TLS; HSTS when TLS; double-submit CSRF token (BUG-14).
- Per-room connection cap and per-IP SSE cap; tighten rate limits.
- Run `govulncheck`; add secret scanning; document threat model.
- DoD: security tests pass; threat model committed.

**Day 12 — Container and packaging**
- Multi-stage `Dockerfile` (distroless, non-root, healthcheck), `.dockerignore`,
  `docker-compose.yml` with a volume for `data/`.
- Makefile targets: `docker-build`, `docker-run`, `verify`.
- DoD: one-command run; SSE works through the container.

**Day 13 — Deployment docs, TLS, backups**
- Caddy and nginx samples (SSE buffering off, timeouts).
- systemd unit; runbook for logs/metrics/backups.
- `scripts/backup.sh`, `scripts/restore.sh`, bbolt compaction (BUG-16).
- DoD: a new operator can deploy and restore from docs alone.

**Day 14 — Load test and v1.2.0**
- k6 (or `hey`) scenarios: room creation, 12 voters, SSE fan-out, reconnect storm.
- Fix findings; document capacity limits; cut `v1.2.0`.
- DoD: measured capacity and a published hardening release.

### Week 3 — High-value team features

**Day 15 — Facilitator transfer, leave, kick (BUG-12, BUG-13)**
- Transfer host to another voter; leave room; facilitator kicks a participant.
- Reassign host on explicit transfer only; add a host recovery code.
- DoD: no orphaned rooms; tests for authorization.

**Day 16 — Room lifecycle controls**
- Lock room (no new joins), optional room passcode, delete room, extend TTL.
- DoD: facilitator can fully manage a room; tests.

**Day 17 — Topic queue / backlog**
- Add multiple topics; vote one at a time; mark done; reorder.
- Persist queue; broadcast changes.
- DoD: a session can run a full backlog without recreating topics.

**Day 18 — Round history and export**
- Persist completed rounds (topic, deck, votes, stats, timestamp).
- History panel + JSON/CSV export.
- DoD: results survive topic changes; export validates.

**Day 19 — Estimation insight**
- Voting timer; consensus indicator; standard deviation and confidence.
- Facilitator controls for timer.
- DoD: insights render correctly for numeric and non-numeric decks.

**Day 20 — Sharing and PWA**
- QR code, LAN URL picker (fixes first-IP sharing UX), invite text.
- Web manifest + icons; installable; offline shell.
- DoD: join flow works from a phone via QR.

**Day 21 — UX and accessibility pass; v1.3.0**
- Dark mode, reconnect banner, offline state, keyboard shortcuts, reduced motion.
- Dialog focus traps, labels, contrast, live-region announcements.
- DoD: axe reports no critical issues; cut `v1.3.0`.

### Week 4 — Launch readiness

**Day 22 — End-to-end tests**
- Playwright: create → join → vote → reveal → reset → topic → participant weight.
- Add e2e job to CI with a built binary.
- DoD: e2e green in CI; flake rate tracked.

**Day 23 — Accessibility audit**
- Full axe + manual screen-reader pass; fix findings; document a11y statement.
- DoD: no critical/serious issues; keyboard-only flow works.

**Day 24 — Performance and caching**
- Static asset hashing + immutable caching (BUG-11); frontend render budget.
- Verify SSE payload size and fan-out at 12 voters.
- DoD: Lighthouse performance >= 95 on LAN; no layout thrash on updates.

**Day 25 — Documentation**
- Rewrite README (quick start, deploy, config, API), add OpenAPI spec,
  `SECURITY.md`, `CODE_OF_CONDUCT.md`, troubleshooting and FAQ.
- DoD: docs reviewed; every env var and endpoint documented.

**Day 26 — Observability and failure drills**
- Dashboards + alerts: 5xx rate, SSE drops, GC failures, DB errors, disk.
- Chaos: `kill -9`, disk full, DB permission loss, clock skew.
- DoD: alerts fire; runbook steps verified.

**Day 27 — Security review**
- Threat model review, dependency audit, secret scan, release checksums
  (and optional cosign signing), penetration checklist.
- DoD: no open high/critical findings; signed artifacts.

**Day 28 — Release candidate v2.0.0-rc1**
- Full regression, migration test from a v1 database, rollback plan.
- Bug bash; freeze features.
- DoD: RC published; known-issues list.

**Days 29–30 — Buffer and launch**
- Day 29: fix RC findings, final load test, publish.
- Day 30: launch `v2.0.0`, monitor for 24h, retro, seed next-quarter backlog.
- DoD: stable release, post-launch metrics reviewed.

---

## 6. Backlog after the 30 days

- Optional accounts / SSO for teams that want persistent identity.
- Multi-room dashboard and room templates.
- Integrations: Jira/Linear/GitHub Issues import and estimate write-back.
- Multi-instance support (external store + pub/sub) if self-hosting scale demands it.
- Internationalization (i18n) and localized decks.
- Native mobile wrapper / richer PWA offline behavior.
- Advanced analytics: velocity trends, estimate accuracy vs actuals.

---

## 7. Definition of Done (every change)

- Code formatted, `go vet` clean, `go test -race ./...` green.
- Regression test for every bug fix; tests for every new use case.
- No new dependency without justification and license check.
- Security headers/CSP still valid; no inline script/style.
- CHANGELOG entry for user-visible changes.
- Docs updated (README/API/config) when behavior changes.
- Works on localhost and LAN; SSE verified through a proxy for deploy changes.

## 8. Release plan

| Version | Scope | Target |
| --- | --- | --- |
| v1.1.0 | Core bugs, routing/health, SSE reliability, shutdown, tests | Day 7 |
| v1.2.0 | Logging, config, metrics, security, Docker, backups, load test | Day 14 |
| v1.3.0 | Facilitator tools, lifecycle, topic queue, history/export, insight, PWA | Day 21 |
| v2.0.0 | E2E, a11y, performance, docs, observability, security review | Day 30 |

## 9. Risks and mitigations

- **Single-writer bbolt**: no horizontal scaling; document single-instance and
  add backup/restore. Revisit only if demand appears.
- **Anonymous cookie identity**: host loss is possible; mitigate with transfer +
  recovery code (Day 15).
- **SSE behind proxies**: buffering and timeouts break streams; ship tested
  Caddy/nginx configs and a deployment checklist.
- **Scope creep**: freeze features at Day 28; move extras to the post-launch backlog.
