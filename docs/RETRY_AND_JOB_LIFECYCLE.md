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
