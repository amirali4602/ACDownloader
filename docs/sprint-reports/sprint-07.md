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
