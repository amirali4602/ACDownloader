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

## Local asset inventory (Sprint 2, Issue #12)

The `internal/recording` package now exposes `InspectDirectory`, a read-only scanner for an already-downloaded recording directory. It returns a versioned JSON-ready manifest with slash-normalized relative paths, conservative asset kinds, byte sizes and extensions in deterministic path order. Known categories include canonical MP4, FLV/F4V segments, ZIP archives, VTT/SRT captions, transcript/chat text, `metadata.json`, recognized Adobe Connect XML evidence files, common office/PDF documents and unknown files. Unknown regular files are retained. The scanner does not parse file contents, inspect media streams, extract archives, write a manifest, or follow symlinks; symlinks and non-regular entries are skipped. It does not read `metadata.json`, so URLs, cookies and session values are not copied into the manifest.

## Observed XML evidence fixtures (Sprint 2, Issue #14)

The checked-in anonymized fixtures contain six XML files across `lecture1`, `lecture2` and `lecture5`:

| Source fixture | File | Observed structure |
|---|---|---|
| `lecture1` | `indexstream.xml` | `onMetaData` with attendee `Object` entries (`anonymousName`, `fullName`, optional custom first/last names and product IDs), plus a `playEvent` with `String` and `Number` values. |
| `lecture1`, `lecture5` | `transcriptstream.xml` | `cycleEntry` records with `CYCLEFORMAT/MSG`; the lecture5 sample also has `SND` speaker data. lecture1 additionally has chat records with `iconType`, `label`, `name` and child `time`. |
| `lecture1`, `lecture2` | `fttitle*.xml` | A `data` message whose `Object/newValue` is CDATA containing rich-text markup. The markup is retained as opaque text; it is not interpreted as trusted HTML. |
| `lecture1` | `ftfileshare10.xml` | `cycleEntry` messages with `Object/filePath`, `fileName`, `fileSize` and `userName`. |

The new `ParseXMLEvidence` API supports these four observed filename families. Each normalized document carries a relative source path, schema version, header values, source-order record ordinals and unsupported element/attribute names (not their values). Timestamp attributes and transcript child-time fields are preserved as raw strings with unit `unspecified`; no conversion or cross-file correlation is performed.

The checked-in recording fixtures do **not** contain a raw `ftresource*.xml` file. However, `internal/downloader/documents_test.go` contains a synthetic resource-pod XML fixture with `Array/Object/newValue` entries for file and link resources. The structured parser supports that tested shape and extracts only name, resource type, size and encoded name; it deliberately omits `url`, `downloadUrl` and `playbackFileName` values. This is unit-test-fixture coverage, not confirmation of every real-world resource-pod variant. URLs and unknown XML field values are not copied into normalized evidence; common credential-bearing query values in retained text are redacted.

## Known limitations and unverified cases

- No real Adobe Connect account or credential is needed for the automated test suite; local `httptest` servers exercise the observed request/response behavior. Real-world compatibility across Adobe Connect releases remains unverified.
- The page parser uses targeted HTML tokenization and JavaScript regular expressions, not a full JavaScript runtime. Obfuscated scripts, JSON bootstrap payloads, dynamically generated URLs and alternate variable syntax may not be discovered.
- Recording IDs are inferred from the last URL path segment. Alternate URL forms, aliases and pages whose ID differs from the final path segment may not work.
- The implementation classifies HTTP 500 as an authentication error for page requests. This is inherited behavior and may misclassify unrelated server failures.
- MP4 validation is intentionally shallow: a non-HTML response and a minimum size do not prove that the file is a valid, complete MP4. Content length, checksums and FFprobe validation are not currently enforced by the acquisition path.
- ZIP validation initially checks the ZIP signature; full archive parsing occurs later during extraction. Malformed or truncated archives may therefore fail after the ZIP has been downloaded.
- The recording inventory classifies files from conservative path/extension patterns only. The XML evidence parser handles only the fixture-observed formats listed above and does not parse unobserved resource-pod schemas or infer timeline relationships. A separate local media inspector now invokes FFprobe for allowlisted container and stream facts; it does not validate reconstruction outputs or correlate media timestamps with XML evidence.
- Archive extraction path-containment checks are covered by tests, but additional platform-specific path forms and symlink/hardlink behavior require further security review before treating extraction as fully hardened.
- There is no exhaustive matrix for private recordings, expired CAS signatures, all caption endpoint variants, all document-pod schemas, very large recordings, or Windows/macOS filesystem semantics.

## Local media stream inspection

Sprint 2 Issue #15 adds `internal/recording.InspectMedia`, a read-only local-file adapter for an installed FFprobe executable.

