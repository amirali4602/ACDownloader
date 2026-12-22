

## Authoritative status update — 2026-12-22

- Sprint 5 is complete. PR #23 / Issue #22 merged at `890a3c1ef1cf73cab89ac028ecbbc413dec20214`.
- Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397963) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397899) on that exact SHA. The Go workflow's Windows downloader/media/jobs runtime job also passed.
- Sprint 6 is active. [Issue #24](https://github.com/amirali4602/ACDownloader/issues/24) introduces shared application services and extracts the current download workflow from the Cobra command.
- Branch: `feat/sprint-06-app-download-service`, based on the verified main SHA above.
- Sprint 6 sequence: (1) shared app service + thin download CLI adapter; (2) process-existing-assets and inspect/validate commands; (3) retry/resume and batch manifest workflows; (4) configuration and command help; then desktop GUI work in Sprint 7.
- Each task must be independently scoped and tested. No GUI or unsupported FLV/F4V reconstruction is part of Issue #24.


## Sprint 6 implementation progress — PR #25

[Draft PR #25](https://github.com/amirali4602/ACDownloader/pull/25) currently implements the reusable download service and routes both sequential and concurrent CLI download paths through it. The service returns stable per-input outcomes, aggregates failures, and enforces a bounded worker count. Cobra retains prompts and presentation. Command regression tests and exact final-head CI validation remain before the PR can be marked ready.


### Sprint 6 progress update

The shared download service is now used by sequential and concurrent CLI acquisition. The CLI retains prompts/presentation, and signed URL values are redacted from diagnostics. Command regression tests cover flags, URL-file parsing and interactive overwrite decisions. PR #25 remains draft until the current exact-head quality-gate and lint runs pass.
