

## Authoritative status update — 2026-12-22 (Sprint 5 complete)

- Current `main`: `890a3c1ef1cf73cab89ac028ecbbc413dec20214` (merged PR #23).
- Sprint 5 is complete: Issue #20 / PR #21 delivered persistent job management; Issue #22 / PR #23 delivered validator-safe HTTP byte-range resume.
- PR #23: https://github.com/amirali4602/ACDownloader/pull/23. Issue #22 is closed.
- Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397963) on the exact merge SHA, including Linux tests/race checks and the Windows downloader/media/jobs runtime job.
- Post-merge [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397899) on the exact merge SHA.
- Safe resume requires explicit byte-range support and a strong ETag or valid Last-Modified validator. Continuations use Range/If-Range and strict Content-Range/validator/body checks; incompatible responses restart from zero. Resume metadata excludes raw URL query values and credentials.
- Sprint 6 has started. [Issue #24](https://github.com/amirali4602/ACDownloader/issues/24) is the first task: introduce a reusable `internal/app` download service and make the Cobra command a thin adapter.
- Implementation branch: `feat/sprint-06-app-download-service`, created from the verified main merge SHA above. No implementation PR has been opened yet.
- Sprint 6 initial scope excludes new inspect/process/retry commands, config-file design and GUI; those follow-up tasks must build on the shared service boundary.
- Keep all future PRs unmerged until the user explicitly approves.


## Sprint 6 implementation update — PR #25 (2026-12-22)

- [Draft PR #25](https://github.com/amirali4602/ACDownloader/pull/25) is open for Issue #24 on `feat/sprint-06-app-download-service`.
- `internal/app.DownloadService` provides an injectable downloader boundary, bounded batch concurrency, stable input-order results, per-item errors and aggregate batch errors.
- Both sequential and concurrent download execution in `cmd/download.go` now delegate through the application service. CLI prompting and presentation remain in Cobra.
- Deterministic service tests cover empty input, mixed outcomes, cancellation and concurrency bounds.
- PR remains draft. Command-level regression tests and exact final-head CI validation are still required. Do not mark Issue #24 complete yet.


## Sprint 6 update — CLI boundary and safe diagnostics

- The sequential interactive overwrite flow now uses a dedicated CLI helper; both the original attempt and an approved retry call the shared application service. Prompt/output remain in Cobra.
- Added regression tests for the existing public download flags, URL-file parsing, overwrite approval/decline and URL redaction.
- CLI logs and failed-URL summaries remove URL userinfo, signed query values and fragments; raw error strings are not emitted to avoid accidental URL leakage.
- PR #25 remains draft pending exact-head CI and final review.
