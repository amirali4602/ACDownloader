

## Authoritative continuation — Sprint 6 / Issue #24 (2026-12-22)

Sprint 5 is complete. PR #23 / Issue #22 merged into `main` as `890a3c1ef1cf73cab89ac028ecbbc413dec20214`.

Post-merge CI on that exact SHA:
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397963), including the Windows downloader/media/jobs runtime job.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397899).

Sprint 6 first task: [Issue #24 — introduce shared application services and make download CLI a thin adapter](https://github.com/amirali4602/ACDownloader/issues/24).
- Branch: `feat/sprint-06-app-download-service`, based on `890a3c1ef1cf73cab89ac028ecbbc413dec20214`.
- Current implementation is still the inherited monolithic `cmd/download.go`; there is no `internal/app` package yet.
- Extract the download workflow into an injectable application service. Cobra owns argument parsing, interactive overwrite prompts and presentation only. The service must not import Cobra or perform terminal I/O.
- Preserve the existing `download` CLI flags and behavior, propagate context cancellation, retain bounded batch execution and per-recording outcomes, and aggregate failures.
- Use deterministic fakes in service tests; do not require private Adobe Connect recordings or credentials.
- Do not add new processing/inspect/retry commands, configuration format or GUI in Issue #24.
- Update architecture, testing, roadmap, project state, handoff and Sprint 6 report as the implementation evolves.
- Run GitHub Actions Go quality gates, Windows runtime, cross-compilation, vet/build, dependency/license checks and lint on the exact final PR head. Do not claim success without checking run SHA and job conclusions.
- Never merge a PR without the user's explicit approval.

### Required safety constraints

No auth/access-control/DRM bypass; never log session tokens or signed query strings; no inferred FLV/F4V ordering, stream identity, clock mapping or synchronization. Preserve upstream MIT copyright/license and keep source assets safe.

### Next-chat prompt

Continue development of ACDownloader at https://github.com/amirali4602/ACDownloader. First refresh live GitHub state (main SHA, Issue #24, branch, PRs and Actions). Read `PROJECT_STATE.md`, `docs/CHATGPT_HANDOFF.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `docs/TESTING.md`, `docs/RETRY_AND_JOB_LIFECYCLE.md` and the Sprint 5 report. Sprint 5 is complete: PR #23 merged at `890a3c1ef1cf73cab89ac028ecbbc413dec20214`; post-merge Go quality gates run 51038397963 and lint run 51038397899 passed on that exact SHA. Continue Sprint 6 Issue #24 on branch `feat/sprint-06-app-download-service`. Inspect current `cmd/download.go`, downloader APIs and jobs APIs before editing. Extract an injectable reusable download application service under `internal/app`; make Cobra a thin adapter, preserve CLI compatibility, cancellation, bounded batch processing and per-item results. Add deterministic tests and synchronize docs. Use GitHub Actions for tests and verify exact SHAs. Never merge without my explicit approval. Never infer FLV/F4V ordering or synchronization; never bypass Adobe Connect access controls or persist/log credentials. At the end of every session, update the handoff and provide the next continuation prompt.


## Sprint 6 live work update — PR #25

- [Draft PR #25](https://github.com/amirali4602/ACDownloader/pull/25) tracks Issue #24. Branch: `feat/sprint-06-app-download-service`.
- Current branch head at this update: `e564f8a88475bdf7f5adbfb5b75b57a2bf031878` (refresh before acting).
- `internal/app/download.go` now provides an injectable downloader interface, bounded concurrent batch execution, stable per-input result order, per-item errors and aggregate batch errors. Context cancellation is propagated and unstarted items receive cancellation results.
- `cmd/download.go` now routes both concurrent and sequential downloads through `internal/app.DownloadService`; interactive overwrite prompts remain in Cobra.
- Tests cover empty input, stable item ordering, partial failure, cancellation and concurrency bounds.
- PR #25 remains draft. Next: inspect/fix current CI, add command-level regression coverage, review output/overwrite behavior and finalize docs. Do not mark Issue #24 complete or request review until acceptance criteria pass.
- First lint attempts failed on gofmt/golines and WaitGroup modernize checks; fixes were applied. Latest exact-head workflows must be refreshed and checked before claiming success.

### Next-chat continuation prompt

Continue ACDownloader development at https://github.com/amirali4602/ACDownloader. Refresh live GitHub state first. Sprint 5 is complete at main SHA `890a3c1ef1cf73cab89ac028ecbbc413dec20214`; post-merge Go quality gates run 51038397963 and lint run 51038397899 passed on that exact SHA. Continue Sprint 6 Issue #24 and draft PR #25 on `feat/sprint-06-app-download-service`. Refresh PR #25 head SHA and its GitHub Actions runs. Read `PROJECT_STATE.md`, `docs/CHATGPT_HANDOFF.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `docs/TESTING.md`, `docs/sprint-reports/sprint-05.md` and `docs/sprint-reports/sprint-06.md`. Current code adds `internal/app.DownloadService` with bounded batch execution, stable item ordering, cancellation and aggregate errors; `cmd/download.go` routes both concurrent and sequential download workflows through it, keeping prompts/presentation in Cobra. Fix any CI failures, add command-level regression tests for existing flags, URL file input, overwrite prompts and exit status, then verify all checks on the exact final PR head. Keep PR #25 draft until Issue #24 acceptance is complete. Never merge without my explicit approval. Preserve auth/credential safety and never infer FLV/F4V ordering or synchronization. Update docs and provide a continuation prompt at the end of every session.


## Latest Sprint 6 work — CLI compatibility and redaction

The CLI overwrite prompt/retry is now isolated in `downloadOneWithOverwrite`; the service performs the initial attempt and approved retry, while Cobra owns the prompt and output. Tests cover accepted/declined prompts and ensure overwrite is only enabled after approval. Tests also cover the public download flags, URL-file parsing and redaction. CLI diagnostics strip URL userinfo/query/fragment and avoid logging raw error strings. Refresh PR #25's exact head and Actions before any claims; latest checks may still be running. Keep the PR draft until all checks pass and command behavior is reviewed.
