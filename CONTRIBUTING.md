# Contributing

Thanks for considering a contribution to Planning Poker.

## Getting started

1. Fork the repository and clone your fork.
2. Make sure Go 1.26+ is installed. Node.js 20+ is only needed for the Playwright end-to-end tests.
3. Run the test suite before making changes:

   ```bash
   go test ./...
   ```

4. Start the app locally with `go run .`.

## Making changes

- Keep the hexagonal architecture intact: business rules belong in `internal/domain`, use cases in `internal/app`, external concerns in `internal/adapters`, and cross-layer contracts in `internal/ports`.
- Keep the domain layer free of I/O, locks, and framework types.
- Add or update tests in the package you change (`internal/app/service_test.go`, `internal/domain/view_test.go`, `internal/adapters/boltstore/store_test.go`).
- Follow standard Go formatting (`gofmt`) and keep frontend code dependency-free (vanilla HTML/CSS/JS).
- Do not commit the local database (`data/`), build artifacts, or `.DS_Store` files.

## End-to-end tests

The browser suite lives in `tests/e2e/` and uses Playwright with Chromium. It
covers room creation, joining, voting, revealing, reset, the topic queue and
history export, weights, watcher roles, passcodes, locks, invites, deletion,
and facilitator transfer/reclaim.

```bash
npm install
npx playwright install chromium
npm run test:e2e
```

`make e2e` runs the same steps. The Playwright config starts a dedicated server
on `127.0.0.1:18080` with a throwaway database in `.e2e/` (git-ignored), so tests
never touch `data/` or a running local server. See
[tests/e2e/README.md](tests/e2e/README.md) for the coverage list and debugging
tips.

## Before opening a pull request

- Run `gofmt -l .` and `go vet ./...`.
- Run `go test ./...` (or `make test`) and make sure everything passes.
- Run `npm run test:e2e` when Node.js is available; CI runs the same suite.
- Describe what changed and why in the pull request description.
- Reference any related issues.

## Releases

- Releases follow Semantic Versioning (`vMAJOR.MINOR.PATCH`) and are documented in `CHANGELOG.md`.
- Maintainers publish a release by pushing an annotated version tag, for example `git tag -a v1.1.0 -m "v1.1.0"` and `git push origin v1.1.0`.
- The GitHub Actions release workflow runs the tests, builds cross-platform archives, and creates the GitHub release.

## Reporting issues

When reporting a bug, include:

- Steps to reproduce
- Expected vs. actual behavior
- Browser and operating system
- Server logs or relevant output, if available

## Code of conduct

Be respectful and constructive. Harassment or abusive behavior will not be tolerated.
