# ChatGPT Handoff — ACDownloader

Paste this entire prompt into a new ChatGPT chat. **Always refresh live GitHub state before acting.**

You are my senior Go/software architect, media processing engineer and technical project manager for **ACDownloader**. Work directly in my connected GitHub repository when tools permit.

## Repository and current state

- Repository: https://github.com/amirali4602/ACDownloader
- Upstream: https://github.com/keanucz/AdobeConnectDL (MIT; preserve Keanu Czirjak's original copyright and license).
- Default branch: `main`.
- Sprint 0 PR #8 merged as `7994f237f1e735fb2eae1a722de496da3afc39ae`.
- Sprint 1 Issue #5 PR #9 merged as `aa577351b4376d879b2aace2dff0a5dc6803d1be`.
- On PR #9 head `c68812e579668d09fd862ba6c435a7aac237bcbf`, [Test / quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50647126227) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50647126233) both passed.
- Current `main` after Sprint 3 Issue #16: `c3de48019be40bbfb81da298ce31911228308628` (PR #16 merge commit).
- PR #11's feature branch `feat/sprint-01-safe-acquisition-lifecycle` has been merged; continue from `main`.
- Issue #6 is complete and closed; [PR #10 merged](https://github.com/amirali4602/ACDownloader/pull/10) as `3be3c45c1684ecfec41ade57ba86e4e55b1fe7d0`.
- PR #10 and PR #11 are merged; do not resume their feature branches.
- On that head, [Test / quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50649167251) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50649167179) both passed. The test job passed module checks, license report, race tests, vet and build.
- Issues #5, #6 and #7 are merged and closed. Sprint 1 is complete.
- Issue #7 is complete; [PR #11](https://github.com/amirali4602/ACDownloader/pull/11) merged into `main` as `8d2c5ed9f320540115241b9ed0ff9449d623c4b4`; Issue #7 is closed.
- Latest validated code revision: `139b80db11ae4de884a26e5a69fa11148b843057`.
- Read `PROJECT_STATE.md`, `docs/sprint-reports/sprint-00.md`, `docs/sprint-reports/sprint-01.md`, `docs/ARCHITECTURE.md`, `docs/REQUIREMENTS.md`, `docs/ROADMAP.md`, `docs/TESTING.md`, `docs/SUPPORTED_RECORDINGS.md`, `docs/LICENSING.md`, `DEPENDENCIES.md`, `THIRD_PARTY_NOTICES.md`, `BINARIES.md` and `docs/RETRY_AND_JOB_LIFECYCLE.md`.

## Product objective

Build a reliable Windows-first but cross-platform Adobe Connect downloader with Go core, Cobra CLI, later Wails + React + TypeScript GUI, SQLite job history, FFmpeg/FFprobe, GitHub Actions and GoReleaser. Prefer authorized canonical MP4 retrieval; inspect raw archives and timestamps before reconstructing. Never assume FLV concatenation is valid. Preserve source assets; never silently drop streams or claim success without validation.

Current code is inherited upstream CLI behavior. The Go module is `github.com/amirali4602/ACDownloader`; the inherited user-facing command and executable remain `adobeconnectdl`. Do not rename them without a separate approved scope.

## Sprint 0 — complete

PR #8 is merged. Sprint 0 established CI quality gates, dependency/license inventory, MP4Box/GPAC distribution safety, project documentation and handoff. Embedded MP4Box/GPAC archives and extraction code were removed from the current source tree; historical commits retain old blobs, which must not be restored to releases. Preserve upstream MIT attribution.

## Sprint 1 — complete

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

Issue #7 subsequently implemented safe temporary-file transfer, cleanup and promotion semantics. See the Issue #7 section below.

### Issue #7 — safe acquisition lifecycle — complete and merged

Branch: `feat/sprint-01-safe-acquisition-lifecycle`.

PR #11 implements:
- Unique sibling temporary-file downloads; response/body validation before promotion; sync and close before publication.
- Cleanup on HTTP, read, write, validation and cancellation errors; preservation of prior outputs unless explicit overwrite is requested.
- Atomic no-overwrite publication on non-Windows systems and Windows `MoveFileExW` with `MOVEFILE_WRITE_THROUGH`; `MOVEFILE_REPLACE_EXISTING` is used only for explicit overwrite.
- Explicit overwrite propagation through MP4, ZIP, VTT and document paths, including pool job submission.
- Non-blocking pool submission; explicit rejection when not started, stopped or full; convenience methods complete their result channels; concurrent Stop calls wait for shutdown.
- Context cancellation through active HTTP requests and queued-job processing.
- Typed HTTP status errors, transient classification for network failures, incomplete bodies, 408, 429 and 5xx, permanent 4xx handling, and raw `Retry-After` retention.
- Regression tests for pool rejection, full queue, concurrent shutdown, cancellation, existing-output preservation, explicit overwrite and HTTP status classification.
- CI includes Linux race/quality gates, Windows cross-compilation, and a Windows runtime downloader test job.

The transfer layer does not implement automatic retry scheduling or byte-range resume. Those remain higher-level/future work; `Retry-After` is retained as metadata for that layer.

Latest validated code revision `139b80db11ae4de884a26e5a69fa11148b843057`: [Test / Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50673832984), including Linux race tests, module/license checks, Windows cross-compilation, vet/build and the Windows downloader runtime job; [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50673833014). Coverage: `cmd` 25.7%, `internal/downloader` 86.1%, `internal/mp4box` 92.2%, `internal/version` 100.0%. The final documentation-only commits should be followed by a fresh check; always refresh live GitHub state.

**Completion:** User confirmed PR #11 was merged. The live `main` branch is at `8d2c5ed9f320540115241b9ed0ff9449d623c4b`; PR #11 is closed/merged and Issue #7 has been closed. Final PR-head test/quality gates, Windows runtime downloader job and lint passed.

- [#7 — Define acquisition interfaces and safe transfer lifecycle](https://github.com/amirali4602/ACDownloader/issues/7) — complete, closed.
- Sprint 1 is complete through Issue #7. Sprint 2 Issues #12, #14 and #15 are complete and merged. Sprint 3 starts with Issue #16.

## Sprint 2 — Recording inspection (complete)

### Completed Issue #12 — read-only recording asset inventory
- [Issue #12](https://github.com/amirali4602/ACDownloader/issues/12) and [PR #13](https://github.com/amirali4602/ACDownloader/pull/13) are complete; merge commit `38bb614e03b02f761f00acee913b7a840796a6dc`.

### Completed Issue #14 — structured XML evidence parsing
- [Issue #14](https://github.com/amirali4602/ACDownloader/issues/14) and [PR #14](https://github.com/amirali4602/ACDownloader/pull/14) are merged; Issue #14 is closed.
- Merge commit / current Sprint 2 base: `5383324b7f6db30db47b6ea6336d1348cd4b58e1`.
- Final PR head: `1cae54916d1dad362691a8f5579243e8590e25a2`.
- [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50680811969) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50680811887) passed on the final PR head. Both workflows also passed on the merge commit.
- `internal/recording` now includes the deterministic read-only asset manifest and fixture-grounded `ParseXMLEvidence`. XML timestamps remain raw with unspecified units; resource URLs are omitted; this is not timeline reconstruction.

### Completed Issue #15 — FFprobe-based local media stream inspection
- [Issue #15](https://github.com/amirali4602/ACDownloader/issues/15) and [PR #15](https://github.com/amirali4602/ACDownloader/pull/15) are merged; Issue #15 is closed.
- Merge commit / current main baseline: `d3e3fbeee60a69f9461f0d9fca5a07f6e0b9bf1d`.
- The merged `InspectMedia` API provides a typed, versioned, deterministic report of allowlisted local FFprobe stream/format facts. Execution is local-only, bounded and cancellable; arbitrary tags and raw stderr are not retained.
- Fake-process tests cover streams, malformed output, process errors, cancellation, limits and path validation. A generated two-stream MP4 passed an additional FFprobe smoke test.
- [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50682810519) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50682810575) passed on implementation revision `f2d5d6366445945fc12b31a42a42f78b9b89edca`; `internal/recording` coverage was 91.6%.

## Sprint 3 — Evidence correlation (complete)

### Completed Issue #16 — evidence-backed XML/media correlation
- [Issue #16](https://github.com/amirali4602/ACDownloader/issues/16) and [PR #16](https://github.com/amirali4602/ACDownloader/pull/16) are merged/closed.
- Merge commit: `c3de48019be40bbfb81da298ce31911228308628`.
- `internal/recording.BuildEvidenceCorrelation` produces a deterministic versioned inventory of XML raw time observations and FFprobe start-time facts with provenance. XML clock domains remain unknown; no timestamp conversion, offset fitting or synchronization is claimed; `playEvent/Number` remains unclassified.
- Final implementation CI passed: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50757006369) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50757006380). Post-merge CI also passed on merge commit: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50759040706), [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50759040541). Windows downloader runtime passed.
- No timeline reconstruction, FLV parsing/concatenation, remux/transcode or FFmpeg invocation was added.

## Sprint 4 — Media processing plan and output validation (in progress)

