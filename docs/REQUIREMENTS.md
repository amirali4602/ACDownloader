# ACDownloader Requirements

## Functional requirements

### Recording acquisition
- Accept a single authorized Adobe Connect recording URL.
- Accept multiple URLs from arguments or a batch manifest.
- Discover and download the canonical recording media when available.
- Download available captions and raw/supporting assets, including transcript, chat, metadata, attachments and shared links.
- Preserve raw source assets when requested; do not destroy them during processing.
- Support session-based access without printing tokens in logs.

### Processing
- Offer download-only and download-plus-process modes.
- Process an existing downloaded recording without a network download.
- Support MP4 as the first-class output; add MKV where it improves preservation or compatibility.
- Inspect source media before selecting a processing strategy.
- Preserve synchronization and all supported streams.
- Explain unsupported or failed reconstruction instead of silently omitting streams.
- Validate output using FFprobe and a processing report.

### Jobs and batch
- Support bounded concurrency and cancellation.
- Continue a batch after individual job failures by default.
- Record per-job acquisition and processing states.
- Retry failed transient operations within a configurable limit.
- Resume only safe, validated partial downloads.
- Allow retry and reprocess without repeating successful acquisition.
- Produce a batch summary and non-zero process exit when required jobs fail.

### User interfaces
- CLI is the first interface and must expose core workflows.
- Desktop GUI uses the same application services as the CLI.
- GUI is not allowed to become the source of business logic.

## Non-functional requirements

- Windows-first usability with cross-platform architecture (Windows, Linux and macOS).
- Safe handling of user-provided URLs, session credentials, paths and archives.
- Deterministic cleanup and cancellation.
- No silent data loss; retain source files by default.
- Clear diagnostics and actionable error messages.
- Tests for success, failure, cancellation, retry, malformed input, unsafe archive paths and media validation.
- Documentation must distinguish implemented behavior from planned behavior.

## Acceptance criteria

A feature is accepted only when:
1. Behavior is implemented and documented.
2. Unit tests cover normal and failure paths.
3. Relevant integration tests use safe fixtures or explicitly authorized test recordings.
4. Tests run on supported CI platforms.
5. Errors, cancellation and cleanup are verified.
6. Existing user data and outputs are not silently overwritten.
7. License and third-party notices are updated when dependencies or binaries change.
