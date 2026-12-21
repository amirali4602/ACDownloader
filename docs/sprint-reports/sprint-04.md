# Sprint 4 — Media processing plan and MP4/MKV validation

**Status:** In progress. [Issue #17 — Build evidence-driven media processing planner](https://github.com/amirali4602/ACDownloader/issues/17) is open.

## Baseline

- Sprint 0 through Sprint 3 are complete.
- Sprint 3 PR #16 merged into `main` as `c3de48019be40bbfb81da298ce31911228308628`.
- Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50759040706) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50759040541); Windows downloader runtime passed.
- Active branch: `feat/sprint-04-media-planning`.
- Issue #17: https://github.com/amirali4602/ACDownloader/issues/17.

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

- [ ] Inspect and document the existing manifest, media inspection and correlation models and their invariants.
- [ ] Define a typed, versioned processing plan with explicit strategy, status, reason codes, required validation and source provenance.
- [ ] Implement deterministic strategy selection for one MP4 candidate, multiple MP4 candidates, FLV/F4V-only, mixed assets and no-media cases.
- [ ] Require matching inspection reports and reject unsupported schemas, unsafe/duplicate/mismatched provenance and inconsistent evidence.
- [ ] Ensure unresolved clock relationships never authorize reconstruction.
- [ ] Add table-driven tests and input-permutation determinism tests.
- [ ] Update architecture, testing, supported-recordings, project state, handoff and this report.
- [ ] Run Go quality gates and lint on the final PR head.

## Scope boundaries

No FFmpeg/FFprobe invocation (reports are supplied), actual remux/transcode, FLV parsing/concatenation, demuxing, timeline reconstruction, archive extraction, downloading, network access, CLI/GUI, job orchestration, persistence, filesystem writes or output promotion.

## Work log

No Issue #17 implementation or tests have been started yet. The current branch was created from the Sprint 3 merge commit and contains only this planning/documentation setup. Record implementation commits, exact CI run IDs, coverage and known exclusions here as work proceeds.

## Acceptance

Issue #17 is complete only when the processing planner is deterministic, provenance-preserving, conservative about unsupported media, covered by table-driven tests, documented, and validated by Go quality gates and lint. Do not merge without explicit user approval.
