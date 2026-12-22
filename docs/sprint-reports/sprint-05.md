# Sprint 5 — Persistent job management and validator-safe resume

**Status: Complete.** Issues #20 and #22 are merged; PRs #21 and #23 are merged.

## Objective

Add persistent job orchestration with independent acquisition/processing stages, bounded transient retries, cancellation, restart continuation, and safe validator-gated HTTP byte-range resume.

## Delivered

- Versioned job records with stable IDs, sanitized recording URLs, separate acquisition and processing states, independent attempt counters and validated transitions.
- Atomic JSON persistence with restrictive permissions, schema validation, corrupt-record rejection and platform-specific replacement.
- Bounded exponential retry with jitter, Retry-After parsing and transient-only classification.
- Cancellable bounded worker coordination, per-job results, batch continuation, processing-only retry and restart continuation.
- HTTP byte-range resume only when the server explicitly advertises `Accept-Ranges: bytes` and supplies a strong ETag or valid Last-Modified validator.
- Continuations use Range and If-Range. Content-Range start/total, validator and body length are checked before appending.
- Ignored ranges (200), 416, changed validators and malformed/incompatible 206 responses trigger a safe full restart.
- Partial metadata stores a credential-free resource fingerprint, validator and total size; it does not persist raw URLs, credentials, cookies or signed query values.
- Durable partial staging, output validation and atomic promotion; existing destinations are protected unless overwrite is explicit.

## Validation

Merged main SHA: `890a3c1ef1cf73cab89ac028ecbbc413dec20214`.

- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397963) on the exact merge SHA. This includes Linux Go tests/race checks, dependency/license validation, Windows cross-compilation, vet/build and the Windows runtime job for downloader, media and jobs.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397899) on the exact merge SHA.
- PR #23: https://github.com/amirali4602/ACDownloader/pull/23.
- Issue #20 / PR #21 merge baseline: `e9259de10dd012790656ebedaedd21ed0e7fa47f`.

## Safety constraints retained

No media reconstruction, FLV/F4V ordering, clock mapping or synchronization inference. Permanent/authentication/validation failures are not retried. Raw credentials, cookies, session tokens and signed query strings are not persisted. No auth/access-control/DRM bypass.

## Next sprint

Sprint 6 begins with [Issue #24](https://github.com/amirali4602/ACDownloader/issues/24): extract the existing download workflow into reusable `internal/app` services and make Cobra a thin adapter. See [docs/CHATGPT_HANDOFF.md](../CHATGPT_HANDOFF.md) for the continuation prompt.
