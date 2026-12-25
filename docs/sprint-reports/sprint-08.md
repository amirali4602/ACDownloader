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
