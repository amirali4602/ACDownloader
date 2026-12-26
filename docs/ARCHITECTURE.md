# ACDownloader Architecture

## Goals

Deliver reliable acquisition and media handling without coupling the core to a user interface. Keep source assets recoverable, make each stage observable, and ensure outputs are validated before they are marked complete.

## High-level components

```text
CLI (Cobra) ─────┐
                 ├── Application services ── Job orchestration / persistence
Desktop (Wails) ─┘             │
                               ├── Recording discovery
                               ├── Asset acquisition
                               ├── Archive inventory / extraction
                               ├── Media inspection (FFprobe)
                               ├── Reconstruction / remux / transcode (FFmpeg)
                               ├── Output validation
                               └── Reporting / metadata
```

The repository has a Cobra CLI, the inherited `internal/downloader` package, and an `internal/recording` domain package for read-only asset inventory, fixture-grounded XML evidence parsing, and bounded local FFprobe inspection (Sprint 2, Issues #12, #14 and #15), plus deterministic evidence correlation (Sprint 3, Issue #16). Sprint 4 adds a pure processing planner and a separate safe FFmpeg execution/output-validation boundary; no reconstruction strategy is enabled yet. The remaining boxes are target architecture, not a statement that they all exist today.

## Target package boundaries

- `internal/connect`: Adobe Connect URL parsing, recording page discovery and supported response parsing.
- `internal/acquire`: HTTP transfers, authentication context, retries, safe temporary files, resume and asset manifests.
- `internal/archive`: safe archive inventory/extraction and raw asset indexing.
- `internal/recording`: domain types, a versioned read-only local asset manifest, fixture-grounded XML evidence parsing, a versioned local FFprobe stream/format inspection report, a versioned evidence-correlation report that preserves raw XML/media time observations with provenance while leaving unsupported clock relationships unresolved, and a pure processing-plan builder that selects only safe, evidence-supported next actions. XML resource URLs are omitted and XML timestamps remain raw with unspecified units. FFprobe output is allowlisted, bounded, cancellable and local-only; no timeline reconstruction is performed.
- `internal/media`: shell-free FFmpeg execution, output validation and safe publication; it reuses `internal/recording.InspectMedia` for FFprobe validation.
- `internal/media/reconstruct`: timeline-aware reconstruction strategies selected from inspected evidence.
- `internal/jobs`: job state machine, batch orchestration, cancellation and persistence.
- `internal/app`: application services shared by CLI and GUI.
- `cmd`: Cobra commands and CLI presentation only.
- `desktop`: Wails shell and React/TypeScript UI, introduced later.

Avoid premature package proliferation: extract boundaries when a tested use case requires them.

## Acquisition and processing pipeline

1. Validate the supplied recording URL and redact secrets from all diagnostic representations.
2. Discover recording metadata and available canonical media/caption URLs.
3. After acquisition, inventory the local recording directory with `internal/recording`; pre-transfer asset discovery and download planning remain acquisition responsibilities.
4. Download the canonical MP4 when available; separately preserve relevant raw ZIP and supporting assets.
5. Verify transfer completion (HTTP status, expected length when known, checksum where available).
6. Safely extract the archive, then inventory local assets. The manifest records file paths, conservative kinds, extensions and sizes. The XML evidence parser normalizes only fields observed in checked-in anonymized fixtures, records source-file provenance, and preserves timestamp strings without guessing units. `BuildEvidenceCorrelation` inventories those raw XML time fields alongside FFprobe start-time facts, preserves file/record/field provenance and emits unresolved clock/unit relationships because current fixtures do not prove a shared clock. It does not convert values, fit offsets, or reconstruct a timeline. Sprint 4 Issue #17 adds `BuildProcessingPlan`, a pure, versioned planner over the manifest, supplied FFprobe reports and correlation report. It selects a single MP4 only for validation/preservation, leaves multiple MP4s ambiguous, and blocks FLV/F4V reconstruction without authoritative ordering/timing/synchronization evidence. The planner preserves evidence references and does not invoke media tools or modify files; actual processing and output validation remain future work.
7. Inspect media streams, timestamps, durations and source relationships with FFprobe.
8. Choose a supported processing strategy based on evidence. Prefer remuxing over transcoding when possible.
9. Reconstruct only when source structure and timing information are sufficient. Never concatenate arbitrary FLV chunks.
10. Validate final container, streams, duration and expected tracks.
11. Atomically promote the validated output and write a processing report.

## Job state model

Acquisition and processing are separate dimensions.

- Acquisition: queued, discovering, downloading, downloaded, failed, cancelled.
- Processing: not_requested, queued, inspecting, processing, validating, completed, failed, cancelled.
- Overall: queued, running, succeeded, partially_succeeded, failed, cancelled.

A downloaded job whose processing failed retains its source assets and can be reprocessed independently.

## Reliability and security

- Context cancellation must reach HTTP and FFmpeg/FFprobe processes.
- Retries are bounded and classify transient vs permanent errors.
- Resume requires validated range semantics and matching validators.
- Use temporary paths and atomic rename/promotion.
- Preserve existing outputs unless explicit overwrite is requested.
- Sanitize output names and enforce archive extraction path containment.
- Redact session tokens, cookies and signed query parameters in logs.
- Avoid storing credentials in plaintext; never put tokens in crash reports.
- Bound workers, queue sizes, file sizes, process duration and temporary storage.

## Media strategy

The canonical MP4 is preferred when supplied by Adobe Connect. Raw FLV/XML archives are treated as evidence and source material. FFprobe is used for bounded, read-only local stream/format inspection; its normalized report is evidence, not a reconstruction decision. Any later reconstruction strategy must establish stream identity, timing, ordering and synchronization from multiple sources. If evidence is insufficient, report the limitation and retain the original assets. The `internal/media` boundary now provides safe FFmpeg execution and output validation, but no remux/transcode or segmented reconstruction strategy is enabled; MP4Box is optional and its licensing/redistribution must be audited separately.

## Delivery sequence

Stabilize the existing downloader and add tests first. Then add inspection, media processing, job orchestration and persistence. Add GUI only after application services have stable APIs.


## Media execution boundary (Sprint 4, Issue #18)

The pure `recording.BuildProcessingPlan` remains responsible only for evidence-backed strategy selection. Actual process execution lives in the separate `internal/media` package. `media.Process` accepts an argument-builder callback and explicit output expectations, resolves FFmpeg, executes it shell-free with cancellation/time/output bounds, then calls `recording.InspectMedia` to validate the temporary output before publication. Typed validation errors carry stable reason codes. The package does not infer a processing strategy or inspect XML timing evidence.

The output lifecycle uses a unique sibling temporary file so promotion stays on the destination filesystem. Unix and Windows promotion implementations enforce explicit overwrite semantics. A failed process, failed validation or cancellation must leave a pre-existing destination untouched.


## Application services — Sprint 6, Issue #24 (in progress)

The initial `internal/app.DownloadService` boundary accepts the existing downloader capability through an interface, exposes typed batch request/result values, preserves per-input result order, applies a bounded worker count and returns an aggregate error when any item fails. It performs no terminal I/O and has no Cobra dependency. The current `download` command delegates both concurrent batches and sequential/interactive downloads through this service. Cobra retains URL/flag parsing, progress presentation and overwrite prompting. The service does not coordinate persisted `internal/jobs` records yet. The application service does not yet coordinate persisted `internal/jobs` records.
 

### CLI boundary update — Issue #24

The download command now routes both sequential and concurrent acquisition through `internal/app.DownloadService`. Cobra owns progress presentation, output, URL/flag parsing and interactive overwrite decisions. The overwrite prompt/retry is isolated in a CLI helper that invokes the service for both attempts. CLI URL diagnostics strip userinfo, query strings and fragments; errors are logged by type to avoid echoing signed request URLs. The application service returns stable per-input outcomes and aggregate errors, and supplies independent progress callbacks per recording.

### Signed URL diagnostics

The CLI strips URL userinfo, query strings and fragments from URL diagnostics. Since HTTP client error strings can themselves contain the full signed request URL, downloader and pool error logs record the error type rather than the raw message. The downloader still returns the original error to its caller for programmatic classification; the CLI reports safe error types and sanitized URL summaries.


## Read-only inspection application service — Sprint 6, Issue #26

The next CLI workflow is implemented in draft PR #27 as `internal/app.InspectService`. It composes existing `recording.InspectDirectory`, `ParseXMLEvidence`, `InspectMedia`, `BuildEvidenceCorrelation` and `BuildProcessingPlan` primitives for a local recording directory. The application layer owns orchestration; Cobra owns arguments and JSON output. The report uses relative source paths and stable diagnostics, and does not copy arbitrary metadata contents or raw FFprobe stderr. Inspection is local-only and read-only: it does not download, extract, invoke FFmpeg, modify source assets or publish outputs. Per-file inspection failures prevent the processing plan from being represented as complete; unresolved evidence remains unresolved.


## Read-only inspection workflow — Sprint 6, Issue #26 (merged)

The `internal/app.InspectService` and `adobeconnectdl inspect <recording-directory>` command are merged. The application service composes the existing manifest, recognized XML evidence parser, bounded local FFprobe inspector, evidence-correlation builder and processing planner. The CLI owns arguments and JSON presentation. Reports use relative paths and stable diagnostics; arbitrary metadata values and raw FFprobe stderr are not copied into the report. Inspection is local-only and read-only.

Post-merge verification on `e40ad3b052bea268265d48978c017bcddbc02cef`: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51083376864) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51083376846) passed.

