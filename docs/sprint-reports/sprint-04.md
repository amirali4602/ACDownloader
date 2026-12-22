# Sprint 4 — Media processing plan and MP4/MKV validation

**Status:** Issue #17 implementation merged; Sprint 4 continues with safe media execution and validated output lifecycle.

## Baseline

- Sprint 0 through Sprint 3 are complete.
- Sprint 3 PR #16 merged into `main` as `c3de48019be40bbfb81da298ce31911228308628`.
- Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50759040706) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50759040541); Windows downloader runtime passed.
- [Issue #17](https://github.com/amirali4602/ACDownloader/issues/17) / [PR #17](https://github.com/amirali4602/ACDownloader/pull/17) merged on 2026-12-22.
- Merge commit: `34f25746027b927d913f09e141c94a1d3d16c798`.
- PR head: `b689e79930aea67430abfea4f38cd22e643ea51a`; validated implementation revision: `369c257ef465eb8c0b720557637ef606c2714003`.

## Objective

Create a deterministic, typed processing plan from already-inspected local assets and evidence. This sprint begins by deciding which operations are justified, not by executing FFmpeg or changing media files.

## Current evidence constraints

- The asset manifest classifies files conservatively by extension/path; it does not prove a media file is valid.
- `InspectMedia` reports allowlisted FFprobe facts for local regular files.
- `BuildEvidenceCorrelation` preserves XML raw time values and FFprobe start-time observations but leaves XML clocks and XML/media relationships unresolved.
- Current anonymized XML fixtures do not establish FLV segment ordering, shared time origins, stream identity or synchronization.
- Never order or synchronize segments using filenames, archive/manifest order, file size, timestamp magnitude or apparent similarity.
- One MP4 candidate is eligible only for a validation/preservation path; its extension alone does not establish validity. Multiple MP4 candidates remain ambiguous.

## Issue #17 plan

- [x] Inspect and document the existing manifest, media inspection and correlation models and their invariants.
- [x] Define a typed, versioned processing plan with explicit strategy, status, reason codes, required validation and source provenance.
- [x] Implement deterministic strategy selection for one MP4 candidate, multiple MP4 candidates, FLV/F4V-only, mixed assets and no-media cases.
- [x] Require matching inspection reports and reject unsupported schemas, unsafe/duplicate/mismatched provenance and inconsistent evidence.
- [x] Ensure unresolved clock relationships never authorize reconstruction.
- [x] Add table-driven tests and input-permutation determinism tests.
- [x] Update architecture, testing, supported-recordings, project state, handoff and this report.
- [x] Run Go quality gates and lint on the final PR head.

## Scope boundaries

No FFmpeg/FFprobe invocation (reports are supplied), actual remux/transcode, FLV parsing/concatenation, demuxing, timeline reconstruction, archive extraction, downloading, network access, CLI/GUI, job orchestration, persistence, filesystem writes or output promotion.

## Work log

Implemented `internal/recording.BuildProcessingPlan` and typed versioned plan models. The plan preserves candidate source paths and indexed references to XML, media, unclassified and relationship evidence. It requires an FFprobe inspection for each recognized media candidate; validates schema versions, path provenance, extension/kind consistency and correlation references; and emits deterministic statuses, strategies, validations and reason codes.

- One MP4 candidate: selected only for non-destructive validation/preservation; validation remains required.
- Multiple MP4 candidates: ambiguous; no candidate is selected using filename, size, order or stream metadata.
- FLV/F4V-only: reconstruction blocked with explicit unknown segment order, clock mapping, stream synchronization and no implemented reconstruction strategy.
- Mixed MP4/segments: only the single MP4 is selected for validation; segments are not combined.
- No recognized media: explicit no-media result.
- No filesystem access, external process invocation, FFmpeg/FFprobe execution, archive extraction, download or media modification.

Final implementation revision: `369c257ef465eb8c0b720557637ef606c2714003`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50763192928): module download/tidy, dependency/license report, `go test -race`, Windows cross-compilation, `go vet`, build and Windows downloader runtime.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50763192868).
- `internal/recording` coverage: 89.4%.

PR #17 is merged. Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50998342324) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50998342294). Actual FFmpeg execution, media reconstruction, output validation and output promotion remain future work.

## Acceptance

Issue #17 is complete and merged: the processing planner is deterministic, provenance-preserving, conservative about unsupported media, covered by table-driven tests, documented, and validated by Go quality gates and lint. Sprint 4 remains in progress until safe execution and validated output lifecycle work is completed. Segment reconstruction remains blocked without authoritative evidence.


## Issue #18 — safe FFmpeg execution and validated output lifecycle

**Implementation PR:** [#18](https://github.com/amirali4602/ACDownloader/pull/18) (open; draft during initial CI validation).  
**Branch:** `feat/sprint-04-safe-media-output`.

Implemented in `internal/media`:

- Shell-free FFmpeg execution through `exec.CommandContext`, explicit executable lookup (default `ffmpeg` on PATH), argument-array construction, bounded stdout/stderr, context cancellation and a capped timeout.
- A unique sibling temporary output retaining the destination extension, independent FFprobe validation using `recording.InspectMedia`, exact expected stream-type counts, supported container checks and plausible duration bounds.
- Stable typed validation reason codes; sanitized errors do not retain child stderr or command arguments.
- Atomic platform-specific promotion and explicit overwrite semantics. Validation and process failures clean up the temporary output and preserve an existing destination.
- Fake-process tests for argument boundaries, failures, missing executable, timeout/cancellation, output bounds, malformed probe output, container/stream/duration checks, empty files, cleanup and overwrite behavior.
- The Windows runtime CI job now runs `internal/media` tests in addition to downloader tests.

No FLV/F4V ordering, reconstruction or synchronization is enabled. The pure processing planner remains separate. Final PR-head CI passed on `a5d836ba1b5d5d74a1c72b84ac615d2e0b87d526`: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51014083105) passed, including tests, Windows runtime tests, Windows cross-compilation, `go vet` and package builds; [lint](https://github.com/amirali4602/ACDownloader/actions/runs/51014083127) passed. PR #18 is open and ready for review; do not merge without explicit user approval.

The final documentation synchronization is included in the validated PR head above. Issue #18 is ready for user review; merging remains subject to explicit user approval.


## Sprint 4 completion — Issue #18 merged

[Issue #18](https://github.com/amirali4602/ACDownloader/issues/18) and [PR #18](https://github.com/amirali4602/ACDownloader/pull/18) are closed/merged into `main` as `6730f8fb0eb193fd09b1361578943ee68d2c8457` on 2026-12-22.

The merged `internal/media` boundary provides shell-free bounded FFmpeg execution, cancellation, temporary sibling output, FFprobe validation, explicit stream/container/duration expectations, typed validation errors and atomic publication with explicit overwrite semantics. It remains separate from the pure processing planner and does not enable segmented reconstruction.

Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51018619783) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51018619733). Sprint 4 is complete. Sprint 5 begins with Issue #20.
