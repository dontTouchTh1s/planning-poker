# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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

[1.0.0]: https://github.com/dontTouchTh1s/planning-poker/releases/tag/v1.0.0