## Next boundary — plan-gated local media validation (Issue #28)

The next application service/CLI task is validation-only. It may inspect an existing MP4 with FFprobe only when the processing plan authorizes that single candidate and all required expectations are explicit and defensible. It must not infer stream counts, duration, segment ordering, clocks or synchronization. It must not invoke FFmpeg, modify source files or publish outputs. Ambiguous candidates, stale evidence, symlinks and paths outside the recording root must fail closed.


## Plan-gated local media validation — Sprint 6, Issue #28

PR #28 adds `internal/app.ValidateService` and a `validate` Cobra command. The service rebuilds the current `InspectService` report and accepts only the single MP4 candidate authorized by `ProcessingPlanValidationRequired` / `validate_existing_mp4`. The user must supply an explicit MP4 container expectation and explicit stream-type counts; optional duration bounds are also explicit.

Before probing the selected candidate, the service normalizes its relative path and uses `Lstat` on each path component to reject symlinks, missing components and non-regular files. It delegates content checks to `media.ValidateOutput`, which uses FFprobe and checks container, positive finite duration and exact stream-type counts. The command emits a versioned JSON report with relative paths and stable diagnostics. Incomplete inspection does not emit a placeholder processing plan.

This boundary is read-only: it does not invoke FFmpeg, alter assets, extract archives or publish outputs. It does not choose among multiple MP4s and does not enable FLV/F4V reconstruction.


