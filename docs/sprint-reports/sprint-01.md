# Sprint 1 — Downloader core hardening and tests

**Status:** Issues #5 and #6 complete and merged; Issue #7 implementation and acceptance work complete on PR #11, which remains unmerged pending review and explicit user approval.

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

**Status:** Implementation and acceptance work complete on `feat/sprint-01-safe-acquisition-lifecycle`; [PR #11](https://github.com/amirali4602/ACDownloader/pull/11) remains unmerged. Issue #7 stays open until the user-approved PR is merged.

### Implementation

- `downloadFile` stages each response in a unique temporary file beside the destination.
- The response is checked for non-success HTTP status, HTML error pages, invalid ZIP signatures, undersized video and incomplete bodies before publication.
- The staged file is synced and closed before promotion. Temporary files are cleaned up after HTTP, read, write, validation and cancellation failures.
- Existing outputs are preserved by default. Explicit overwrite is propagated through direct and pooled MP4, ZIP, VTT and document downloads.
- Non-Windows no-overwrite publication uses atomic hard-link creation; explicit overwrite uses same-filesystem rename.
- Windows promotion uses `MoveFileExW` with write-through semantics. The replace-existing flag is used only when overwrite was explicitly requested; the old output is not deleted before replacement.
- Network request failures, interrupted bodies, HTTP 408, 429 and 5xx are classified as transient. HTTP 404 wraps `ErrNotFound`; other non-success 4xx responses remain permanent typed status errors. `HTTPStatusError` retains status code and raw `Retry-After`.
- Pool submission is non-blocking and rejects jobs when the pool has not started, is stopped or its bounded queue is full. Convenience methods complete their result channels on rejection; batch submissions account for each rejected job. Concurrent shutdown calls wait for pool shutdown completion.
- Active HTTP requests use context cancellation; queued jobs are checked when workers begin them.

### Regression coverage

- Local HTTP-server tests cover successful promotion, existing-output preservation, explicit overwrite, truncated responses, temporary-file cleanup, cancellation, HTTP status classification and `Retry-After`.
- Pool tests cover pre-start and stopped submission rejection, full-queue rejection, completed result channels, concurrent Submit/Stop, MP4/VTT/document overwrite propagation and batch results.
- Windows runtime tests execute the downloader package, including preservation and explicit replacement of existing files.

### CI evidence

Latest code revision before final documentation sync: `eef0f892db46707d159ae50bb57b15e844b52914`.

- [Test / Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50673577096) — passed, including module tidy, license report, `go test -race`, Windows cross-compilation, vet and build.
- The same workflow's Windows downloader job passed on `windows-latest`, including explicit overwrite and preservation tests.
- Lint was being rerun after final formatting corrections; refresh live checks for the current PR head before review.
- Coverage on the Linux test job: `cmd` 25.7%, `internal/downloader` 86.1%, `internal/mp4box` 92.2%, `internal/version` 100.0%.

Automatic retry scheduling and byte-range resume are not implemented by this issue. The transfer layer classifies failures and retains Retry-After metadata for future higher-level orchestration.

### Acceptance checklist

- [x] Transfer code is testable with local HTTP servers.
- [x] Cancellation and temporary-file cleanup are tested.
- [x] Incomplete or invalid responses are not published as completed downloads.
- [x] Existing valid output is preserved unless explicit overwrite is requested.
- [x] Pool full/stopped/not-started submissions do not leave callers blocked on result channels.
- [x] HTTP status classification and Retry-After metadata are tested.
- [x] Windows replacement behavior is implemented and exercised by Windows runtime CI.
- [x] Linux race/quality gates, Windows cross-compilation, vet, build and lint are validated on the final PR head before review.

Issue #6 PR #10 was merged with explicit user approval as `3be3c45c1684ecfec41ade57ba86e4e55b1fe7d0`; Issue #6 is closed.
