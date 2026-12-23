# ACDownloader

ACDownloader is a Windows-first, cross-platform project to make Adobe Connect recording downloads dependable and verifiable.

This repository currently contains the inherited Go CLI baseline from [keanucz/AdobeConnectDL](https://github.com/keanucz/AdobeConnectDL). Sprint 0 established the project architecture, dependency/licensing records and CI baseline. The application has **not** yet been rewritten into the planned job-processing architecture.

> **Current baseline note:** the Go module now uses `github.com/amirali4602/ACDownloader`. The inherited CLI command and executable remain named `adobeconnectdl`; renaming that user-facing command is separate from the module-path migration. No ACDownloader release binaries are published yet.

## Current inherited CLI capabilities

The existing CLI can:
- Discover the canonical MP4 and WebVTT subtitle URLs from an authorized Adobe Connect recording page.
- Download the MP4, captions and raw ZIP archive.
- Extract available transcript, chat, metadata, links and attached documents from supporting assets.
- Optionally use MP4Box to embed subtitles into the MP4 when MP4Box is available.

These are inherited capabilities, not a guarantee that every Adobe Connect recording format or account configuration is supported. The current implementation does not yet provide the complete processing/reconstruction, resumable transfer, persistent job history or robust retry model planned for later sprints.

## Build and run from source

Requires **Go 1.25.0**.

From the repository root:

```powershell
go test ./...
go vet ./...
go build -o adobeconnectdl.exe .
.\adobeconnectdl.exe --help
```

To run the inherited downloader:

```powershell
.\adobeconnectdl.exe download "https://example.adobeconnect.com/recording-id/"
```

Replace the example with a recording URL you are authorized to access. If the recording requires a session URL, handle that URL as a credential: do not paste it into public issues, commit it, or share logs containing it.

If MP4Box is installed separately, provide its path with `--mp4box` or the `ADOBECONNECTDL_MP4BOX` environment variable. The inherited embedded MP4Box/GPAC archives and extraction code were removed in Sprint 0. MP4Box is external-only; do not restore the unverified upstream binaries to release artifacts.

## Project direction

The planned architecture is:
- Go application core shared by all interfaces.
- Cobra CLI first; Wails + React + TypeScript desktop UI later.
- SQLite-backed job history when persistent jobs are introduced.
- FFmpeg/FFprobe for media inspection, processing and validation.
- GitHub Actions for tests, vet, build and lint.
- GoReleaser only after dependency and bundled-tool distribution checks are cleared.

Planned workflows include download-only, download-and-process, process-existing-assets, validation, batch manifests, bounded concurrency, safe retry/resume and preservation of raw assets. These are roadmap items, not current features.

See:
- [Project state](PROJECT_STATE.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Requirements](docs/REQUIREMENTS.md)
- [Roadmap](docs/ROADMAP.md)
- [Testing strategy](docs/TESTING.md)
- [Supported recording patterns and current limitations](docs/SUPPORTED_RECORDINGS.md)
- [Licensing and attribution](docs/LICENSING.md)
- [Go dependency inventory](DEPENDENCIES.md)
- [Third-party notices](THIRD_PARTY_NOTICES.md)

## CI

GitHub Actions runs:
- `go list -m all` and a dependency-license report.
- `go test -v -race -coverprofile=coverage.out ./...`
- `go vet ./...`
- `go build ./...`
- `golangci-lint`

The exact current run results are linked from the repository's [Actions tab](https://github.com/amirali4602/ACDownloader/actions).

## Security and authorized use

Use ACDownloader only for recordings and materials you are authorized to access. The project does not aim to bypass authentication, access controls or DRM. Treat session-bearing recording URLs as secrets and redact them from logs and bug reports.

## License

The inherited upstream code is distributed under the MIT License. Preserve the original copyright and permission notice in [LICENSE](LICENSE). Third-party dependencies and bundled tools have separate license terms; see [DEPENDENCIES.md](DEPENDENCIES.md) and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). The MIT license does not override those separate obligations.


## Local inspection workflow

The Sprint 6 `adobeconnectdl inspect <recording-directory>` workflow is available. It produces a read-only, versioned JSON report of the local asset inventory, recognized XML evidence, FFprobe media facts, evidence correlation and processing plan. It does not download, extract, modify or reconstruct media. FLV/F4V-only recordings remain blocked from reconstruction unless authoritative ordering and synchronization evidence becomes available. The read-only `adobeconnectdl validate <recording-directory> <candidate-relative-path>` workflow is available. It validates one plan-authorized MP4 with explicit container and stream expectations using FFprobe; it does not invoke FFmpeg or modify source assets. Publishing a byte-preserving validated MP4 copy is tracked in [Issue #30](https://github.com/amirali4602/ACDownloader/issues/30).


### Publish an existing MP4 (Issue #30 — in progress)

A byte-preserving `publish-mp4` workflow is under development. It will require a fresh inspection plan authorizing one MP4 and explicit expectations, validate the source and staged copy with FFprobe, verify SHA-256/byte-count equality, then atomically publish a temporary copy. It does not remux, transcode or reconstruct FLV/F4V assets. This command is not available on `main` until the work is merged.


### Publish an existing MP4 (PR #31 — under review)

The `publish-mp4` command is being developed in [PR #31](https://github.com/amirali4602/ACDownloader/pull/31). It will publish a byte-preserving copy only when a fresh inspection plan authorizes one MP4, with explicit FFprobe expectations, digest/size verification and atomic output promotion. The code head passed Go quality gates and lint; the PR is ready for review but not merged, so this command is not available on `main` yet. No FFmpeg transformation or FLV/F4V reconstruction is involved.


### Publish an existing MP4 (Sprint 6 — available)

The `adobeconnectdl publish-mp4 <recording-directory> <candidate-relative-path> <destination>` command publishes a byte-preserving copy of an existing MP4 only when a fresh complete inspection plan authorizes exactly one candidate. It requires explicit FFprobe container and stream-count expectations, validates the source and staged copy, verifies SHA-256 and byte count, and atomically publishes through a temporary sibling. Existing destinations require explicit overwrite. Unsafe paths and symlinks fail closed.

This command does not remux, transcode or reconstruct FLV/F4V assets. See [Issue #30](https://github.com/amirali4602/ACDownloader/issues/30) and [PR #31](https://github.com/amirali4602/ACDownloader/pull/31) for implementation history.
