# ACDownloader

ACDownloader is a Windows-first, cross-platform Adobe Connect recording downloader and inspection tool written in Go.

The project has a Cobra CLI and a shared application/domain core. Current workflows include authorized recording acquisition, local asset inspection, plan-gated MP4 validation and byte-preserving publication, plus persistent CLI job history. Media reconstruction remains deliberately evidence-gated: unsupported FLV/F4V structures are not guessed or concatenated.

## Current CLI workflows

- `download <recording-url>`: acquire an authorized recording and its available supporting assets.
- `inspect <recording-directory>`: produce a read-only, versioned inventory, XML evidence, FFprobe facts, evidence correlation and processing plan.
- `validate <recording-directory> <candidate-relative-path>`: validate one plan-authorized MP4 using explicit FFprobe expectations without modifying source files.
- `publish-mp4 <recording-directory> <candidate-relative-path> <destination>`: publish a byte-preserving copy of the one MP4 authorized by a fresh complete plan, with digest/size checks and staged validation.
- `jobs list` and `jobs show <job-id>`: inspect persistent acquisition job history.

Persistent job records use the platform user configuration directory by default. Override the location with the root `--jobs-dir` flag:

```bash
adobeconnectdl --jobs-dir ./acdownloader-jobs jobs list
adobeconnectdl --jobs-dir ./acdownloader-jobs download <recording-url>
```

Recording URL userinfo, query values and fragments are removed before persistence. Raw error messages are not stored. Acquisition and processing states are separate: successful download does not mean media processing is complete.

## Build and test

The CLI requires Go 1.25.0. The optional Wails desktop application is a separate Go module under `desktop/` and requires Go 1.26.0 or later.

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

Run the CLI help with:

```bash
go run . --help
go run . download --help
go run . jobs --help
```

GitHub Actions runs Go quality gates (tests/race, Windows runtime, Windows cross-compilation, module/license checks, vet and build) and golangci-lint. Check the [Actions tab](https://github.com/amirali4602/ACDownloader/actions) for the exact current commit.

## Desktop application (Sprint 7)

A first Wails v3 + React/TypeScript desktop shell is under review in [draft PR #35](https://github.com/amirali4602/ACDownloader/pull/35), implementing [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34). It provides a read-only Jobs screen backed by `internal/app.JobHistoryService`, with explicit refresh and separate acquisition/processing status. It does not start downloads or process media.

The desktop app is isolated in its own Go module so the existing CLI remains on Go 1.25. See [`desktop/README.md`](desktop/README.md) for Wails v3 prerequisites and build/run instructions.

See [Project state](PROJECT_STATE.md), [Architecture](docs/ARCHITECTURE.md), [Requirements](docs/REQUIREMENTS.md), [Roadmap](docs/ROADMAP.md), [Testing](docs/TESTING.md), [Supported recordings](docs/SUPPORTED_RECORDINGS.md), and [Licensing](docs/LICENSING.md).

## Media safety boundary

The project prefers a canonical MP4 when Adobe Connect provides one. The inspection planner does not invent media relationships. The MP4 publication command only copies and validates an existing authorized MP4; it does not remux or transcode.

Do not infer FLV/F4V segment ordering, clock mapping, stream identity or synchronization. Do not concatenate arbitrary fragments. If evidence is insufficient, report the limitation and retain the original assets.

## Security and authorized use

Use ACDownloader only for recordings and materials you are authorized to access. The project does not bypass authentication, access controls or DRM. Treat session-bearing recording URLs as secrets; do not publish them in issues, commits or logs.

## Licensing

The inherited upstream code is distributed under MIT. Preserve its original notice. Third-party dependencies and tools have separate license obligations; see [DEPENDENCIES.md](DEPENDENCIES.md), [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md), and [docs/LICENSING.md](docs/LICENSING.md).

## Current repository checkpoint — 2026-12-23

- `main` baseline: `588cfe3418e0160685839209934c2d26cbbb4aa4`; Go quality gates and lint both passed on this exact SHA.
- Sprint 6 PR #33 / Issue #32 is merged and closed.
- Sprint 7 [Issue #34](https://github.com/amirali4602/ACDownloader/issues/34) is being implemented in [draft PR #35](https://github.com/amirali4602/ACDownloader/pull/35), branch `feat/sprint-07-wails-job-history`. The PR is intentionally unmerged; validate the final PR head before review.