- Input must be an existing regular local file; URL-like inputs, directories and symlinks are rejected.
- The process is started with argument arrays (no shell), a context deadline (30-second default, 5-minute hard cap), and 8 MiB default stdout/stderr limits (each hard-capped at 64 MiB); stderr is drained but never retained or logged.
- FFprobe is asked for an explicit `show_entries` allowlist. The versioned report contains container name/count/start/duration/size/bitrate and per-stream codec, dimensions, pixel/sample format, sample rate, channels, frame-rate rational, time base, start/duration and bitrate fields when supplied.
- Numeric timing/rate values remain source strings. Field names state units (seconds, bytes, bits/second, Hz, pixels); rational frame rates and time bases are not converted. Missing values remain absent.
- Arbitrary format/stream tags, filenames, and raw FFprobe diagnostics are not copied into the report.
- This is inspection evidence only. `BuildEvidenceCorrelation` inventories XML `Message@time` and transcript `Object/time` observations plus media container/stream start-time fields, but keeps XML clock domains unknown and relationships unresolved because the fixture set does not establish a shared origin or unit. The `playEvent/Number` value is retained separately as unclassified, not treated as a timestamp. It does not convert values, fit offsets, infer synchronization, build a cross-file timeline, validate a reconstructed output, or invoke FFmpeg for processing. Sprint 4 Issue #17 adds `BuildProcessingPlan` to consume the manifest, supplied FFprobe reports and correlation report. It selects one MP4 only for validation/preservation, leaves multiple MP4 candidates ambiguous, and blocks FLV/F4V reconstruction when ordering/timing/synchronization evidence is missing. The plan retains indexed evidence references. This is planning only: it does not invoke FFmpeg, modify source files, reconstruct media or validate/publish outputs.
- CI tests use a fake child process and do not require a system FFprobe binary or real recording files.

## Verification scope

See `internal/downloader/characterization_test.go`, `internal/downloader/downloader_test.go` and `internal/recording/manifest_test.go` for deterministic fixtures. The tests cover URL parsing, page discovery patterns, redirects, selected HTTP status handling, missing media, output-name sanitization, existing-output collisions, archive traversal rejection and URL credential redaction. These tests characterize selected behavior; they do not imply that every limitation above has been resolved.


## Sprint 2 completion and next work

Issue #15 was merged on 2026-12-21 as `d3e3fbeee60a69f9461f0d9fca5a07f6e0b9bf1d`; [PR #15](https://github.com/amirali4602/ACDownloader/pull/15) is merged and [Issue #15](https://github.com/amirali4602/ACDownloader/issues/15) is closed. Sprint 2's read-only asset inventory, XML evidence parser and local FFprobe inspection are now complete. Sprint 3 Issue #16 — evidence-backed XML/media correlation — is now merged as `c3de48019be40bbfb81da298ce31911228308628`. Sprint 4 [Issue #17 — evidence-driven media processing planner](https://github.com/amirali4602/ACDownloader/issues/17) and [PR #17](https://github.com/amirali4602/ACDownloader/pull/17) merged on 2026-12-22 as `34f25746027b927d913f09e141c94a1d3d16c798`. The planner selects a single MP4 only for validation/preservation, leaves multiple MP4 candidates ambiguous, and blocks FLV/F4V reconstruction without authoritative ordering/timing/synchronization evidence. Issue #18 now provides a safe FFmpeg execution and FFprobe-validated output-publication boundary, but no reconstruction/remux strategy is enabled or selected by the planner. No timestamp conversion or timeline alignment should be assumed until its semantics are established from fixture or authoritative format evidence.


## Safe media output foundation (Sprint 4, Issue #18)

The new `internal/media.Process` service provides a generic safe FFmpeg execution and output-publication boundary. It does not select or infer a reconstruction strategy. Callers must supply explicit FFmpeg arguments through an argument-builder callback and an `OutputExpectation` describing the expected container, exact stream-type counts and applicable duration bounds.

FFmpeg is resolved from an explicitly configured executable or, by default, from `ffmpeg` on PATH. It is invoked without a shell. Stdout/stderr, process duration and cancellation are bounded. The output is directed to a unique sibling temporary file with the intended output extension, then checked by the existing local FFprobe inspector. A successful process exit or filename extension alone never establishes output validity. Only a validated output is promoted; replacement of an existing destination requires explicit overwrite. Platform-specific promotion uses same-filesystem atomic operations (Unix link/rename; Windows MoveFileEx with write-through and optional replace).

