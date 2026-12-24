# Sprint 7 — Wails desktop job history

**Status:** In progress — Issue #34 / draft PR #35.

## Objective

Deliver a first Wails + React/TypeScript desktop vertical slice that reuses the existing Go application history service. The GUI is read-only; it does not duplicate job persistence or orchestration.

## Scope delivered in the initial implementation

- Separate `desktop/` Go module requiring Go 1.26.0+ and pinned Wails v3.1.0. The root CLI remains on Go 1.25.
- Wails entry point registers a history adapter backed by `internal/app.JobHistoryService` and the existing JSON store/default per-user directory.
- Read-only DTOs omit recording URLs, URL query values/fragments, local asset/output paths and raw diagnostics.
- React/TypeScript Jobs screen with explicit refresh, list selection, detail view, loading/empty/error states and separate acquisition/processing status.
- Go adapter tests and frontend behavior tests.
- Desktop CI: Ubuntu frontend/adapter checks and native Windows build; root Go quality gates and lint remain enabled.
- Dependency versions and direct licenses reviewed and platform prerequisites documented.

## Implementation branch and review

- Branch: `feat/sprint-07-wails-job-history`.
- [Draft PR #35](https://github.com/amirali4602/ACDownloader/pull/35) implements [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34).
- Last fully validated implementation checkpoint: `76629bf625874755e1e45310f47bacedde4ed2b2`; subsequent commits in this branch are documentation-only synchronization.
- All three workflows passed on exact PR head `76629bf625874755e1e45310f47bacedde4ed2b2`: [Desktop](https://github.com/amirali4602/ACDownloader/actions/runs/51368701288), [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51368701230), and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51368701193). The native Windows binary compiled successfully. An interactive GUI startup smoke test remains a manual acceptance check.
- The Desktop workflow passed frontend behavior tests, TypeScript/Vite production build, Go adapter race tests, `go vet`, Go dependency license reporting and native Windows compilation. Interactive GUI startup/visual smoke test remains manual.

## Design decisions

- Wails v3.1.0 was chosen because Wails v3 is the stable current major; v2 is in maintenance mode. Wails v3 requires Go 1.26+, so the desktop app is a nested module rather than upgrading the CLI's Go requirement.
- The adapter only consumes `JobHistoryService.List/Get`; it does not reach into the JSON store or jobs state machine directly.
- UI DTOs use an allowlist rather than serializing `jobs.Job`. URLs, query values, fragments, local paths and raw diagnostic strings are never sent to the frontend.
- Acquisition and processing remain separate. A successful download is not represented as a processed recording.
- Frontend direct dependencies are pinned. Wails/runtime, React, Vite, Testing Library, Vitest and jsdom use MIT; TypeScript uses Apache-2.0. The desktop Go dependency license report is part of CI.

## Remaining acceptance checks

- Inspect the final PR diff and generated Wails TypeScript binding output.
- Verify all workflows against the final PR head SHA.
- Perform an interactive Windows startup smoke test if an appropriate environment is available. The current Windows CI job compiles the binary but does not launch a GUI.
- Document any remaining platform limitations and ask the user before changing PR #35 from draft or merging.

## Explicit non-goals

No download controls, cancellation/retry/resume controls, media processing, reconstruction, FFmpeg execution, output publication, SQLite migration, authentication or credential entry. Do not infer FLV/F4V segment order, clock mapping, stream identity or synchronization.

## Final acceptance update — 2026-12-24

**Status:** Acceptance complete; PR #35 ready for review, not merged.

- The project owner manually tested the Windows x64 preview and confirmed that the application launches and the Jobs screen works.
- [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) was closed as completed after this confirmation.
- [PR #35](https://github.com/amirali4602/ACDownloader/pull/35) is open and marked ready for review. Its implementation head is `0096b5ad9468c078d2c1df284742a39ff2a4a91f` before this documentation-only update.
- Exact-head Go quality gates [run 51583828458](https://github.com/amirali4602/ACDownloader/actions/runs/51583828458), lint [run 51583828474](https://github.com/amirali4602/ACDownloader/actions/runs/51583828474), and Desktop (Wails + React) [run 51583828611](https://github.com/amirali4602/ACDownloader/actions/runs/51583828611) passed.
- Windows x64 Actions artifact `ACDownloader-Windows-x64` (artifact ID `17766293356`, expires 2027-01-23) includes `ACDownloader.exe`, `SHA256SUMS.txt` and `TESTING-WINDOWS.md`. The downloaded artifact was independently checked for valid ZIP structure, PE signature and matching SHA-256. Interactive launch/rendering was then confirmed by the project owner.
- The artifact is a temporary Actions preview, not a permanent GitHub Release. A versioned release requires explicit user approval after merge.

## Remaining gate

Refresh live GitHub state and verify every required workflow against the final documentation-updated PR head. Do not merge PR #35 or publish a versioned GitHub Release without explicit user approval.

## Post-merge verification — 2026-12-24

**Status:** Merged; all post-merge CI checks passed.

- PR #35 merged as `f6f2c35acf0355c6543838af6617045a955f6648`; this was the live `main` SHA at verification.
- Issue #34 is closed as completed.
- The project owner confirmed the Windows x64 preview launches and the Jobs screen works.
- All five post-merge checks passed on the exact merge SHA: frontend-and-adapter, golangci-lint, windows-downloader, test and windows-native-build. Workflow runs: [Desktop](https://github.com/amirali4602/ACDownloader/actions/runs/51600038298), [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51600038376), [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51600038481).
- The Windows x64 Actions artifact remains a temporary preview, not a permanent versioned GitHub Release. Publishing a permanent release is a separate action and requires explicit user confirmation.
