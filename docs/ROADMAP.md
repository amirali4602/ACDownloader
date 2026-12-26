# ACDownloader Roadmap

This roadmap describes intended work. A roadmap item is not implemented merely because it appears here.

| Sprint | Focus | Exit outcome |
| --|---|---|
| 0 | Research, licensing, architecture, repository baseline | Approved architecture, dependency/binary audit, project docs, milestones and issues |
| 1 | Acquisition core hardening | Tested URL discovery, HTTP transfer, safe paths, clear errors and cancellation |
| 2 | Recording inspection | Asset manifest, fixture-grounded XML evidence and local FFprobe stream inspection |
| 3 | Evidence correlation | Establish timestamp semantics and correlate only explicitly supported facts; completed in PR #16 |
| 4 | Evidence-driven processing plans, MP4/MKV export and validation | Deterministic safe strategy selection followed by validated output with stream/duration checks and processing report |
| 5 | Job management | Persistent states, batch continuation, retry and safe resume |
| 6 | CLI workflows | Download, process, inspect, validate, retry, batch and configuration commands |
| 7 | Desktop GUI | Wails + React/TypeScript UI using shared application services |
| 8 | Integration testing | Fixture suite and Windows/Linux/macOS CI coverage |
| 9 | Packaging and releases | Reproducible builds, audited dependencies, release assets and installation docs |
| 10 | Optional AI features | Opt-in transcription, summaries, categorization and searchable transcripts |

## Release direction

- Use annotated SemVer tags for software releases, not sprint labels.
- First usable preview: v0.1.0, after core download and validation acceptance gates.
- Use v0.x patch releases for preview fixes and minor releases for preview features.
- v1.0.0 only after documented stable behavior, cross-platform tests and licensing review.
- Never ship embedded third-party binaries until redistribution obligations are documented.


## Sprint 4 implementation notes

Issue #17 provides the pure evidence-driven planner. Issue #18 adds the independent safe FFmpeg execution and validated-output lifecycle. The two layers intentionally remain separate: the planner does not execute processes, and the media adapter does not infer segment ordering or synchronization. Sprint 4 remains in progress until the Issue #18 implementation is accepted and its final CI evidence is recorded.


## Current sprint status — 2026-12-22

- Sprint 4 is complete: Issue #17 planner and Issue #18 safe FFmpeg execution/output validation are merged.
undefined

