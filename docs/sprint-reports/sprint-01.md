# Sprint 1 — Downloader core hardening and tests

**Status:** Issue #5 merged and verified; Issue #6 implementation and CI acceptance complete. [PR #10](https://github.com/amirali4602/ACDownloader/pull/10) is open and awaiting explicit merge approval.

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

### Validation evidence — latest PR head `b09bacd`

- [Test / quality gates — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50648668470)
- [Lint — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50648668469)
- The test workflow passed module tidy, dependency graph, license report, `go test -race`, `go vet` and `go build`.
- Coverage: `cmd` 25.7%, `internal/downloader` 85.4%, `internal/mp4box` 92.2%, `internal/version` 100.0%.
- Verified on Ubuntu 26.04 / Go 1.25.0 only; Windows/macOS remain unverified.

### Acceptance checklist

- [x] Deterministic local HTTP tests cover supported page discovery and failure behavior.
- [x] URL/session/cookie/signed-query redaction tests pass.
- [x] Output collision and archive traversal tests pass.
- [x] Current supported page patterns and limitations are documented.
- [x] Go test/race/vet/build and lint pass on the PR head.
- [ ] Issue #6 is closed only after the user-approved PR is merged.

## Next

Finish Issue #6 validation and focused PR. After its merge and user approval, proceed to Issue #7: acquisition boundaries, context cancellation, safe temporary-file transfer, error classification and preservation of existing outputs.
