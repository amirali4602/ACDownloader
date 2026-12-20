# Sprint 2 — Recording inspection

**Status:** In progress. First task: [Issue #12 — Add a read-only recording asset inventory and manifest](https://github.com/amirali4602/ACDownloader/issues/12).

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

No Go tests, vet, build or lint have been run yet for this branch. The local container has Go 1.23.2, while the repository requires Go 1.25.0. GitHub Actions on the project toolchain is the authoritative validation path.

### Acceptance checklist

- [ ] Domain model documented and independent of CLI/downloader internals.
- [ ] Read-only recursive inventory with relative slash-normalized paths.
- [ ] Conservative classifications and unknown-file retention.
- [ ] Deterministic ordering and versioned JSON schema.
- [ ] No credential or signed URL leakage from metadata.
- [ ] Missing optional assets represented without failure.
- [ ] Root/traversal errors handled; symlink/non-regular behavior safe and tested.
- [ ] Unit tests cover normal, nested, empty, malformed, unknown and failure cases.
- [ ] Go 1.25 CI passes race tests, vet, build, Windows downloader tests and lint.
- [ ] Architecture, testing, supported-recording, project-state, handoff and this report updated.
- [ ] User reviews and explicitly approves merge; do not merge automatically.

## Follow-up candidates (not yet issues)

After #12 is reviewed, split remaining Sprint 2 work into focused tasks: parse recording metadata/XML into structured evidence; inspect canonical media and source segments with FFprobe; correlate timestamps/timeline evidence; and produce an inspection report without attempting reconstruction prematurely.
