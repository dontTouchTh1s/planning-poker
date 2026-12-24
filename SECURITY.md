# Security policy and threat model

## Reporting a vulnerability

Please report suspected vulnerabilities privately to the maintainers rather
than opening a public issue. Use GitHub's private vulnerability reporting:
<https://github.com/dontTouchTh1s/planning-poker/security/advisories/new>.
Include steps to reproduce, affected versions, and the impact you observed.
We aim to acknowledge reports within 72 hours and to ship a fix or mitigation
as soon as practical.

## Scope and assets

Planning Poker is a self-hosted, unauthenticated team estimation tool. The
primary assets are:

- **Room state and votes** — in memory and in the local bbolt file.
- **Sessions** — random 256-bit bearer tokens stored in an `HttpOnly` cookie,
  identifying a participant across requests.
- **Host integrity** — the server process and its data directory.

The application has no accounts, passwords, email, or third-party integrations.
Anyone with a room link can join by default (subject to per-room capacity,
optional lock, and optional passcode set by the facilitator).

## Threat model

| Threat | Mitigation |
| --- | --- |
| **Session hijacking over the network** | Cookies are `HttpOnly`, `SameSite=Lax`, and `Secure` on TLS or when `PP_SECURE_COOKIES=true`. Deploy behind TLS in production. Tokens are 256-bit random values; server state is keyed by a SHA-256 hash of the token. |
| **Cross-site request forgery (CSRF)** | State-changing `/api/*` requests require a same-origin `Origin`/`Referer` (when sent) and a double-submit token: the `pp_csrf` cookie must match the `X-CSRF-Token` header in constant time. Cookies are also `SameSite=Lax`. |
| **Cross-site scripting (XSS)** | The UI builds DOM nodes with `textContent` and never injects user text via `innerHTML`. Strict CSP (`script-src 'self'`, `object-src 'none'`, `frame-ancestors 'none'`) blocks inline and third-party scripts. All user-supplied names and topics are length-limited and sanitized. |
| **Clickjacking** | `X-Frame-Options: DENY` and CSP `frame-ancestors 'none'`. |
| **Cross-origin data access** | `Cross-Origin-Opener-Policy`/`Cross-Origin-Resource-Policy: same-origin`, plus same-origin checks on mutations. CORS is not enabled. |
| **Denial of service — resource exhaustion** | Request bodies capped at 64 KiB; per-IP API rate limit (burst 30, sustained 10 req/s); per-IP SSE stream cap (`PP_MAX_SSE_PER_IP`, default 16); per-room subscriber cap (`PP_MAX_SUBSCRIBERS`, default 64); room cap (`PP_MAX_ROOMS`, default 10000); idle room GC (`PP_ROOM_TTL`, default 12h); bounded room/participant/topic lengths. |
| **Denial of service — slow clients** | `ReadHeaderTimeout` 10s, `ReadTimeout` 20s, `IdleTimeout` 120s, `MaxHeaderBytes` 64 KiB; SSE pings every 20s and subscriber removal on disconnect or GC. |
| **Spoofing client IP to bypass limits** | `X-Forwarded-For`/`X-Real-IP` are honored only when `PP_TRUST_PROXY=true`. Enable it only behind a proxy that overwrites those headers. |
| **Path traversal / file access** | Static assets are served from an embedded `fs.FS`; room IDs are validated against a strict pattern; no user-controlled filesystem paths are used except the configured database path. |
| **Malformed input / parser bugs** | JSON decoding is strict (unknown fields and trailing data rejected, 64 KiB cap). Vote values are strictly validated per deck (no exponents, hex, NaN, or extra precision). All vote/name/topic/passcode inputs are length- and range-checked. |
| **Unauthorized room access** | Facilitators can lock joins and set an optional room passcode (4–32 characters). Passcodes and recovery codes are stored as domain-separated SHA-256 hashes and compared in constant time. Recovery codes are shown once after creation. |
| **Database tampering or corruption** | The database is a local file; access is governed by filesystem permissions. Unreadable room records and malformed lifecycle fields are sanitized or skipped and logged rather than crashing startup; writes are per-room transactions. Backups are taken read-only. |
| **Information leakage in logs** | Requests log method, path, status, duration, remote IP, and request ID. Session/CSRF tokens, passcodes, recovery codes, vote values, and participant names are never logged. Panic logs include stack traces — restrict log access. |
| **Supply chain** | Minimal dependencies (`bbolt` and `go-qrcode`). CI runs `go vet`, race tests, `govulncheck`, and secret scanning; Dependabot watches Go modules and GitHub Actions. Releases are built from tagged source with `-trimpath` and pinned Go toolchain. |

## Out of scope / accepted risks

- **Anyone with a room link can join unless the facilitator locks or
  passcode-protects it.** Passcodes are a lightweight room gate, not an account
  system; rooms remain visible to link holders who have the passcode, and the
  recovery code is a bearer secret stored in the creator's browser.
- **No user authentication.** Participants are anonymous by design; clearing
  cookies loses facilitator status unless the facilitator recovery code is used
  to reclaim it (or another voter is promoted).
- **Self-hosted deployment security.** TLS termination, OS patching, firewall
  rules, database file permissions, and network exposure are the operator's
  responsibility. See [DEPLOYMENT.md](DEPLOYMENT.md).
- **Metrics and pprof are unauthenticated.** `/metrics` is safe to expose only
  to a trusted scraper; `/debug/pprof/` must stay disabled or proxy-restricted
  in production.
- **Rate limits are per-process and in-memory.** They protect a single instance,
  not a multi-instance deployment; run one instance per database file.

## Hardening checklist

- Serve over HTTPS (reverse proxy or `PP_TLS_CERT`/`PP_TLS_KEY`).
- Set `PP_TRUST_PROXY=true` only behind a trusted proxy.
- Run as an unprivileged user; keep the data directory writable only by it.
- Keep `PP_ENABLE_PPROF=false` on public listeners.
- Scrape `/metrics` from a private network.
- Run `govulncheck ./...` before deploying a new release.
- Back up regularly and verify restores (`scripts/backup.sh`,
  `scripts/restore.sh`).