This adapter does not concatenate FLV/F4V segments, infer their ordering, map clocks, identify corresponding streams or claim audio/video synchronization. The processing planner remains a separate pure function and reconstruction remains blocked until authoritative ordering, clock mapping, stream identity and synchronization evidence exist. No compatibility guarantee for unverified Adobe Connect variants is implied.


## Job orchestration boundary (Sprint 5)

The persistent job-management layer does not change recording-page discovery or compatibility guarantees. It records acquisition and processing as independent stages, preserves successful acquisition when processing fails, and supports explicit continuation of unfinished work. Recording URL query strings and userinfo are not persisted; authentication material must be provided separately at runtime. No additional Adobe Connect recording variants or FLV/F4V timeline semantics are claimed by this layer.


## Safe transfer resume (Sprint 5)

Asset downloads may resume only when the server explicitly advertises `Accept-Ranges: bytes` and supplies a strong ETag or valid Last-Modified validator. The downloader persists a partial sibling file and metadata containing only a SHA-256 resource-location fingerprint, validator and expected total size. Userinfo, query strings, fragments, cookies and signed URL values are not persisted.

A resumed request uses `Range` and `If-Range`. A 206 response is appended only when Content-Range begins exactly at the current partial length, its total matches saved metadata, the validator matches and the body length is consistent. A 200 response, 416, changed validator or malformed range causes a full restart; file size alone never authorizes appending. Completed files are validated and atomically promoted. This does not add new recording-structure compatibility or infer FLV/F4V timeline semantics.


Issue #22 implementation and cross-platform tests passed in GitHub Actions on PR head `1fd5fc7c372285286fd74ec4792c51ba35f4cc62`: [quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51027887388) and [lint](https://github.com/amirali4602/ACDownloader/actions/runs/51027887335).


## Read-only inspection CLI (Sprint 6, Issue #26)

A local inspection command is being added in draft PR #27. It composes the existing manifest, fixture-observed XML parser, local FFprobe adapter, evidence-correlation report and processing planner into a deterministic JSON report. It does not fetch remote resources, read credential-bearing metadata contents, extract archives, run FFmpeg or modify files. Unsupported or malformed XML and media inspection failures are reported as safe diagnostics; an incomplete evidence set must not be represented as a complete processing plan. The planner continues to block FLV/F4V reconstruction where ordering, clock mapping, stream identity or synchronization evidence is unresolved.


## Read-only inspection CLI — available (Sprint 6, Issue #26)

The merged `adobeconnectdl inspect <recording-directory>` command emits a versioned JSON report containing the local manifest, recognized XML evidence, FFprobe media facts, evidence correlation and the current processing plan. It is local-only and read-only. Missing FFprobe and per-file parse/inspection failures are represented as safe diagnostics; an incomplete evidence set must not be reported as a complete processing plan.

