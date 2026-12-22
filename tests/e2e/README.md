# End-to-end tests

Browser tests for Planning Poker, written with
[Playwright](https://playwright.dev/) and Chromium. The suite exercises the
real Go server and embedded frontend over HTTP and SSE.

## Requirements

- Go 1.26+ (to build the server)
- Node.js 20+

## Running

```bash
npm install
npx playwright install chromium
npm run test:e2e
```

Or simply:

```bash
make e2e
```

Useful variants:

```bash
npm run test:e2e:headed   # watch the browser
npm run test:e2e:ui       # Playwright UI mode
npx playwright test -g "passcode"   # run a single test by title
npx playwright test --debug         # step through with the inspector
```

## How it runs

`playwright.config.js` starts `tests/e2e/start-server.sh` as its `webServer`
and waits for `GET /healthz` on `http://127.0.0.1:18080`.

`start-server.sh`:

1. removes the `.e2e/` directory (git-ignored),
2. builds the app into `.e2e/planning-poker`,
3. runs it with `PP_ADDR=127.0.0.1:18080`, `PP_DB_PATH=.e2e/planning-poker.db`,
   and `PP_LOG_LEVEL=warn`.

The suite is serial (`workers: 1`) and each test creates its own room and
browser contexts, so tests never touch the local `data/` database or a server
running on port 8080/8090. Override the port with `PP_E2E_PORT=18081`.

If a server is already listening on the test port, Playwright reuses it locally
(`reuseExistingServer: !CI`); in CI it always starts a fresh one.

## Coverage

`planning-poker.spec.js` covers the main user flows:

- Landing page: create a room with name, room name, topic, and deck; creator
  lands as facilitator; recovery code is saved in `localStorage`; theme toggle
  switches `data-theme` between `light` and `dark`; missing name shows a
  validation error.
- Joining: join from the landing room-code field; second browser context joins
  with a display name.
- Voting: two voters vote, the facilitator reveals, average and distribution
  appear for both clients, reset clears the results.
- Topics: queue a topic, start it, previous revealed round appears in history;
  JSON/CSV export links and the JSON endpoint work.
- Weights: facilitator opens a participant dialog, sets a 2× weight, and the
  revealed result becomes a weighted average (`3.67` for 5/3 with 3×2).
- Roles: watcher joins, sees the watcher panel, has no voting deck, and still
  sees revealed results.
- Lifecycle: passcode join failure and success; locked room blocks joins until
  unlocked; invite dialog shows link and QR; delete room returns to the landing
  page and the old URL renders the not-found page; facilitator transfer and
  reclaim with the recovery code.

## Debugging

- Traces are recorded on the first retry, videos and screenshots on failure.
  The HTML report is written to `playwright-report/`; open it with
  `npx playwright show-report`.
- Run headed or with `--debug` to watch a failing flow.
- Server output is available in the Playwright output; for more detail run
  `PP_LOG_LEVEL=debug ./tests/e2e/start-server.sh` manually.

## CI

`.github/workflows/ci.yml` has an `e2e` job that sets up Go and Node 22,
installs Chromium (`npx playwright install --with-deps chromium`), runs
`npm run test:e2e`, and uploads `playwright-report/` and `test-results/` as an
artifact. The Go `test` and `security` jobs are unchanged.

> Node.js is not installed in every development environment. If `node` is
> unavailable locally, the suite still runs in CI; validate changes with a
> static review of the selectors and flows.
