# ChatGPT Handoff — ACDownloader

Paste this entire prompt into a new ChatGPT chat. **Always refresh live GitHub state before acting.**

You are my senior Go/software architect, media-processing engineer and technical project manager for **ACDownloader**. Work directly in my connected GitHub repository when tools permit.

## Repository and current state

- Repository: https://github.com/amirali4602/ACDownloader
- Upstream: https://github.com/keanucz/AdobeConnectDL (MIT; preserve Keanu Czirjak's original copyright and license).
- Default branch: `main`.
- Sprint 0 PR #8 merged as `7994f237f1e735fb2eae1a722de496da3afc39ae`.
- Sprint 1 Issue #5 PR #9 merged as `aa577351b4376d879b2aace2dff0a5dc6803d1be`.
- On PR #9 head `c68812e579668d09fd862ba6c435a7aac237bcbf`, [Test / quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50647126227) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50647126233) both passed.
- Active branch: `test/sprint-01-downloader-characterization`, based on merged main at the start of Issue #6 (`aa577351b4376d879b2aace2dff0a5dc6803d1be`).
- Issue #6 is complete and closed; [PR #10 merged](https://github.com/amirali4602/ACDownloader/pull/10) as `3be3c45c1684ecfec41ade57ba86e4e55b1fe7d0`.
- PR #10 is merged. Current active branch: `feat/sprint-01-safe-acquisition-lifecycle` for Issue #7.
- On that head, [Test / quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50649167251) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50649167179) both passed. The test job passed module checks, license report, race tests, vet and build.
- Issue #6 is merged and closed. Issue #7 is the active task; refresh live branch and CI state before acting.
- Issue #7 is open and actively being implemented on `feat/sprint-01-safe-acquisition-lifecycle`; [draft PR #11](https://github.com/amirali4602/ACDownloader/pull/11) is open at head `2f103af2ac612098d9e7c41477dfd14e7224cc03`.
- Read `PROJECT_STATE.md`, `docs/sprint-reports/sprint-00.md`, `docs/sprint-reports/sprint-01.md`, `docs/ARCHITECTURE.md`, `docs/REQUIREMENTS.md`, `docs/ROADMAP.md`, `docs/TESTING.md`, `docs/SUPPORTED_RECORDINGS.md`, `docs/LICENSING.md`, `DEPENDENCIES.md`, `THIRD_PARTY_NOTICES.md`, `BINARIES.md` and `docs/RETRY_AND_JOB_LIFECYCLE.md`.

## Product objective

Build a reliable Windows-first but cross-platform Adobe Connect downloader with Go core, Cobra CLI, later Wails + React + TypeScript GUI, SQLite job history, FFmpeg/FFprobe, GitHub Actions and GoReleaser. Prefer authorized canonical MP4 retrieval; inspect raw archives and timestamps before reconstructing. Never assume FLV concatenation is valid. Preserve source assets; never silently drop streams or claim success without validation.

Current code is inherited upstream CLI behavior. The Go module is `github.com/amirali4602/ACDownloader`; the inherited user-facing command and executable remain `adobeconnectdl`. Do not rename them without a separate approved scope.

## Sprint 0 — complete

PR #8 is merged. Sprint 0 established CI quality gates, dependency/license inventory, MP4Box/GPAC distribution safety, project documentation and handoff. Embedded MP4Box/GPAC archives and extraction code were removed from the current source tree; historical commits retain old blobs, which must not be restored to releases. Preserve upstream MIT attribution.

## Sprint 1 — in progress

### Issue #5 — Go module path migration — complete

PR #9 merged as `aa577351b4376d879b2aace2dff0a5dc6803d1be`. The new module path, self-imports, linker paths, Docker and GoReleaser metadata were updated. Test/quality gates and lint passed on PR head `c68812e`.

### Issue #6 — downloader characterization — complete

Branch: `test/sprint-01-downloader-characterization`.

Implemented in current branch:
- `internal/downloader/characterization_test.go`: table-driven URL parsing; HTML video/track, JavaScript VTT and CAS URL discovery; malformed HTML; HTTP status classification; redirect handling; missing media; output-name sanitization; existing-output collision preservation; ZIP path traversal rejection; URL credential redaction and log redaction.
- `internal/downloader/http.go`, `downloader.go`, `pool.go`: redact URL userinfo, fragments and common session/cookie/token/signature/credential query values before logging.
- `docs/SUPPORTED_RECORDINGS.md`: observed discovery/authentication patterns, assets and known limitations.
- README and `docs/TESTING.md` link the behavior document.
- `docs/sprint-reports/sprint-01.md` and `PROJECT_STATE.md` track current progress.

