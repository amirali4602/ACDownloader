# Sprint 8 — Desktop acquisition workflow

**Status:** In progress — Issue #36 / draft PR #39.

## Objective

Extend the Sprint 7 Wails desktop foundation so users can create and manage real acquisition jobs from the GUI. The desktop must call the same application service and persistent job store as the CLI; it must not duplicate downloader logic.

## Current implementation checkpoint

- Issue: [#36 — Add desktop recording download jobs and live acquisition status](https://github.com/amirali4602/ACDownloader/issues/36).
- Branch: `feat/sprint-08-desktop-download-jobs`.
- Draft PR: [#39](https://github.com/amirali4602/ACDownloader/pull/39).
- Current implementation is under exact-head CI validation; refresh the PR head before recording workflow results.

### Backend

- Added `desktop/acquisition.Service`, which creates a sanitized pending job in the shared JSON store before starting acquisition.
- Delegates to the existing `internal/app.DownloadService` / `DownloadBatch` with the persisted job ID, preserving the existing tracked acquisition lifecycle.
- Raw recording URLs are retained only in the active in-memory request. Persisted job URLs and emitted event payloads do not include query values or fragments.
- Added safe job-update and progress event payloads. Progress is based on the downloader's existing video byte callback; unknown totals remain indeterminate.
- Added context-backed cancellation, normal-shutdown cancellation/waiting, duplicate-active-URL rejection and a two-active-job limit. The shared app service exposes an OnJobStarted callback after persisting running state; the desktop adapter waits for it before returning the new job to the UI.
- Progress events are throttled; progress snapshots are removed when the job finishes.
- The desktop defaults to the current user's `Downloads/ACDownloader` directory.

### Frontend

- Added an Add a recording form and Start download action.
- Added active-job refresh/polling, acquisition progress display and Cancel download for running jobs.
- Added Wails event subscriptions with cleanup and retained separate acquisition/processing status.
- Updated frontend tests for submission, cancellation and safe error states.

### Documentation and CI

- Updated root README, desktop README, Windows testing guide and architecture notes.
- Desktop CI now tests/race-checks and vets both `desktop/history` and `desktop/acquisition`, and verifies Go formatting.
- Windows preview packaging remains part of desktop CI; a manual Windows smoke test is still required.

## Safety and scope boundaries

- A successful acquisition remains processing-pending.
- No retry scheduler, byte-range resume, processing execution, FFmpeg reconstruction or SQLite migration is added here.
- Do not infer FLV/F4V segment ordering, clock mapping, stream identity or synchronization.
- The raw session-bearing URL must never appear in DTOs, emitted events, screenshots, logs or documentation.
- A forced process termination cannot guarantee a final persisted state; only normal shutdown can cancel and wait for active work.

## Acceptance still required

- [ ] Exact-head Desktop workflow for the latest PR head passes: frontend tests/build, adapter race tests/vet, Go formatting and native Windows build.
- [ ] Exact-head root Go quality gates and lint pass.
- [ ] Inspect generated Wails bindings and review all changed files.
- [ ] Confirm cancellation is persisted as cancelled through the real tracked application service.
- [ ] Manual Windows test: add authorized recording URL, observe status/progress, cancel a job, restart app and confirm history persists.
- [ ] Verify output location and ensure no URL credentials or local paths are exposed.
- [ ] Update PROJECT_STATE.md, ROADMAP.md and CHATGPT_HANDOFF.md after acceptance.
- [ ] Obtain explicit user approval before merging PR #39.

## Separate release automation

- [Issue #37](https://github.com/amirali4602/ACDownloader/issues/37) is implemented in [PR #38](https://github.com/amirali4602/ACDownloader/pull/38), branch `ci/windows-desktop-release-assets`.
- The new release-published workflow builds the Wails Windows x64 app from the exact published v* tag, verifies the ZIP and SHA-256, then attaches both the ZIP and manifest to the GoReleaser-created release.
- It does not create tags or publish a release. Exact-head CI/actionlint validation and PR review remain required.


## Live implementation checkpoint — 2026-12-25

- Release automation PR #38 is now merged at `3663caf919ba54decb66d60a233bc89ba2ef90c8`; Issue #37 is closed. No versioned tag or release exists yet.
- PR #39 remains draft/open; Issue #36 remains open. Initial exact-head CI failures were diagnosed from logs: TypeScript rejected nullable `progress` accesses in the percentage-rendering branch, and golangci-lint found a gofmt alignment mismatch in `internal/app/download.go`.
- Fix commits: `f08ccc55ed7e2983dae6f2802337228dc9502079` uses null-safe progress byte fallbacks; `76caf9302b1683d91e28b9402d697f001e8c4de3` applies gofmt alignment. Lint passed on the latter exact SHA; Desktop and Go quality-gates were running at the last poll. Refresh all three on the final PR head before recording acceptance.
- The earlier failing Desktop run had 8/8 frontend behavior tests passing; type-check/build stopped on the nullability error before adapter race/vet/license checks and Windows build/preview packaging. The earlier Go quality-gates workflow passed, including Linux tests and Windows downloader runtime.
- Manual Windows acquisition acceptance is still required. Do not mark Sprint 8 complete or merge until the preview is built, the owner verifies adding/downloading/cancelling/restarting, and explicit merge approval is received.


### Additional credential-persistence hardening

Code review found that the inherited downloader wrote the raw source URL into `metadata.json`. The writer now strips userinfo, query values and fragments before persistence, and `TestWriteMetadataSanitizesSourceURL` protects this boundary. This complements sanitized job records and frontend/event DTOs.

- The same security pass also hardens title-derived output directory names: `.` and `..` (including values that become dot-only after invalid-character replacement) now fall back to `recording`, preventing the remote title from escaping its per-job output directory. Regression cases cover `.`, `..` and `../`.

- A real downloader cancellation regression was found: cancellation before page/asset discovery could be returned as a generic "no assets" error and persisted as failed. `Download` now checks its context before returning no-assets or success, and `TestDownloadReturnsContextCancellationWhenNoAssetsArrive` verifies `context.Canceled` survives this path.


## Final exact-head CI and preview — 2026-12-25

- PR #39 final implementation head at this checkpoint: `3240577e796e5a4cab0717a2231789bb086b593b`.
- Exact-head workflows all passed: Desktop `51791321334`; Go quality-gates `51791321336` (including Linux tests, Windows cross-compilation, vet/build and Windows downloader runtime); lint `51791321352` (including actionlint and golangci-lint).
- Windows preview artifact `ACDownloader-Windows-x64` (artifact ID `17850816415`) was uploaded by the successful Windows native-build job. It includes `ACDownloader.exe`, `TESTING-WINDOWS.md`, `SHA256SUMS.txt`; ZIP integrity and executable checksum verification passed. Executable SHA-256: `5a435baa029ad577b160d841115a72a492bb0f371307ffea6076a7198e11b3b4`. [Open the Actions run and download the artifact](https://github.com/amirali4602/ACDownloader/actions/runs/51791321334). Artifact retention ends 2027-01-24.
- Remaining acceptance gate: owner-run Windows smoke test, especially add URL, persisted job state, progress/indeterminate state, cancellation, duplicate prevention, two-job cap, output location, restart/history, URL redaction and processing remaining pending. Do not merge until feedback and explicit approval.
