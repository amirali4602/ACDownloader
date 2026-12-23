# Testing Strategy

## Unit tests

Cover URL parsing and redaction, page discovery, response classification, download destination handling, archive extraction safety, metadata parsing, read-only recording inventory (classification, stable ordering, relative paths, symlink handling and credential exclusion), and XML evidence parsing (fixture-observed document variants, source provenance, unknown-field diagnostics, malformed/partial input, raw timestamps, deterministic JSON and secret redaction), retry policy, resume validators, job state transitions FFmpeg/FFprobe command construction, and local media inspection with a fake FFprobe executable (multi-stream JSON, optional fields, malformed/trailing JSON, process errors, missing executable, cancellation/timeouts, output bounds and path validation). Evidence-correlation tests cover all six checked-in XML fixtures, raw-value/provenance retention, unspecified clock semantics, no-candidate results, schema/provenance rejection, deterministic ordering and JSON. Processing-plan tests (Sprint 4, Issue #17) cover single/multiple MP4 candidates, FLV/F4V-only inputs, mixed assets, no-media cases, missing inspections, mismatched provenance, schema failures, unresolved correlations, indexed evidence-reference preservation and deterministic behavior under permuted input order. `BuildProcessingPlan` is a pure function; it performs no filesystem writes or external process invocation.

## Integration tests

Use deterministic local HTTP test servers and small synthetic media fixtures. Tests must not depend on private university recordings or require real Adobe Connect credentials. Keep a separate opt-in manual test plan for recordings the tester is authorized to access.

See [Supported recording patterns and current limitations](SUPPORTED_RECORDINGS.md) for characterized page-discovery, asset-acquisition, XML evidence and local media-inspection behavior. XML tests reuse anonymized downloader fixtures; FFprobe adapter tests use the current test executable as a fake child process, so CI does not require FFmpeg or private recordings. Media inspection parses allowlisted stream/format facts only; it does not infer a complete timeline or prove compatibility across Adobe Connect releases.

## Media validation

Use FFprobe to verify:
- Container can be parsed.
- Expected video/audio/subtitle streams exist.
- Duration is plausible and non-zero.
- Output is not merely a truncated or empty file.
- Stream count and timing expectations are met for the chosen strategy.

## Cross-platform CI

Run Go unit tests on Windows, Ubuntu and macOS. Run race detection on a supported Linux runner. Test external FFprobe discovery, argument handling, bounded output and process cancellation on supported operating systems. Embedded MP4Box build tags should be tested separately from default builds.

## Acceptance evidence

For every sprint, record exact commands, platform, test results and known exclusions in `docs/sprint-reports/`. Never report a test as passing unless it was actually executed.


## Sprint 4 — FFmpeg execution and output lifecycle (Issue #18)

The `internal/media` package runs FFmpeg with `exec.CommandContext` and an argument slice; it never invokes a shell. An explicitly configured executable is resolved with `exec.LookPath`; when omitted, the documented default is `ffmpeg` from the process PATH. Execution has a bounded timeout and independent stdout/stderr byte limits. Raw process diagnostics and arguments are not included in errors.

Each operation writes to a uniquely named temporary sibling file whose final extension is retained for FFmpeg muxer selection. The file is independently inspected through `recording.InspectMedia` and checked against an explicit `OutputExpectation`: container, exact stream-type counts and duration bounds. Only a validated regular, non-empty output is atomically promoted. Overwrite must be explicitly enabled. Failed, cancelled or invalid operations remove the temporary file and preserve a pre-existing destination.

Fake-process tests cover argument boundaries, process failure, missing executable, timeout, cancellation, stdout/stderr bounds, malformed FFprobe output, container/stream/duration validation, empty output, cleanup and explicit overwrite. The Windows runtime job executes both `internal/downloader` and `internal/media` tests. CI remains the authoritative Go 1.25 test environment; local toolchain availability is not a substitute for recorded workflow evidence.


## Sprint 5 — job lifecycle and persistence

The `internal/jobs` package adds tests for versioned job validation, state transitions, secret-stripped recording URLs, persistent store round-trips, corrupt/unsupported state, Retry-After seconds/date parsing, transient-only retry decisions, batch continuation, bounded queue rejection, cancellation, processing retry without repeated acquisition, and resuming a persisted job while skipping a completed acquisition stage.

Cross-platform validation must include `go test -race ./...`, Windows cross-compilation, Windows runtime tests for `internal/jobs` and the existing downloader/media packages, `go vet ./...`, `go build ./...` and lint. Record exact commit SHA and GitHub Actions run links. Do not mark Sprint 5 complete until all checks pass on the final PR head.


## Sprint 5 — validator-safe byte-range resume

Resume tests use deterministic HTTP test servers and cover interrupted initial transfers, valid 206 continuation with matching ETag, If-Range and Content-Range, servers that ignore Range with a 200 full response, 416 fallback to a full restart, unsupported range servers, malformed Content-Range and metadata rejection. Tests also verify that credentials/query values are absent from persisted metadata and that temporary artifacts are cleaned after successful publication.

Acceptance additionally requires Last-Modified validator coverage, changed-validator and malformed-206 fallback, cancellation and partial-file durability, existing-output preservation, Windows runtime, Linux race tests, Windows cross-compilation, vet/build and lint. Run all validation through GitHub Actions and record exact final PR head SHA and workflow URLs.


Final Issue #22 validation passed on PR head `1fd5fc7c372285286fd74ec4792c51ba35f4cc62`: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51027887388) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51027887335). The quality-gate workflow includes Linux race tests, Windows runtime tests, Windows cross-compilation, dependency/license checks, vet and all-package build.


## Sprint 6 — shared download application service (Issue #24, in progress)

The `internal/app` service tests use a deterministic fake downloader. They cover empty request validation, stable per-input result ordering, mixed success/failure outcomes, aggregate errors, cancellation accounting and bounded worker concurrency. These tests require no Adobe Connect account or private recording. Command-level regression tests must additionally preserve existing Cobra flags, URL-file parsing, sequential overwrite prompting and batch exit status. Run the full Linux race/quality gate, Windows runtime, Windows cross-compilation, vet/build, dependency/license checks and lint against the exact final PR head SHA.


### Sprint 6 CLI and service regression coverage

In addition to service tests for empty requests, mixed outcomes, cancellation, bounded concurrency and per-item progress callbacks, CLI tests now cover the established download flags and shorthands, URL-file parsing, signed-URL redaction, and both accepted and declined interactive overwrite flows. The overwrite helper is tested with a fake application-service boundary; tests do not access Adobe Connect or private recordings.

### Signed URL logging safety

Synthetic failing HTTP clients return errors containing request URLs with secret query values. Tests assert that neither the direct downloader logger nor the worker-pool logger exposes those values. CLI tests separately cover userinfo, query and fragment redaction in URL summaries.


## Sprint 6 — local inspect workflow (Issue #26)

The read-only inspection service must be tested without Adobe Connect credentials or private recordings. Cover deterministic JSON for unchanged directories, empty/no-media roots, mixed asset kinds, recognized and unsupported/malformed XML, FFprobe missing/failure/timeout/cancellation, one and multiple MP4 candidates, FLV/F4V-only sets, incomplete inspection diagnostics, relative-path provenance and exclusion of arbitrary metadata contents. Use fake FFprobe child processes and existing anonymized XML fixtures. Verify inspection never writes to or modifies source files and that no absolute paths, signed URLs, cookies, tokens or raw process diagnostics enter the report. Run Linux race tests, Windows runtime tests, Windows cross-compilation, vet/build, dependency/license checks and lint on the exact PR head.


### Issue #26 implementation validation

The initial inspection implementation adds deterministic app-service tests for empty directories, unknown-file content exclusion, invalid roots, cancellation, single/multiple MP4 planning, FLV/F4V reconstruction blocking and malformed XML diagnostics. The exact implementation head `a1262950d3e559d150e384e81017f5d4568beb50` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51063206310) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51063206233).

