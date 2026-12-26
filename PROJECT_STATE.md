# ACDownloader — Project State

> Authoritative project status. The compact continuation prompt is [docs/CHATGPT_HANDOFF.md](docs/CHATGPT_HANDOFF.md). Keep this file, the handoff and sprint reports synchronized.

## Repository

  Project: ACDownloader
- Repository: https://github.com/amirali4602/ACDownloader
- Upstream: https://github.com/keanucz/AdobeConnectDL
- Default branch: `main`
- Sprint 0 baseline PR: [#1 — merged](https://github.com/amirali4602/ACDownloader/pull/1)
- Sprint 0 completion PR: [#8 — CI, dependency cleanup and distribution safety](https://github.com/amirali4602/ACDownloader/pull/8)
- Latest product merge: [PR #17](https://github.com/amirali4602/ACDownloader/pull/17) merged into `main` as `34f25746027b927d913f09e141c94a1d3d16c798` (2026-12-22).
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


## Sprint 2 — Recording inspection (complete)

### Completed: Issue #12 — read-only recording asset inventory

- [Issue #12](https://github.com/amirali4602/ACDownloader/issues/12) is closed; [PR #13](https://github.com/amirali4602/ACDownloader/pull/13) merged into `main` as `38bb614e03b02f761f00acee913b7a840796a6dc`.
- The merged `internal/recording` package provides a versioned, deterministic, read-only local asset manifest with relative slash-normalized paths, conservative kinds, byte sizes and extensions.
- Unknown regular files are retained; symlinks and non-regular entries are skipped without following targets. Metadata contents are not read and credentials are not copied.
- The scanner does not extract archives, inspect media streams, invoke FFprobe/FFmpeg, or alter downloader/CLI behavior.
- Coverage for `internal/recording` was 89.8% on the validated implementation revision.

### Merge validation

- [Test / Go quality gates — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50679050375) on merge commit `38bb614e03b02f761f00acee913b7a840796a6dc`, including Go 1.25 quality gates and Windows downloader runtime job.
- [Lint — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50679050303) on the merge commit.

### Issue #14 — structured XML evidence parsing (complete and merged)

- [Issue #14](https://github.com/amirali4602/ACDownloader/issues/14) is closed; [PR #14](https://github.com/amirali4602/ACDownloader/pull/14) merged into `main` as `5383324b7f6db30db47b6ea6336d1348cd4b58e1`.
- The merged `internal/recording.ParseXMLEvidence` parser emits versioned typed evidence for the checked-in indexstream, transcriptstream, fttitle and ftfileshare fixtures, plus the synthetic-test-observed ftresource shape.
- It preserves source provenance, source order and raw timestamp strings with units marked unspecified; unknown field names are surfaced without values, resource URLs are omitted and common credential-bearing query values are redacted.
- Parser limits cover input bytes, XML depth and node count. It is local/read-only and does not infer a cross-file timeline or inspect media.
- Final PR head `1cae54916d1dad362691a8f5579243e8590e25a2`: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50680811969) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50680811887).
- Issue #14 is closed and the merge commit is now the Sprint 2 baseline.

### Completed: Issue #15 — FFprobe-based local media stream inspection

- [Issue #15](https://github.com/amirali4602/ACDownloader/issues/15) is closed; [PR #15](https://github.com/amirali4602/ACDownloader/pull/15) merged into `main` as `d3e3fbeee60a69f9461f0d9fca5a07f6e0b9bf1d` on 2026-12-21.
- The merged `internal/recording.InspectMedia` adapter emits a deterministic versioned report of allowlisted local FFprobe container and stream facts. It validates local regular files, uses safe argument passing, enforces bounded execution/output, supports cancellation, and does not retain raw stderr or arbitrary tags.
- Tests use a fake FFprobe child process; a generated two-stream MP4 also passed a local FFprobe smoke test.
- CI passed on implementation revision `f2d5d6366445945fc12b31a42a42f78b9b89edca`: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50682810519) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50682810575). Go 1.25 race tests, module/license checks, Windows cross-compilation and runtime, vet/build and lint passed. `internal/recording` coverage was 91.6%.
- The merge commit is now the Sprint 2 baseline. Sprint 2 Issues #12, #14 and #15 are complete.

## Sprint 3 — Evidence correlation (complete)

### Completed: Issue #16 — evidence-backed XML/media correlation

- [Issue #16](https://github.com/amirali4602/ACDownloader/issues/16) and [PR #16](https://github.com/amirali4602/ACDownloader/pull/16) are merged/closed.
- Merge commit: `c3de48019be40bbfb81da298ce31911228308628`; previous main parent: `d3e3fbeee60a69f9461f0d9fca5a07f6e0b9bf1d`.
- The merged `internal/recording.BuildEvidenceCorrelation` emits a versioned, deterministic inventory of XML raw time fields and FFprobe container/stream start-time facts with provenance. XML units/clocks remain unknown; relationships remain unresolved absent authoritative shared-clock evidence; `playEvent/Number` remains unclassified.
- Tests cover all six checked-in XML fixtures, raw values/provenance, deterministic ordering/JSON, missing media start candidates, ambiguous streams, schema mismatches and invalid provenance.
- Post-merge CI on merge commit: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50759040706) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50759040541). Windows downloader runtime and Go quality job both passed. The implementation revision's `internal/recording` coverage was 90.5%.
- No timeline reconstruction, FLV parsing/concatenation, remux/transcode, FFmpeg invocation, archive extraction, downloading, CLI/UI or persistence was added.

## Sprint 4 — Media processing plan and MP4/MKV validation (in progress)

### Active: Issue #17 — evidence-driven media processing planner

- [Issue #17](https://github.com/amirali4602/ACDownloader/issues/17) is open.
- Branch: `feat/sprint-04-media-planning`, based on merge commit `c3de48019be40bbfb81da298ce31911228308628`.
- Scope: a typed, versioned, deterministic plan using existing asset manifests, per-file FFprobe reports and evidence-correlation reports. One MP4 candidate may be selected for non-destructive validation/preservation; multiple candidates remain ambiguous; FLV/F4V-only sets remain blocked unless authoritative timing/order/synchronization evidence exists.
- No FFmpeg execution, media modification, FLV ordering/concatenation, archive extraction, downloading, CLI/UI, persistence or output promotion in Issue #17.
- Implemented `internal/recording.BuildProcessingPlan` and versioned `ProcessingPlan` models with candidate provenance, explicit statuses/strategies/reason codes, required validations and indexed evidence references.
- Exactly one MP4 candidate is selected only for non-destructive validation/preservation; multiple MP4s remain ambiguous; FLV/F4V-only sets remain reconstruction-blocked with explicit missing ordering, clock-mapping and synchronization reasons.
- Requires a supplied FFprobe inspection for every recognized media candidate and validates schema versions, media-kind extensions, path provenance, observation fields and relationship indexes. The planner is pure: no filesystem access, FFmpeg/FFprobe invocation, output promotion or media modification.
- Tests cover one/multiple MP4, FLV/F4V-only, mixed media, no media, missing inspections, schema/provenance failures, unresolved correlation, evidence-reference preservation and deterministic output under permuted inputs.
- [PR #17](https://github.com/amirali4602/ACDownloader/pull/17) is open and ready for review. CI on implementation revision `369c257ef465eb8c0b720557637ef606c2714003`: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50763192928) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50763192868); Windows downloader runtime passed. `internal/recording` coverage: 89.4%.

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
2. Recording inspection — complete (Issues #12, #14 and #15 merged).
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

## Sprint 4 — Media processing plan and output validation (in progress)

- [Issue #17](https://github.com/amirali4602/ACDownloader/issues/17) / [PR #17](https://github.com/amirali4602/ACDownloader/pull/17) merged on 2026-12-22 into `main` as `34f25746027b927d913f09e141c94a1d3d16c798`.
- PR #17 head: `b689e79930aea67430abfea4f38cd22e643ea51a`; implementation revision validated by its PR CI: `369c257ef465eb8c0b720557637ef606c2714003`.
- Post-merge CI on `main` merge commit: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50998342324) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50998342294). Both runs completed successfully.
- `internal/recording.BuildProcessingPlan` is now merged. One MP4 candidate is selected only for validation/preservation; multiple MP4s remain ambiguous; FLV/F4V reconstruction remains blocked without authoritative ordering, clock mapping and synchronization evidence. The planner does not invoke FFmpeg or modify files.
- Next implementation boundary: build a bounded, cancellable, shell-free FFmpeg process adapter and a validated output lifecycle (FFprobe checks for readable container, expected streams and non-zero/plausible duration; temporary output and atomic promotion; preserve prior output on failure). This infrastructure must not enable heuristic FLV/F4V reconstruction. Keep reconstruction disabled until authoritative segment ordering/timing/synchronization evidence exists.

## Current next action

Sprint 0 through Sprint 3 are complete. Sprint 4 Issue #17 is merged. Issue #18 is now in implementation in PR #18 on `feat/sprint-04-safe-media-output`. Verify the final Go quality-gate, Windows runtime and lint results on the latest PR head; resolve any failures, then request user review. Do not merge without explicit approval. Use GitHub Actions CI/CD for testing when local tooling is unavailable. Keep the process runner separate from strategy selection; do not claim a valid output based on extension or process exit code alone. Never infer segment order or synchronization from filenames, archive order, file size or timestamp magnitude. Always update project state, handoff and sprint report at each milestone, and provide a continuation prompt at the end of each work session.

## Sprint 4 — Issue #18 active implementation (2026-12-22)

- [Issue #18](https://github.com/amirali4602/ACDownloader/issues/18) is being implemented in [PR #18](https://github.com/amirali4602/ACDownloader/pull/18), branch `feat/sprint-04-safe-media-output`.
- Added `internal/media.Process`: shell-free FFmpeg execution, explicit executable resolution (default `ffmpeg` from PATH), bounded stdout/stderr, timeout and cancellation.
- Added unique sibling temporary output, FFprobe validation through `recording.InspectMedia`, explicit expected container/stream-count/duration checks, stable typed validation reason codes, and platform-specific atomic promotion with explicit overwrite.
- Added fake-process tests for argument boundaries, failure, missing executable, cancellation/timeout, stdout/stderr limits, malformed probe JSON, output validation, cleanup and overwrite/preservation.
- Extended the Windows runtime workflow to run `go test -v ./internal/downloader ./internal/media`.
- Synchronized `docs/CHATGPT_HANDOFF.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `docs/TESTING.md`, `docs/SUPPORTED_RECORDINGS.md` and `docs/sprint-reports/sprint-04.md`.
- **Final PR-head CI evidence:** [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51014083105) and [lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51014083127) on `a5d836ba1b5d5d74a1c72b84ac615d2e0b87d526`. The Go run passed tests, dependency/license checks, Windows cross-compilation, `go vet` and all-package build; the Windows runtime job passed with both downloader and media tests. PR #18 is open and ready for review, not merged. Never merge without explicit user approval.
- Safety boundary unchanged: no FLV/F4V ordering, timeline reconstruction or synchronization is inferred or enabled.


## Authoritative continuation update — 2026-12-22

This section supersedes older continuation notes above.

- Sprint 4 is **complete**. Issue #18 / [PR #18](https://github.com/amirali4602/ACDownloader/pull/18) merged into `main` as `6730f8fb0eb193fd09b1361578943ee68d2c8457`.
- Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51018619783) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51018619733).
undefined
- No FLV/F4V ordering, clock mapping, stream identity or synchronization is inferred. Reconstruction remains disabled without authoritative evidence.

- Separate byte-range resume follow-up: [Issue #22](https://github.com/amirali4602/ACDownloader/issues/22). It requires matching validators and valid Content-Range; no resume by file size alone.


## Sprint 5 — validator-safe byte-range resume

- PR #21 merged at `e9259de10dd012790656ebedaedd21ed0e7fa47f`; Issue #20 is closed.
- Issue #22 is being implemented in [PR #23 (ready for review)](https://github.com/amirali4602/ACDownloader/pull/23), branch `feat/sprint-05-validator-safe-resume`.
- Resume requires an initial `Accept-Ranges: bytes` response and a strong ETag or valid Last-Modified validator. Subsequent requests use Range and If-Range and validate the exact Content-Range start, total and validator before appending.
- Metadata stores only a SHA-256 resource-location fingerprint, validator and total size; it does not persist userinfo, query values, fragments, cookies or signed URLs.
- 200 responses, 416, changed validators and malformed/incompatible 206 responses restart from zero rather than append uncertain bytes.
- Completed output is validated and atomically promoted; incomplete partials are synced before being retained. Existing destinations remain protected unless overwrite is explicit.
- GitHub Actions CI/CD is the authoritative test environment. Record final results against the exact PR head SHA before marking Issue #22 complete.


- Final PR implementation head `1fd5fc7c372285286fd74ec4792c51ba35f4cc62`: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51027887388), [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51027887335). This includes race tests, Windows runtime, Windows cross-compilation, dependency/license checks, vet and build.

## Authoritative update — 2026-12-22, Sprint 6 active

Sprint 5 is complete. PR #23 / Issue #22 merged into `main` as `890a3c1ef1cf73cab89ac028ecbbc413dec20214`. Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397963) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51038397899) on that exact SHA.

Sprint 6 Issue #24 is active: [Introduce shared application services and make download CLI a thin adapter](https://github.com/amirali4602/ACDownloader/issues/24). [Draft PR #25](https://github.com/amirali4602/ACDownloader/pull/25) is open on branch `feat/sprint-06-app-download-service`; the current head at this update is `128181245bcfba3f3cfc7ccb5e69bf62e87046b2` (refresh before acting). It remains unmerged and draft.

Implementation delivered so far:
- Added `internal/app.DownloadService` with an injectable downloader interface, typed request/result values, blank-URL validation, bounded concurrency, stable per-input outcomes and aggregate errors.
- Context cancellation reaches active downloads and records cancellation for inputs not started.
- Per-recording progress callbacks are independently created.
- Both sequential and concurrent CLI acquisition use the application service. Cobra retains flags, URL-file parsing, progress/output presentation and interactive overwrite prompts.
- The interactive overwrite helper routes initial and approved retry attempts through the application service. Declining skips without retrying.
- CLI URL diagnostics remove userinfo, query values and fragments; raw error strings are not logged.
- Tests cover service validation, batch outcomes, cancellation, concurrency, progress callback identity, command flags, URL-file parsing, URL redaction and overwrite decisions.

The latest exact-head Actions runs for `128181245bcfba3f3cfc7ccb5e69bf62e87046b2` are:
- [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51042468433) — queued/in progress at last check.
- [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51042468438) — queued/in progress at last check.

Do not mark Issue #24 complete or PR #25 ready until the exact latest head passes all jobs and a final command behavior review is complete. Never merge without explicit user approval.

## Sprint 6 validation update — 2026-12-22

Latest validated implementation head: `22c312fc8a4efbed46765bb3efb72d9253dbdfda`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51043194786): Linux tests/race, module tidy, dependency/license report, Windows cross-compilation, vet, all-package build and Windows downloader runtime tests all passed.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51043194844) on the same exact SHA.
- Coverage now includes active-download cancellation, blank URL validation, command flags, URL-file input, overwrite accepted/declined behavior and signed URL redaction.
- PR #25 remains draft and unmerged. Final acceptance review remains; refresh live head and checks before marking ready.

## Security review and final Sprint 6 CI update — 2026-12-22

Latest validated implementation head: `410ee833980821753c95a8e364e35378b906f117`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044091217) on this exact SHA: Linux tests/race, module tidy, dependency/license report, Windows cross-compilation, vet, build and Windows downloader runtime.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044090645) on the same exact SHA.
- Security review found that underlying HTTP client errors can embed signed request URLs. Downloader and pool error logs now emit error types rather than raw error strings; URL fields remain redacted. Tests cover both direct downloader and pool log paths with synthetic signed query values.
- PR #25 remains draft and unmerged pending final review against every Issue #24 acceptance criterion. Refresh live state before acting.

## Latest exact-head verification — 2026-12-22

Current PR #25 head: `c2b36a591945a3f3a3f48de27730165a373171f6`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044597961) on the exact head, including Linux tests/race, module tidy, dependency/license report, Windows cross-compilation, vet/build and Windows downloader runtime.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044597875) on the exact same head.
- PR #25 remains draft and unmerged; final review against Issue #24 remains before marking ready.

## PR #25 review state — 2026-12-22

PR #25 is now **ready for review** (not draft), remains open and unmerged, and targets `main`. The implementation code was validated at `835e30081a8371e8ebc7a2bf44d68ce567015b6d`: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51045002513) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51045002475) on that exact SHA. No merge has been performed. Do not merge without explicit user approval.


## Sprint 6 — current authoritative status (2026-12-22)

- Sprint 6 Issue #24 is complete: [PR #25](https://github.com/amirali4602/ACDownloader/pull/25) merged into `main` as `a507b975e559f62941d615b9a1c390510b9da1a4`; Issue #24 is closed. Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51060496361) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51060496340) on that merge commit.
- The merged `internal/app.DownloadService` provides an injectable bounded batch acquisition service with stable per-input outcomes, cancellation, aggregate errors and independent progress callbacks. The download CLI delegates acquisition to it while retaining prompts and presentation.
- Next task: [Issue #26 — read-only inspect workflow](https://github.com/amirali4602/ACDownloader/issues/26), implemented in draft [PR #27](https://github.com/amirali4602/ACDownloader/pull/27) on branch `feat/sprint-06-read-only-inspect`. Latest validated implementation head before this documentation refresh: `c9a03d3dd06c6f6f36985682ecdb183c09c50e02`; [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51065535859) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51065535611) on that exact SHA. The report includes safe missing-FFprobe/failure diagnostics, propagates parent cancellation, the Cobra command has JSON-output coverage, and a regression test preserves the `-1` no-candidate correlation index while combining media reports. Do not merge without explicit user approval.
- PR #27 adds an application inspection service and `adobeconnectdl inspect <recording-directory>`, producing a deterministic JSON report from the existing manifest, XML evidence, FFprobe inspection, evidence correlation and processing planner. The workflow is read-only; per-file failures are represented as safe diagnostics. FFmpeg processing, output promotion and reconstruction remain out of scope.


## Sprint 6 authoritative status — 2026-12-22 (PR #27)

- PR #27 / Issue #26 is complete. PR #27 merged as `e40ad3b052bea268265d48978c017bcddbc02cef`; `main` points to that exact merge commit and Issue #26 is closed.
- Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51083376864) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51083376846), both on the exact merge SHA.
- The read-only `adobeconnectdl inspect <recording-directory>` command and `internal/app.InspectService` are now merged. They produce a versioned JSON inspection report using the existing manifest, recognized XML evidence parser, FFprobe inspector, correlation builder and evidence planner. Per-file failures are represented with safe diagnostics. The workflow does not download, extract, modify or process media.
- Next task: [Issue #28 — plan-gated validation for existing local media assets](https://github.com/amirali4602/ACDownloader/issues/28). It must validate only a plan-authorized existing MP4 using explicit, defensible expectations; it is read-only and must reject ambiguous candidates, symlinks, path escapes and missing/stale evidence.
- FFmpeg execution, remuxing, transcoding, output promotion and FLV/F4V reconstruction remain out of scope for Issue #28. Never infer segment order, clock mapping, stream identity or synchronization.


## Sprint 6 authoritative update — Issue #26 merged (2026-12-22)

- Current `main` at the time of this documentation refresh: `188c29f37f005f1c8d7efefa0e101408e643d601`. The PR #27 merge commit remains `e40ad3b052bea268265d48978c017bcddbc02cef`.
- [PR #27](https://github.com/amirali4602/ACDownloader/pull/27), branch `feat/sprint-06-read-only-inspect`, merged on 2026-12-22. Final PR head: `67c93567784bd8c93a6f93f6b0bae54f6a06325b`.
- [Issue #26](https://github.com/amirali4602/ACDownloader/issues/26) is closed as completed.
- Post-merge Actions on the exact merge commit: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51083376864) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51083376846). Windows downloader runtime passed; Linux tests/race, Windows cross-compilation, module/license checks, vet and build passed.
- The merged `internal/app.InspectService` and `adobeconnectdl inspect <recording-directory>` compose local manifest, fixture-observed XML parsing, FFprobe, evidence correlation and the processing planner into a deterministic versioned JSON report. Inspection is local-only and read-only; safe per-file diagnostics omit raw stderr and arbitrary metadata contents.
- Next active task: [Issue #28 — plan-gated validation for existing local media assets](https://github.com/amirali4602/ACDownloader/issues/28). It is open. Scope is read-only validation of one plan-authorized MP4 candidate using FFprobe and explicit, defensible expectations. Reject ambiguous candidates, symlinks, path escapes and stale/incomplete evidence.
- FFmpeg execution, remuxing, transcoding, output promotion and FLV/F4V reconstruction remain out of scope for Issue #28. Never infer segment order, clock mapping, stream identity or synchronization.
- Never merge a PR without explicit user approval.


## Sprint 6 current implementation — Issue #28 / PR #28 (2026-12-22)

- [Issue #28](https://github.com/amirali4602/ACDownloader/issues/28) and [PR #28](https://github.com/amirali4602/ACDownloader/pull/28) add plan-gated validation for existing local MP4 assets.
- Branch: `feat/sprint-06-plan-gated-validation`.
- Last fully validated implementation head before this documentation refresh: `0685b161c473c6bbcdea04af34ea2cd1cce4d7f2`. [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51087091333) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51087091182) on that exact SHA.
- Adds `internal/app.ValidateService` and `adobeconnectdl validate <recording-directory> <candidate-relative-path>`. It rebuilds the current inspection plan, requires exactly one authorized MP4 candidate, requires explicit MP4 container and stream-count expectations, and rechecks the candidate path for symlinks/non-regular components before FFprobe validation.
- Validation is read-only and returns a versioned JSON report with relative paths and safe diagnostics. Incomplete inspection omits the processing plan rather than emitting a placeholder.
- No FFmpeg execution, remuxing, transcoding, output promotion, archive extraction or FLV/F4V reconstruction is enabled. PR #28 remains draft and unmerged; do not merge without explicit user approval.


### Issue #28 validation checkpoint — exact-head CI (2026-12-22)

- Latest implementation head before this final documentation sync: `13d4929af4dac71821b9c6d91b47336733c03abb`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51088606867) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51088606880) on that exact SHA.
- Candidate path normalization and Lstat preflight now happen before inspection, so missing files, non-regular files, symlinks and path escapes produce a safe `unsafe_candidate_path` diagnostic. The selected candidate is rechecked after the plan authorizes it and immediately before FFprobe validation.
- A service-level symlink regression test was added. PR #28 is ready for review, open and unmerged. Documentation commits below will change the PR head; refresh and verify CI on the latest head.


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


## Sprint 6 — Issue #30 implementation in progress (2026-12-23)

[Issue #30](https://github.com/amirali4602/ACDownloader/issues/30) is being implemented on `feat/sprint-06-publish-validated-mp4-copy`. The current branch adds `media.PublishValidatedCopy`, `app.PublishService` and a `publish-mp4` CLI adapter. The operation validates one plan-authorized MP4, copies bytes through a bounded/cancellable temporary sibling, verifies SHA-256 and byte count against the source, validates the staged copy with FFprobe, and atomically publishes it. It rejects unsafe source/destination paths, symlinks, destination aliases and ambiguous/incomplete plans. No FFmpeg is invoked. Exact-head CI and full review are pending; this is not merged.


## Verification checkpoint — Issue #30 / PR #31 (2026-12-23)

[PR #31](https://github.com/amirali4602/ACDownloader/pull/31) is open and ready for review on `feat/sprint-06-publish-validated-mp4-copy`; it is not merged. The validated code head is `d27d3f579b5b2bc5d43a85d9ffb235c670f44d85`. [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51338113937) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51338113895) on that exact SHA. Go quality gates include Linux race/unit tests, Windows downloader/media runtime tests, Windows cross-compilation, module/license checks, `go vet` and `go build`. A documentation-only checkpoint commit followed the code head; exact-head Go quality gates and lint also passed on the latest PR head. PR is ready for review and remains unmerged.

Issue #30 remains open. The implementation is a byte-preserving publication of one plan-authorized MP4 only. Never invoke FFmpeg, remux, transcode, trim, concatenate, extract archives or reconstruct FLV/F4V. Never infer segment order, clock mapping, stream identity or synchronization. Never merge without explicit user approval.


Latest docs checkpoint commit: `06fd19eb524bd7868e207272ab9d30adadfcefdd`. This commit changes documentation only; no Go source or tests changed after validated code head `d27d3f579b5b2bc5d43a85d9ffb235c670f44d85`. Re-run Actions on the latest PR head before changing PR #31 from draft to ready.


## Sprint 6 — Issue #30 / PR #31 merged (2026-12-23)

- [PR #31](https://github.com/amirali4602/ACDownloader/pull/31) merged into `main` as `33614e4b8f27210a5d20e8a64faef2f57ad371f0`; [Issue #30](https://github.com/amirali4602/ACDownloader/issues/30) is closed as completed.
- The merged `adobeconnectdl publish-mp4 <recording-directory> <candidate-relative-path> <destination>` workflow publishes a byte-preserving copy of exactly one MP4 authorized by a fresh complete inspection/processing plan.
- The service validates source and staged output with FFprobe using explicit container/stream expectations, uses bounded cancellable temporary-sibling copying, checks SHA-256 and byte count, rejects unsafe paths/symlinks/aliases, and requires explicit overwrite.
- This is not media transformation: no FFmpeg, remux, transcode, trim, concatenation, archive extraction or FLV/F4V reconstruction is enabled.
- Post-merge Actions on exact merge SHA `33614e4b8f27210a5d20e8a64faef2f57ad371f0`: [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51349963219); Windows downloader runtime passed in [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51349963195). Linux test and Windows cross-compilation had completed/pending respectively at the documentation checkpoint; refresh the run before claiming the full quality-gate workflow passed.
- Current live open-issue list was empty after closing Issue #30. Define the next bounded task from the roadmap before implementation; do not infer FLV/F4V ordering, clocks, stream identity or synchronization.


## Current Sprint 6 checkpoint — Issue #32 / PR #33 (2026-12-23)

The validated MP4 publication work is complete: [PR #31](https://github.com/amirali4602/ACDownloader/pull/31) merged as `33614e4b8f27210a5d20e8a64faef2f57ad371f0`; Issue #30 is closed. Post-merge Go quality gates and lint both passed on that exact merge SHA: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51349963195) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51349963219).

The next task is [Issue #32](https://github.com/amirali4602/ACDownloader/issues/32), implemented in [PR #33](https://github.com/amirali4602/ACDownloader/pull/33), branch `feat/sprint-06-persistent-cli-job-history`. It connects the existing JSON job store to CLI downloads and adds read-only `jobs list` / `jobs show <job-id>` commands. Each attempted acquisition is persisted before network work, then records succeeded/failed/cancelled status. Processing remains pending; successful acquisition is not represented as a completed media-processing job. URLs are sanitized before persistence; stable error codes are stored instead of raw diagnostics. `--jobs-dir` overrides the per-user default store path.

Interactive overwrite retries reuse the original job ID and are bound to the same sanitized recording URL. Declining overwrite leaves that attempt cancelled. Batch results preserve input order and each attempted recording has a separate job record.

At this documentation checkpoint the PR head is `6e47d17454b88a187f944c90f177c7e0d102a120`. Refresh GitHub Actions for the exact latest PR head after this docs commit; do not claim checks passed until both Go quality gates and lint finish on the final head. PR #33 is open, ready for review, and unmerged. Issue #32 remains open. Never merge without explicit user approval.

Scope exclusions: no new retry scheduler/resume policy, processing-stage executor, SQLite, GUI, or FLV/F4V reconstruction. Never infer segment order, clock mapping, stream identity or synchronization.

## Authoritative current status — 2026-12-23

- Current `main` at this documentation checkpoint: `f3fae56321709daeeaf57f5a455a0bc8219b0ef3` (documentation-only commit after the verified PR #33 merge).
- [PR #33](https://github.com/amirali4602/ACDownloader/pull/33) merged as `c46dbf663af2035422eced32b23baeead89962af`; [Issue #32](https://github.com/amirali4602/ACDownloader/issues/32) is closed.
- PR #33 adds persistent CLI acquisition history through the existing JSON store, `jobs list` / `jobs show`, sanitized URL persistence, stable error codes, and reuse of the job ID for an interactive overwrite retry. Processing remains pending after acquisition.
- Post-merge Lint passed on the exact merge SHA: [run 51359098494](https://github.com/amirali4602/ACDownloader/actions/runs/51359098494). The Go quality-gates workflow [run 51359098479](https://github.com/amirali4602/ACDownloader/actions/runs/51359098479) passed on the exact merge SHA, including Linux tests, Windows downloader runtime, Windows cross-compilation, module/license checks, `go vet` and `go build`. The subsequent docs-only commit triggered its own CI runs; refresh those against the current main SHA.
- Live repository check: no open pull requests and no other open issues before creating the next task.
- [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) is the proposed first Sprint 7 vertical slice: Wails desktop shell with a read-only persistent job-history screen. No implementation branch or PR has been started. Agree the scope before implementation.
- README, architecture, roadmap, testing, supported-recordings, project state and handoff now need to reflect this authoritative state; older historical checkpoints below are retained as history and must not override this section.


## Authoritative Sprint 7 checkpoint — 2026-12-23

- Main baseline before Sprint 7: `588cfe3418e0160685839209934c2d26cbbb4aa4`. Both [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51359897583) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51359897747) passed on that exact SHA.
- User approved [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34), the Wails desktop shell with read-only job history.
- Implementation branch: `feat/sprint-07-wails-job-history`.
- [Draft PR #35](https://github.com/amirali4602/ACDownloader/pull/35) is open and unmerged. Last fully validated implementation checkpoint: `76629bf625874755e1e45310f47bacedde4ed2b2`. The branch has subsequent documentation-only synchronization commits; refresh the live PR head and verify workflows before further changes. All three workflows passed on exact PR head `76629bf625874755e1e45310f47bacedde4ed2b2`: [Desktop](https://github.com/amirali4602/ACDownloader/actions/runs/51368701288), [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51368701230), and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51368701193). The native Windows binary compiled successfully. An interactive GUI startup smoke test remains a manual acceptance check.
- Added a separate `desktop/` Go module requiring Go 1.26.0+ and Wails v3.1.0. The existing root CLI module and Go 1.25 toolchain are unchanged.
- Added `desktop/history.JobHistoryService`, a read-only adapter over the existing `internal/app.JobHistoryService`. Its DTOs omit recording URLs, local asset/output paths and raw diagnostic strings. It presents acquisition and processing separately.
- Added the React/TypeScript Jobs screen with refresh, list selection, loading, empty and safe error states; component tests cover the principal states and stage distinction.
- Added `.github/workflows/desktop.yaml`: frontend/adapter checks on Ubuntu and a native Windows desktop build. Root Go quality gates and lint also run for the PR.
- Dependency review: Wails v3.1.0 is selected as the stable major version (Wails v2 is in maintenance mode); Wails/runtime, React, Vite, test libraries and TypeScript versions are pinned. Wails/runtime/React/Vite and test libraries are MIT; TypeScript is Apache-2.0. Desktop Go transitive license reporting is included in CI.
- Native prerequisites are documented in `desktop/README.md`. The current CI builds on Windows but does not automate an interactive GUI smoke test; perform that before declaring Issue #34 complete.
- No download controls, retry/resume controls, processing, SQLite, authentication or media reconstruction were added. Never merge without explicit user approval.


## Sprint 7 — Windows preview artifact checkpoint (2026-12-24)

- [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) is implemented in [draft PR #35](https://github.com/amirali4602/ACDownloader/pull/35), branch `feat/sprint-07-wails-job-history`. It remains open, draft and unmerged.
- Latest verified PR head: `69aaee5c8ca219164317c7b1efe14cc691d10c48`; base/main baseline: `588cfe3418e0160685839209934c2d26cbbb4aa4`.
- Exact-head workflows passed: [Desktop (Wails + React), run 51583350456](https://github.com/amirali4602/ACDownloader/actions/runs/51583350456), [Go quality gates, run 51583350441](https://github.com/amirali4602/ACDownloader/actions/runs/51583350441), and [Lint, run 51583350457](https://github.com/amirali4602/ACDownloader/actions/runs/51583350457).
- The Windows job built `desktop/bin/ACDownloader.exe`, packaged it with `desktop/TESTING-WINDOWS.md` and a SHA-256 manifest, extracted the ZIP, and verified the executable checksum. GitHub Actions artifact `ACDownloader-Windows-x64` (artifact ID `17766898657`) is available until 2027-01-23.
- The downloaded artifact was independently inspected: nested ZIP contents are readable, the executable has a valid PE signature, and its SHA-256 matches the packaged manifest.
- The artifact is a 30-day Actions preview, not a versioned GitHub Release. A release must wait for Issue #34 acceptance and explicit release approval.
- Manual Windows GUI startup/rendering smoke test is still outstanding. Follow `desktop/TESTING-WINDOWS.md`; do not claim the GUI was interactively tested from CI compilation alone.
- Keep PR #35 draft and unmerged until the user completes the Windows smoke test and accepts the result. Never merge without explicit user approval.

## Sprint 7 acceptance update — 2026-12-24

- [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) is closed as completed after the project owner confirmed the Windows x64 preview launches and the Jobs screen works.
- [PR #35](https://github.com/amirali4602/ACDownloader/pull/35), branch `feat/sprint-07-wails-job-history`, is open and ready for review (not merged). Current implementation head before this documentation-only sync: `0096b5ad9468c078d2c1df284742a39ff2a4a91f`.
- Go quality gates [run 51583828458](https://github.com/amirali4602/ACDownloader/actions/runs/51583828458), lint [run 51583828474](https://github.com/amirali4602/ACDownloader/actions/runs/51583828474), and Desktop (Wails + React) [run 51583828611](https://github.com/amirali4602/ACDownloader/actions/runs/51583828611) passed on that exact implementation head.
- Windows x64 Actions preview artifact `ACDownloader-Windows-x64` (artifact ID `17766293356`) includes the executable, SHA-256 manifest and testing guide; it expires 2027-01-23. The artifact's nested ZIPs and executable signature/checksum were independently verified.
- The user completed the interactive Windows smoke test successfully. This confirms launch and Jobs-screen rendering; it is separate from CI compilation.
- This is still an Actions preview, not a versioned GitHub Release. Do not merge PR #35 or publish a versioned release without explicit user approval. Re-run all workflows against the final documentation-updated PR head before merge.

## Sprint 7 post-merge status — 2026-12-24

- [PR #35](https://github.com/amirali4602/ACDownloader/pull/35) was merged by the project owner. Merge commit: `f6f2c35acf0355c6543838af6617045a955f6648`; live `main` points to this SHA at this checkpoint.
- [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) is closed as completed. The owner confirmed the Windows preview launches and the Jobs screen works.
- All five post-merge checks passed on the exact merge commit: frontend-and-adapter, golangci-lint, windows-downloader, test, and windows-native-build. Runs: [Desktop](https://github.com/amirali4602/ACDownloader/actions/runs/51600038298), [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51600038376), [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51600038481).
- Windows x64 Actions preview artifact remains available until 2027-01-23; it is a temporary CI artifact, not a versioned GitHub Release.
- Next decision: ask the user to explicitly confirm whether to publish a permanent versioned Windows GitHub Release. Do not infer release approval solely from the user's confirmation that PR #35 was merged.


## Authoritative current checkpoint — 2026-12-25

- Live `main` baseline at the start of this work: `351bde59e5fb4a385c5d08ed0c4387cdc57f51a5`. Go quality-gates and lint both passed on this exact SHA.
- Sprint 7 [PR #35](https://github.com/amirali4602/ACDownloader/pull/35) / [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) is merged/closed. The project owner manually confirmed the Windows app launches and renders the Jobs screen. Sprint 7 was a read-only history foundation, not the final desktop product.
- Sprint 8 [Issue #36](https://github.com/amirali4602/ACDownloader/issues/36) is in progress in draft [PR #39](https://github.com/amirali4602/ACDownloader/pull/39), branch `feat/sprint-08-desktop-download-jobs`.
  - Adds a desktop URL form, shared tracked acquisition through `internal/app.DownloadService`, persisted pending jobs, safe job/progress events, progress snapshots, context-backed cancellation, shutdown cancellation/waiting, duplicate active URL rejection and a two-active-job limit.
  - Desktop output defaults to the user's `Downloads/ACDownloader` directory.
  - The raw URL is only held for the active in-memory request; job persistence and UI DTOs remain sanitized. Successful acquisition leaves processing pending.
  - Frontend and backend tests, formatting check, exact-head CI and manual Windows acquisition smoke test remain pending. Keep PR #39 draft and unmerged until all acceptance gates pass and the project owner explicitly approves merge.
- Release automation [Issue #37](https://github.com/amirali4602/ACDownloader/issues/37) is in progress in [PR #38](https://github.com/amirali4602/ACDownloader/pull/38), branch `ci/windows-desktop-release-assets`.
  - Adds `.github/workflows/release-desktop.yaml`, triggered only after a published `v*` GitHub Release. It checks out the exact tag, builds/tests the Wails Windows x64 app, verifies the ZIP and SHA-256, then uploads the ZIP and standalone checksum manifest to the existing GoReleaser release.
  - It does not create tags or publish releases. All five PR checks, including actionlint workflow syntax validation, passed on exact head `9e54f4201f2a9c4e734a48604e0d6de66788c56f`; PR review and explicit merge approval remain pending. Do not merge without explicit user approval.
- No permanent versioned GitHub Release or version tag has been published yet.
- Sprint 8 report: `docs/sprint-reports/sprint-08.md`. See `docs/ROADMAP.md` for the revised remaining sequence: desktop acquisition, desktop processing workflow, integration/fixture testing, packaging/releases, optional AI.
- Preserve all existing media evidence constraints. Never infer FLV/F4V segment ordering, clock mapping, stream identity or synchronization. Never merge PRs or publish releases without explicit user approval.


## Live checkpoint — 2026-12-25 (supersedes earlier pending-release notes)

- Live `main`: `3663caf919ba54decb66d60a233bc89ba2ef90c8`.
- PR #38 (`ci/windows-desktop-release-assets`) merged as this SHA; Issue #37 is closed. The release-published workflow is on `main`; no tag or versioned release has been created.
- PR #39 (`feat/sprint-08-desktop-download-jobs`) remains open and draft; Issue #36 remains open. Latest reviewed code commits: `f08ccc55ed7e2983dae6f2802337228dc9502079` (frontend nullable progress guard) and `76caf9302b1683d91e28b9402d697f001e8c4de3` (gofmt alignment).
- Initial exact-head CI failure causes were confirmed from logs: `App.tsx` dereferenced nullable progress in a derived-percentage branch, and `internal/app/download.go` had a gofmt mismatch. Both fixes are committed. New exact-head Desktop, Go quality-gates and lint runs must be checked on the final updated PR head before acceptance; lint has passed on `76caf9302b1683d91e28b9402d697f001e8c4de3`, while Desktop and Go quality gates were still running at the last poll.
- Sprint 8 is not accepted yet. A fresh Windows preview and owner-run manual acquisition smoke test (authorized URL, progress, cancellation, duplicate prevention, output folder, restart/history, processing remains pending) are still required. Keep PR #39 draft and unmerged until acceptance and explicit approval.
- Sprint 9 is desktop processing workflow: surface existing inspection, plan-gated validation and byte-preserving MP4 publication in the GUI; only enable processing strategies supported by current evidence. Sprint 10 is end-to-end fixtures/platform integration; Sprint 11 is packaging and releases; Sprint 12 is optional AI.
- Preserve all constraints: no URL credential/path/raw diagnostic leakage; acquisition success is not processing success; no guessed FLV/F4V ordering, clock mapping, stream identity or synchronization; never merge or publish without explicit user approval.

- Sprint 8 security review found that inherited downloader `metadata.json` persisted the raw `SourceURL`; this is now sanitized by removing userinfo, query values and fragments before writing metadata, with a regression test in `internal/downloader/characterization_test.go`.

- Output-title sanitization now rejects `.`/`..` after invalid-character cleanup, preventing a recording title from resolving outside its per-job output folder; regression cases cover dot and traversal-shaped titles.

- Real downloader cancellation is now preserved when cancellation occurs before page/asset discovery; `Download` returns the context error instead of a generic no-assets failure, with an HTTP-server regression test.


## Final Sprint 8 implementation checkpoint — 2026-12-25

- Latest PR #39 head: `3240577e796e5a4cab0717a2231789bb086b593b`; PR remains open/draft and Issue #36 remains open. Feature branch is 0 commits behind `main` (`3663caf919ba54decb66d60a233bc89ba2ef90c8`).
- Exact-head CI is green: Desktop run `51791321334`, Go quality-gates run `51791321336`, and lint run `51791321352` all completed successfully on the exact head.
- Windows x64 preview artifact `ACDownloader-Windows-x64` (artifact ID `17850816415`) was uploaded from Desktop run `51791321334`. The ZIP contains `ACDownloader.exe`, `TESTING-WINDOWS.md`, and `SHA256SUMS.txt`; ZIP integrity and executable SHA-256 verification passed. Executable SHA-256: `5a435baa029ad577b160d841115a72a492bb0f371307ffea6076a7198e11b3b4`. Artifact expires 2027-01-24.
- Additional Sprint 8 hardening: sanitized persisted `metadata.json` source URLs; safe dot-only output title handling; preserved real downloader context cancellation; fixed nullable progress rendering, Go formatting and desktop Go composite literals. Regression tests cover each security/lifecycle case.
- Implementation and CI are ready for owner testing, but Sprint 8 is not accepted until the owner runs the Windows smoke test in `desktop/TESTING-WINDOWS.md` and reports results. Keep PR #39 draft and unmerged. Never merge without explicit approval.
- Next milestone after Windows acceptance and merge: Sprint 9 desktop processing workflow (inspection, plan-gated validation and validated MP4 publishing), keeping acquisition and processing states separate and enabling only evidence-supported processing.


## Authoritative live checkpoint — Sprint 9 started (2026-12-26)

- Live `main`: `8a81d1bf23ac40ce1ea0c94067be4e3c97f398e6`. Sprint 8 PR #39 is merged and Issue #36 is closed. The project owner confirmed the Windows acquisition workflow worked.
- Exact post-merge checks on `main` SHA `8a81d1bf23ac40ce1ea0c94067be4e3c97f398e6` passed: Desktop run [51998264734](https://github.com/amirali4602/ACDownloader/actions/runs/51998264734), Go quality gates [51998264761](https://github.com/amirali4602/ACDownloader/actions/runs/51998264761), and lint [51998264793](https://github.com/amirali4602/ACDownloader/actions/runs/51998264793).
- PR #39 merged; Issue #36 closed. No version tags or GitHub Releases currently exist. Release automation remains tag/release-triggered and does not publish by itself.
- Sprint 9 Issue [#40](https://github.com/amirali4602/ACDownloader/issues/40) is open. Draft PR [#41](https://github.com/amirali4602/ACDownloader/pull/41) is open on branch `feat/sprint-09-desktop-processing-workflow`; latest known branch head at this documentation update: `de7d73a1204cf9f1b9cc67d99bdb99d20e76cc8d`. Refresh the live PR head and exact-head CI before further edits.
- Sprint 9 implementation adds `desktop/processing.Service`, which composes the existing `internal/app.InspectService`, `ValidateService`, and `PublishService`. It loads completed jobs internally and does not return absolute asset/output paths to the frontend.
- Desktop processing UI now exposes read-only asset inventory and FFprobe facts, evidence-based plan/reasons, plan-gated MP4 validation with explicit user-supplied stream counts, and validated byte-preserving publication to `Downloads/ACDownloader/Published/<job-id>/`. Existing source assets are retained.
- Processing status is persisted separately from acquisition. Publication can be cancelled; normal shutdown cancels and waits. A processing state left running by a prior app lifetime is recovered as an interrupted failed attempt before retry.
- Desktop CI now includes race tests and vet for `desktop/processing` and still builds/packages the Windows preview. Exact-head Desktop, Go quality-gates and lint runs for the latest PR head are pending; do not claim success until they complete on that exact SHA.
- Acceptance still requires generated Wails bindings/build, CI green on the final head, Windows preview artifact, manual Windows testing of inspection, blocked FLV/F4V plan, explicit MP4 validation/publication and source preservation, then user review. PR #41 remains draft/unmerged.
- No FLV/F4V reconstruction is implemented. No segment ordering, stream identity, clock mapping or synchronization is inferred. Do not concatenate assets arbitrarily.
- Root CLI Go version is unchanged; desktop remains a separate Go module. Never merge PR #41 or publish a release without explicit project-owner approval.
- Sprint 10 remains end-to-end fixture/platform integration; Sprint 11 packaging and releases; Sprint 12 optional AI.

## Final Sprint 9 implementation validation — 2026-12-26

- Validated implementation commit: `0a898482dcb6480e111bd46762a995f2b8daef47`.
- Exact-commit workflows all passed: Desktop (Wails + React) run [52000932675](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675), Go quality gates [52000932658](https://github.com/amirali4602/ACDownloader/actions/runs/52000932658), and lint [52000932636](https://github.com/amirali4602/ACDownloader/actions/runs/52000932636).
- Desktop run passed Wails binding generation, 10 frontend behavior tests, TypeScript build, Go formatting, race tests for history/acquisition/processing, vet, dependency license audit, Windows x64 native build, packaged ZIP checksum verification and artifact upload.
- Windows preview artifact: `ACDownloader-Windows-x64`, artifact ID `17932707044`, 5,103,789 bytes, archive SHA-256 `992ec62e31d1c7759fddee71ef0d81a2b486a8cc5c2eeb8339276c9e1aa1ae8c`, expires 2027-01-25. Download from [successful Actions run](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675).
- The desktop processing adapter now returns a deliberately narrow `InspectionView`: asset manifest, XML evidence count, allowlisted media facts, evidence plan and safe diagnostics. Raw XML evidence and correlation payloads remain inside Go and are not serialized to the frontend.
- PR #41 remains draft and unmerged. Issue #40 remains open until the project owner completes the manual Windows smoke test and explicitly approves merge.
- Manual Windows acceptance remains outstanding: inspect a completed download, verify unsupported FLV/F4V remains blocked, validate and publish a supported single-MP4 case with explicit stream expectations, verify source preservation, overwrite protection, cancellation and persisted stage separation.
