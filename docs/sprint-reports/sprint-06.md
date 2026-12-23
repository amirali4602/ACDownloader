# Sprint 6 — Shared application services and CLI workflows

**Status:** In progress — Issue #28.

## Sprint objective

Expose the downloader through reusable application services shared by CLI and the future desktop GUI. Complete the CLI workflows on top of that service boundary without putting business logic in Cobra commands.

## First task — Issue #24 (completed)

[Introduce shared application services and make download CLI a thin adapter](https://github.com/amirali4602/ACDownloader/issues/24).

Branch: `feat/sprint-06-app-download-service`.

### Planned scope

- Add an injectable `internal/app` download service and typed request/result boundary.
- Move download orchestration out of `cmd/download.go` while preserving current command compatibility. (The first extraction now routes sequential and concurrent download execution through the service.)
- Keep terminal output, progress presentation and interactive overwrite prompts in `cmd`.
- Propagate cancellation and retain bounded concurrency, per-recording outcomes and aggregate failure reporting.
- Test with deterministic fake downloaders; no private recording or Adobe Connect credentials in CI.

### Out of scope for Issue #24

New inspect/process/retry subcommands, configuration format, GUI, and any FLV/F4V reconstruction.

## Acceptance and validation

- Cobra delegates acquisition to `internal/app`; application service has no Cobra dependency or terminal I/O.
- Existing download flags remain compatible.
- Cancellation reaches active downloads; batch results preserve one outcome per input and report aggregate failure.
- Tests cover validation, single/batch behavior, cancellation, partial failure and overwrite semantics owned by the service.
- GitHub Actions validates Linux tests/race, Windows runtime, Windows cross-compilation, vet/build, dependency/license checks and lint on the exact PR head SHA.
- Update project state, handoff, roadmap, architecture and testing docs before completion.

## Safety

No auth/access-control/DRM bypass. Do not log or persist session credentials or signed query values. Do not infer FLV/F4V ordering, clock mapping, stream identity or synchronization. Do not merge without explicit user approval.

## Baseline

Sprint 5 merge SHA: `890a3c1ef1cf73cab89ac028ecbbc413dec20214`.

- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397963).
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397899).


## Implementation progress — PR #25 (draft)

- Added `internal/app.DownloadService` with an injectable `RecordingDownloader` interface, bounded worker count, stable input-order results, per-item errors and aggregate failure reporting.
- Context cancellation is propagated to active downloads; inputs not started after cancellation receive explicit cancelled outcomes.
- Updated `cmd/download.go` so both concurrent and sequential download execution delegate to the application service. Cobra retains terminal output and interactive overwrite prompting.
- Deterministic tests cover empty input, mixed outcomes, cancellation and worker concurrency limits.
- [Draft PR #25](https://github.com/amirali4602/ACDownloader/pull/25) is intentionally not ready for review yet. Command-level regression coverage and exact-head CI validation remain.


## Additional implementation — CLI compatibility and URL safety

- Extracted the interactive overwrite prompt/retry into a CLI helper; both attempts use the shared application service and terminal I/O remains in the CLI layer.
- Added tests for accepted/declined overwrite, existing overwrite flag behavior, command flags and shorthands, URL-file parsing and signed URL redaction.
- CLI log and failure-summary URLs now omit userinfo, query values and fragments. Error details are logged as error types rather than raw messages that might contain signed request URLs.
- Latest work is in draft PR #25; verify CI on its exact current head SHA before considering it ready.

## Latest validation evidence — 2026-12-22

Validated head: `22c312fc8a4efbed46765bb3efb72d9253dbdfda`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51043194786): Linux/race tests, module tidy, dependency/license checks, Windows cross-compilation, vet, build and Windows downloader runtime.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51043194844) on the same exact head.
- The active-download cancellation test and blank URL validation test are included in this validated revision.
- PR #25 remains draft pending final review against every Issue #24 acceptance criterion; no merge has been performed.

## Security review and latest CI — 2026-12-22

- Sanitized URL fields in CLI diagnostics and stopped logging raw HTTP error strings in downloader/pool paths, because those errors can include signed request URLs.
- Added synthetic HTTP-client tests for direct downloader and worker-pool log redaction.
- Latest validated head: `410ee833980821753c95a8e364e35378b906f117`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044091217) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044090645) on that exact SHA.
- PR #25 remains draft pending final review against Issue #24; it has not been merged.

## Final current-head CI evidence — 2026-12-22

Current PR #25 head: `c2b36a591945a3f3a3f48de27730165a373171f6`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044597961).
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044597875).
Both passed on the exact same SHA, including Windows runtime tests, Linux/race tests, cross-compilation, vet and build. PR #25 remains draft pending final review against Issue #24; no merge has occurred.

## Review handoff

PR #25 is ready for review and remains unmerged. The implementation head `835e30081a8371e8ebc7a2bf44d68ce567015b6d` passed Go quality gates (run 51045002513) and lint (run 51045002475). This report was updated after marking the PR ready; refresh and validate the resulting documentation commit before merge. Explicit user approval is required to merge.