Post-merge Go quality gates and lint passed on merge SHA `e40ad3b052bea268265d48978c017bcddbc02cef`: [quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51083376864), [lint](https://github.com/amirali4602/ACDownloader/actions/runs/51083376846).

Issue #28 will add plan-gated validation of an existing local MP4. It does not enable FFmpeg processing or FLV/F4V reconstruction.


## Existing MP4 validation — Sprint 6, Issue #28 (ready for review)

PR #28 adds a `validate` CLI workflow for an existing MP4 only when the current inspection plan authorizes exactly one candidate. Container and stream-count expectations must be explicit. FFprobe verifies the actual container, positive finite duration and exact stream-type counts; an extension, manifest classification or file size is not sufficient. The command is read-only and emits safe versioned JSON diagnostics.

Multiple MP4 candidates remain ambiguous. FLV/F4V-only inputs remain blocked from reconstruction. This workflow does not invoke FFmpeg, remux, transcode, extract archives or publish outputs.


Issue #28 candidate preflight also rejects missing, non-regular, symlinked and path-escaping candidates before inspection, then rechecks the authorized MP4 before FFprobe. The workflow remains validation-only and read-only.


## PR #28 current verification checkpoint — 2026-12-22

[PR #28](https://github.com/amirali4602/ACDownloader/pull/28) is open, ready for review (not draft), and unmerged on branch `feat/sprint-06-plan-gated-validation`. Current verified head: `7680ff7493763d78fdfc454c942784af7f36286d`. [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/51089804136) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/51089803919) on that exact SHA. The quality-gate run includes Linux race/unit tests, Windows downloader runtime, Windows cross-compilation, module/license checks, vet and build.

The validation service/CLI remains read-only: it rebuilds the current inspection plan, accepts only the single plan-authorized MP4, requires explicit MP4 container and stream-count expectations, rejects ambiguous/mismatched candidates and unsafe paths, and validates with FFprobe. Tests cover source-byte and directory-entry preservation, symlink/path escape rejection, stream/container/duration checks, missing FFprobe, cancellation and safe versioned JSON diagnostics. No FFmpeg execution, remux, transcode, output promotion, archive extraction or FLV/F4V reconstruction is included. Never merge without explicit user approval.


## Sprint 6 update — Issue #28 merged; Issue #30 next (2026-12-23)

- [PR #28](https://github.com/amirali4602/ACDownloader/pull/28) merged into `main` as `6c556d5e24484cd7ba12690a1f1e345e351bc260`; [Issue #28](https://github.com/amirali4602/ACDownloader/issues/28) is closed.
- Post-merge [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51335194709) passed on the exact merge commit. Post-merge [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51335194600) were still running at the last check; Windows downloader runtime passed. Do not claim the full quality-gate workflow passed until it completes successfully.
- The merged `adobeconnectdl validate <recording-directory> <candidate-relative-path>` workflow is read-only. It rebuilds the inspection plan, requires exactly one authorized MP4 and explicit MP4 container/stream-count expectations, rejects unsafe paths/symlinks and validates via FFprobe. It does not invoke FFmpeg or modify source assets.
- Next task: [Issue #30 — publish a validated MP4 copy from existing recording assets](https://github.com/amirali4602/ACDownloader/issues/30). It is deliberately byte-preserving: fresh complete plan, one eligible MP4, explicit expectations, source FFprobe validation, bounded cancellable copy to a temporary sibling, digest/byte-count equality, staged-output FFprobe validation and atomic publication. Existing destinations require explicit overwrite. No media transformation or FLV/F4V reconstruction.
- Issue #29 is a closed duplicate; do not use it as the active task. Issue #30 is authoritative.
- Never infer segment order, clock mapping, stream identity or synchronization. Never merge a PR without explicit user approval.


## Validated MP4 copy publication — Issue #30 (in progress)

Issue #30 adds a non-transforming way to publish a copy of an existing MP4 only when the current inspection plan authorizes exactly one candidate. The source and staged copy are both checked with FFprobe against explicit expectations, and SHA-256 plus byte count verify the copy. This does not make FLV/F4V segments processable and does not establish any ordering, clock mapping, stream identity or synchronization semantics. Until merged, this workflow is not part of a released CLI.


## Issue #30 / PR #31 verification checkpoint (2026-12-23)

A byte-preserving MP4 publication path is under review in [PR #31](https://github.com/amirali4602/ACDownloader/pull/31). Code head `d27d3f579b5b2bc5d43a85d9ffb235c670f44d85` passed [Go quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/51338113937) and [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/51338113895); the PR is ready for review but not merged, so the command is not yet available on main. This only copies a current plan-authorized MP4. It does not make FLV/F4V segments processable and does not establish segment ordering, clock mapping, stream identity or synchronization.


## Validated MP4 copy publication — available (Sprint 6, Issue #30)

The merged `adobeconnectdl publish-mp4 <recording-directory> <candidate-relative-path> <destination>` workflow can publish a byte-preserving copy only when a fresh complete processing plan authorizes exactly one MP4. The source and staged output are checked with FFprobe against explicit expectations; SHA-256 and byte count verify the copy; publication uses a temporary sibling and requires explicit overwrite. Unsafe paths, symlinks, non-regular files, aliases and ambiguous/incomplete evidence fail closed.

This workflow does not remux, transcode, trim, concatenate, extract archives or reconstruct FLV/F4V. It establishes no segment ordering, clock mapping, stream identity or synchronization semantics. PR #31 merged as `33614e4b8f27210a5d20e8a64faef2f57ad371f0`.


## Job history and recording support boundary — Issue #32 / PR #33

Persistent job history is independent of recording-format support. CLI acquisition records can be listed with `adobeconnectdl jobs list` and inspected with `adobeconnectdl jobs show <job-id>`. A successful acquisition leaves processing pending; it does not make an unsupported recording reconstructable. This change adds no new MP4/FLV/F4V support and does not infer segment ordering, clock mapping, stream identity or synchronization.

## Persistent job history and desktop boundary — 2026-12-23

PR #33 / Issue #32 is merged as `c46dbf663af2035422eced32b23baeead89962af`. CLI job history records acquisition status separately from processing. A successful acquisition leaves processing pending and does not make an unsupported recording reconstructable.

The proposed desktop issue #34 adds only a read-only view over the same job records. It adds no media-format support and no evidence about FLV/F4V segment ordering, clock mapping, stream identity or synchronization. Existing unsupported-recording restrictions remain unchanged.
