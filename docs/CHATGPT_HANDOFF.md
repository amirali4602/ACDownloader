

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
