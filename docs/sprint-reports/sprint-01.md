# Sprint 1 — Downloader core hardening and tests

**Status:** Issue #5 and Issue #6 complete and merged; Issue #7 is now in progress.

## Sprint baseline

- Sprint 0 completion PR #8 merged as `7994f237f1e735fb2eae1a722de496da3afc39ae`.
- Issue #5 PR #9 merged as `aa577351b4376d879b2aace2dff0a5dc6803d1be`.
- On PR #9 head `c68812e579668d09fd862ba6c435a7aac237bcbf`:
  - [Test / quality gates — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50647126227)
  - [Lint — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50647126233)
- Main branch at the start of Issue #6: `aa577351b4376d879b2aace2dff0a5dc6803d1be`.

## Issue #5 — Go module path migration

**Status:** Complete; [PR #9](https://github.com/amirali4602/ACDownloader/pull/9) merged.

- Migrated `go.mod` to `github.com/amirali4602/ACDownloader`.
- Updated self-imports, linker paths and Docker/GoReleaser build metadata.
- Preserved upstream MIT attribution and the inherited `adobeconnectdl` executable name.
- CI test/quality gates and lint both passed on the PR head.

## Issue #6 — Characterize existing downloader behavior

**Goal:** Lock down inherited behavior using deterministic local HTTP fixtures before larger acquisition refactors.

### Current implementation on `test/sprint-01-downloader-characterization`

- Added `internal/downloader/characterization_test.go` covering recording URL parsing, HTML/JavaScript/CAS media discovery, malformed pages, HTTP status classification, redirects, missing media, output-name sanitization, existing-output collisions, ZIP traversal rejection and URL credential redaction.
- Added URL redaction for session/cookie/token/signature/credential query parameters, URL userinfo and fragments; applied it to downloader and worker-pool URL log fields.
- Added `docs/SUPPORTED_RECORDINGS.md` describing observed page patterns, authentication behavior, supplementary assets and known limitations.
- Linked the supported-recording document from README and testing strategy.
- Existing fixtures remain anonymized and tests require no Adobe Connect credentials.

### Validation evidence — latest validated branch revision

- [Test / quality gates — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50649167251)
- [Lint — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50649167179)
- The test workflow passed module tidy, dependency graph, license report, `go test -race`, `go vet` and `go build`.
- Coverage: `cmd` 25.7%, `internal/downloader` 85.4%, `internal/mp4box` 92.2%, `internal/version` 100.0%.
- Verified on Ubuntu 26.04 / Go 1.25.0 only; Windows/macOS remain unverified.

### Acceptance checklist

- [x] Deterministic local HTTP tests cover supported page discovery and failure behavior.
- [x] URL/session/cookie/signed-query redaction tests pass.
- [x] Output collision and archive traversal tests pass.
- [x] Current supported page patterns and limitations are documented.
- [x] Go test/race/vet/build and lint pass on the PR head.
- [x] Issue #6 was closed after user-approved PR #10 merged.

## Issue #7 — Define acquisition interfaces and safe transfer lifecycle

**Status:** In progress on `feat/sprint-01-safe-acquisition-lifecycle`; [draft PR #11](https://github.com/amirali4602/ACDownloader/pull/11) opened for early validation.

Implemented so far:
- `downloadFile` stages response bytes in a unique temporary file in the destination directory.
- HTML/ZIP signature and minimum video-size checks run before promotion.
- The temporary file is flushed, synced and closed before rename into the destination.
- Temporary files are cleaned up on errors and cancellation.
- Existing destination files are preserved by default; explicit overwrite is carried through the top-level MP4/ZIP download paths and pool jobs.
- Network failures, incomplete bodies, HTTP 408, 429 and 5xx are marked transient; HTTP status and Retry-After are retained in a typed error.
- Added deterministic tests for successful promotion, existing-output preservation, truncated responses and context cancellation.

Early CI on draft PR #11, head `2f103af2ac612098d9e7c41477dfd14e7224cc03`:
- [Test / quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50670055406) — queued at last check.
- [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50670055444) — in progress at last check.

Remaining acceptance work:
- Check CI results and fix failures; verify Go formatting/build.
- Ensure all pool submission paths preserve the overwrite policy and handle stopped/cancelled queue submissions without blocked result channels.
- Add focused HTTP status classification tests, including Retry-After.
- Review atomic replacement behavior on Windows and failure cleanup.
- Inspect the complete PR diff and document API/behavior changes.
- Run full race/vet/build/lint gates and update this report/handoff with exact final evidence.

Issue #6 PR #10 was merged with explicit user approval as `3be3c45c1684ecfec41ade57ba86e4e55b1fe7d0`; Issue #6 is closed.
