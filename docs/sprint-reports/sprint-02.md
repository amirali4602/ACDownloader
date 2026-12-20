# Sprint 2 — Recording inspection

**Status:** Issue #12 complete and merged via [PR #13](https://github.com/amirali4602/ACDownloader/pull/13). Sprint 2 continues with [Issue #14](https://github.com/amirali4602/ACDownloader/issues/14).

## Objective

Create the first recording-inspection primitive: a read-only, deterministic inventory of files already acquired for a recording. This is not yet media-stream inspection or reconstruction.

## Issue #12 — Read-only recording asset inventory and manifest

### Scope

- Add a small domain package at `internal/recording`.
- Scan an existing recording directory without modifying it.
- Emit a versioned JSON-ready manifest containing relative path, conservative asset kind, byte size and extension.
- Retain unknown regular files; skip symlinks and non-regular entries without following symlink targets.
- Never read metadata contents or copy source URLs, signed query values, cookies or session credentials into the manifest.
- Keep CLI, downloader, FFprobe, reconstruction, persistence and extraction behavior unchanged.

### Initial implementation

Branch: `feat/sprint-02-recording-inventory`

- `internal/recording/manifest.go`: `Manifest`, `Asset`, `AssetKind`, schema version 1 and `InspectDirectory`.
- `internal/recording/manifest_test.go`: classification, relative paths, stable JSON, credential exclusion, empty/malformed/unknown files, existing anonymized fixture reuse, invalid roots and symlink skipping.

### Validation status

Validated implementation revision: `c6d336a3883368286f42c1e6d10eb9bc819054cb`. Merge commit: `38bb614e03b02f761f00acee913b7a840796a6dc`.

- [Go quality gates — passed on the merge commit](https://github.com/amirali4602/ACDownloader/actions/runs/50679050375): Go 1.25.0, module tidy, resolved module graph, dependency/license report, `go test -v -race -coverprofile=coverage.out ./...`, Windows cross-compilation, `go vet ./...`, `go build ./...` and Windows downloader runtime job. Earlier implementation validation: [run 50678318849](https://github.com/amirali4602/ACDownloader/actions/runs/50678318849).
- Windows runtime downloader job — passed (`go test -v ./internal/downloader` on `windows-latest`).
- [Lint — passed on the merge commit](https://github.com/amirali4602/ACDownloader/actions/runs/50679050303) with golangci-lint v2.16.0. Earlier implementation validation: [run 50678318846](https://github.com/amirali4602/ACDownloader/actions/runs/50678318846).
- Coverage: `cmd` 25.7%, `internal/downloader` 86.1%, `internal/mp4box` 92.2%, `internal/recording` 89.8%, `internal/version` 100.0%.
- The local container has Go 1.23.2, below the repository's Go 1.25.0 requirement; all authoritative Go validation was performed in GitHub Actions.

### Acceptance checklist

- [x] Domain model documented and independent of CLI/downloader internals.
- [x] Read-only recursive inventory with relative slash-normalized paths.
- [x] Conservative classifications and unknown-file retention.
- [x] Deterministic ordering and versioned JSON schema.
- [x] No credential or signed URL leakage from metadata.
- [x] Missing optional assets represented without failure (empty/missing asset sets are valid manifests).
- [x] Root/traversal errors handled; symlink and non-regular entries are skipped safely and tested.
- [x] Unit tests cover normal, nested, empty, malformed, unknown, symlink, named-pipe and root failure cases.
- [x] Go 1.25 CI passes race tests, vet, build, Windows downloader tests and lint.
- [x] Architecture, testing, supported-recording, project-state, handoff and this report updated.
- [x] User confirmed merge; PR #13 is merged and Issue #12 is closed.

## Follow-up: Issue #14 — structured XML evidence parsing

[Issue #14](https://github.com/amirali4602/ACDownloader/issues/14) is open. The active branch is `feat/sprint-02-xml-evidence`, based on merge commit `38bb614e03b02f761f00acee913b7a840796a6dc`.

Start by inspecting the anonymized XML fixtures already in the repository and recording the observed formats. Then implement typed, versioned and deterministic parsing for fixture-supported fields, with source-file provenance and explicit timestamp units. Do not infer schemas or timestamp semantics from filenames. Keep parsing read-only/local and separate from FFprobe, cross-file timeline correlation heuristics, reconstruction, CLI, persistence and GUI.

Later Sprint 2 work: FFprobe-based stream inspection, evidence-backed timeline correlation, and an inspection report. Reconstruction remains a later phase.
