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

Recording URL userinfo, query values and fragments are removed before persistence, including the `source_url` field written to each download's `metadata.json`. Raw error messages are not stored. Acquisition and processing states are separate: successful download does not mean media processing is complete.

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

## Desktop application (Sprint 7–8)

The Wails v3 + React/TypeScript desktop app is built as a separate Go module under `desktop/`, keeping the CLI on Go 1.25 while the desktop module uses Go 1.26+.

- Sprint 7 [PR #35](https://github.com/amirali4602/ACDownloader/pull/35) is merged. It established the Windows desktop shell and safe persisted job history.
- Sprint 8 [Issue #36](https://github.com/amirali4602/ACDownloader/issues/36) is being implemented in [draft PR #39](https://github.com/amirali4602/ACDownloader/pull/39). It adds desktop recording URL submission, acquisition through the shared Go application service, job status refresh, available byte progress and context-backed cancellation.
- Desktop downloads currently use the user's `Downloads/ACDownloader` directory and allow up to two active recording jobs.

The GUI is not the final media-processing workflow yet. Successful acquisition remains separate from processing. Retry scheduling, resume controls and media reconstruction are not part of this desktop acquisition slice. See [desktop/README.md](desktop/README.md) and [desktop/TESTING-WINDOWS.md](desktop/TESTING-WINDOWS.md) for platform requirements and smoke-test steps.

See [Project state](PROJECT_STATE.md), [Architecture](docs/ARCHITECTURE.md), [Requirements](docs/REQUIREMENTS.md), [Roadmap](docs/ROADMAP.md), [Testing](docs/TESTING.md), [Supported recordings](docs/SUPPORTED_RECORDINGS.md), and [Licensing](docs/LICENSING.md).

## Media safety boundary

The project prefers a canonical MP4 when Adobe Connect provides one. The inspection planner does not invent media relationships. The MP4 publication command only copies and validates an existing authorized MP4; it does not remux or transcode.

Do not infer FLV/F4V segment ordering, clock mapping, stream identity or synchronization. Do not concatenate arbitrary fragments. If evidence is insufficient, report the limitation and retain the original assets.

## Security and authorized use

Use ACDownloader only for recordings and materials you are authorized to access. The project does not bypass authentication, access controls or DRM. Treat session-bearing recording URLs as secrets; do not publish them in issues, commits or logs.

## Licensing

The inherited upstream code is distributed under MIT. Preserve its original notice. Third-party dependencies and tools have separate license obligations; see [DEPENDENCIES.md](DEPENDENCIES.md), [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md), and [docs/LICENSING.md](docs/LICENSING.md).

## Current repository checkpoint — 2026-12-25

- Current `main` SHA: `3663caf919ba54decb66d60a233bc89ba2ef90c8` (PR #38 merge).
- Sprint 7 PR #35 / Issue #34 is merged and closed; the Windows Jobs shell was manually tested by the project owner.
- Sprint 8 desktop acquisition is in draft [PR #39](https://github.com/amirali4602/ACDownloader/pull/39), implementing [Issue #36](https://github.com/amirali4602/ACDownloader/issues/36). Its first exact-head CI run exposed a TypeScript nullability error and a gofmt alignment issue; both were fixed in commits `f08ccc55ed7e2983dae6f2802337228dc9502079` and `76caf9302b1683d91e28b9402d697f001e8c4de3`. Fresh exact-head CI is running; manual Windows acquisition testing remains required.
- Windows desktop release asset automation [PR #38](https://github.com/amirali4602/ACDownloader/pull/38) is merged and [Issue #37](https://github.com/amirali4602/ACDownloader/issues/37) is closed. It attaches a verified desktop ZIP and checksum manifest to a future GoReleaser-published release; it does not create tags or publish releases.
- No versioned GitHub Release or tag has been published.
