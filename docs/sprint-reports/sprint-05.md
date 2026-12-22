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

The first Go quality-gate runs passed on intermediate revisions. Lint runs exposed formatting and static-analysis issues; fixes were pushed. The current PR head is `26e11c36a0fab663ef973450b6bbb93b80b839ae`; its GitHub Actions runs are in progress and must be refreshed before recording final results. No current-head pass is claimed here.

## Remaining acceptance work

- Verify final Go quality-gate and lint runs on the latest PR head; fix any failures.
- Expand tests for interrupted acquisition recovery, store write failure/preservation, cancellation while queued, and graceful concurrent shutdown.
- Review job-state invariants and ensure the coordinator cannot overwrite an actively running persisted job during resume.
- Ensure no secret-bearing URL or error text can enter persisted records.
- Keep byte-range resume out of this issue; implement separately only with validators and Content-Range correctness.
- Finalize docs and PR summary; close Issue #20 only after final CI passes and explicit user review/merge.

## Safety constraints

No media reconstruction, FLV/F4V ordering, clock mapping or synchronization inference is introduced. Do not retry permanent/authentication/validation failures. Do not persist raw credentials, cookies, session tokens or signed query strings.

Byte-range resume is tracked separately in [Issue #22](https://github.com/amirali4602/ACDownloader/issues/22), with strict ETag/Last-Modified and Content-Range preconditions.