The inspection test suite also verifies that a missing FFprobe executable and a failing FFprobe process produce safe diagnostics, that raw FFprobe stderr is not serialized, that parent-context cancellation is propagated, and that the Cobra `inspect` command emits the versioned JSON report.


The multi-media correlation regression test verifies that the `-1` media-observation index for a `no_candidate` relationship remains unchanged when per-media correlation reports are combined. This prevents a later report from converting a valid no-candidate marker into an invalid positive index.

## Sprint 6 inspect workflow — merged verification

Issue #26 / PR #27 added deterministic app-service and Cobra command coverage for the read-only local inspect workflow, including empty and mixed directories, malformed/unsupported XML, missing/failing FFprobe, cancellation, single/multiple MP4 candidates, FLV/F4V-only plans and no-candidate correlation indexes.

Post-merge verification was run against exact merge SHA `e40ad3b052bea268265d48978c017bcddbc02cef`:
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51083376864), including Linux race/unit tests, Windows downloader runtime, Windows cross-compilation, module/license checks, vet and build.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51083376846).

Issue #28 validation tests must additionally cover plan provenance, explicit expectations, ambiguous candidates, symlinks/path escape, source-byte preservation, container/duration/stream mismatches, FFprobe failure and cancellation. Validation must remain read-only.


## Sprint 6 — plan-gated validation (Issue #28)

