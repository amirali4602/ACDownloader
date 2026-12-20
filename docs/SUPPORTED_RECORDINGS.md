# Supported recording-page patterns and current limitations

This document describes behavior verified in the inherited downloader code and its deterministic local-server tests. It is not a compatibility guarantee for every Adobe Connect version, hosting configuration, authentication setup or recording type.

## Recording URL and discovery

The current parser accepts HTTP(S) recording URLs and treats the final non-empty path segment as the recording ID. The recording page is fetched with Go's HTTP client; normal HTTP redirects are followed by the default client.

The page parser currently recognizes:

- The HTML `<title>` as the output directory title (sanitized for filesystem use).
- A JavaScript `casRecordingURL` variable as the preferred MP4/stream URL.
- An HTML `<video src="...">` URL when no CAS URL is present.
- An HTML `<track src="...">` WebVTT path.
- A JavaScript `transcriptFilename` ending in `.vtt` as a fallback when no HTML track was found.
- A JavaScript `casCaptionURL` endpoint. If present with a VTT filename, the page is fetched again immediately before caption download because signed caption URLs may expire.

The raw archive URL is constructed from the recording base path as `output/{recording-id}.zip?download=zip`. The current downloader attempts the raw ZIP even when the page contains no MP4 URL.

## Authentication and request behavior

- A `session` query parameter is copied into a `BREEZESESSION` cookie when no explicit session option is provided.
- An explicit session option is also sent as `BREEZESESSION`.
- Cookies returned by the recording page are combined with the session cookie for subsequent asset requests.
- The recording page treats HTTP 401, 403 and 500 as `ErrAuthRequired`. Other HTTP statuses >= 400 are returned as unexpected-status errors.
- Asset downloads treat 403 as an expired/used-token style error, 404 as `ErrNotFound`, and other statuses >= 300 as unexpected-status errors. The standard HTTP client follows redirects by default.
- URL logging redacts user information, fragments and common session/token/signature/credential query parameters. Do not log cookie values or paste signed recording URLs into issues.

## Assets and supplementary data

- MP4 downloads are accepted when the response is not detected as HTML and the downloaded payload is at least 1 KiB.
- ZIP downloads are checked for the local-file ZIP signature before being saved.
- If the ZIP is unavailable or invalid but an MP4 is available, the download can still succeed with a warning.
- If the MP4 is unavailable but a valid ZIP is available, the download can still succeed with a warning.
- The current archive parser recognizes legacy `ftfileshare*.xml` and newer `ftresource*.xml` document pods, as well as resource pods containing shared web links.
- Transcript, chat, lecturer/user mapping and document extraction depend on the raw XML/VTT structures found in the archive.

## Known limitations and unverified cases

- No real Adobe Connect account or credential is needed for the automated test suite; local `httptest` servers exercise the observed request/response behavior. Real-world compatibility across Adobe Connect releases remains unverified.
- The page parser uses targeted HTML tokenization and JavaScript regular expressions, not a full JavaScript runtime. Obfuscated scripts, JSON bootstrap payloads, dynamically generated URLs and alternate variable syntax may not be discovered.
- Recording IDs are inferred from the last URL path segment. Alternate URL forms, aliases and pages whose ID differs from the final path segment may not work.
- The implementation classifies HTTP 500 as an authentication error for page requests. This is inherited behavior and may misclassify unrelated server failures.
- MP4 validation is intentionally shallow: a non-HTML response and a minimum size do not prove that the file is a valid, complete MP4. Content length, checksums and FFprobe validation are not currently enforced by the acquisition path.
- ZIP validation initially checks the ZIP signature; full archive parsing occurs later during extraction. Malformed or truncated archives may therefore fail after the ZIP has been downloaded.
- The existing transfer path writes directly to its destination. Safe temporary-file promotion, cleanup of all partial downloads, retry classification, validated resume and preservation of old files during replacement are separate hardening work tracked by Issue #7.
- Archive extraction path-containment checks are covered by tests, but additional platform-specific path forms and symlink/hardlink behavior require further security review before treating extraction as fully hardened.
- There is no exhaustive matrix for private recordings, expired CAS signatures, all caption endpoint variants, all document-pod schemas, very large recordings, or Windows/macOS filesystem semantics.

## Verification scope

See `internal/downloader/characterization_test.go` and `internal/downloader/downloader_test.go` for deterministic fixtures. The tests cover URL parsing, page discovery patterns, redirects, selected HTTP status handling, missing media, output-name sanitization, existing-output collisions, archive traversal rejection and URL credential redaction. These tests characterize selected behavior; they do not imply that every limitation above has been resolved.