- Byte-range resume follow-up: [Issue #22](https://github.com/amirali4602/ACDownloader/issues/22), requiring validator and Content-Range correctness.


## Sprint 5 progress — 2026-12-22

- Issue #20 persistent job management merged in PR #21 (`e9259de10dd012790656ebedaedd21ed0e7fa47f`).
- Issue #22 validator-safe byte-range resume is in progress in [PR #23](https://github.com/amirali4602/ACDownloader/pull/23).
- Resume is allowed only with explicit byte-range support and a matching strong ETag or Last-Modified validator. Content-Range must match the exact local partial offset and original total.
- Server range rejection, ignored Range, validator changes and malformed partial responses trigger a safe full restart; never append based on file size alone.
- GitHub Actions is used for Go tests, race, Windows runtime/cross-build, vet, build and lint.


- PR #23 validation passed on `1fd5fc7c372285286fd74ec4792c51ba35f4cc62`: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51027887388) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51027887335), including race tests and Windows runtime.

## Current authoritative status — 2026-12-22

Sprint 5 is complete: PR #23 / Issue #22 merged at `890a3c1ef1cf73cab89ac028ecbbc413dec20214`. Post-merge [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51038397963) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51038397899) passed on that exact SHA.

Sprint 6 is active. Issue #24 is implemented in progress through [draft PR #25](https://github.com/amirali4602/ACDownloader/pull/25), branch `feat/sprint-06-app-download-service`. The shared download service is used by both sequential and concurrent CLI acquisition. Cobra retains prompts and presentation; overwrite retry, public flags, URL-file parsing and URL redaction have regression tests. PR #25 remains draft pending final exact-head CI and review.

Next Sprint 6 tasks after Issue #24: process-existing-assets and inspect/validate commands; retry/resume and batch-manifest workflows; configuration and command help. Each must be separately scoped. GUI remains Sprint 7. Do not infer or implement unsupported FLV/F4V reconstruction.


## Sprint 6 authoritative update — 2026-12-22

Issue #24 / PR #25 is complete and merged at `a507b975e559f62941d615b9a1c390510b9da1a4`; post-merge Go quality gates (run 51060496361) and lint (run 51060496340) passed. The shared download application service is now the acquisition boundary used by the CLI.

Issue #26 is the next focused task: expose the existing local inspection pipeline through a read-only CLI command. It is in draft PR #27 on `feat/sprint-06-read-only-inspect`. Subsequent tasks should separately cover process-existing-assets / safe MP4 validation, retry/resume and batch manifests, then configuration. No FLV/F4V reconstruction should be enabled without authoritative ordering, clock mapping, stream identity and synchronization evidence.


## Sprint 6 authoritative update — 2026-12-22

PR #25 / Issue #24 and PR #27 / Issue #26 are merged. Current `main` is `e40ad3b052bea268265d48978c017bcddbc02cef`. PR #27's post-merge Go quality gates [51083376864](https://github.com/amirali4602/ACDownloader/actions/runs/51083376864) and lint [51083376846](https://github.com/amirali4602/ACDownloader/actions/runs/51083376846) passed on that exact SHA.

The shared download application service and read-only `inspect` CLI are complete. Next is [Issue #28 — plan-gated validation for existing local media assets](https://github.com/amirali4602/ACDownloader/issues/28). Keep it non-destructive: validate only a plan-authorized, unambiguous MP4 with explicit expectations; do not invoke FFmpeg or publish outputs. Broader process-existing-assets work must be separately scoped after validation semantics are established. FLV/F4V reconstruction remains blocked without authoritative ordering, clock mapping, stream identity and synchronization evidence.


## Sprint 6 — Issue #28 in progress (2026-12-22)

[Issue #28](https://github.com/amirali4602/ACDownloader/issues/28) is being implemented in [PR #28](https://github.com/amirali4602/ACDownloader/pull/28), branch `feat/sprint-06-plan-gated-validation`. It adds a non-destructive validation boundary for one MP4 selected by the current processing plan. Explicit container and stream-count expectations are required; ambiguity and unsafe paths fail closed. The implementation uses FFprobe only and does not invoke FFmpeg or publish outputs.

Code head `0685b161c473c6bbcdea04af34ea2cd1cce4d7f2` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51087091333) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51087091182) on that exact SHA before this documentation refresh. Verify CI again on the latest PR head. PR #28 is ready for review and remains unmerged; never merge without explicit user approval.


Issue #28 latest implementation checkpoint: head `13d4929af4dac71821b9c6d91b47336733c03abb` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51088606867) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51088606880) on the exact SHA. Candidate path normalization and symlink/non-regular preflight now happen before inspection and are rechecked before FFprobe. PR #28 remains draft/unmerged; reverify after documentation commits.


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


## Sprint 6 — Issue #30 in progress (2026-12-23)

[Issue #30](https://github.com/amirali4602/ACDownloader/issues/30) adds a byte-preserving publication path for one plan-authorized MP4 from existing local assets. The current branch introduces media/app/CLI layers and deterministic tests. It validates source and staged output with FFprobe, hashes source and staged bytes, uses bounded cancellable copy and temporary sibling publication, and requires explicit overwrite. It does not transform media or enable FLV/F4V reconstruction. Exact-head CI and review remain pending.


## Issue #30 / PR #31 verification checkpoint (2026-12-23)

[PR #31](https://github.com/amirali4602/ACDownloader/pull/31) implements byte-preserving publication of a single plan-authorized MP4. Code head `d27d3f579b5b2bc5d43a85d9ffb235c670f44d85` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51338113937) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51338113895), including Windows runtime tests and cross-compilation. PR is ready for review and remains unmerged. The documentation checkpoint commit requires fresh exact-head CI before marking ready.


## Sprint 6 completion — validated MP4 publication (2026-12-23)

[Issue #30](https://github.com/amirali4602/ACDownloader/issues/30) and [PR #31](https://github.com/amirali4602/ACDownloader/pull/31) are complete. PR #31 merged to `main` as `33614e4b8f27210a5d20e8a64faef2f57ad371f0`; Issue #30 is closed. The new `publish-mp4` CLI workflow copies only the single MP4 authorized by a fresh complete processing plan. It requires explicit FFprobe expectations, validates source and staged copy, verifies SHA-256 and byte count, uses bounded cancellable temporary-sibling publication, and requires explicit overwrite. It does not transform media or enable FLV/F4V reconstruction.

Post-merge [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51349963219) passed on the exact merge SHA. [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51349963195) had passed Linux tests and Windows downloader runtime; Windows cross-compilation was still running at the last check. Refresh before recording final success.

No open issues were returned by the live repository query after Issue #30 closed. Before further implementation, inspect the roadmap and open PR/issue state and create a narrowly scoped next task with explicit acceptance criteria. FLV/F4V reconstruction remains blocked until authoritative ordering, clock mapping, stream identity and synchronization evidence exists.


## Sprint 6 — persistent CLI job history (Issue #32 / PR #33)

[Issue #32](https://github.com/amirali4602/ACDownloader/issues/32) is being implemented in [PR #33](https://github.com/amirali4602/ACDownloader/pull/33), branch `feat/sprint-06-persistent-cli-job-history`. The scope connects the existing JSON job store to CLI downloads and adds read-only `jobs list` and `jobs show <job-id>` commands. The root `--jobs-dir` flag overrides the default per-user config path. Acquisition status is persisted separately from processing; successful download leaves processing pending. URLs are sanitized and raw error messages are not persisted.

Interactive overwrite retries reuse one job ID and verify the retry URL matches the stored sanitized URL. Batch association and continue-after-failure behavior remain intact. This issue does not add new retry scheduling/resume behavior or processing execution.

PR #33 is open, ready for review, and unmerged. Validate Go quality gates and lint against the exact final PR head before review. Never merge without explicit user approval.

## Authoritative roadmap update — 2026-12-23

Sprint 6 CLI workflows are implemented through [PR #33](https://github.com/amirali4602/ACDownloader/pull/33), merged at `c46dbf663af2035422eced32b23baeead89962af`. Issue #32 is closed. Current CLI surface includes download, inspect, validate, publish-mp4 and read-only job history commands. The persistent job history integration records acquisition separately from processing; a successful download leaves processing pending.

The next planned phase is Sprint 7 (desktop GUI). [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) proposes a narrow first vertical slice: Wails + React/TypeScript desktop shell with a read-only Jobs screen backed by the existing application history service and JSON store. This is a proposal only; implementation must not start until the user confirms the scope. Download controls, retry/resume controls, media processing, authentication and SQLite migration are explicitly excluded.

Post-merge lint passed on PR #33 merge SHA: [run 51359098494](https://github.com/amirali4602/ACDownloader/actions/runs/51359098494). Go quality gates [run 51359098479](https://github.com/amirali4602/ACDownloader/actions/runs/51359098479) were still running at the last checkpoint; refresh before recording final success.


## Sprint 7 — Wails desktop job history (Issue #34 / draft PR #35)

The user approved [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34). Its first vertical slice is in [draft PR #35](https://github.com/amirali4602/ACDownloader/pull/35), branch `feat/sprint-07-wails-job-history`.

The implementation introduces a separate Go 1.26 desktop module with Wails v3.1.0, preserving the root CLI's Go 1.25 module. The React/TypeScript UI is read-only and calls the existing `internal/app.JobHistoryService` through a thin adapter. The view omits URLs, local paths and raw diagnostics and shows acquisition and processing independently. Refresh, selection, loading, empty and safe error states are included.

CI checks frontend behavior/type-check/build and Go adapter tests on Ubuntu, plus a native Windows build. The root Go quality gates and lint also run on the PR. Last fully validated implementation checkpoint is `76629bf625874755e1e45310f47bacedde4ed2b2`; the branch now also contains documentation-only synchronization commits. Refresh the live PR head and verify workflows before further changes. All three workflows passed on exact PR head `76629bf625874755e1e45310f47bacedde4ed2b2`: [Desktop](https://github.com/amirali4602/ACDownloader/actions/runs/51368701288), [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51368701230), and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51368701193). The native Windows binary compiled successfully. An interactive GUI startup smoke test remains a manual acceptance check.

Remaining acceptance work: inspect the final diff, verify binding generation and native Windows startup where an interactive environment is available, document any platform limits, and ask before marking ready or merging. The issue excludes download controls, retries, media processing, authentication, SQLite and reconstruction.

## Sprint 7 acceptance update — 2026-12-24

Sprint 7 Issue #34 is closed as completed after the project owner confirmed the Windows x64 preview launches and the Jobs screen renders correctly. PR #35 is open and ready for review, not merged. The PR contains the Wails + React/TypeScript read-only job-history desktop vertical slice and a 30-day Windows x64 Actions preview artifact. The preview artifact was independently inspected and its executable checksum verified. Go quality gates, lint and the Desktop workflow all passed on implementation head `0096b5ad9468c078d2c1df284742a39ff2a4a91f`; run fresh exact-head checks after this documentation-only sync. A permanent versioned release remains gated on explicit user approval to merge/release.

## Sprint 7 — post-merge status (2026-12-24)

Sprint 7 PR #35 has been merged. Merge commit/current main checkpoint: `f6f2c35acf0355c6543838af6617045a955f6648`. Issue #34 is closed, and the project owner confirmed the Windows x64 preview launches and the Jobs screen works. All five post-merge checks passed on the exact merge SHA: frontend-and-adapter, golangci-lint, windows-downloader, test and windows-native-build ([Desktop](https://github.com/amirali4602/ACDownloader/actions/runs/51600038298), [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51600038376), [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51600038481)). The Actions ZIP is still a temporary preview artifact. A permanent versioned Windows GitHub Release is a separate step and requires explicit user confirmation.


## Authoritative roadmap update — 2026-12-25

Sprint 7 is complete: [PR #35](https://github.com/amirali4602/ACDownloader/pull/35) merged and the project owner confirmed the Windows app launches and renders the Jobs screen. The read-only history screen was a foundation, not the final desktop product.

The remaining delivery sequence is now:

| Phase | Focus | Exit outcome |
|---|---|---|
| Sprint 8 | Desktop acquisition workflow | Add recording URL, create persisted job through shared application service, show acquisition status/progress, cancel safely, retain processing separation |
| Sprint 9 | Desktop processing workflow | Expose the existing inspect/validate/publish pipeline in the GUI and orchestrate supported canonical-MP4 processing without speculative reconstruction |
| Sprint 10 | Integration and fixture testing | Exercise acquisition and processing end to end across representative fixtures and supported platforms; preserve recording-structure limits |
| Sprint 11 | Packaging, releases and documentation | Reproducible CLI and desktop release assets, checksum verification, SemVer tags, installation/testing docs and licensing review |
| Sprint 12 (optional) | AI-assisted features | Opt-in transcription, summaries, categorization and transcript search |

### Sprint 8 — Desktop acquisition (in progress)

- [Issue #36](https://github.com/amirali4602/ACDownloader/issues/36) is implemented in draft [PR #39](https://github.com/amirali4602/ACDownloader/pull/39), branch `feat/sprint-08-desktop-download-jobs`.
- The Wails UI now has a recording URL form and uses the existing tracked `internal/app.DownloadService`; it does not duplicate acquisition logic.
- The adapter persists a sanitized pending job before network work, emits safe job/progress events, supports context-backed cancellation and shutdown cleanup, rejects duplicate active URLs and caps desktop concurrency at two.
- The frontend refreshes active jobs, shows video-transfer byte progress only where available, and leaves processing as a separate stage.
- Exact-head CI, final review and manual Windows acquisition smoke test remain pending. Do not merge without explicit user approval.
- Retry scheduling, byte-range resume, processing execution and FLV/F4V reconstruction are not in this issue. Sprint 9 is the next user-facing phase: wire the existing evidence-driven inspection, validation and byte-preserving publication capabilities into the desktop and add an explicit processing workflow for supported canonical MP4s. Do not promise generic reconstruction for unsupported recording structures.

### Windows desktop release asset workflow

- [Issue #37](https://github.com/amirali4602/ACDownloader/issues/37) is implemented in [PR #38](https://github.com/amirali4602/ACDownloader/pull/38), branch `ci/windows-desktop-release-assets`.
- The workflow is triggered only by a published `v*` GitHub Release, checks out the exact release tag, builds and tests the Wails Windows x64 app, verifies the ZIP and SHA-256, then uploads the ZIP and checksum manifest to the existing GoReleaser release.
- It does not create tags or publish releases. Exact-head validation and PR review remain pending.
- A permanent versioned release should be published only after the product acceptance gates are satisfied and the project owner explicitly approves the release.


## Live roadmap checkpoint — 2026-12-25

- Sprint 7 is complete and manually verified by the project owner.
- Sprint 8 is in progress in draft [PR #39](https://github.com/amirali4602/ACDownloader/pull/39), Issue #36. Desktop acquisition now has URL submission, persisted shared-service jobs, live state/progress, context cancellation, duplicate protection and a two-job cap. Exact-head CI is being rerun after fixing a frontend nullable-progress type error and a Go formatting issue. Windows manual acquisition testing is still outstanding.
- Release automation [PR #38](https://github.com/amirali4602/ACDownloader/pull/38) / Issue #37 is merged/closed. It attaches a verified Windows desktop ZIP to an already-published versioned release; no version tag/release has yet been published.
- Sprint 9: desktop processing workflow; Sprint 10: end-to-end fixtures and cross-platform integration; Sprint 11: packaging/permanent releases; Sprint 12: optional AI-assisted features.
- Never enable speculative FLV/F4V reconstruction or merge/publish without explicit user approval.


## Final Sprint 8 checkpoint — 2026-12-25

- Desktop acquisition implementation and exact-head CI are complete on PR #39 head `3240577e796e5a4cab0717a2231789bb086b593b`; Desktop, Go quality-gates and lint all pass.
- A verified Windows x64 preview is available from [Actions run #51791321334](https://github.com/amirali4602/ACDownloader/actions/runs/51791321334). The project owner must complete the manual smoke test before Sprint 8 is accepted or PR #39 is merged.
- Sprint 9 begins after acceptance/merge: desktop processing workflow with inspection, evidence-backed planning, plan-gated validation and validated MP4 publishing. Keep acquisition and processing separate; do not invent media synchronization or segment ordering.


## Sprint 9 live implementation — 2026-12-26

- Sprint 8 PR #39 is merged; Issue #36 is closed. Owner confirmed the Windows acquisition workflow works. Post-merge Desktop, Go quality gates and lint all passed on main SHA `8a81d1bf23ac40ce1ea0c94067be4e3c97f398e6`.
- Sprint 9 is active in Issue [#40](https://github.com/amirali4602/ACDownloader/issues/40) and draft PR [#41](https://github.com/amirali4602/ACDownloader/pull/41), branch `feat/sprint-09-desktop-processing-workflow`.
- The first implementation wires existing shared inspection, plan-gated validation and byte-preserving publication services into a separate desktop processing adapter and React workspace. It presents inventory, media facts, plan reasons and safe diagnostics; requires explicit stream-count expectations; and writes validated MP4 copies to `Downloads/ACDownloader/Published/<job-id>/`.
- Processing state is persisted independently. Publication cancellation and normal-shutdown cleanup are supported; stale running processing is recovered as interrupted before retry.
- Exact-head CI is pending for the latest PR head. Do not mark Sprint 9 accepted or merge until all three workflows pass on the final SHA, a Windows preview is verified, and the owner completes manual testing.
- FLV/F4V reconstruction remains blocked unless future authoritative evidence supports a safe strategy. No guessed ordering, stream identity, clock mapping or synchronization.
- Sprint 10 remains end-to-end fixture/platform integration; Sprint 11 packaging and permanent releases; Sprint 12 optional AI. No tags/releases exist yet.

## Final Sprint 9 implementation validation — 2026-12-26

- Validated implementation commit: `0a898482dcb6480e111bd46762a995f2b8daef47`.
- Exact-commit workflows all passed: Desktop (Wails + React) run [52000932675](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675), Go quality gates [52000932658](https://github.com/amirali4602/ACDownloader/actions/runs/52000932658), and lint [52000932636](https://github.com/amirali4602/ACDownloader/actions/runs/52000932636).
- Desktop run passed Wails binding generation, 10 frontend behavior tests, TypeScript build, Go formatting, race tests for history/acquisition/processing, vet, dependency license audit, Windows x64 native build, packaged ZIP checksum verification and artifact upload.
- Windows preview artifact: `ACDownloader-Windows-x64`, artifact ID `17932707044`, 5,103,789 bytes, archive SHA-256 `992ec62e31d1c7759fddee71ef0d81a2b486a8cc5c2eeb8339276c9e1aa1ae8c`, expires 2027-01-25. Download from [successful Actions run](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675).
- The desktop processing adapter now returns a deliberately narrow `InspectionView`: asset manifest, XML evidence count, allowlisted media facts, evidence plan and safe diagnostics. Raw XML evidence and correlation payloads remain inside Go and are not serialized to the frontend.
- PR #41 remains draft and unmerged. Issue #40 remains open until the project owner completes the manual Windows smoke test and explicitly approves merge.
- Manual Windows acceptance remains outstanding: inspect a completed download, verify unsupported FLV/F4V remains blocked, validate and publish a supported single-MP4 case with explicit stream expectations, verify source preservation, overwrite protection, cancellation and persisted stage separation.