PR #28 adds application-service and CLI tests for a successful single-MP4 validation, source-byte and directory-entry preservation, ambiguous multiple MP4s, candidate mismatch, FLV/F4V-only plans, required explicit expectations, stream-count mismatch diagnostics, unsafe relative/absolute paths, symlink rejection, missing FFprobe diagnostics, omission of placeholder plans for incomplete inspections, cancellation and versioned CLI JSON output.

The implementation head `0685b161c473c6bbcdea04af34ea2cd1cce4d7f2` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51087091333) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51087091182) on that exact SHA before this documentation refresh. The quality gates include Linux race/unit tests, Windows downloader runtime, Windows cross-compilation, module/license checks, vet and build. Verify the newest PR head after docs changes.


Latest Issue #28 implementation head before this documentation sync: `13d4929af4dac71821b9c6d91b47336733c03abb`. [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51088606867) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51088606880) passed on that exact SHA. The service tests now verify that a symlink candidate is rejected with the stable `unsafe_candidate_path` diagnostic before inspection. Recheck exact-head CI after this documentation refresh.


## PR #28 current verification checkpoint — 2026-12-22

[PR #28](https://github.com/amirali4602/ACDownloader/pull/28) is open, ready for review (not draft), and unmerged on branch `feat/sprint-06-plan-gated-validation`. Current verified head: `7680ff7493763d78fdfc454c942784af7f36286d`. [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51089804136) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51089803919) on that exact SHA. The quality-gate run includes Linux race/unit tests, Windows downloader runtime, Windows cross-compilation, module/license checks, vet and build.

The validation service/CLI remains read-only: it rebuilds the current inspection plan, accepts only the single plan-authorized MP4, requires explicit MP4 container and stream-count expectations, rejects ambiguous/mismatched candidates and unsafe paths, and validates with FFprobe. Tests cover source-byte and directory-entry preservation, symlink/path escape rejection, stream/container/duration checks, missing FFprobe, cancellation and safe versioned JSON diagnostics. No FFmpeg execution, remux, transcode, output promotion, archive extraction or FLV/F4V reconstruction is included. Never merge without explicit user approval.


## Sprint 6 update — Issue #28 merged; Issue #30 next (2026-12-23)

- [PR #28](https://github.com/amirali4602/ACDownloader/pull/28) merged into `main` as `6c556d5e24484cd7ba12690a1f1e345e351bc260`; [Issue #28](https://github.com/amirali4602/ACDownloader/issues/28) is closed.
- Post-merge [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51335194709) passed on the exact merge commit. Post-merge [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51335194600) were still running at the last check; Windows downloader runtime passed. Do not claim the full quality-gate workflow passed until it completes successfully.
- The merged `adobeconnectdl validate <recording-directory> <candidate-relative-path>` workflow is read-only. It rebuilds the inspection plan, requires exactly one authorized MP4 and explicit MP4 container/stream-count expectations, rejects unsafe paths/symlinks and validates via FFprobe. It does not invoke FFmpeg or modify source assets.
- Next task: [Issue #30 — publish a validated MP4 copy from existing recording assets](https://github.com/amirali4602/ACDownloader/issues/30). It is deliberately byte-preserving: fresh complete plan, one eligible MP4, explicit expectations, source FFprobe validation, bounded cancellable copy to a temporary sibling, digest/byte-count equality, staged-output FFprobe validation and atomic publication. Existing destinations require explicit overwrite. No media transformation or FLV/F4V reconstruction.
- Issue #29 is a closed duplicate; do not use it as the active task. Issue #30 is authoritative.
- Never infer segment order, clock mapping, stream identity or synchronization. Never merge a PR without explicit user approval.


## Issue #30 — validated MP4 copy publication tests (in progress)

The new media/app/CLI tests cover byte-for-byte output equality, SHA-256/size reporting, source preservation, source/output FFprobe facts, destination collision and explicit overwrite, unsafe paths, symlink rejection, output inside the recording root, ambiguous candidates, incomplete inspection, missing FFprobe, cancellation and temporary-file cleanup. Before merge, verify exact-head Linux race/unit tests, Windows downloader/media runtime, Windows cross-compilation, module/license checks, vet/build and lint. Add/retain regression coverage for source mutation detection, size-limit enforcement and output aliasing.


## Issue #30 / PR #31 verification checkpoint (2026-12-23)

Code head `d27d3f579b5b2bc5d43a85d9ffb235c670f44d85` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51338113937) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51338113895). The quality-gate workflow completed Linux race/unit tests, Windows downloader/media runtime tests, Windows cross-compilation, module/license checks, `go vet` and `go build`. The source-mutation-during-copy test uses a deterministic first-chunk hook so it is stable across Windows and Unix. PR #31 is ready for review and remains unmerged. Refresh exact-head CI after any further changes.


## Sprint 6 publication workflow — Issue #30 (merged)

The merged `publish-mp4` workflow is covered by media, application-service and CLI tests. Coverage includes source and staged FFprobe validation, byte-for-byte equality, SHA-256/byte-count reporting, bounded copy and cancellation, source mutation during validation/copy, temporary-file cleanup, destination collision and explicit overwrite, path traversal, symlink/non-regular paths, aliases, output-inside-source rejection, ambiguous candidates, incomplete evidence and sanitized deterministic reports.

Post-merge validation must be checked against exact merge SHA `33614e4b8f27210a5d20e8a64faef2f57ad371f0`: [Go quality gates run 51349963195](https://github.com/amirali4602/ACDownloader/actions/runs/51349963195) and [Lint run 51349963219](https://github.com/amirali4602/ACDownloader/actions/runs/51349963219). At the last checkpoint Linux tests, Windows downloader runtime and lint had passed; Windows cross-compilation was still running.


## Persistent CLI job history — Issue #32 / PR #33

Coverage added for tracked acquisition success, failure with stable error codes, cancellation, initial persistence failure (download must not start), retry with the same job ID, rejection of a retry URL that differs from the stored sanitized URL, and batch partial failure with one persisted record per input. The history service test verifies newest-first ordering and retrieval. CLI tests verify `jobs list` and `jobs show <job-id>` JSON output and confirm query values/fragments are not exposed.

Run Linux unit/race tests, Windows downloader/media/jobs runtime tests, Windows cross-compilation, module/license checks, `go vet ./...`, `go build ./...` and lint against the exact latest PR head.

## Post-merge validation — PR #33 / Issue #32 (2026-12-23)

PR #33 merged as `c46dbf663af2035422eced32b23baeead89962af`. Post-merge lint passed on that exact SHA: [run 51359098494](https://github.com/amirali4602/ACDownloader/actions/runs/51359098494). Go quality gates [run 51359098479](https://github.com/amirali4602/ACDownloader/actions/runs/51359098479) passed on the exact merge SHA, including Linux tests, Windows downloader runtime, Windows cross-compilation, module/license checks, vet and build. The subsequent docs-only commit triggered separate CI; refresh against the current main SHA.

The persistent job-history tests cover acquisition success/failure/cancellation, failure to persist before network work, same-ID overwrite retry, URL mismatch rejection, batch partial failure, newest-first history, CLI JSON output and URL-secret redaction.

## Sprint 7 desktop test proposal — Issue #34

The proposed first desktop slice requires Go tests for the Wails-facing history adapter and its error/empty cases, plus frontend type-check/build and component tests for loading, empty, error, refresh, list selection and separate acquisition/processing status. CI should validate the frontend build and Go code. Platform-specific Wails native dependencies must be explicit in the CI matrix and documentation; do not silently omit unsupported targets.


## Sprint 7 desktop validation — Issue #34 / draft PR #35

The desktop module is isolated at `desktop/` and requires Go 1.26.0+ with Wails v3.1.0. The root CLI module remains on Go 1.25. Desktop CI (`.github/workflows/desktop.yaml`) performs:

- Wails TypeScript binding generation.
- Frontend dependency installation, Vitest component behavior tests, TypeScript checking and Vite production build.
- Go race tests and `go vet` for `desktop/history`.
- Go transitive dependency license reporting.
- Native Windows desktop compilation after the frontend bundle is generated.

The root Go quality-gates and lint workflows also run on the PR. Always verify all workflows against the exact current PR head SHA, especially after documentation-only commits.

The adapter tests cover independent acquisition/processing state, omission of URLs/paths/raw diagnostics, safe display-name handling, generic storage errors, missing jobs and unavailable history. Frontend tests cover the initial populated view, independent stage display, empty history, safe storage errors and explicit refresh.

Manual acceptance still required: launch the Windows binary on a supported interactive Windows desktop and verify initial empty/populated history, selecting a job, refreshing, and the separate stage statuses. CI compilation is not evidence that the native window successfully starts. macOS/Linux native builds are not currently validated; their prerequisites are documented in `desktop/README.md`.


### Verified Sprint 7 CI checkpoint

At PR head `76629bf625874755e1e45310f47bacedde4ed2b2`, all required workflows passed:
- [Desktop (Wails + React)](https://github.com/amirali4602/ACDownloader/actions/runs/51368701288) — frontend behavior tests, TypeScript/Vite production build, Go adapter race tests, vet, Go dependency license report, and native Windows build.
- [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51368701230).
- [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51368701193).

The Windows build compiled successfully. Interactive GUI startup and visual rendering still require a manual smoke test; do not treat compilation as proof of successful launch.
