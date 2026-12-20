# Retry and Job Lifecycle

## Separate acquisition from processing

A recording job has two independently tracked stages:

- Acquisition: discover, download and preserve assets.
- Processing: inspect, reconstruct/remux/transcode, validate and promote output.

If processing fails after acquisition succeeds, keep the downloaded assets and allow processing to be retried without network transfer.

## Retry classification

Retry candidates include temporary network failures, connection resets/timeouts, HTTP 408, HTTP 429 and selected 5xx responses. Honor Retry-After when valid. Use a bounded attempt count, exponential backoff and jitter.

Do not blindly retry invalid URLs, malformed recording pages, unsupported formats, path-policy violations or authentication/authorization failures. Surface actionable errors instead.

Use separate retry budgets for discovery/acquisition and media processing. A failed FFmpeg invocation should not trigger another download.

## Resume

Resume is permitted only when:
- The server supports byte ranges.
- A partial file and its metadata are present.
- The resumed request uses a compatible validator (ETag or Last-Modified).
- Content-Range and response status are correct.
- The final size and, where available, checksum are validated.

If these conditions cannot be established, restart the transfer safely rather than appending uncertain bytes.

## Batch behavior

- Continue processing remaining recordings after an individual failure by default.
- Bound concurrency and queue depth.
- Record succeeded, failed, cancelled and skipped outcomes for each item.
- Redact secrets from URLs in logs and summaries.
- Return a non-zero CLI exit code if any required job failed, while still reporting all results.

## Output safety

Write to unique temporary paths. Validate the completed artifact before atomically promoting it to its final name. Never truncate a previously valid output before the replacement is ready. On Windows, use the native replace-existing move operation so explicit overwrite does not first delete the previous file. Preserve raw assets by default.
