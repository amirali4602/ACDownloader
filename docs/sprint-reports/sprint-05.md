# Sprint 5 — Persistent job management

**Status:** In progress — Issue #20 / draft PR #21.

## Objective

Add persistent batch/job orchestration with independent acquisition and processing stages, bounded transient retries, cancellation, restart continuation and complete per-job results. Keep this layer independent of CLI/GUI and preserve raw recording assets after processing failures.

## Current implementation

- Added `internal/jobs/model.go`: versioned job record, random stable ID, sanitized recording URL, stage state, transition validation and independent attempt counters.
- Added `internal/jobs/store.go` and platform-specific replacement files: atomic JSON persistence, restrictive file mode, schema validation, safe IDs, corrupt-record rejection and non-regular-file rejection.
- Added `internal/jobs/retry.go`: bounded exponential backoff, injectable jitter, Retry-After seconds/date parsing, and transient classification for downloader transient errors and FFmpeg timeouts.
- Added `internal/jobs/coordinator.go`: bounded worker queue, duplicate/queue-full rejection, per-job cancellation, graceful draining, separate acquisition and processing execution, continuation of remaining batch items, processing-only retries and persisted job resume.
- Added unit tests for stage transitions, URL secret removal, store round-trip/corruption/schema rejection, retry policy, Retry-After parsing, processing retry without reacquisition, batch continuation, queue limits, cancellation and restart resume.

## Validation

Validated implementation head: `efba86d108415fdec71b59085c42979e29685fe0`. [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51022855594), including unit/race tests, dependency/license checks, Windows cross-compilation, `go vet` and all-package build. [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51022855676). The Windows runtime job passed with downloader, media and jobs tests.

## Remaining acceptance work

- Final CI passed on implementation head `efba86d108415fdec71b59085c42979e29685fe0`.
- Remaining work is review and explicit user approval to merge PR #21; then verify post-merge CI and proceed to [Issue #22](https://github.com/amirali4602/ACDownloader/issues/22) for validator-safe byte-range resume.
- Keep Issue #20 open until PR #21 is merged.

## Safety constraints

No media reconstruction, FLV/F4V ordering, clock mapping or synchronization inference is introduced. Do not retry permanent/authentication/validation failures. Do not persist raw credentials, cookies, session tokens or signed query strings.

Byte-range resume is tracked separately in [Issue #22](https://github.com/amirali4602/ACDownloader/issues/22), with strict ETag/Last-Modified and Content-Range preconditions.