### Candidate path preflight refinement — Issue #28

The validation service normalizes the caller-supplied relative candidate path and checks the recording root and each path component with `Lstat` before running inspection. This ensures missing candidates, non-regular files, symlinks and path escapes receive a safe `unsafe_candidate_path` diagnostic rather than being hidden behind a later plan failure. After the current processing plan authorizes the single candidate, the path is checked again immediately before FFprobe validation. This is still a read-only workflow.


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


## Validated MP4 copy publication (Sprint 6, Issue #30 — in progress)

The planned `publish-mp4` workflow composes the existing read-only inspection/planner and FFprobe validation boundaries. It accepts only the single MP4 authorized by a fresh complete plan, requires explicit container/stream expectations, and copies original bytes to a temporary sibling output. SHA-256 and byte count are compared across the source and staged copy; the staged copy is independently validated before platform-specific atomic promotion. The source and pre-existing destination must survive all failures. This is a byte-preserving publication, not an FFmpeg processing strategy.


## Issue #30 / PR #31 verification checkpoint (2026-12-23)

The byte-preserving MP4 publication implementation is in [PR #31](https://github.com/amirali4602/ACDownloader/pull/31), ready for review but not yet merged. Code head `d27d3f579b5b2bc5d43a85d9ffb235c670f44d85` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51338113937) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51338113895). The media layer hashes the source before FFprobe, verifies it remains unchanged after validation, copies to a temporary sibling through a bounded/cancellable stream, checks digest/size, validates the staged copy and atomically promotes it. App logic rebuilds the plan and only authorizes the one selected MP4. No media transformation is performed.


## Plan-gated MP4 publication — Sprint 6, Issue #30 (merged)

The merged `internal/media.PublishValidatedCopy`, `internal/app.PublishService` and `publish-mp4` CLI provide a byte-preserving publication path for one MP4 authorized by a freshly rebuilt, complete processing plan. The source and staged copy are independently checked with FFprobe against caller-supplied container and stream-count expectations. Bounded cancellable streaming writes to a unique temporary sibling; SHA-256 and byte-count checks bind the validated source to the staged bytes before atomic promotion. Existing destinations require explicit overwrite. Unsafe paths, symlinks, non-regular files, aliases and destinations inside the recording directory fail closed.

This does not invoke FFmpeg or transform media. It does not enable FLV/F4V reconstruction or infer ordering, clock mapping, stream identity or synchronization.


## CLI job-history integration — Issue #32 / PR #33

The application download service can optionally persist acquisition lifecycle through the `JobPersister` boundary. The CLI uses the existing JSON `jobs.Store`, writing a pending record before acquisition, transitioning it to running, then recording succeeded, failed or cancelled. Processing is intentionally left pending after download. A retry of an interactive overwrite attempt supplies the original job ID; the service loads it, verifies that the retry URL sanitizes to the same stored URL, and advances the same record rather than creating a duplicate.

`JobHistoryService` exposes read-only list/get operations. Listing is newest-first with job ID as a deterministic tie-breaker. Cobra adapters expose `jobs list` and `jobs show <job-id>`; JSON is emitted without raw URLs or diagnostic strings. The default store directory is under `os.UserConfigDir()/AdobeConnectDownloader/jobs`; root `--jobs-dir` supports explicit override.

This integration does not introduce new retry scheduling, resume behavior, processing-stage execution or a new storage backend.

## Current desktop integration boundary — Sprint 7 proposal

The CLI now uses `internal/app.JobHistoryService` for read-only job history over the existing JSON job store. The first proposed desktop vertical slice is [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34): a Wails + React/TypeScript shell that binds to this service and presents a Jobs list and selected-job detail view. Acquisition and processing state must be shown independently. The frontend is presentation only; job persistence, ordering and state semantics remain in Go application/domain layers.

No desktop implementation has started. Before implementation, confirm the issue scope, audit Wails/frontend dependencies and licenses, document platform prerequisites, and ensure the CLI remains unchanged. The first slice excludes download orchestration, retry/resume controls, media processing, authentication and SQLite migration.


## Desktop job-history adapter — Sprint 7 / Issue #34

The desktop application lives in a separate Go module under `desktop/` so Wails v3's Go 1.26 toolchain requirement does not force a toolchain upgrade on the existing CLI. Wails v3.1.0 registers `desktop/history.JobHistoryService` as a frontend-bound service. The adapter depends only on the existing `internal/app.JobHistoryService` read interface and maps its records to deliberately narrow UI DTOs.

The DTOs include the stable job ID, a sanitized display name, timestamps, acquisition status and processing status/attempt counts. They omit the persisted recording URL, URL query values/fragments, local asset/output paths and raw error diagnostics. Storage errors are mapped to generic safe messages. The frontend cannot mutate job state or invoke acquisition/processing services.

The React/TypeScript screen is a presentation layer: it lists jobs, loads selected-job details, explicitly refreshes, and renders loading, empty and error states. Acquisition and processing remain separate; successful acquisition remains processing-pending. The UI does not start, cancel, retry or resume downloads.

The desktop dependency graph and build prerequisites are isolated in `desktop/README.md`; frontend and adapter CI run on Ubuntu, while the native Wails binary is built on Windows. The current build job is not an interactive GUI smoke test. See [draft PR #35](https://github.com/amirali4602/ACDownloader/pull/35) and [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34).

## Desktop acquisition service — Sprint 8 (Issue #36 / PR #39)

The Wails desktop service exposes the same `internal/app.DownloadService` used by the CLI. It creates a new job in the shared JSON store before starting the request, then invokes `DownloadBatch` with that persisted job ID so the existing acquisition state transitions, URL sanitization and stable error-code handling remain authoritative.

The raw recording URL is retained only for the in-memory active request. The job store removes URL userinfo, query values and fragments; frontend DTOs and Wails events contain only the job ID, safe display name, acquisition/processing states, timestamps and transfer byte counters. Local output paths and raw errors are not sent to the frontend.

The desktop acquisition adapter tracks cancellable contexts by job ID, rejects duplicate active URLs after sanitization, and caps active recording jobs at two. It waits for the shared application service's OnJobStarted callback, which fires only after the running state is persisted, before returning the new job to the UI; this prevents normal shutdown from cancelling a context before the tracked lifecycle has started. A normal application shutdown cancels active contexts and waits for the acquisition goroutines before closing idle HTTP connections. A forced process termination cannot guarantee a final persisted state and remains a recovery concern for a future job-lifecycle task.

The default desktop output root is the current user's `Downloads/ACDownloader`; each job gets a unique job-ID subdirectory so repeated recordings cannot collide or overwrite each other by default. The current downloader progress callback reports video-transfer bytes only; other acquisition phases do not have a meaningful percentage. The UI therefore renders an indeterminate state until a known total is available. Progress events are throttled, and the frontend also polls persisted job state while newly queued or running acquisitions are present.

Cancellation is wired to the active context and the existing tracked-download service records the resulting cancelled state. Retry scheduling, byte-range resume, processing execution, SQLite and media reconstruction remain outside this issue. Acquisition success continues to leave processing pending.


### Persisted recording URL redaction

The downloader's `metadata.json` records a source URL with userinfo, query values and fragments removed. The raw session-bearing URL is used only for the active acquisition request and is not copied into persisted job records, metadata source fields, UI DTOs or emitted desktop events.


The inherited downloader sanitizes remote recording titles before using them as output directory names. Dot-only names (`.` and `..`), including names reduced to those values after invalid-character replacement, fall back to `recording` so a remote title cannot escape the selected output root.


The downloader preserves `context.Canceled`/deadline errors at its final result boundary, including cancellation before any rendition is discovered. The tracked application service can therefore persist cancellation rather than misclassifying an empty partial acquisition as a generic failure.


## Desktop processing adapter — Sprint 9 / Issue #40 / PR #41

The desktop module now has a thin `desktop/processing.Service` adapter over the shared `internal/app` inspection, validation and publication services. The adapter loads the persisted job from the existing JSON store and permits processing only after acquisition is succeeded and an asset directory is present. Absolute paths remain internal to the adapter; inspection reports use the existing recording-relative asset paths and allowlisted FFprobe facts.

Inspection is read-only. The shared planner determines whether the recording has no media, ambiguous media candidates, one canonical MP4 eligible for validation, or a reconstruction-blocked segmented structure. The UI displays the planner's evidence and reasons; it does not invent a preferred candidate.

Validation delegates to `app.ValidateService`, which rebuilds the current plan and only validates its single authorized MP4 using explicit caller-supplied container and stream-count expectations. Publication delegates to `app.PublishService`, which rebuilds the plan and uses the existing safe byte-preserving copy, SHA-256/size checks, source and staged-output FFprobe validation, and atomic promotion. The desktop adapter accepts only an output filename and places the result under `Downloads/ACDownloader/Published/<job-id>/`; it does not accept an arbitrary destination path from the frontend. Existing destinations are protected unless the user explicitly enables overwrite.

The persisted acquisition and processing stage states remain separate. Publication transitions processing to running and then succeeded, failed or cancelled. A processing state left running without an active in-process operation is treated as interrupted and recovered before a retry. The adapter supports cancellation of active publication and cancels/waits on normal shutdown. Inspection and validation remain read-only and do not mark processing complete.

No FFmpeg transformation, remux, transcode, FLV/F4V reconstruction, segment ordering, clock mapping, stream identity inference or synchronization is added. Successful acquisition remains distinct from successful processing. See [Issue #40](https://github.com/amirali4602/ACDownloader/issues/40) and [draft PR #41](https://github.com/amirali4602/ACDownloader/pull/41).

## Final Sprint 9 implementation validation — 2026-12-26

- Validated implementation commit: `0a898482dcb6480e111bd46762a995f2b8daef47`.
- Exact-commit workflows all passed: Desktop (Wails + React) run [52000932675](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675), Go quality gates [52000932658](https://github.com/amirali4602/ACDownloader/actions/runs/52000932658), and lint [52000932636](https://github.com/amirali4602/ACDownloader/actions/runs/52000932636).
- Desktop run passed Wails binding generation, 10 frontend behavior tests, TypeScript build, Go formatting, race tests for history/acquisition/processing, vet, dependency license audit, Windows x64 native build, packaged ZIP checksum verification and artifact upload.
- Windows preview artifact: `ACDownloader-Windows-x64`, artifact ID `17932707044`, 5,103,789 bytes, archive SHA-256 `992ec62e31d1c7759fddee71ef0d81a2b486a8cc5c2eeb8339276c9e1aa1ae8c`, expires 2027-01-25. Download from [successful Actions run](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675).
- The desktop processing adapter now returns a deliberately narrow `InspectionView`: asset manifest, XML evidence count, allowlisted media facts, evidence plan and safe diagnostics. Raw XML evidence and correlation payloads remain inside Go and are not serialized to the frontend.
- PR #41 remains draft and unmerged. Issue #40 remains open until the project owner completes the manual Windows smoke test and explicitly approves merge.
- Manual Windows acceptance remains outstanding: inspect a completed download, verify unsupported FLV/F4V remains blocked, validate and publish a supported single-MP4 case with explicit stream expectations, verify source preservation, overwrite protection, cancellation and persisted stage separation.