## Issue #24 completed — PR #25 merged (2026-12-22)

PR #25 merged into `main` as `a507b975e559f62941d615b9a1c390510b9da1a4`; Issue #24 is closed. Post-merge [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51060496361) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51060496340) passed on the exact merge commit. The shared injectable `internal/app.DownloadService` now handles bounded batch acquisition, stable per-input results, cancellation, aggregate errors and progress callback isolation; Cobra retains presentation and interactive overwrite behavior.

## Next task — Issue #26 / draft PR #27

[Issue #26](https://github.com/amirali4602/ACDownloader/issues/26) adds a read-only local inspection workflow. Draft [PR #27](https://github.com/amirali4602/ACDownloader/pull/27) on `feat/sprint-06-read-only-inspect` adds `internal/app.InspectService` and `adobeconnectdl inspect <recording-directory>`. It composes existing manifest, XML, FFprobe, correlation and processing-plan primitives and emits versioned JSON with safe diagnostics. Validated implementation head before this documentation refresh: `c9a03d3dd06c6f6f36985682ecdb183c09c50e02`. [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51065535859) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51065535611) on that exact SHA. Linux race/unit tests, Windows downloader runtime, Windows cross-compilation, module/license checks, vet and build passed. Service tests cover missing FFprobe, process failure without stderr leakage, parent cancellation, malformed XML, ambiguous MP4 candidates, blocked FLV/F4V-only inputs and no-candidate correlation indexes; the Cobra command has JSON output coverage. Full review remains pending; no FFmpeg processing, reconstruction, archive extraction or output promotion is included.


## Issue #26 completed — PR #27 merged (2026-12-22)

PR #27 merged into `main` as `e40ad3b052bea268265d48978c017bcddbc02cef`; Issue #26 is closed. Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51083376864) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51083376846) on that exact SHA.

The merged read-only `inspect` CLI is backed by `internal/app.InspectService`. It composes the existing manifest, recognized XML parser, local FFprobe inspection, correlation and processing-plan services. It emits deterministic versioned JSON with safe per-file diagnostics and does not download, extract, invoke FFmpeg or modify source assets.

## Next task — Issue #28

[Issue #28 — plan-gated validation for existing local media assets](https://github.com/amirali4602/ACDownloader/issues/28) is scoped. It will add a non-destructive validation command/service for an existing, plan-authorized MP4 using FFprobe and explicit expectations. Ambiguous candidates and unsafe paths must be rejected. No FFmpeg execution, remuxing, transcoding, output publication or FLV/F4V reconstruction is in scope. Broader processing workflows require a separate evidence-backed design.


## Issue #28 implementation — PR #28 ready for review

[Issue #28](https://github.com/amirali4602/ACDownloader/issues/28) is in progress in [PR #28](https://github.com/amirali4602/ACDownloader/pull/28), branch `feat/sprint-06-plan-gated-validation`. It adds a plan-gated, read-only `validate` CLI and `internal/app.ValidateService` for one existing MP4. The service rebuilds the inspection plan, requires one authorized candidate and explicit container/stream expectations, rejects unsafe paths, and uses FFprobe-backed validation. It does not invoke FFmpeg or modify source files.

Implementation head `0685b161c473c6bbcdea04af34ea2cd1cce4d7f2` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51087091333) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51087091182) on that exact SHA before this docs refresh. PR #28 is ready for review and remains unmerged.


### Issue #28 exact-head validation checkpoint

Implementation head `13d4929af4dac71821b9c6d91b47336733c03abb` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51088606867) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51088606880). Candidate path preflight and a service-level symlink regression test were added. PR #28 is ready for review, open and unmerged. Recheck CI on the final head after this docs sync.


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


## Issue #30 — validated MP4 copy publication (in progress, 2026-12-23)

Branch `feat/sprint-06-publish-validated-mp4-copy` adds a byte-preserving `publish-mp4` path. Current implementation includes:
- `internal/media.PublishValidatedCopy`: explicit MP4 validation, bounded cancellable streaming copy, source/copy/staged SHA-256 and byte-count checks, staged FFprobe validation and atomic promotion.
- `internal/app.PublishService`: rebuilds the inspection plan and accepts only one current plan-authorized MP4; rejects incomplete evidence, ambiguous candidates, mismatches and destinations inside the source recording directory.
- `cmd/publish-mp4`: thin Cobra adapter with explicit container/stream expectations, overwrite opt-in and size limit.
- Tests cover byte preservation, source preservation, digest/report fields, destination collision/overwrite, path and symlink safety, ambiguous candidates, incomplete inspection and cancellation.

Exact-head CI, source review and cross-platform validation remain pending. No merge has been performed. The workflow never invokes FFmpeg and does not transform media or reconstruct FLV/F4V segments.


## Issue #30 / PR #31 verification checkpoint (2026-12-23)

