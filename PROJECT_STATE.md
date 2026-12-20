# ACDownloader — Project State

> Authoritative project status. The compact continuation prompt is [docs/CHATGPT_HANDOFF.md](docs/CHATGPT_HANDOFF.md). Keep this file, the handoff and sprint reports synchronized.

## Repository

- Project: ACDownloader
- Repository: https://github.com/amirali4602/ACDownloader
- Upstream: https://github.com/keanucz/AdobeConnectDL
- Default branch: `main`
- Sprint 0 baseline PR: [#1 — merged](https://github.com/amirali4602/ACDownloader/pull/1)
- Sprint 0 completion PR: [#8 — CI, dependency cleanup and distribution safety](https://github.com/amirali4602/ACDownloader/pull/8)
- Latest product merge: PR #11 merged as `8d2c5ed9f320540115241b9ed0ff9449d623c4b4`. Latest `main` baseline for Sprint 2: `1b2a0053c8bef20270daeb136aaa5b8f794aa207`.
- Sprint 0 status: **Complete; PR #8 merged into `main` as `7994f237f1e735fb2eae1a722de496da3afc39ae`.**
- Sprint 1 Issue #5: **Complete; PR #9 merged into `main` as `aa577351b4376d879b2aace2dff0a5dc6803d1be`.** Test/quality gates and lint passed on PR head `c68812e`.
- Sprint 1 Issue #6: complete; [PR #10 merged](https://github.com/amirali4602/ACDownloader/pull/10) as `3be3c45c1684ecfec41ade57ba86e4e55b1fe7d0`; Issue #6 closed.
- Sprint 1 Issue #7: **Complete; [PR #11](https://github.com/amirali4602/ACDownloader/pull/11) merged** into `main` as `8d2c5ed9f320540115241b9ed0ff9449d623c4b4`; Issue #7 closed.

### Issue #7 validation evidence

Latest validated code revision: `139b80db11ae4de884a26e5a69fa11148b843057`.
- [Test / Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50673832984) passed: module tidy, dependency/license report, `go test -race`, Windows cross-compilation, vet and build.
- The same workflow's `windows-downloader` job passed on `windows-latest`, executing `go test -v ./internal/downloader` including overwrite/preservation tests.
- [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50673833014) passed.
- Coverage: `cmd` 25.7%, `internal/downloader` 86.1%, `internal/mp4box` 92.2%, `internal/version` 100.0%.

The validated PR head was `c6a9283caf7969ebaf65b34bdd0cbf4ed88f087b`; PR #11 is now merged. Final PR-head checks passed.


## Sprint 2 — Recording inspection (in progress)

- First task: [Issue #12 — Add a read-only recording asset inventory and manifest](https://github.com/amirali4602/ACDownloader/issues/12).
- Working branch: `feat/sprint-02-recording-inventory`.
- Validated implementation revision: `c6d336a3883368286f42c1e6d10eb9bc819054cb`; [draft PR #13](https://github.com/amirali4602/ACDownloader/pull/13) contains the live branch head (refresh GitHub before continuing).
- Implemented in this branch: `internal/recording/manifest.go` and `manifest_test.go`. The scanner is read-only, deterministic, uses relative slash-normalized paths, conservatively classifies known file types, retains unknown regular files, skips symlinks/non-regular entries and never reads metadata contents.
- Validation: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50678318849) on the implementation revision, including `go test -race`, Windows cross-compilation, `go vet`, build, dependency/license checks and the Windows downloader runtime job. [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50678318846). `internal/recording` coverage is 89.8%. The local Go 1.23.2 toolchain is below the required 1.25.0, so CI is the authoritative test evidence. PR #13 remains a draft pending documentation sync and final review.
- Next: format/review implementation, complete docs and fixtures, run CI on a draft PR, fix any failures, then request user review. Do not merge without explicit approval.

## Objective

Build a reliable, cross-platform Adobe Connect recording downloader that can acquire authorized recordings and associated assets, preserve raw inputs, inspect and reconstruct media where technically possible, and produce validated MP4/MKV outputs. A download must not be reported as a successful completed recording if required media reconstruction or validation failed.

Planned user workflows:
- Download only (retain source assets; no media processing).
- Download and process automatically.
- Process/reconstruct an existing download without downloading again.
- Retry failed jobs and reprocess with changed output settings.
- Validate existing outputs.
- Batch jobs with bounded concurrency, per-job status, and continue-on-failure behavior.
- Preserve captions, transcripts, chat, metadata, attachments and links where available.

Use only recordings the user is authorized to access. Do not bypass Adobe Connect authentication, access controls or DRM. Never expose session tokens in logs or reports.

## Product and architecture direction

- Core: Go.
- CLI: Cobra; retain and improve the inherited CLI.
- Desktop GUI: Wails + React + TypeScript, introduced only after stable application services exist.
- Local job/history store: SQLite when job persistence is designed.
- Media tooling: FFmpeg/FFprobe for inspection, validation, remuxing and transcoding.
- CI: GitHub Actions.
- Release automation: GoReleaser, only after distribution checks are satisfied.
- Keep the core independent of the GUI. CLI and GUI must call the same application/service layer.

Prefer Adobe's canonical MP4 when available and authorized. If unavailable, inspect the raw archive and metadata before attempting reconstruction. Do not assume FLV files can be concatenated in filename or archive order. Preserve source assets and report unsupported or incomplete reconstruction rather than silently dropping streams.

## Current inherited application baseline

The fork is still based on the upstream Go CLI:
- `cmd/`: Cobra CLI commands.
- `internal/downloader/`: recording-page parsing, HTTP download, archive extraction, captions, documents and related assets.
- `internal/mp4box/`: adapter for an externally installed MP4Box executable.
- `internal/version/`: version metadata.
- The Go module path is `github.com/amirali4602/ACDownloader` (Sprint 1, Issue #5). The inherited CLI command and executable remain `adobeconnectdl`; this is intentionally unchanged by the module-path-only migration.

The inherited downloader prioritizes direct MP4/VTT retrieval and downloads a raw ZIP for supplementary assets. This is a useful acquisition baseline, not proof that every Adobe Connect recording variant is handled correctly. The full planned job model, safe resume/retry policy, persistent history and reconstruction pipeline have not yet been implemented.

## Sprint 0 — completed acceptance work (PR #8)

- Established project objective, architecture, requirements, roadmap, retry/job lifecycle and testing strategy.
- Modernized README to separate current inherited behavior from planned features and added authorization/security guidance.
- Corrected golangci-lint v2 configuration: `exhaustive.check: mapliteral`; pinned golangci-lint to v2.16.0 for reproducible CI.
- CI now runs Go 1.25.0: `go mod download`, `go mod tidy -diff`, `go list -m all`, `go-licenses report ./...`, `go test -v -race -coverprofile=coverage.out ./...`, `go vet ./...`, and `go build ./...`.
- GoReleaser is configured for this fork's GitHub and GHCR namespaces and no longer enables `embed_mp4box`.
- Removed inherited compressed GPAC/MP4Box archives and embedded extraction implementation from the current source tree. MP4Box is external-only if needed; no unverified binary is shipped by configured releases. Historical Git commits still retain upstream blobs; do not restore them into distributions.
- Removed the now-unused sevenzip module requirement and tidied `go.mod`/ `go.sum`.
- Rebuilt `DEPENDENCIES.md` from the current 3 direct + 17 indirect requirements, recorded the resolved module graph and package-level license report, and preserved separate license notes.
- Preserved the upstream MIT `LICENSE` and copyright notice.

### CI evidence

Latest PR #8 head `1c9d3b946098c222edf89ef172183dcf7bc856a6`, GitHub Actions, Ubuntu 26.04, Go 1.25.0:

- [Test / quality gates — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50643115151)
- [Lint — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50643115198)

Successful commands:
- `go mod download`
- `go mod tidy -diff`
- `go list -m all` — 36 external modules in the resolved build list (plus the main module).
- `go run github.com/google/go-licenses@v1.6.0 report ./...`
- `go test -v -race -coverprofile=coverage.out ./...`
- `go vet ./...`
- `go build ./...`
- golangci-lint v2.16.0

Test coverage from the verified run:
- `cmd`: 25.7%
- `internal/downloader`: 83.0%
- `internal/mp4box`: 92.2%
- `internal/version`: 100.0%

CI now includes Linux full quality gates plus a Windows runtime downloader job. Broader Windows/macOS application-level integration remains future work.

### Sprint 0 issue disposition

- [#2 dependency inventory](https://github.com/amirali4602/ACDownloader/issues/2): resolved for current Go source/build configuration; 20 declared requirements, tidy module files and successful package license report.
- [#3 MP4Box/GPAC audit](https://github.com/amirali4602/ACDownloader/issues/3): resolved by removing embedded archives and extraction code from the current tree and disabling embedded release builds; no GPAC binary is distributed. Historical Git commits retain the original upstream files.
- [#4 baseline tests and CI](https://github.com/amirali4602/ACDownloader/issues/4): resolved; test, vet, build, module checks and lint all pass.
- [#5 module path migration](https://github.com/amirali4602/ACDownloader/issues/5): complete; [PR #9 merged](https://github.com/amirali4602/ACDownloader/pull/9).
- [#6 downloader characterization tests](https://github.com/amirali4602/ACDownloader/issues/6): complete; [PR #10 merged](https://github.com/amirali4602/ACDownloader/pull/10).
- [#7 acquisition interfaces and safe transfer lifecycle](https://github.com/amirali4602/ACDownloader/issues/7): complete; [PR #11 merged](https://github.com/amirali4602/ACDownloader/pull/11) as `8d2c5ed9f320540115241b9ed0ff9449d623c4b4`; issue closed.

## Sprint roadmap

0. Research, licensing, architecture and repository baseline — complete; PR #8 merged.
1. Harden and modularize the existing acquisition/downloader core.
2. Recording inspection and asset inventory — in progress (Issue #12).
3. Media processing and reconstruction pipeline.
4. MP4/MKV export and validation.
5. Persistent batch/job management, retries and resume.
6. CLI workflows and configuration.
7. Desktop GUI.
8. Integration, fixture and cross-platform testing.
9. Packaging, releases and documentation.
10. Optional AI features (transcription, summaries, categorization and transcript search).

## Sprint 1 Issue #7 — implementation status

Implemented on PR #11:
- Unique sibling temporary-file transfers; response validation, file sync/close and promotion only after completion.
- Cleanup on HTTP, read, write, validation and cancellation failures; previous outputs remain intact unless explicit overwrite is requested.
- Atomic no-overwrite publication on non-Windows systems and native Windows `MoveFileExW` replacement semantics.
- Explicit overwrite propagation through MP4, ZIP, VTT and document paths, including worker-pool jobs.
- Non-blocking pool submission, queue-full/stopped/not-started rejection handling, completed result channels, cancellation propagation and synchronized shutdown.
- Typed HTTP status errors, transient/permanent classification, and raw `Retry-After` retention.
- Local HTTP-server tests, pool lifecycle regression tests, Windows cross-compilation and Windows runtime downloader tests.

The transfer layer does not yet implement automatic retry scheduling or byte-range resume; these remain higher-level/future work. See `docs/RETRY_AND_JOB_LIFECYCLE.md`.

## Important quality requirements

- Separate acquisition status from processing status. Failed processing must remain retryable without another download.
- When retry scheduling is implemented, retry only transient failures (network interruptions, 408, 429, selected 5xx); use bounded attempts, exponential backoff with jitter and `Retry-After`.
- Resume only with range support and matching ETag/Last-Modified validators.
- Download to temporary files, validate, then atomically promote. Preserve prior valid outputs.
- Batch continues after an individual failure by default, records each outcome and exits non-zero if any required job failed.
- Validate container/streams/duration with FFprobe; do not infer validity from file existence or extension.
- Protect against path traversal, unsafe archive entries, accidental overwrite, credential leakage and unbounded resource use.
- Make cancellation and cleanup predictable.

## Working rules

- Refresh live PR, branch, issue and CI state before editing.
- Work on focused branches and PRs; keep main stable.
- Every sprint has objective, tasks, files, tests, acceptance criteria, commits, documentation and report.
- Give exact file paths and complete relevant patches; explain non-obvious decisions.
- Report only tests actually executed. Never invent results.
- Keep docs aligned with implemented behavior; distinguish current from planned features.
- Preserve upstream copyright and independently audit third-party dependencies and executables.
- At each sprint end, update this file, the handoff and the sprint report, then provide a continuation prompt.
- Do not merge PRs, publish releases or start a new sprint without satisfying the acceptance gate and obtaining user approval.

## Current next action

Sprint 1 issues #5, #6 and #7 are complete and merged. Sprint 2 is active: Issue #12 is being implemented on `feat/sprint-02-recording-inventory`. Review the branch and its CI before opening the PR for review. Do not merge without explicit user approval. See [Sprint 2 report](docs/sprint-reports/sprint-02.md).
