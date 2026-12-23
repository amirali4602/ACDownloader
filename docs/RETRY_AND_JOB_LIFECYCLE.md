# Retry and Job Lifecycle

## Separate acquisition from processing

A recording job has two independently tracked stages:

- Acquisition: discover, download and preserve assets.
- Processing: inspect, reconstruct/remux/transcode, validate and promote output.

If processing fails after acquisition succeeds, keep the downloaded assets and allow processing to be retried without network transfer.

## Retry classification

The transfer layer classifies network request failures, interrupted response bodies, HTTP 408, HTTP 429 and 5xx responses as transient. HTTP 404 additionally wraps `ErrNotFound`; other non-success 4xx responses are returned as permanent typed HTTP errors. HTTP 403 includes an authentication/session hint.

`HTTPStatusError` retains the response status code and the raw `Retry-After` header value. This issue does not add an automatic retry scheduler: bounded attempts, exponential backoff, jitter and parsing/honoring `Retry-After` belong in the higher-level job orchestration layer.

Do not blindly retry invalid URLs, malformed recording pages, unsupported formats, path-policy violations or authentication/authorization failures. Surface actionable errors instead.

Use separate retry budgets for discovery/acquisition and media processing. A failed FFmpeg invocation should not trigger another download.

## Resume

Resume is not implemented by the current transfer layer. When introduced, it is permitted only when:

- The server supports byte ranges.
- A partial file and its metadata are present.
- The resumed request uses a compatible validator (ETag or Last-Modified).
- Content-Range and response status are correct.
- The final size and, where available, checksum are validated.

If these conditions cannot be established, restart the transfer safely rather than appending uncertain bytes.

## Pool submission and shutdown

- Call `Start` before submitting work.
- `Submit` is non-blocking and returns false when the pool has not started, is stopped, or its bounded queue is full.
- Convenience submission methods complete their buffered result channels with the context error or `ErrPoolUnavailable` when a job is rejected. Batch document submission accounts for every rejected job before closing its results channel.
- `Stop` serializes queue closure against submissions, drains accepted jobs, and makes concurrent Stop callers wait for shutdown completion.
- Active HTTP requests use the job context; queued jobs are checked for cancellation when a worker begins them.

## Batch behavior

- Continue processing remaining recordings after an individual failure by default.
- Bound concurrency and queue depth.
- Record succeeded, failed, cancelled and skipped outcomes for each item.
- Redact secrets from URLs in logs and summaries.
- Return a non-zero CLI exit code if any required job failed, while still reporting all results.

## Output safety

- Write to a unique temporary file in the destination directory.
- Validate the response and completed body before promotion.
- Sync and close the temporary file before publishing it.
- On non-Windows platforms, no-overwrite promotion atomically creates the destination with a hard link before removing the temporary name; explicit overwrite uses same-filesystem rename.
- On Windows, use `MoveFileExW` with write-through semantics. Add the replace-existing flag only when explicit overwrite is requested; never delete the prior output before attempting replacement.
- Remove temporary files on HTTP, read, write, validation and cancellation failures.
- Preserve previously valid destination files unless explicit overwrite is requested. Preserve raw assets by default.


## Persistent job orchestration (Sprint 5)

The `internal/jobs` package stores a versioned JSON job record with independent acquisition and processing stage states, attempt counts and stable error codes. Recording URL userinfo, query strings and fragments are removed before persistence; callers must supply any required authorization through a separate runtime channel rather than persisting signed query values.

The store writes a unique temporary sibling file, syncs and closes it, then atomically replaces the job record using platform-specific promotion. Invalid IDs, unsupported schema versions, malformed records and non-regular stored files are rejected.

The coordinator has a bounded worker queue, per-job context cancellation, duplicate-active-job and queue-full rejection, graceful queue draining, continue-after-failure behavior, and a `Resume` operation. A completed acquisition stage is preserved when processing is retried. Interrupted running stages are marked and resumed; the executor must make acquisition safe to retry and must validate/reuse any already-published assets.

Retry policy is bounded by attempt count and exponential backoff with injectable jitter. Only explicitly classified transient transfer failures and FFmpeg execution timeouts are retried. HTTP `Retry-After` seconds/date values are treated as a minimum delay. Authentication, authorization, invalid-input and output-validation errors are not retried. Byte-range resume remains unimplemented and separate.

Byte-range resume is tracked separately in [Issue #22](https://github.com/amirali4602/ACDownloader/issues/22); it is not implemented by the job store or coordinator.


## Validator-safe transfer resume

The downloader's resumable transfer path is separate from job retry scheduling. A transfer may retain a partial file only when the server advertised byte ranges and returned a strong ETag or valid Last-Modified validator. On continuation it sends Range and If-Range and appends only after strict Content-Range, validator, total-size and body-length checks.

If the server ignores Range (200), rejects the range (416), changes the validator or returns malformed/inconsistent 206 metadata, the downloader discards the partial state and starts a fresh full transfer. Partial metadata contains a SHA-256 URL resource fingerprint but no raw URL, query string, credentials, cookies or signed values. The job coordinator remains responsible for bounded retry scheduling; resume does not add its own retry loop.


Issue #22 CI validation passed on PR head `1fd5fc7c372285286fd74ec4792c51ba35f4cc62`: [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51027887388) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51027887335). The job coordinator remains the owner of bounded retries; the transfer layer only retains and validates eligible partial bytes.


## CLI acquisition tracking — Issue #32 / PR #33

The normal CLI download workflow now uses the existing persistent job store. It creates a job before acquisition, records the running transition, and persists the terminal acquisition status. Successful acquisition leaves the processing stage pending; it does not claim that media processing or reconstruction has completed.

A declined overwrite prompt is represented as a cancelled acquisition. If the user approves overwrite, the second attempt reuses the same job ID, first transitions the cancelled/failed stage back to pending, then running, and increments the attempt count. The retry URL must sanitize to the same stored URL. This is limited to the existing interactive overwrite flow and does not add a new retry scheduler or resume policy.

Use `adobeconnectdl jobs list` and `adobeconnectdl jobs show <job-id>` to inspect persisted history. The store defaults to the per-user config directory and can be overridden with `--jobs-dir`. Raw URL query values, fragments, userinfo and raw error diagnostics are not persisted.