[PR #31](https://github.com/amirali4602/ACDownloader/pull/31) adds the plan-gated byte-preserving `publish-mp4` command. Code head `d27d3f579b5b2bc5d43a85d9ffb235c670f44d85` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51338113937) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51338113895); Windows downloader/media runtime and cross-compilation passed as part of the quality-gate workflow. A deterministic test mutates the source after the first copy chunk and verifies that publication aborts and cleans the temporary output. PR is ready for review and remains unmerged. The latest docs checkpoint passed exact-head CI.


## Sprint 6 completion — Issue #30 / PR #31 (2026-12-23)

[PR #31](https://github.com/amirali4602/ACDownloader/pull/31) merged into `main` as `33614e4b8f27210a5d20e8a64faef2f57ad371f0`; [Issue #30](https://github.com/amirali4602/ACDownloader/issues/30) closed as completed.

Delivered:
- `internal/media.PublishValidatedCopy`: plan-authorized MP4 byte-preserving publication with bounded/cancellable temporary-sibling copy, source/copy/staged SHA-256 and byte-count verification, staged FFprobe validation and atomic promotion.
- `internal/app.PublishService`: rebuilds fresh inspection evidence and requires a complete plan authorizing exactly one MP4.
- `adobeconnectdl publish-mp4`: thin Cobra adapter with explicit container/stream expectations, overwrite opt-in and maximum-size bound.
- Regression tests cover source mutation during FFprobe and copy, cancellation, temp cleanup, destination collision/overwrite, path and symlink safety, ambiguous candidates and incomplete evidence.
- All project documentation was synchronized with the implementation and handoff.

Post-merge [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51349963219) passed on exact merge SHA. [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51349963195): Linux tests and Windows downloader runtime passed; Windows cross-compilation was still in progress at the last check. Refresh the workflow before recording its final conclusion.

The workflow only copies and validates an existing MP4. No FFmpeg transformation, archive extraction or FLV/F4V reconstruction is enabled. No segment ordering, clock mapping, stream identity or synchronization is inferred.


## Issue #32 — persistent CLI job history (2026-12-23)

[Issue #32](https://github.com/amirali4602/ACDownloader/issues/32) is implemented in [PR #33](https://github.com/amirali4602/ACDownloader/pull/33), branch `feat/sprint-06-persistent-cli-job-history`.

Delivered in the current draft:
- The shared application download service persists one acquisition job per attempted recording using the existing JSON job store.
- Job records are saved before acquisition and transition through running to succeeded, failed or cancelled. Processing remains pending after download.
- Recording URLs are sanitized before persistence; stable error codes are stored instead of raw diagnostics.
- Interactive overwrite retry reuses the original job ID and verifies the retry URL against the stored sanitized URL.
- Read-only `jobs list` and `jobs show <job-id>` commands emit JSON through the application history service.
- Default storage uses the platform user config directory; root `--jobs-dir` allows explicit override.
- Tests cover success/failure/cancellation, persistence failure, retry identity and URL binding, partial batch failure, ordering, and secret redaction.

PR #33 remains open, ready for review, and unmerged. Exact-head Go quality gates and lint must pass before review. No new retry scheduler, processing executor, SQLite backend, GUI or FLV/F4V reconstruction is included.

## Sprint 6 completion — Issue #32 / PR #33 (2026-12-23)

[PR #33](https://github.com/amirali4602/ACDownloader/pull/33) merged into `main` as `c46dbf663af2035422eced32b23baeead89962af`; [Issue #32](https://github.com/amirali4602/ACDownloader/issues/32) is closed.

Delivered:
- Persist acquisition-stage state for every attempted CLI download through the shared application service and existing JSON job store.
- Add read-only `jobs list` and `jobs show <job-id>` commands.
- Sanitize recording URLs and persist stable error codes rather than raw diagnostics.
- Reuse the same job ID for interactive overwrite retry and reject retry URL mismatches.
- Keep acquisition and processing separate; successful download leaves processing pending.
- Add the `--jobs-dir` override and per-user default store path.
- Test success, failure, cancellation, persistence failure, retry identity, batch partial failure, history ordering and redaction.

Post-merge lint passed on exact merge SHA: [run 51359098494](https://github.com/amirali4602/ACDownloader/actions/runs/51359098494). Go quality gates [run 51359098479](https://github.com/amirali4602/ACDownloader/actions/runs/51359098479) passed on the exact merge SHA, including Linux tests, Windows downloader runtime, Windows cross-compilation, module/license checks, vet and build. The subsequent docs-only commit triggered separate CI; refresh against the current main SHA.

## Sprint 7 proposal — Issue #34

[Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) proposes a minimal Wails + React/TypeScript desktop shell with a read-only persistent Jobs screen. It should reuse `internal/app.JobHistoryService` and the existing JSON store, expose typed bindings, show acquisition and processing separately, and include refresh/loading/empty/error states. No implementation has started; confirm scope before creating a branch. Download controls, retries, processing, authentication and SQLite migration are out of scope.