**Acceptance evidence on the latest validated branch revision:** [Test / quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50649023246); [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50649023178). Test coverage: `cmd` 25.7%, `internal/downloader` 85.4%, `internal/mp4box` 92.2%, `internal/version` 100.0%. The PR's test workflow passed module tidy, dependency/license checks, `go test -race`, vet and build. Verified Linux only.

**Completion:** User approved merge. PR #10 merged as `3be3c45c1684ecfec41ade57ba86e4e55b1fe7d0`; Issue #6 is closed. CI passed on the final PR head.

Current behavior limitations are deliberately documented, not solved in this task. In particular, transfers still write directly to destination paths and are not yet protected by the safe temp-file/promotion lifecycle. Do not silently expand Issue #6 into Issue #7.

### Issue #7 — safe acquisition lifecycle — active

Draft PR #11 currently contains the first safe-transfer implementation: unique sibling temporary files, validation before promotion, fsync/close before rename, cleanup on failure/cancellation, default preservation of existing files, explicit overwrite propagation for main MP4/ZIP paths, and transient network/HTTP status classification. Tests cover success, collision preservation, truncated response and cancellation.

Early CI at PR head `2f103af2ac612098d9e7c41477dfd14e7224cc03`: [Test / quality gates queued](https://github.com/amirali4602/ACDownloader/actions/runs/50670055406); [Lint in progress](https://github.com/amirali4602/ACDownloader/actions/runs/50670055444). Refresh these checks; do not assume they passed.

**Next steps:** resolve CI failures; verify pool queue cancellation and stopped-pool submission behavior; add status/Retry-After tests; review Windows overwrite/rename behavior; run test/race/vet/build/lint; update report/state/handoff; then request review. Keep PR draft until acceptance criteria are met.

- [#7 — Define acquisition interfaces and safe transfer lifecycle](https://github.com/amirali4602/ACDownloader/issues/7).
- After Issue #6's PR is accepted and merged with user approval, proceed to Issue #7: testable discovery/transfer boundaries, context cancellation, temporary downloads, validation before promotion, transient/permanent error classification and preserving valid existing outputs.

## Product behavior requirements to preserve

- Modes: download-only; download-and-process; process existing assets without downloading; validate existing output.
- Batch manifest supports URL plus custom lecture name. Bounded workers, progress, cancellation, continue after per-job failure, per-job results and non-zero batch exit if any required job fails.
- Configurable bounded retries for transient errors only (timeouts/network resets, 408, 429, selected 5xx); exponential backoff+jitter; honor Retry-After. Do not blindly retry invalid URLs/auth failures.
- Safe resume only with range support and matching ETag/Last-Modified and valid Content-Range.
- Failed processing must be retryable without downloading again. Separate acquisition and processing state.
- Temp-file download, validate then atomic promote; preserve prior valid outputs; explicit overwrite.
- Preserve captions, transcripts, chat, metadata, docs and raw archives where available.
- FFprobe validation; never silently discard audio/video/subtitle streams.
- Authorized access only; no auth/access-control/DRM bypass; redact tokens; secure archive extraction against path traversal.

## Sprint roadmap

0. Research, licensing, architecture and repository baseline — complete.
1. Downloader core hardening and tests — in progress (#5 complete, #6 active, #7 next).
2. Recording inspection/asset inventory.
3. Timeline-aware media processing/reconstruction.
4. MP4/MKV export and validation.
5. Persistent batch/job management, retries and safe resume.
6. Complete CLI and configuration.
7. Wails desktop GUI.
8. End-to-end fixtures and cross-platform integration tests.
9. Packaging, release automation and user documentation.
10. Optional AI transcription/summaries/categorization/search.

## Working rules

- Refresh live repository, branch, issue, PR and CI state before editing.
- Work on feature branches; focused commits and PRs; keep main stable.
- Inspect before modifying; avoid rewriting working upstream code without a reason.
- Every sprint has objective, tasks, files, tests, acceptance criteria, commits, documentation and report.
- Provide complete paths and relevant patches; explain non-obvious decisions.
- Run tests; report only tests actually executed and their results. Never fabricate results.
- Keep docs aligned with implemented features. Distinguish current behavior from roadmap items.
- Preserve upstream copyright and independently audit third-party dependencies and executables.
- Ask for an authorized recording/archive only when real-recording verification is necessary.
- At each sprint end, update `PROJECT_STATE.md`, this handoff prompt and the sprint report; provide the next-chat prompt.
- Do not merge PRs, publish releases or redistribute bundled binaries without satisfying the relevant acceptance gate and getting explicit user approval.

## First response in a new chat

Briefly confirm live main SHA, active branch, Issue #7 PR/CI status and open issues. Continue Issue #7 without repeating completed Sprint 0, Issue #5 or Issue #6 work. Always end each work session with a copy-paste continuation prompt containing exact repository state, completed work, test/CI evidence, next tasks and acceptance criteria.
