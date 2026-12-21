# Sprint 2 — Recording inspection

**Status:** Sprint 2 complete. Issues #12, #14 and #15 are merged via [PR #13](https://github.com/amirali4602/ACDownloader/pull/13), [PR #14](https://github.com/amirali4602/ACDownloader/pull/14) and [PR #15](https://github.com/amirali4602/ACDownloader/pull/15).

## Objective

Build read-only, deterministic recording-inspection primitives for local assets, Adobe Connect XML evidence and FFprobe media streams. Timeline correlation and reconstruction remain separate follow-up work.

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

[Issue #14](https://github.com/amirali4602/ACDownloader/issues/14) is complete and closed. [PR #14](https://github.com/amirali4602/ACDownloader/pull/14) merged into main as `5383324b7f6db30db47b6ea6336d1348cd4b58e1`.

Start by inspecting the anonymized XML fixtures already in the repository and recording the observed formats. Then implement typed, versioned and deterministic parsing for fixture-supported fields, with source-file provenance and explicit timestamp units. Do not infer schemas or timestamp semantics from filenames. Keep parsing read-only/local and separate from FFprobe, cross-file timeline correlation heuristics, reconstruction, CLI, persistence and GUI.

## Issue #14 — structured XML evidence parsing (complete and merged)

### Fixture inspection

Inspected the complete XML fixture set at `internal/downloader/testdata`. The six XML files are:

- `lecture1/indexstream.xml`
- `lecture1/transcriptstream.xml`
- `lecture1/fttitle2.xml`
- `lecture1/ftfileshare10.xml`
- `lecture2/fttitle0.xml`
- `lecture5/transcriptstream.xml`

Observed data shapes:
- Index stream: header values, an `onMetaData` record with attendee Objects (anonymous/full/custom names and optional product IDs), and a `playEvent` record with String/Number values.
- Transcript stream: `CYCLEFORMAT/MSG` stage records, optional `SND` speaker in lecture5, and chat Objects with `iconType`, `label`, `name`, and child `time` in lecture1.
- Title pods: `Object/newValue` CDATA containing rich-text markup. It is retained as opaque text rather than interpreted as HTML.
- File-share pod: message time/type and Object fields `filePath`, `fileName`, `fileSize`, and `userName`.
- No raw recording `ftresource*.xml` file exists. However, `internal/downloader/documents_test.go` includes a synthetic resource-pod XML fixture with `Array/Object/newValue` file and link entries. The structured parser supports that exact tested shape, extracting name, type, size and encoded name while omitting URL values; this is not a claim of compatibility with all real resource-pod variants.

### Implementation merged

- `internal/recording/xml_evidence.go`: typed schema-versioned evidence models and `ParseXMLEvidence`.
- Supports four real recording-fixture filename families (indexstream, transcriptstream, fttitle and ftfileshare) plus the synthetic ftresource unit-test shape.
- Stores the relative source path, header metadata, source-order message ordinal, message type/method and observed typed payloads.
- Timestamp strings are preserved raw with unit `unspecified`; no millisecond conversion or cross-file timeline inference is performed.
- Unknown element/attribute names are reported deterministically without copying their values. Common credential-bearing query values in retained strings are redacted.
- The parser is local and read-only, with input size, nesting-depth and node-count limits. It does not resolve URLs or use external entities.
- `internal/recording/xml_evidence_test.go` covers all six real XML fixtures plus malformed/empty/wrong-root/unsupported inputs, missing optional values, duplicate records, raw timestamps, deterministic JSON, unknown-field exclusion, secret redaction, path traversal and size limits.

### Validation — final PR head

Validated implementation revision: `dac6e69c40efd7c2635a58bf768ec5131c19cabf`.

- [Go quality gates — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50680638590): Go 1.25.0, module tidy, resolved module graph, dependency/license report, `go test -v -race -coverprofile=coverage.out ./...`, Windows cross-compilation, `go vet ./...` and `go build ./...`.
- Windows downloader runtime job — passed on `windows-latest`.
- [Lint — passed](https://github.com/amirali4602/ACDownloader/actions/runs/50680638534) with golangci-lint v2.16.0.
- Coverage: `internal/recording` 93.7%; `cmd` 25.7%, `internal/downloader` 86.1%, `internal/mp4box` 92.2%, `internal/version` 100.0%.
- All six anonymized recording XML fixtures and synthetic resource-pod file/link cases passed.
- The local installed Go toolchain is 1.23.2, below the repository's Go 1.25.0 requirement; authoritative validation was performed in GitHub Actions.

### Merge and validation

- Merge commit: `5383324b7f6db30db47b6ea6336d1348cd4b58e1`; Issue #14 is closed.
- Final PR head: `1cae54916d1dad362691a8f5579243e8590e25a2`.
- [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50680811969) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50680811887) on the final PR head.
- Both workflows also completed successfully on the merge commit.

## Issue #15 — FFprobe-based local media stream inspection

[Issue #15 — Inspect local media streams with FFprobe](https://github.com/amirali4602/ACDownloader/issues/15) is closed; [PR #15](https://github.com/amirali4602/ACDownloader/pull/15) merged into main.

Branch: `feat/sprint-02-ffprobe-inspection`, based on merge commit `5383324b7f6db30db47b6ea6336d1348cd4b58e1`.

### Implementation and merge complete

- Added `internal/recording/media_inspection.go`: `InspectMedia`, schema version 1, typed format/stream models, allowlisted FFprobe JSON fields, explicit units, stable stream ordering, local regular-file/symlink checks and URL rejection.
- FFprobe runs with argument arrays (no shell), `-show_entries` allowlisting, `context.WithTimeout`, 30-second default / 5-minute hard timeout, 8 MiB default stdout/stderr limits / 64 MiB hard caps, and no retained stderr. Raw tags, filenames and process diagnostics are not retained.
- Added `internal/recording/media_inspection_test.go` using the Go test executable as a cross-platform fake FFprobe child. It covers multi-stream audio/video, optional fields, deterministic JSON, malformed/trailing/empty JSON, process failure and stderr secrecy, missing executable, timeout/cancellation, output bounds, URL/directory/empty input and symlink rejection.
- Local isolated harness (Go 1.23.2): `go test -race -cover ./...` passed. A generated two-stream MP4 also passed an additional smoke test against the installed FFprobe binary.
- CI-validated implementation revision: `f2d5d6366445945fc12b31a42a42f78b9b89edca`.
- Merge commit: `d3e3fbeee60a69f9461f0d9fca5a07f6e0b9bf1d` (2026-12-21). Issue #15 is closed; this is the current `main` head. [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50682810519): Go 1.25.0 race tests, module tidy/dependency/license checks, Windows cross-compilation, `go vet`, `go build`, and Windows downloader runtime. [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50682810575). `internal/recording` package coverage: 91.6%.

### Acceptance and next action

- [x] Typed versioned inspection report with explicit units and stable JSON.
- [x] Local regular-file validation, URL rejection and safe argument handling.
- [x] Context cancellation, bounded process duration, and bounded stdout/stderr.
- [x] Typed errors without leaking raw command output or arbitrary metadata.
- [x] Fake-process tests for multi-stream JSON, optional values, malformed/trailing/empty JSON, process failure, missing executable, cancellation/timeouts, output bounds and path validation.
- [x] Go 1.25 quality gates, Windows runtime tests, vet/build and lint pass.
- [x] Architecture, testing, supported-recording, project-state, handoff and Sprint 2 report updated.
- [x] [PR #15](https://github.com/amirali4602/ACDownloader/pull/15) merged; Issue #15 closed.
- [x] Main branch merge commit verified: `d3e3fbeee60a69f9461f0d9fca5a07f6e0b9bf1d`.

Sprint 2 is complete. Sprint 3 begins with [Issue #16 — evidence-backed XML/media correlation](https://github.com/amirali4602/ACDownloader/issues/16). See `docs/sprint-reports/sprint-03.md` for the scoped next task.

Issue #15 did not correlate XML and media timelines or reconstruct media. Those remain separate tasks.
