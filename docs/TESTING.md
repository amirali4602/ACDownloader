# Testing Strategy

## Unit tests

Cover URL parsing and redaction, page discovery, response classification, download destination handling, archive extraction safety, metadata parsing, read-only recording inventory (classification, stable ordering, relative paths, symlink handling and credential exclusion), retry policy, resume validators, job state transitions and FFmpeg/FFprobe command construction.

## Integration tests

Use deterministic local HTTP test servers and small synthetic media fixtures. Tests must not depend on private university recordings or require real Adobe Connect credentials. Keep a separate opt-in manual test plan for recordings the tester is authorized to access.

See [Supported recording patterns and current limitations](SUPPORTED_RECORDINGS.md) for characterized page-discovery and asset-acquisition behavior. `internal/recording` inventory tests reuse the anonymized downloader fixtures and synthetic filesystem fixtures; they do not parse media streams or prove recording compatibility.

## Media validation

Use FFprobe to verify:
- Container can be parsed.
- Expected video/audio/subtitle streams exist.
- Duration is plausible and non-zero.
- Output is not merely a truncated or empty file.
- Stream count and timing expectations are met for the chosen strategy.

## Cross-platform CI

Run Go unit tests on Windows, Ubuntu and macOS. Run race detection on a supported Linux runner. Test external FFmpeg/FFprobe discovery and process cancellation on supported operating systems. Embedded MP4Box build tags should be tested separately from default builds.

## Acceptance evidence

For every sprint, record exact commands, platform, test results and known exclusions in `docs/sprint-reports/`. Never report a test as passing unless it was actually executed.
