# ACDownloader — Project State

> Authoritative project status. For a ready-to-paste new-chat continuation prompt, use [docs/CHATGPT_HANDOFF.md](docs/CHATGPT_HANDOFF.md). Update both files as progress changes.

## Repository

- Project: ACDownloader
- Repository: https://github.com/amirali4602/ACDownloader
- Upstream: https://github.com/keanucz/AdobeConnectDL
- Default branch: `main`
- Current work branch: `docs/sprint-00-project-baseline`
- Open pull request: [#1 — Sprint 0 project baseline](https://github.com/amirali4602/ACDownloader/pull/1) (draft; open)
- Always refresh the live PR/branch head before editing; do not rely on a commit SHA copied from an earlier chat or report.
- Baseline upstream commit observed on fork: `dba8401e8599f5dacc4f042707f39681df548770`
- Current sprint: Sprint 0 — research, licensing, architecture and repository baseline
- Sprint status: In progress. Documentation baseline and partial source-level dependency inventory are committed. No new application implementation has started.

## Objective

Build a reliable, cross-platform Adobe Connect recording downloader that can acquire authorized recordings and associated assets, preserve raw inputs, inspect and reconstruct media where technically possible, and produce validated MP4/MKV outputs. A download must not be reported as a successful completed recording if required media reconstruction or validation failed.

The app should support:
- Download only (retain source assets; no media processing).
- Download and process automatically.
- Process/reconstruct an existing download without downloading again.
- Retry failed jobs and reprocess with changed output settings.
- Validate existing outputs.
- Batch jobs with bounded concurrency, per-job status, and continue-on-failure behavior.
- Captions, transcripts, chat, metadata, attachments, and links where present.

Use only recordings the user is authorized to access. Do not bypass Adobe Connect authentication, access controls, or DRM. Never expose session tokens in logs or reports.

## Product and architecture direction

- Core language: Go.
- CLI: Cobra (retain and improve the upstream CLI).
- Desktop GUI: Wails + React + TypeScript, introduced only after stable application services exist.
- Local job/history store: SQLite, introduced when job persistence is designed.
- Media tooling: FFmpeg/FFprobe for inspection, validation, remuxing and transcoding when needed. MP4Box may remain an optional tool for a narrowly defined supported operation.
- CI: GitHub Actions.
- Release automation: GoReleaser, after licensing and packaging review.
- Keep the core independent of the GUI. CLI and GUI should call the same application/service layer.

Prefer Adobe's canonical MP4 when available and authorized. If it is unavailable, inspect the raw archive and metadata before attempting reconstruction. Do not assume FLV files can be concatenated in filename or archive order. Preserve source assets and report unsupported or incomplete reconstruction rather than silently dropping streams.

## Existing upstream baseline

The fork currently contains the upstream Go CLI and its tests:
- `cmd/`: Cobra CLI commands.
- `internal/downloader/`: recording-page parsing, HTTP download, archive extraction, captions, documents and related assets.
- `internal/mp4box/`: MP4Box runner and optional embedded binaries.
- `internal/version/`: version metadata.
- Existing CI workflows: test, lint, build/release.
- Existing module path: `github.com/keanucz/AdobeConnectDL` (must be deliberately migrated before publishing ACDownloader as an independently importable Go module).

The upstream downloader currently prioritizes direct MP4/VTT extraction and downloads the raw ZIP for supplementary assets. This is a useful acquisition baseline, not proof that all Adobe Connect recording variants are handled correctly.

## User workflow and delivery preferences

- Develop and explain one focused task at a time.
- Primary development environment: Windows + PowerShell.
- Give exact file paths and complete relevant file contents or patches.
- Explain why changes are made; avoid unexplained large code dumps.
- Run tests and report actual commands/results. Never claim tests ran when they did not.
- Keep documentation aligned with implemented behavior; label planned features as planned.
- At the end of every sprint, update this file, add a sprint report, and provide a self-contained continuation prompt for the next chat.

## Sprint roadmap

0. Research, licensing, architecture and repository baseline.
1. Harden and modularize the existing acquisition/downloader core.
2. Recording inspection and asset inventory.
3. Media processing and reconstruction pipeline.
4. MP4/MKV export and validation.
5. Persistent batch/job management, retries and resume.
6. CLI workflows and configuration.
7. Desktop GUI.
8. Integration, fixture and cross-platform testing.
9. Packaging, releases and documentation.
10. Optional AI features (transcription, summaries, categorization and transcript search).

## Important quality requirements

- Separate acquisition status from processing status. A successful download with failed processing remains available for retry/reprocessing without re-downloading.
- Retry only transient failures (e.g. network interruption, 408, 429, selected 5xx); do not retry permanent invalid-input or authentication failures blindly.
- Use bounded retries, exponential backoff with jitter, and honor Retry-After where applicable.
- Resume only when HTTP range support and validators (ETag/Last-Modified) establish that the partial file belongs to the same representation.
- Download to temporary files, validate, then atomically promote. Preserve prior valid outputs.
- Batch continues after an individual failure by default, records each outcome, and exits non-zero if any required job failed.
- Validate container/streams/duration with FFprobe; do not infer validity from file existence or extension.
- Protect against path traversal, unsafe archive entries, accidental overwrite, credential leakage and unbounded resource use.
- Make cancellation and cleanup predictable.

## Current blockers / limitations

- GitHub Issues are enabled. Issues #2–#7 are open; PR #1 remains draft/open.
- **Issue #2 — dependency inventory:** `DEPENDENCIES.md` now records 31 declared modules (4 direct, 27 indirect), pinned versions, purposes, repository-level license classifications and upstream license links. MIT, BSD-3-Clause, Apache-2.0 and MPL-2.0 obligations were identified. Still pending: run `go list -m all` with Go 1.25, reconcile the resolved graph, and inspect nested/file-level notices. Do not close #2 yet.
- **Issue #3 — MP4Box/GPAC:** embedded binary provenance, per-platform versions/checksums/build options and LGPL source/relinking obligations remain unresolved. `BINARIES.md` also lists aria2 as GPL v2; its actual presence/use/distribution scope needs inspection.
- **Issue #4 — baseline tests/CI:** no test, vet, build or lint command has executed successfully in this workflow. The test and lint YAML files exist on `main` and the PR branch and include `pull_request` triggers. Added `workflow_dispatch` to `.github/workflows/test.yaml` in commit `c55aafd41f880211346aacd1ae753227fa7989b3`; after that PR update, GitHub still reported zero runs for both `pull_request` and `push`, zero repository workflow runs, and no commit statuses. The connected GitHub Actions workflow lookup returned 404 for workflow files even though the Contents API can read them; the connector exposes no workflow-dispatch action. This does not establish whether Actions is disabled in repository settings or the connected app lacks Actions API permission. Do not claim CI passed.
- Connector does not expose a repository-settings mutation, fork action, or milestone-creation action. No milestones have been created.
- The local execution container reports Go 1.23.2 (below the go.mod requirement of 1.25.0); cloning the repository from this runtime failed at DNS resolution for github.com. Therefore go list -m all, go test, go vet and build have not been executed locally. Remote execution remains blocked until GitHub Actions can be accessed/enabled or a Go 1.25-capable runner is provided.

## GitHub tracking

- [PR #1 — Sprint 0 project baseline](https://github.com/amirali4602/ACDownloader/pull/1)
- [Issue #2 — Go dependency license inventory](https://github.com/amirali4602/ACDownloader/issues/2)
- [Issue #3 — MP4Box/GPAC binary audit](https://github.com/amirali4602/ACDownloader/issues/3)
- [Issue #4 — Baseline Go tests and CI evidence](https://github.com/amirali4602/ACDownloader/issues/4)
- [Issue #5 — Go module path migration (Sprint 1)](https://github.com/amirali4602/ACDownloader/issues/5)
- [Issue #6 — Downloader characterization tests (Sprint 1)](https://github.com/amirali4602/ACDownloader/issues/6)
- [Issue #7 — Acquisition interfaces and safe transfer lifecycle (Sprint 1)](https://github.com/amirali4602/ACDownloader/issues/7)

## ChatGPT continuation prompt

Use [docs/CHATGPT_HANDOFF.md](docs/CHATGPT_HANDOFF.md) as the single compact prompt to paste into every new ChatGPT chat. It instructs the next chat to verify live GitHub state first, read the project docs, and resume the next unfinished Sprint 0 task without repeating discovery.

## Current next action

Continue Sprint 0 in order: finish #2 by running `go list -m all` with Go 1.25 and reconciling nested notices; then complete #3's embedded-binary audit and #4's actual test/CI evidence. Modernize the README only after verified behavior and audit status are clear. Do not begin Sprint 1 until Sprint 0 acceptance checks are met.
