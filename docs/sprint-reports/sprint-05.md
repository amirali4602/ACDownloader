# Sprint 5 — Persistent job management

**Status:** Issue #20 merged in PR #21; Issue #22 is in progress in PR #23 (ready for review).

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
- Issue #20 merged at `e9259de10dd012790656ebedaedd21ed0e7fa47f`.
- Complete Issue #22 in PR #23 and verify final CI against its exact head SHA before requesting review.

## Safety constraints

No media reconstruction, FLV/F4V ordering, clock mapping or synchronization inference is introduced. Do not retry permanent/authentication/validation failures. Do not persist raw credentials, cookies, session tokens or signed query strings.

Byte-range resume is tracked separately in [Issue #22](https://github.com/amirali4602/ACDownloader/issues/22), with strict ETag/Last-Modified and Content-Range preconditions.


## Issue #22 — validator-safe HTTP byte-range resume

PR #23 implements a separate downloader transfer-resume path. It requires explicit Accept-Ranges support and a strong ETag or valid Last-Modified validator, persists only a credential-free URL fingerprint plus validator and total size, sends Range/If-Range on continuation, and validates Content-Range offset/total, validator and body length before appending. 200, 416, changed validators and malformed/inconsistent range responses restart from zero. Successful outputs are validated and atomically promoted; partial data is synced before retention.

Validation is being run through GitHub Actions on the PR head. Do not mark this issue complete until Linux race tests, Windows runtime tests, Windows cross-compilation, vet/build and lint all pass on the final exact SHA.


## Final CI evidence for Issue #22

Validated PR head: `1fd5fc7c372285286fd74ec4792c51ba35f4cc62`.

- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51027887388): Linux race tests, Windows runtime tests, Windows cross-compilation, dependency/license checks, `go vet` and all-package build.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51027887335).
- PR #23 is ready for review. Do not merge until the user explicitly approves.

## Final merged status — 2026-12-22

Sprint 5 is complete. Issue #22 / PR #23 merged into main as `890a3c1ef1cf73cab89ac028ecbbc413dec20214`.

- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397963) on the exact merge SHA, including Linux/race tests and the Windows downloader/media/jobs runtime job.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397899) on the exact merge SHA.
- The next sprint is Sprint 6, beginning with [Issue #24](https://github.com/amirali4602/ACDownloader/issues/24), tracked in [draft PR #25](https://github.com/amirali4602/ACDownloader/pull/25).