### Completed Issue #17 — evidence-driven media processing planner
- [Issue #17](https://github.com/amirali4602/ACDownloader/issues/17) and [PR #17](https://github.com/amirali4602/ACDownloader/pull/17) merged on 2026-12-22.
- Merge commit / current `main` baseline at merge: `34f25746027b927d913f09e141c94a1d3d16c798`.
- PR head: `b689e79930aea67430abfea4f38cd22e643ea51a`; CI-validated implementation revision: `369c257ef465eb8c0b720557637ef606c2714003`.
- Post-merge Go quality gates passed: https://github.com/amirali4602/ACDownloader/actions/runs/50998342324. Post-merge lint passed: https://github.com/amirali4602/ACDownloader/actions/runs/50998342294.
- `internal/recording.BuildProcessingPlan` emits a deterministic versioned plan with provenance/evidence references. One MP4 is selected only for validation/preservation; multiple MP4 candidates remain ambiguous; FLV/F4V-only reconstruction is blocked when authoritative ordering, clock mapping and synchronization evidence are absent.
- No FFmpeg execution, media reconstruction, source mutation or output promotion was introduced.

### Next implementation task
Build the safe media execution and output-validation foundation in a focused issue/PR:
- Add a shell-free, bounded, cancellable FFmpeg process adapter with explicit executable resolution, argument construction, timeout and output limits, and safe diagnostics (no raw secrets or unbounded stderr).
- Add output validation using FFprobe: parseable container, expected stream types/counts, non-zero/plausible duration, and integrity checks appropriate to the chosen operation.
- Write to a unique temporary sibling path; validate before atomic promotion; preserve an existing output on every failure; support explicit overwrite only.
- Keep execution separate from the pure processing planner and do not enable FLV/F4V reconstruction. Never infer ordering or synchronization from filenames, archive order, file size or timestamp magnitude.
- Test with fake child processes and small generated media fixtures; document platform-specific atomicity and external FFmpeg installation/licensing assumptions.

## Product behavior requirements to preserve

- Modes: download-only; download-and-process; process existing assets without downloading; validate existing output.
- Batch manifest supports URL plus custom lecture name. Bounded workers, progress, cancellation, continue after per-job failure, per-job results and non-zero batch exit if any required job fails.
- Future retry scheduling must use bounded attempts for transient errors only (timeouts/network resets, 408, 429, selected 5xx), exponential backoff+jitter and the retained Retry-After value. Do not blindly retry invalid URLs/auth failures. Automatic retries are not implemented yet.
- Safe resume is future work and requires range support, matching ETag/Last-Modified and valid Content-Range.
- Failed processing must be retryable without downloading again. Separate acquisition and processing state.
- Temp-file download, validate then atomic promote; preserve prior valid outputs; explicit overwrite.
- Preserve captions, transcripts, chat, metadata, docs and raw archives where available.
- FFprobe validation; never silently discard audio/video/subtitle streams.
- Authorized access only; no auth/access-control/DRM bypass; redact tokens; secure archive extraction against path traversal.

## Sprint roadmap

0. Research, licensing, architecture and repository baseline — complete.
1. Downloader core hardening and tests — complete (#5, #6 and #7 merged).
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

Refresh live GitHub state before acting. Sprint 0, 1, 2 and 3 are complete. PR #16 / Issue #16 merged into `main` as `c3de48019be40bbfb81da298ce31911228308628`. Post-merge Go quality gates passed at https://github.com/amirali4602/ACDownloader/actions/runs/50759040706 and lint passed at https://github.com/amirali4602/ACDownloader/actions/runs/50759040541; the Windows downloader runtime job passed.

Sprint 4 Issue #17 / PR #17 is merged into `main` as `34f25746027b927d913f09e141c94a1d3d16c798`. Post-merge Go quality gates passed (run 50998342324) and lint passed (run 50998342294). Read `PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `docs/TESTING.md`, `docs/SUPPORTED_RECORDINGS.md` and `docs/sprint-reports/sprint-04.md`. Issue #18 is now implemented in progress in PR #18; check GitHub Actions on the latest branch head, fix failures and request review after all checks pass. Use GitHub Actions CI/CD for Go tests and Windows runtime verification when local tooling is unavailable. Do not infer FLV/F4V segment ordering or synchronization from filenames, archive order, file size or timestamp magnitude. Keep docs synchronized and provide a continuation prompt at the end of each session.

## Current continuation — Sprint 4 Issue #18 (2026-12-22)

- Current base `main`: `b096f1059a51f6bfae3dbcb7be8a3460755c67c3`.
- Implementation branch: `feat/sprint-04-safe-media-output`.
- [Issue #18](https://github.com/amirali4602/ACDownloader/issues/18) is implemented in [PR #18](https://github.com/amirali4602/ACDownloader/pull/18). PR is open and ready for review; it is not merged. Never merge without the user's explicit approval.
- Implementation is in `internal/media/process.go`, `internal/media/process_test.go`, `internal/media/promote_unix.go` and `internal/media/promote_windows.go`.
- The adapter runs FFmpeg shell-free with argument arrays, explicit executable lookup (default `ffmpeg` from PATH), bounded stdout/stderr, timeout/cancellation, unique sibling temporary output, FFprobe validation, explicit stream/container/duration expectations, typed validation reason codes and atomic promotion.
- The Windows runtime job was expanded to test `internal/media` in addition to `internal/downloader`.
- Six project docs were synchronized, including this handoff and the Sprint 4 report.
- **Always use GitHub Actions CI/CD for Go tests and cross-platform verification when local tooling is unavailable.** A local Go 1.25 installation or local clone is not a prerequisite when GitHub Actions can run the checks. Verify actual workflow results and exact final PR head SHA before claiming success.
- CI passed on implementation head `1c847901bc70da0fd1576531a01d1e0ae7029dd8`: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51013605810), including Windows runtime tests for downloader and media, Windows cross-compilation, `go vet` and package builds; [lint](https://github.com/amirali4602/ACDownloader/actions/runs/51013605786). A documentation-only sync is being applied after these results; verify the rerun on its final head, review the full PR diff, then mark ready for user review. Do not merge without explicit approval.
- Never infer FLV/F4V ordering or synchronization from filenames, archive order, file size or timestamp magnitude. Keep reconstruction disabled without authoritative ordering, clock mapping, stream identity and synchronization evidence.


## Current continuation — Sprint 5 (authoritative update, 2026-12-22)

This section supersedes the older Sprint 4 / Issue #18 continuation notes above.

- Sprint 4 completed. [PR #18](https://github.com/amirali4602/ACDownloader/pull/18) merged as `6730f8fb0eb193fd09b1361578943ee68d2c8457`.
- Post-merge CI passed: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51018619783), [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51018619733).
- Sprint 5 Issue #20 job management merged in PR #21 at `e9259de10dd012790656ebedaedd21ed0e7fa47f`.
- Issue #22 is in progress in [PR #23 (ready for review)](https://github.com/amirali4602/ACDownloader/pull/23), branch `feat/sprint-05-validator-safe-resume`.
- Current implementation: validator-gated HTTP Range/If-Range, SHA-256 resource fingerprint without raw URL/query credentials, strict Content-Range and validator checks, safe full restart for 200/416/incompatible responses, durable partial staging and atomic promotion.
- GitHub Actions is the authoritative test environment. Verify Linux race tests, Windows runtime, cross-compilation, vet/build and lint against the exact final PR head SHA before requesting review.
- Always use GitHub Actions CI/CD for tests when local tooling is unavailable. Do not report tests as passing without checking their actual run and tested SHA.
- Preserve safety boundaries: no inferred FLV/F4V ordering or synchronization; no auth/access-control/DRM bypass; do not store signed URLs or raw credentials.

- Byte-range resume is tracked separately in [Issue #22](https://github.com/amirali4602/ACDownloader/issues/22); do not append uncertain bytes or treat file size as proof of range continuity.


## Current continuation — Issue #22

PR #21 was merged at `e9259de10dd012790656ebedaedd21ed0e7fa47f`; Sprint 5 job management is now merged. Continue with [Issue #22](https://github.com/amirali4602/ACDownloader/issues/22) in [PR #23 (ready for review)](https://github.com/amirali4602/ACDownloader/pull/23), branch `feat/sprint-05-validator-safe-resume`.

The current implementation uses validator-gated HTTP Range/If-Range requests, a credential-free SHA-256 resource fingerprint, strict Content-Range validation, restart-from-zero fallbacks, durable partial staging and atomic final promotion. Run and verify all tests through GitHub Actions CI/CD; local Go is not required. Always record final test and lint results against the exact PR head SHA. Do not merge without explicit approval.


- Final PR head `1fd5fc7c372285286fd74ec4792c51ba35f4cc62`: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51027887388), [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51027887335). Race tests, Windows runtime, Windows cross-compilation, dependency/license checks, vet and build passed. PR #23 is ready for review; do not merge without explicit approval.

## Authoritative continuation — 2026-12-22, Sprint 6 / PR #25

Sprint 5 is complete: PR #23 / Issue #22 merged into main at `890a3c1ef1cf73cab89ac028ecbbc413dec20214`. Post-merge Go quality gates run 51038397963 and lint run 51038397899 passed on that exact SHA.

Continue Sprint 6 Issue #24: https://github.com/amirali4602/ACDownloader/issues/24
Draft PR #25: https://github.com/amirali4602/ACDownloader/pull/25
Branch: `feat/sprint-06-app-download-service`.
Last known head: `128181245bcfba3f3cfc7ccb5e69bf62e87046b2` — refresh live state first.

Implemented: injectable `internal/app.DownloadService`; bounded batch concurrency; stable per-item outcomes; aggregate failures; context cancellation; blank URL validation; independent progress callbacks; CLI sequential and concurrent downloads routed through the service; CLI-owned interactive overwrite prompt and retry; URL redaction for userinfo, signed query values and fragments; deterministic service and CLI regression tests.

Latest exact-head CI at last check:
- Go quality gates: run 51042468433 — queued/in progress.
- Lint: run 51042468438 — queued/in progress.

Next steps: refresh latest PR head and workflow runs; inspect every job and failure log; fix issues; verify Linux/race, Windows runtime, Windows cross-compilation, vet/build, dependency/license checks and lint on the exact final head. Review command compatibility, URL-file behavior, overwrite prompt acceptance/decline and failure exit behavior. Update docs after validation. Keep PR #25 draft until complete. Never merge without explicit approval.

### Safety requirements

No authentication/access-control/DRM bypass. Do not log or persist credentials, session tokens or signed query values. Do not infer FLV/F4V ordering, stream identity, clock mapping or synchronization. Preserve upstream MIT license and copyright.

### Next-chat prompt

Continue ACDownloader at https://github.com/amirali4602/ACDownloader. First refresh live GitHub state: main SHA, Issue #24, PR #25, branch head and Actions. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/RETRY_AND_JOB_LIFECYCLE.md, docs/sprint-reports/sprint-05.md and docs/sprint-reports/sprint-06.md. Sprint 5 is complete at main SHA `890a3c1ef1cf73cab89ac028ecbbc413dec20214`; Go quality gates run 51038397963 and lint run 51038397899 passed on that exact SHA. Continue Sprint 6 Issue #24 in draft PR #25 on branch `feat/sprint-06-app-download-service`. Last known head `128181245bcfba3f3cfc7ccb5e69bf62e87046b2`; refresh before acting. Current implementation adds `internal/app.DownloadService` with bounded concurrency, per-input results, aggregate errors, cancellation, blank URL validation and independent progress callbacks. Both sequential and concurrent CLI acquisition use the service. Cobra owns prompts/presentation; overwrite retry is covered by tests. CLI diagnostics redact URL userinfo, query and fragment. Latest exact-head CI runs 51042468433 and 51042468438 were queued/in progress at last check. Diagnose/fix all CI failures, add any missing regression tests, and verify exact final-head checks. Do not mark Issue #24 complete until acceptance criteria pass. Never merge without my explicit approval. Preserve Adobe Connect access-control and credential safety, upstream MIT attribution, and never infer FLV/F4V ordering or synchronization. Update the handoff and provide another continuation prompt at the end of every session.

## Latest exact-head validation — 2026-12-22

PR #25 latest validated head: `22c312fc8a4efbed46765bb3efb72d9253dbdfda`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51043194786), including Linux/race tests, module tidy, dependency/license checks, Windows cross-compilation, vet/build and Windows downloader runtime.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51043194844) on the same SHA.
- Added active cancellation coverage and blank recording URL validation. The CLI regression suite covers flags, URL file parsing, overwrite acceptance/decline and URL redaction.
- PR #25 is still draft. Next: review the full diff against Issue #24 acceptance criteria, confirm no CLI behavior regression, then update PR description and mark ready only if all criteria are satisfied. Do not merge without explicit user approval.

### Updated next-chat prompt

Continue ACDownloader at https://github.com/amirali4602/ACDownloader. Refresh live GitHub state first. Sprint 5 is complete at main SHA `890a3c1ef1cf73cab89ac028ecbbc413dec20214`; Sprint 6 Issue #24 is in draft PR #25 on `feat/sprint-06-app-download-service`. Last validated PR head `22c312fc8a4efbed46765bb3efb72d9253dbdfda`: Go quality gates run 51043194786 and lint run 51043194844 both passed on that exact SHA. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/sprint-reports/sprint-05.md and docs/sprint-reports/sprint-06.md. Review PR #25's full diff against Issue #24 acceptance criteria, verify CLI compatibility and safe diagnostics, and identify any remaining gaps. Current implementation includes an injectable shared download service, bounded batch execution, stable per-item results, aggregate errors, cancellation, blank URL validation, per-item progress callbacks, sequential/concurrent CLI delegation, interactive overwrite tests, URL-file/flag tests and signed URL redaction. Keep the PR draft until acceptance is complete. Never merge without my explicit approval. Preserve Adobe Connect auth/credential safety and never infer FLV/F4V ordering or synchronization. Update docs and provide another continuation prompt at the end.

## Security/logging review and latest validation — 2026-12-22

Latest PR #25 validated head: `410ee833980821753c95a8e364e35378b906f117`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044091217): Linux/race tests, module tidy, dependency/license checks, Windows cross-compilation, vet/build and Windows downloader runtime.
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044090645) on the exact same SHA.
- Security review identified that HTTP client errors may contain signed URLs. Downloader and worker-pool logs now record error types instead of raw error strings. New tests verify query-value redaction for both direct downloader and pool paths.
- PR #25 remains draft. The next task is final diff/acceptance review, then mark ready only if every Issue #24 criterion is satisfied. Never merge without explicit user approval.

### Next-chat prompt

Continue ACDownloader at https://github.com/amirali4602/ACDownloader. Refresh live GitHub state first. Sprint 5 is complete at main SHA `890a3c1ef1cf73cab89ac028ecbbc413dec20214`. Continue Sprint 6 Issue #24 in draft PR #25 on branch `feat/sprint-06-app-download-service`. Last validated PR head: `410ee833980821753c95a8e364e35378b906f117`; Go quality gates run 51044091217 and lint run 51044090645 both passed on that exact SHA. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/sprint-reports/sprint-05.md and docs/sprint-reports/sprint-06.md. Review the full PR diff against Issue #24 acceptance criteria. Current work includes shared injectable download service, bounded concurrency, stable per-item results, aggregate errors, cancellation, blank URL validation, independent progress callbacks, sequential and concurrent CLI delegation, interactive overwrite handling, URL-file/flag regression tests, URL redaction, and downloader/pool error-log sanitization tests. Ensure no credentials or signed URL query values can appear in logs. Keep the PR draft until final review is complete. Never merge without my explicit approval. Preserve Adobe Connect access-control safety, upstream MIT attribution, and never infer FLV/F4V ordering or synchronization. Update docs and provide a continuation prompt at the end.

## Current exact-head CI — 2026-12-22

Current PR #25 head: `c2b36a591945a3f3a3f48de27730165a373171f6`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044597961).
- [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51044597875).
Both workflows passed on the exact same head. PR #25 is still draft. Continue with a final review against every Issue #24 acceptance criterion; do not merge without explicit approval.

### Current next-chat prompt

Continue ACDownloader at https://github.com/amirali4602/ACDownloader. Refresh live GitHub state first. Sprint 5 is complete at main SHA `890a3c1ef1cf73cab89ac028ecbbc413dec20214`. Sprint 6 Issue #24 is implemented in draft PR #25 on branch `feat/sprint-06-app-download-service`. Current exact PR head `c2b36a591945a3f3a3f48de27730165a373171f6`: Go quality gates run 51044597961 and lint run 51044597875 both passed on that exact SHA. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/sprint-reports/sprint-05.md and docs/sprint-reports/sprint-06.md. Review the complete PR #25 diff against Issue #24 acceptance criteria. The implementation includes shared injectable download service, bounded concurrency, stable per-item outcomes, aggregate errors, cancellation, blank URL validation, independent progress callbacks, sequential/concurrent CLI delegation, overwrite prompt/retry, public flags/URL-file tests, CLI URL redaction, and downloader/pool error-log sanitization tests. Keep PR draft until final review confirms every acceptance criterion. Never merge without my explicit approval. Preserve Adobe Connect access-control and credential safety, upstream MIT attribution, and never infer FLV/F4V ordering or synchronization. Update handoff and provide a continuation prompt at the end of each session.

## PR #25 review state

PR #25 has been marked **ready for review** and remains open/unmerged. Code head `835e30081a8371e8ebc7a2bf44d68ce567015b6d` passed Go quality gates (run 51045002513) and lint (run 51045002475) on that exact SHA. The next chat should refresh the live head and Actions after these documentation commits. Await explicit user approval before merging; do not merge automatically.


## Current handoff — 2026-12-22

Sprint 6 Issue #24 is complete. PR #25 merged into `main` as `a507b975e559f62941d615b9a1c390510b9da1a4`. Post-merge Go quality gates run 51060496361 and lint run 51060496340 both passed on that exact merge commit. Issue #24 is closed.

Current next task is Issue #26, [read-only inspect workflow for existing recording assets](https://github.com/amirali4602/ACDownloader/issues/26), in draft PR #27: https://github.com/amirali4602/ACDownloader/pull/27. Branch: `feat/sprint-06-read-only-inspect`. Latest validated implementation head before this documentation refresh: `c9a03d3dd06c6f6f36985682ecdb183c09c50e02`. [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51065535859) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51065535611) on that exact SHA. It adds `internal/app.InspectService` and `adobeconnectdl inspect <recording-directory>`, with deterministic JSON, safe per-file diagnostics, local-only FFprobe inspection and evidence-backed planning. Refresh the PR head and verify exact-head CI before proceeding. Review the full diff and expand tests for mixed media, malformed XML, FFprobe failures/cancellation and multiple candidates. Keep the PR draft until all Issue #26 acceptance criteria pass. Never merge without explicit approval.

### Next-chat prompt

Continue ACDownloader at https://github.com/amirali4602/ACDownloader. Refresh live main SHA, PR #27 head/state, Issue #26 and Actions first. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/SUPPORTED_RECORDINGS.md and docs/sprint-reports/sprint-06.md. Sprint 6 Issue #24 / PR #25 is complete; merge SHA is `a507b975e559f62941d615b9a1c390510b9da1a4`; post-merge Go quality gates run 51060496361 and lint run 51060496340 passed. Continue Issue #26 in draft PR #27 on branch `feat/sprint-06-read-only-inspect`; last validated head `c9a03d3dd06c6f6f36985682ecdb183c09c50e02`; Go quality gates run 51065535859 and lint run 51065535611 passed on that exact SHA. Review and improve the read-only inspect service/CLI and tests, run exact-head CI, then update docs and handoff. Do not merge without explicit user approval. Preserve access-control and credential safety, MIT attribution, and never infer FLV/F4V ordering or synchronization. After inspection, separately scope process-existing-assets and output validation commands; do not claim reconstruction support without authoritative evidence.


## Current authoritative handoff — 2026-12-22 (PR #27 merged)

Live GitHub state was verified:
- `main` SHA: `e40ad3b052bea268265d48978c017bcddbc02cef`.
- PR #27 is merged and closed. Head SHA: `67c93567784bd8c93a6f93f6b0bae54f6a06325b`; merge SHA: `e40ad3b052bea268265d48978c017bcddbc02cef`.
- Issue #26 is closed as completed.
- Post-merge Go quality gates [51083376864](https://github.com/amirali4602/ACDownloader/actions/runs/51083376864) and Lint [51083376846](https://github.com/amirali4602/ACDownloader/actions/runs/51083376846) passed on the exact merge SHA.
- PR #27 adds the read-only `inspect` CLI and `internal/app.InspectService`, deterministic versioned JSON, safe per-file diagnostics, local FFprobe inspection and evidence-backed planning. It does not execute FFmpeg or modify source assets.

Next task is [Issue #28 — plan-gated validation for existing local media assets](https://github.com/amirali4602/ACDownloader/issues/28). The task is validation-only: use FFprobe and explicit expectations for a single plan-authorized MP4, return stable safe JSON diagnostics, reject ambiguous/missing/stale candidates and unsafe paths, and leave all source assets unchanged. No FFmpeg processing, remuxing, transcoding, output publication or FLV/F4V reconstruction.

### Next-chat continuation prompt

Continue ACDownloader at https://github.com/amirali4602/ACDownloader.

First refresh live GitHub state: main SHA, open issues/PRs, Issue #28, and GitHub Actions for the exact current commit. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/SUPPORTED_RECORDINGS.md and docs/sprint-reports/sprint-06.md.

Sprint 0–5 are complete. Sprint 6 Issue #24 / PR #25 merged at `a507b975e559f62941d615b9a1c390510b9da1a4`. Sprint 6 Issue #26 / PR #27 merged at `e40ad3b052bea268265d48978c017bcddbc02cef`; post-merge Go quality gates run 51083376864 and lint run 51083376846 both passed on that exact SHA. Issue #26 is closed.

Next: Issue #28, https://github.com/amirali4602/ACDownloader/issues/28 — add plan-gated, read-only validation for existing local MP4 assets. Inspect the current implementation and tests before coding. Reuse existing FFprobe and `internal/media.ValidateOutput` capabilities only where expectations are explicit and evidence-backed. Do not invent duration/stream expectations or select among multiple MP4s. Reject symlinks, path escapes and stale/mismatched evidence. Keep source files unchanged and emit deterministic, versioned JSON with safe diagnostics.

No FFmpeg execution, remuxing, transcoding, output promotion or FLV/F4V reconstruction in this task. Never infer segment order, clock mapping, stream identity or synchronization. Use GitHub Actions for validation, verify exact commit SHAs, preserve upstream MIT attribution, and never merge a PR without my explicit approval. Update project docs and leave a continuation prompt at the end of the session.


## Current handoff — Issue #28 / PR #28 (2026-12-22)

Sprint 6 Issue #24 / PR #25 and Issue #26 / PR #27 are complete. PR #27 merged at `e40ad3b052bea268265d48978c017bcddbc02cef`; post-merge Go quality gates run 51083376864 and lint run 51083376846 passed on that exact merge SHA. Issue #26 is closed.

Current task: [Issue #28](https://github.com/amirali4602/ACDownloader/issues/28), implemented in [PR #28](https://github.com/amirali4602/ACDownloader/pull/28), branch `feat/sprint-06-plan-gated-validation`. Last fully validated implementation head before documentation refresh: `0685b161c473c6bbcdea04af34ea2cd1cce4d7f2`; [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51087091333) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51087091182) on that exact SHA. Refresh and verify Actions against the latest PR head after the docs commits.

PR #28 adds `internal/app.ValidateService` and `adobeconnectdl validate <recording-directory> <candidate-relative-path>`. It rebuilds the inspection plan, permits only one unambiguous plan-authorized MP4, requires explicit container and stream-count expectations, rechecks path components, rejects symlinks/path escapes/non-regular files, and uses the existing FFprobe-backed `media.ValidateOutput`. Reports are versioned JSON with relative paths and safe diagnostics; incomplete inspections omit the plan. It is read-only and never invokes FFmpeg.

### Next-chat continuation prompt

Continue ACDownloader at https://github.com/amirali4602/ACDownloader.

First refresh live GitHub state: main SHA, PR #28 state/head/draft/merged, Issue #28 state, and GitHub Actions for the exact latest PR head. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/SUPPORTED_RECORDINGS.md and docs/sprint-reports/sprint-06.md.

Sprint 0–5 are complete. Sprint 6 Issue #24 / PR #25 merged at `a507b975e559f62941d615b9a1c390510b9da1a4`. Sprint 6 Issue #26 / PR #27 merged at `e40ad3b052bea268265d48978c017bcddbc02cef`; post-merge Go quality gates run 51083376864 and lint run 51083376846 passed on that exact SHA. Issue #26 is closed.

Continue Issue #28 in PR #28: https://github.com/amirali4602/ACDownloader/pull/28, branch `feat/sprint-06-plan-gated-validation`. Last validated code head before docs refresh: `0685b161c473c6bbcdea04af34ea2cd1cce4d7f2`; Go quality gates run 51087091333 and lint run 51087091182 passed on that exact SHA. Refresh the latest head and rerun/verify exact-head checks after documentation commits.

Review the full diff and ensure the read-only validation command is safe: only one current plan-authorized MP4; explicit container and stream expectations; positive finite duration; safe diagnostics; no absolute paths; no symlinks/path escapes; source files unchanged. No FFmpeg execution, remuxing, transcoding, output promotion or FLV/F4V reconstruction. Do not merge without my explicit approval. Preserve access-control and credential safety, upstream MIT attribution, and never infer segment order, clock mapping, stream identity or synchronization. Keep docs synchronized and leave a continuation prompt at the end of the session.


### Latest Issue #28 verification — 2026-12-22

Latest implementation head before this final documentation sync: `13d4929af4dac71821b9c6d91b47336733c03abb`. [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51088606867) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51088606880) both passed on that exact SHA. Candidate path normalization and Lstat preflight now occur before inspection, and the selected candidate is rechecked after plan authorization immediately before FFprobe. Service-level tests cover symlink rejection.

PR #28 is ready for review, open and unmerged. The following documentation sync changes its head, so the next session must refresh the exact PR head and verify both CI workflows against that latest SHA before changing PR status. Do not merge without explicit approval.


## Current continuation prompt — PR #28 (2026-12-22)

Continue ACDownloader at https://github.com/amirali4602/ACDownloader. Refresh live main SHA, PR #28 state/head/draft/merged, Issue #28 and Actions for the exact latest PR head before acting. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/SUPPORTED_RECORDINGS.md and docs/sprint-reports/sprint-06.md.

Sprint 0–5 are complete. Sprint 6 Issue #24 / PR #25 merged at `a507b975e559f62941d615b9a1c390510b9da1a4`. Sprint 6 Issue #26 / PR #27 merged at `e40ad3b052bea268265d48978c017bcddbc02cef`; post-merge Go quality gates run 51083376864 and lint run 51083376846 passed on that exact merge SHA. Issue #26 is closed.

Continue review of [PR #28](https://github.com/amirali4602/ACDownloader/pull/28), branch `feat/sprint-06-plan-gated-validation`. At this checkpoint it is open, ready for review (not draft), and unmerged. Exact head `7680ff7493763d78fdfc454c942784af7f36286d` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51089804136) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51089803919). Refresh state and verify exact-head CI after any changes.

Review `internal/app/validate.go`, `internal/media/process.go`, `cmd/validate.go` and tests. Preserve the validation-only boundary: rebuild current inspection evidence; validate only one plan-authorized MP4; require explicit container and stream-count expectations; reject ambiguity, mismatch, path escapes, symlinks and non-regular files; emit deterministic versioned JSON with safe diagnostics; leave source bytes and directory entries unchanged. No FFmpeg execution, remuxing, transcoding, output promotion or FLV/F4V reconstruction. Never infer segment order, clock mapping, stream identity or synchronization. Never merge without my explicit approval. Keep the seven project docs synchronized and leave a fresh continuation prompt at the end of the session.


## Current continuation prompt — Issue #30 (2026-12-23)

Continue ACDownloader at https://github.com/amirali4602/ACDownloader.

First refresh live GitHub state: main SHA, PRs, Issue #30 state, and GitHub Actions for the latest main SHA. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/SUPPORTED_RECORDINGS.md and docs/sprint-reports/sprint-06.md.

Sprint 0–5 are complete. Sprint 6 Issue #24 / PR #25 merged at `a507b975e559f62941d615b9a1c390510b9da1a4`; Issue #26 / PR #27 merged at `e40ad3b052bea268265d48978c017bcddbc02cef`; Issue #28 / PR #28 merged at `6c556d5e24484cd7ba12690a1f1e345e351bc260`. Issue #28 adds the read-only plan-gated `validate` CLI and `internal/app.ValidateService`.

Post-merge Lint passed on merge SHA `6c556d5e24484cd7ba12690a1f1e345e351bc260`: https://github.com/amirali4602/ACDownloader/actions/runs/51335194709. Go quality gates run 51335194600 were still in progress at the last check; Windows downloader runtime passed. Refresh until completion and record the final conclusion against the exact merge SHA.

Next task: [Issue #30](https://github.com/amirali4602/ACDownloader/issues/30), “Publish a validated MP4 copy from existing recording assets.” Create a new branch from current main. Rebuild inspection/plan at execution time and accept only one eligible plan-authorized MP4 with complete evidence and explicit container/stream expectations. Validate source with FFprobe, copy bytes to a unique temporary sibling using bounded cancellable streaming, compute and verify digest/byte count, validate staged output with FFprobe, then atomically publish. Preserve source and any existing destination on failure; require explicit overwrite. Reject symlinks, path escapes, non-regular files, destination/source aliasing and ambiguous candidates. Keep the report deterministic/versioned/sanitized.

Do not invoke FFmpeg, remux, transcode, trim, concatenate, extract archives or reconstruct FLV/F4V. Never infer segment ordering, clock mapping, stream identity or synchronization. Test source mutation, cancellation, temp cleanup, overwrite behavior, digest equality and cross-platform atomic publication. Use GitHub Actions and verify exact SHAs. Never merge a PR without my explicit approval. Keep docs synchronized and leave a new continuation prompt at the end.


## Current work — Issue #30 (2026-12-23)

Branch: `feat/sprint-06-publish-validated-mp4-copy`, based on main `ecf68896fd358303c6558e9f4469b3db440bda86`.

Implemented so far: `internal/media/copy.go` adds validated byte-preserving MP4 publication; `internal/app/publish.go` adds a fresh-plan-gated service; `cmd/publish.go` adds `publish-mp4`; tests were added in media/app/cmd. CI has not yet been run on this branch. Refresh latest branch head and create/refresh a draft PR to run GitHub Actions. Review for gofmt, compile errors, security edge cases, and exact-head CI.

Preserve Issue #30 invariants: validate fresh complete evidence and exactly one plan-authorized MP4; require explicit MP4 container/stream expectations; validate source with FFprobe; bounded cancellable byte copy to temporary sibling; compare source/copy/staged SHA-256 and byte count; validate staged output with FFprobe; atomic publication; no overwrite without explicit opt-in; preserve source and existing destination on failure; reject symlinks, unsafe paths and aliases. No FFmpeg, transformation, archive extraction or FLV/F4V reconstruction. Never merge without explicit user approval.


## Current continuation prompt — Issue #30 / PR #31 (2026-12-23)

Continue ACDownloader at https://github.com/amirali4602/ACDownloader.

First refresh live main SHA, PR #31 state/draft/head, Issue #30 state, and GitHub Actions for the exact latest PR head. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/SUPPORTED_RECORDINGS.md and docs/sprint-reports/sprint-06.md.

Sprint 0–5 are complete. Sprint 6 Issue #24 / PR #25 merged at `a507b975e559f62941d615b9a1c390510b9da1a4`; Issue #26 / PR #27 merged at `e40ad3b052bea268265d48978c017bcddbc02cef`; Issue #28 / PR #28 merged at `6c556d5e24484cd7ba12690a1f1e345e351bc260`. Issue #30 is the next task.

Current PR: [PR #31 — Publish a validated MP4 copy from existing recording assets](https://github.com/amirali4602/ACDownloader/pull/31), branch `feat/sprint-06-publish-validated-mp4-copy`. At this checkpoint it is open, ready for review and unmerged. Code head `d27d3f579b5b2bc5d43a85d9ffb235c670f44d85` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51338113937) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51338113895). Go quality gates include Linux race/unit tests, Windows downloader/media runtime tests, Windows cross-compilation, module/license checks, vet and build. The latest documentation checkpoint also passed exact-head Go quality gates and lint; refresh live Actions before any further changes.

Issue #30 adds `adobeconnectdl publish-mp4 <recording-directory> <candidate-relative-path> <destination>`. Preserve the invariants: fresh complete inspection plan; exactly one authorized MP4; explicit MP4 container and stream-count expectations; source FFprobe validation; bounded/cancellable streaming copy to a temporary sibling; SHA-256 and byte-count checks binding validation to unchanged source bytes; staged-output FFprobe validation; atomic publication; explicit overwrite opt-in; source and existing destination preserved on failure; reject symlinks, path escapes, non-regular files and aliases. Report must be deterministic/versioned/sanitized.

Never invoke FFmpeg, remux, transcode, trim, concatenate, extract archives or reconstruct FLV/F4V. Never infer segment ordering, clock mapping, stream identity or synchronization. Never merge without my explicit approval. Keep the seven project docs synchronized and leave a new continuation prompt at the end of each session.


## Current continuation prompt — post-merge Sprint 6 (2026-12-23)

Continue ACDownloader at https://github.com/amirali4602/ACDownloader.

First refresh live GitHub state: main SHA, open issues/PRs, and Actions for the latest main SHA. Read PROJECT_STATE.md, docs/CHATGPT_HANDOFF.md, docs/ROADMAP.md, docs/ARCHITECTURE.md, docs/TESTING.md, docs/SUPPORTED_RECORDINGS.md and docs/sprint-reports/sprint-06.md.

Sprint 6 Issue #30 / PR #31 is merged. Merge commit and current main at the last checkpoint: `33614e4b8f27210a5d20e8a64faef2f57ad371f0`. Issue #30 is closed. PR #31 implements `adobeconnectdl publish-mp4`: fresh plan-gated authorization of exactly one MP4, explicit FFprobe expectations, source/staged validation, bounded cancellable byte-preserving copy, SHA-256/byte-count checks, safe temporary sibling and atomic publication, explicit overwrite, path/symlink/alias rejection.

Post-merge Lint passed on exact merge SHA: https://github.com/amirali4602/ACDownloader/actions/runs/51349963219. Go quality gates run 51349963195: Windows downloader runtime passed and Linux tests completed successfully; Windows cross-compilation was still in progress at the last checkpoint. Refresh the run and record final conclusion against exact SHA before claiming all gates passed.

The live open-issue list was empty after Issue #30 closed. Inspect roadmap and current repository state, then propose a narrowly scoped next issue. Do not start a new sprint or create implementation work until its objective and acceptance criteria are clear and approved. Preserve all invariants: never infer FLV/F4V segment ordering, clock mapping, stream identity or synchronization; no reconstruction without authoritative evidence; never merge a PR without explicit user approval. Use GitHub Actions for validation and verify exact SHAs. Keep documentation synchronized and leave a new continuation prompt.


## Current continuation prompt — Issue #32 / PR #33 (2026-12-23)

Continue ACDownloader at https://github.com/amirali4602/ACDownloader.

First refresh live GitHub state: main SHA, PR #33 state/draft/head, Issue #32 state, open issues/PRs, and GitHub Actions for the exact current PR head. Read `PROJECT_STATE.md`, `docs/CHATGPT_HANDOFF.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `docs/TESTING.md`, `docs/RETRY_AND_JOB_LIFECYCLE.md`, `docs/SUPPORTED_RECORDINGS.md`, and `docs/sprint-reports/sprint-06.md`.

Sprint 6 PR #31 / Issue #30 is merged. Merge SHA: `33614e4b8f27210a5d20e8a64faef2f57ad371f0`. Post-merge Go quality gates and lint passed on that exact SHA: https://github.com/amirali4602/ACDownloader/actions/runs/51349963195 and https://github.com/amirali4602/ACDownloader/actions/runs/51349963219.

Current task: [Issue #32](https://github.com/amirali4602/ACDownloader/issues/32), [PR #33](https://github.com/amirali4602/ACDownloader/pull/33), branch `feat/sprint-06-persistent-cli-job-history`. Latest code head at the last checkpoint: `6e47d17454b88a187f944c90f177c7e0d102a120`. The branch connects the existing `internal/jobs` store to the application download service, persists acquisition lifecycle before/after each attempted download, and adds `adobeconnectdl jobs list` and `adobeconnectdl jobs show <job-id>`. The root `--jobs-dir` flag overrides the default per-user config directory. URLs are sanitized before persistence; only stable error codes are stored. Processing remains pending after acquisition success.

Interactive overwrite retries reuse the original persisted job ID, and the retry URL must match the stored sanitized URL. A declined overwrite is recorded as cancelled. Batch result/input association is retained. Tests cover success, failure, cancellation, initial persistence failure, retry identity, mismatched retry URLs, batch partial failure, deterministic history, and secret redaction.

PR #33 is open, ready for review, and unmerged. Refresh exact-head Go quality gates and lint after the documentation commit; prior lint failures were formatting/typecheck issues that have been corrected in later commits. Do not mark ready until both workflows pass on the same latest head. Never merge without explicit user approval.

Out of scope: new retry/resume scheduling, processing execution, SQLite, GUI, or media reconstruction. Preserve all evidence rules: do not infer FLV/F4V segment ordering, clock mapping, stream identity or synchronization. Update all project docs and leave a new continuation prompt after substantial work.

## Latest continuation prompt — Sprint 7 proposal (2026-12-23)

Continue ACDownloader at https://github.com/amirali4602/ACDownloader.

### Refresh first
Refresh live `main` SHA, open issues/PRs, Issue #34 state, and GitHub Actions for the exact latest `main` commit. Read `PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `docs/TESTING.md`, `docs/SUPPORTED_RECORDINGS.md`, `docs/RETRY_AND_JOB_LIFECYCLE.md`, and `docs/sprint-reports/sprint-06.md`.

### Completed
- [PR #31](https://github.com/amirali4602/ACDownloader/pull/31) / Issue #30: plan-gated byte-preserving MP4 publication.
- [PR #33](https://github.com/amirali4602/ACDownloader/pull/33) / Issue #32: persistent CLI acquisition job history.
- PR #33 merged as `c46dbf663af2035422eced32b23baeead89962af`; Issue #32 is closed.
- Post-merge lint passed: https://github.com/amirali4602/ACDownloader/actions/runs/51359098494.
- Post-merge Go quality gates: https://github.com/amirali4602/ACDownloader/actions/runs/51359098479. Both post-merge workflows passed on the exact merge SHA: Go quality gates (including Linux tests, Windows downloader runtime, Windows cross-compilation, module/license checks, vet and build) and lint. The later docs-only main commit triggered separate CI; refresh against the current main SHA.

### Next proposed task
[Issue #34 — Wails desktop shell with read-only job history](https://github.com/amirali4602/ACDownloader/issues/34).

Scope: a minimal Wails + React/TypeScript desktop app, showing persisted jobs and selected job details through typed bindings to the existing `internal/app.JobHistoryService` and JSON store. Separate acquisition and processing statuses. Explicit refresh and loading/empty/error states. No download controls, retries, media processing, authentication, or SQLite migration.

No implementation has started. Confirm the scope with the user before creating a feature branch or writing code. Keep the frontend thin and reuse application services. Audit dependencies/licenses and document platform prerequisites.

### Non-negotiable constraints
- Never merge a PR without explicit user approval.
- Use GitHub Actions for validation when local Go is unavailable; verify checks against exact commit SHAs.
- Do not infer FLV/F4V segment ordering, clock mapping, stream identity or synchronization.
- Do not claim acquisition success means processing is complete.
- Preserve sanitized URLs and stable error codes; do not expose credentials or signed URL values.
- Keep README, project state, roadmap, architecture, testing, supported-recordings, sprint reports and handoff synchronized.
- End substantial sessions with a ready-to-paste continuation prompt.


---

## Current continuation checkpoint — Sprint 7 / PR #35 (2026-12-23)

You are continuing ACDownloader at https://github.com/amirali4602/ACDownloader.

### Refresh first
Refresh live `main` SHA, PR #35 state/head SHA, Issue #34 state, open issues/PRs, and GitHub Actions for the exact latest PR head. Read `PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `docs/TESTING.md`, `docs/SUPPORTED_RECORDINGS.md`, `docs/RETRY_AND_JOB_LIFECYCLE.md`, `docs/sprint-reports/sprint-06.md`, and `docs/sprint-reports/sprint-07.md`.

### User approval and current work
The user explicitly approved Issue #34. [Draft PR #35](https://github.com/amirali4602/ACDownloader/pull/35) is open on `feat/sprint-07-wails-job-history`; it implements the first Wails + React/TypeScript read-only job-history slice. Last fully validated implementation checkpoint: `76629bf625874755e1e45310f47bacedde4ed2b2`. The branch has subsequent documentation-only synchronization commits; refresh the live PR head and verify workflows before further changes. All three workflows passed on exact PR head `76629bf625874755e1e45310f47bacedde4ed2b2`: [Desktop](https://github.com/amirali4602/ACDownloader/actions/runs/51368701288), [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51368701230), and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51368701193). The native Windows binary compiled successfully. An interactive GUI startup smoke test remains a manual acceptance check.

### Implementation summary
- Separate `desktop/` Go module: Go 1.26.0+, Wails v3.1.0. Root CLI remains on Go 1.25.
- `desktop/history.JobHistoryService` adapts the existing `internal/app.JobHistoryService`; no duplicate persistence or job-state logic.
- Narrow DTOs omit recording URLs, query values, fragments, local paths and raw diagnostics.
- React/TypeScript Jobs UI includes refresh, selection, empty/loading/error states and separate acquisition/processing state.
- Frontend behavior tests and Go adapter tests added.
- Desktop CI checks frontend and adapter on Ubuntu and builds a native Windows binary. Root Go quality gates and lint also run on the PR.
- Wails v3.1.0 selected because v3 is the stable current major; v2 is in maintenance mode. Go 1.26 is required by v3, so the desktop module is isolated from the existing CLI module. Dependency versions and direct licenses are documented in `desktop/README.md`.

### Next actions
1. Perform an interactive Windows startup smoke test if a suitable desktop environment is available. CI proves the binary compiles, not that a window launches and renders correctly.
2. Review the final PR #35 diff and confirm the read-only UI meets Issue #34 acceptance criteria.
3. If any change is made, update the docs and re-run all three workflows against the new exact head SHA.
4. Keep PR #35 draft until the smoke test/review is complete. Ask the user before marking it ready or merging.
5. Do not start download controls, retry/resume, or media processing under this issue.

### Non-negotiable constraints
- Never merge a PR without explicit user approval.
- Use GitHub Actions for validation when local Go is unavailable; verify checks against exact commit SHAs.
- Do not infer FLV/F4V segment ordering, clock mapping, stream identity or synchronization.
- Do not claim acquisition success means processing is complete.
- Do not expose credentials, signed URL values, raw diagnostics or local paths in the desktop UI.
- Keep the frontend read-only; no download/retry/process controls in Issue #34.
- End substantial sessions with a ready-to-paste continuation prompt.


## Current continuation prompt — Windows preview / Sprint 7 (2026-12-24)

Continue ACDownloader at https://github.com/amirali4602/ACDownloader.

Refresh live GitHub state before further changes: main SHA, PR #35 state/draft/head, Issue #34 state, and Actions for the exact latest PR head. Read `PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `docs/TESTING.md`, `docs/SUPPORTED_RECORDINGS.md`, `desktop/README.md`, and `desktop/TESTING-WINDOWS.md`.

Sprint 0–6 are complete. Sprint 7 Issue #34 is implemented in [draft PR #35](https://github.com/amirali4602/ACDownloader/pull/35), branch `feat/sprint-07-wails-job-history`. It remains open, draft and unmerged. Latest validated head at this checkpoint: `69aaee5c8ca219164317c7b1efe14cc691d10c48`; base/main baseline: `588cfe3418e0160685839209934c2d26cbbb4aa4`. Exact-head workflows passed: Desktop run 51583350456, Go quality gates run 51583350441, and Lint run 51583350457.

The desktop CI now publishes a 30-day Windows x64 preview artifact named `ACDownloader-Windows-x64`. Successful workflow run: https://github.com/amirali4602/ACDownloader/actions/runs/51583350456. Artifact ID: `17766898657`; expires 2027-01-23. It contains `ACDownloader.exe`, `SHA256SUMS.txt`, and `TESTING-WINDOWS.md`. The Windows build, ZIP packaging, extraction, and SHA-256 verification all passed. The downloaded artifact was independently inspected: both ZIP layers are valid, the executable has a valid PE signature, and its SHA-256 matches the packaged manifest.

Next: ask whether the user has completed the interactive Windows GUI smoke test. If yes, review the results and fix any startup/rendering issues. If not, direct them to the Actions artifact above or the preview ZIP and ask them to follow `desktop/TESTING-WINDOWS.md`. Compilation and PE/ZIP inspection do not prove interactive window startup or rendering.

Do not create a versioned GitHub Release until Issue #34 acceptance and explicit user approval. Keep PR #35 draft and unmerged until acceptance; never merge without explicit user approval. Do not add download/retry/process controls under Issue #34. Acquisition and processing remain independent; do not infer media reconstruction or synchronization behavior. Preserve safe DTO boundaries and keep documentation synchronized.

## Current continuation — Sprint 7 acceptance complete, PR #35 ready (2026-12-24)

- [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) is closed as completed. The project owner manually launched the Windows x64 preview and confirmed the app works, including the Jobs screen.
- [PR #35](https://github.com/amirali4602/ACDownloader/pull/35) is open and ready for review (not draft, not merged), branch `feat/sprint-07-wails-job-history`. The PR title is `Sprint 7: Wails desktop job history`.
- The implementation head before this documentation-only sync was `0096b5ad9468c078d2c1df284742a39ff2a4a91f`. Go quality gates run 51583828458, lint run 51583828474 and Desktop (Wails + React) run 51583828611 all passed on that exact SHA.
- Windows x64 preview artifact `ACDownloader-Windows-x64`, artifact ID `17766293356`, expires 2027-01-23. It contains `ACDownloader.exe`, `SHA256SUMS.txt` and `TESTING-WINDOWS.md`. Its ZIP contents, PE signature and executable checksum were independently verified. This is a 30-day Actions artifact, not a versioned release.
- No GUI process/download controls were added. The desktop screen remains read-only and acquisition/processing status remains separate. Do not infer FLV/F4V ordering, clock mapping, stream identity or synchronization.
- Next: refresh live main/PR/issue state and verify GitHub Actions on the final docs-updated PR head. Never merge without explicit user approval. Do not publish a versioned GitHub Release until the user explicitly approves the merge/release.

## Post-merge continuation — Sprint 7 (2026-12-24)

- Live GitHub confirms [PR #35](https://github.com/amirali4602/ACDownloader/pull/35) is merged and closed. Merge commit and current `main` SHA at this checkpoint: `f6f2c35acf0355c6543838af6617045a955f6648`.
- [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) is closed completed. The project owner manually confirmed the Windows x64 preview launches and the Jobs screen renders correctly.
- All five post-merge checks passed on exact merge SHA `f6f2c35acf0355c6543838af6617045a955f6648`: frontend-and-adapter, golangci-lint, windows-downloader, test and windows-native-build. Workflow runs: [Desktop](https://github.com/amirali4602/ACDownloader/actions/runs/51600038298), [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51600038376), [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51600038481).
- The 30-day Actions artifact `ACDownloader-Windows-x64` is a temporary preview, not a versioned release. The user originally requested a Windows release, but their latest message only confirmed merging PR #35; obtain explicit confirmation before publishing a permanent versioned GitHub Release.
- Next: refresh current `main` and post-merge checks. If user approves a versioned Windows release, inspect the repository's release workflow/tag conventions, choose a version consistent with the project, create release assets from a clean CI build, verify checksums, and update docs. Do not fabricate release artifacts or claim the GUI was CI-smoke-tested; the interactive GUI test was performed by the user.
- Preserve Sprint 7 boundaries: read-only Jobs UI; acquisition and processing separate; no inferred media reconstruction/synchronization; no unapproved features.


## Current continuation prompt — Sprint 8 desktop acquisition (2026-12-25)

Continue ACDownloader at https://github.com/amirali4602/ACDownloader.

### Refresh first

Refresh live `main` SHA, PR #38 and PR #39 state/head SHA, Issues #36 and #37, open issues/PRs, and GitHub Actions for the exact latest PR heads. Read `PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `docs/RETRY_AND_JOB_LIFECYCLE.md`, `docs/TESTING.md`, `desktop/README.md`, `desktop/TESTING-WINDOWS.md`, and `docs/sprint-reports/sprint-08.md`.

### Main checkpoint

- Current main at last refresh: `351bde59e5fb4a385c5d08ed0c4387cdc57f51a5`; Go quality gates and lint passed on this exact SHA.
- Sprint 7 PR #35 / Issue #34 is merged/closed. The owner confirmed the Windows app launches and renders the Jobs screen. This was a read-only foundation, not the finished downloader.

### Sprint 8 — desktop acquisition (in progress)

- Issue #36: https://github.com/amirali4602/ACDownloader/issues/36
- Branch: `feat/sprint-08-desktop-download-jobs`
- Draft PR #39: https://github.com/amirali4602/ACDownloader/pull/39
- Latest known head: `ccf28e21da110cdc0e5a44ac08e5a799eb7042ab` (includes docs updates; refresh before acting).
- Adds an Add a recording form; uses the existing tracked `internal/app.DownloadService` and shared JSON job store; persists a sanitized pending record before network work; uses raw URL only in memory; emits safe job/progress events; supports context-backed cancel and normal-shutdown cancellation/waiting; rejects duplicate active URLs; caps active desktop jobs at two.
- The GUI refreshes pending/running jobs, displays video-transfer byte progress only where known, and keeps acquisition and processing separate. Default output is the user's `Downloads/ACDownloader`.
- Tests added for sanitized persistence, duplicate submission, progress event/snapshot, cancellation and invalid URL. Desktop CI was expanded to run race/vet on both `history` and `acquisition` and verify gofmt.
- Exact-head CI on the latest PR head was queued at last poll. Refresh all workflows and fix failures before changing PR #39 from draft.
- Manual Windows smoke test is still required: add an authorized recording, observe acquisition/progress, cancel a job, restart and verify persistent history. Do not merge without explicit user approval.
- Do not add media processing, retries/resume, SQLite or FLV/F4V reconstruction to this issue.

### Release workflow (separate)

- Issue #37: https://github.com/amirali4602/ACDownloader/issues/37
- Branch: `ci/windows-desktop-release-assets`
- PR #38: https://github.com/amirali4602/ACDownloader/pull/38
- Latest known head: `9e54f4201f2a9c4e734a48604e0d6de66788c56f`.
- Adds `.github/workflows/release-desktop.yaml`: triggered only by a published `v*` release; checks out the exact tag; builds/tests the Wails Windows x64 app; verifies ZIP and SHA-256; uploads the ZIP and checksum manifest to the GoReleaser-created release.
- It does not create tags or publish releases. Actionlint validation was added to the shared lint workflow; all five checks including actionlint passed on this exact head. The command ignores only actionlint's false-positive unknown-label warning for the repo's existing `ubuntu-26.04` hosted runner.
- Never merge PR #38 without explicit user approval. No versioned release has been published.

### Non-negotiable constraints

- Use GitHub Actions for validation when local Go/runtime is unavailable; verify checks against exact commit SHAs.
- Never merge a PR or publish a release without explicit user approval.
- Preserve sanitized URL and DTO boundaries; never emit recording URL query values, local paths or raw diagnostics.
- Acquisition success is not processing success.
- Never infer FLV/F4V segment ordering, clock mapping, stream identity or synchronization.
- After Sprint 8, do not stop at downloads: Sprint 9 is the desktop processing workflow, exposing existing inspect/validate/byte-preserving publish capabilities and supported canonical-MP4 processing. Sprint 10 is end-to-end fixture/platform integration testing; Sprint 11 is packaging/release; Sprint 12 is optional AI. Keep README, architecture, roadmap, project state, sprint report and this handoff synchronized.


## Authoritative continuation — 2026-12-25, Sprint 8

Repository: https://github.com/amirali4602/ACDownloader

### Live state at last refresh

- `main`: `3663caf919ba54decb66d60a233bc89ba2ef90c8`.
- PR #38 merged at that SHA; Issue #37 closed. `.github/workflows/release-desktop.yaml` is now on main. It runs only for a published `v*` Release, builds the Windows desktop app from the exact tag, verifies ZIP/checksum and uploads assets. It does not create tags or releases. No versioned release/tag exists.
- PR #39 remains open/draft on `feat/sprint-08-desktop-download-jobs`; Issue #36 remains open.
- Latest code fixes at last checkpoint: `f08ccc55ed7e2983dae6f2802337228dc9502079` (null-safe progress rendering) and `76caf9302b1683d91e28b9402d697f001e8c4de3` (gofmt). Lint passed on the latter; Desktop and Go quality-gates were still running. Refresh live PR head and exact-head runs before any further action.

### Diagnosed first CI failures

- Desktop workflow run `51787016891` failed `npm run build`: `desktop/frontend/src/App.tsx` dereferenced nullable `progress` after checking the derived `progressPercent`; fixed with null-safe byte fallbacks.
- Lint run `51787016939` failed gofmt on `internal/app/download.go` `DownloadRequest.ProgressFor` field alignment; fixed.
- The same failed Desktop run had all 8 frontend behavior tests passing. Adapter tests, vet, license audit, native Windows build and artifact packaging were skipped after type-check failure.
- Go quality-gates run `51787016901` passed its Linux test/build/vet/cross-compile and Windows downloader jobs.

### Required next steps

1. Refresh PR #39 current head and Desktop, Go quality-gates, and lint runs for that exact SHA. Do not rely on the older `76caf...` if docs commits have advanced the branch.
2. If checks pass, verify a Windows x64 preview artifact exists for that exact commit. If not, diagnose the workflow and rerun after a fix.
3. Review generated Wails bindings and all 18 changed files; particularly check cancellation lifecycle, shutdown, URL sanitization, output paths, duplicate submissions, two-job limit, progress semantics and error persistence.
4. Provide the exact Windows artifact and testing instructions. Wait for the project owner's manual test results; do not merge.
5. After the owner confirms the Windows acquisition test, update acceptance docs and ask for explicit merge approval.
6. Sprint 9 is desktop processing: expose existing inspect, plan-gated validate and byte-preserving publish capabilities; keep processing separate from acquisition. No unsupported FLV/F4V reconstruction.

### Non-negotiable rules

- Root CLI stays on Go 1.25; desktop remains an independent Go 1.26+ module.
- Use GitHub Actions for validation when local Go/runtime is unavailable; verify exact commit SHA.
- Never merge a PR or publish a release without explicit user approval.
- Never expose signed URL query values, local paths or raw diagnostics to UI/events/logs.
- Acquisition success is not processing success. Never infer FLV/F4V ordering, clock mapping, stream identity or synchronization.
- Keep PROJECT_STATE, ROADMAP, ARCHITECTURE, sprint report, README and this handoff synchronized; provide a complete next-chat prompt after each milestone.


### Security review addition — metadata URL persistence

Sprint 8 review discovered the inherited downloader persisted raw `recordingInfo.Source` in `metadata.json`. This was fixed in `internal/downloader/helpers.go` by applying `sanitizeMetadataURL` (remove userinfo, query and fragment) and adding `TestWriteMetadataSanitizesSourceURL` in `internal/downloader/characterization_test.go`. Include this regression test in the exact-head Go quality-gates validation; do not claim credentials stay out of all persisted artifacts unless this change is present.


### Filesystem safety hardening — remote output titles

Sprint 8 review also found that `sanitize` could return `..` for a title reduced to dot-only text after invalid-character replacement. `internal/downloader/helpers.go` now falls back to `recording` for `.`, `..` after cleanup; `internal/downloader/characterization_test.go` covers `.`, `..` and `../`. Keep this change and its tests in the final exact-head validation.


### Real downloader cancellation regression

A real HTTP-level regression was found: when cancellation occurred before page/asset discovery, the downloader could return the generic no-assets error and the tracked service would persist `failed` instead of `cancelled`. `internal/downloader/downloader.go` now returns `ctx.Err()` before no-assets or success returns; `internal/downloader/characterization_test.go` adds `TestDownloadReturnsContextCancellationWhenNoAssetsArrive`. Ensure this runs in final exact-head Go quality gates.


## Final authoritative handoff — 2026-12-25

Repository: https://github.com/amirali4602/ACDownloader

### Exact live state

- `main`: `3663caf919ba54decb66d60a233bc89ba2ef90c8`.
- PR #38 merged; Issue #37 closed. PR #39 remains open/draft; Issue #36 remains open.
- PR #39 branch: `feat/sprint-08-desktop-download-jobs`; latest head `3240577e796e5a4cab0717a2231789bb086b593b`; branch is 0 commits behind main.
- Exact-head checks all passed: Desktop `51791321334`; Go quality-gates `51791321336`; lint `51791321352`.
- Windows preview: artifact `ACDownloader-Windows-x64`, ID `17850816415`, run https://github.com/amirali4602/ACDownloader/actions/runs/51791321334. Contents: `ACDownloader.exe`, `TESTING-WINDOWS.md`, `SHA256SUMS.txt`. Package integrity and executable SHA-256 verified; SHA-256 `5a435baa029ad577b160d841115a72a492bb0f371307ffea6076a7198e11b3b4`. Expires 2027-01-24.

### Implementation review and hardening

- Desktop submission uses shared Go application/download services and the existing job store; pending job is persisted before network work.
- Supports safe URL persistence, live job/progress events, actual context cancellation, shutdown cancellation/waiting, active duplicate prevention and maximum two active desktop jobs.
- Output is organized under `Downloads/ACDownloader/<job-id>/...`.
- Regression hardening strips userinfo/query/fragment from `metadata.json` source URLs; rejects dot-only remote output names; preserves context cancellation before asset discovery. Tests cover those cases.
- Frontend tests, typecheck/build, Go formatting, desktop adapter race tests, vet, dependency license audit, root Go tests, Windows cross-compilation and Windows downloader tests passed on the exact head.

### Immediate next step — owner Windows acceptance

Ask the project owner to download the artifact from the Actions run above, extract it, verify the executable against `SHA256SUMS.txt`, and follow `desktop/TESTING-WINDOWS.md`. Specifically test authorized URL submission, pending/running/succeeded states, byte progress or indeterminate progress, cancellation, duplicate active URL rejection, two-job cap, output folder, restart/history persistence, no URL/path/diagnostic leakage, and processing remaining pending. Do not merge PR #39. Wait for the owner's feedback and explicit merge approval.

### After manual acceptance

1. Fix any reported Windows issues on the same feature branch and rerun all checks on the exact new head.
2. Update the sprint report and handoff with manual results.
3. Ask for explicit approval before merging PR #39.
4. After merge, start Sprint 9: desktop processing workflow exposing inspection, evidence-based processing plans, plan-gated validation and validated MP4 publishing. Keep acquisition/processing states separate; no speculative FLV/F4V ordering, stream identity, clock mapping or synchronization.

### Rules

- Never merge or publish a release without explicit approval.
- Never expose signed URL query values, local paths or raw diagnostics in UI/events/logs.
- Acquisition success is not processing success.
- Do not invent media ordering, stream identity, clock mapping or synchronization.
- Keep project state, roadmap, architecture, README, sprint report and this handoff synchronized.


## Authoritative continuation — Sprint 9 (2026-12-26)

Repository: https://github.com/amirali4602/ACDownloader

### Live baseline

- `main`: `8a81d1bf23ac40ce1ea0c94067be4e3c97f398e6`.
- Sprint 8 PR #39 merged; Issue #36 closed. Owner manually tested the Windows desktop acquisition workflow and confirmed it works.
- Post-merge checks all passed on exact main SHA: Desktop run 51998264734, Go quality gates 51998264761, lint 51998264793.
- No version tags or GitHub Releases exist. Release workflow only runs after a published v* release and does not create one.
- Sprint 9 Issue #40 open; draft PR #41 open; branch `feat/sprint-09-desktop-processing-workflow`; latest recorded head at this update `de7d73a1204cf9f1b9cc67d99bdb99d20e76cc8d`. Refresh PR, branch and exact-head workflows before acting.

### Sprint 9 implementation

- New `desktop/processing/service.go` composes the existing shared `app.InspectService`, `app.ValidateService` and `app.PublishService`. It loads the persisted job internally and only allows processing after successful acquisition and a non-empty asset directory.
- `InspectRecording` is read-only and returns the shared versioned inspection report with relative asset paths; absolute recording paths stay internal.
- `ValidateMP4` delegates to the existing plan-gated validator and requires explicit `media.OutputExpectation` values. It cannot authorize ambiguous candidates or unsupported reconstruction.
- `PublishMP4` delegates to the existing byte-preserving publisher, writes to `Downloads/ACDownloader/Published/<job-id>/<filename>.mp4`, rejects unsafe names, requires explicit overwrite consent, and updates the processing lifecycle independently of acquisition.
- Processing cancellation and shutdown cancellation/waiting are supported. A persisted running processing stage with no active operation is marked interrupted before retry.
- React workspace shows asset inventory, media container/stream facts, evidence plan and reasons, diagnostics, explicit expected video/audio/subtitle stream counts, validation outcome and publication result.
- Desktop CI includes `go test -race` and `go vet` for `./processing`, alongside history/acquisition, frontend tests/build, Wails bindings generation, Windows native build and preview packaging.
- The latest exact-head CI must be refreshed before acceptance. Do not infer success from a prior commit's runs.

### Immediate next steps

1. Refresh PR #41 head and all Desktop, Go quality-gates and lint runs for that exact SHA.
2. Diagnose/fix all failures. Review generated Wails bindings, Go service lifecycle, path redaction, safe output name handling, plan gates, cancellation, stale-running recovery and frontend behavior.
3. Verify Windows preview artifact and SHA-256 from the successful Desktop run on the exact final head.
4. Update docs and tests after all implementation changes; rerun all checks on the final exact head.
5. Give the owner the artifact and ask for manual Windows acceptance: inspect a completed download, verify an FLV/F4V-only plan stays blocked, validate a supported single-MP4 case using explicit expected stream counts, publish the MP4, verify SHA/size and ensure original source assets remain unchanged. Also test overwrite consent and cancellation.
6. Wait for explicit owner approval before merging PR #41. Never merge automatically.

### Safety/architecture rules

- Do not duplicate inspection, validation, hashing, copy, or atomic publication logic in desktop.
- No guessed FLV/F4V segment ordering, stream identity, clock mapping or synchronization; no arbitrary concatenation.
- Acquisition success is not processing success. Keep stages separate.
- Never expose recording URLs, local absolute paths, raw FFprobe stderr or raw diagnostic strings to frontend/events.
- Keep root CLI Go version unchanged; desktop remains separate module.
- Never merge a PR or publish a release without explicit approval.
- After each milestone update PROJECT_STATE, ROADMAP, ARCHITECTURE, README, sprint report and this handoff. Provide the next-chat prompt.

## Final Sprint 9 implementation validation — 2026-12-26

- Validated implementation commit: `0a898482dcb6480e111bd46762a995f2b8daef47`.
- Exact-commit workflows all passed: Desktop (Wails + React) run [52000932675](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675), Go quality gates [52000932658](https://github.com/amirali4602/ACDownloader/actions/runs/52000932658), and lint [52000932636](https://github.com/amirali4602/ACDownloader/actions/runs/52000932636).
- Desktop run passed Wails binding generation, 10 frontend behavior tests, TypeScript build, Go formatting, race tests for history/acquisition/processing, vet, dependency license audit, Windows x64 native build, packaged ZIP checksum verification and artifact upload.
- Windows preview artifact: `ACDownloader-Windows-x64`, artifact ID `17932707044`, 5,103,789 bytes, archive SHA-256 `992ec62e31d1c7759fddee71ef0d81a2b486a8cc5c2eeb8339276c9e1aa1ae8c`, expires 2027-01-25. Download from [successful Actions run](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675).
- The desktop processing adapter now returns a deliberately narrow `InspectionView`: asset manifest, XML evidence count, allowlisted media facts, evidence plan and safe diagnostics. Raw XML evidence and correlation payloads remain inside Go and are not serialized to the frontend.
- PR #41 remains draft and unmerged. Issue #40 remains open until the project owner completes the manual Windows smoke test and explicitly approves merge.
- Manual Windows acceptance remains outstanding: inspect a completed download, verify unsupported FLV/F4V remains blocked, validate and publish a supported single-MP4 case with explicit stream expectations, verify source preservation, overwrite protection, cancellation and persisted stage separation.
