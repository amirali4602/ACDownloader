# ACDownloader Architecture

## Goals

Deliver reliable acquisition and media handling without coupling the core to a user interface. Keep source assets recoverable, make each stage observable, and ensure outputs are validated before they are marked complete.

## High-level components

```text
CLI (Cobra) ─────┐
                 ├── Application services ── Job orchestration / persistence
Desktop (Wails) ─┘             │
                               ├── Recording discovery
                               ├── Asset acquisition
                               ├── Archive inventory / extraction
                               ├── Media inspection (FFprobe)
                               ├── Reconstruction / remux / transcode (FFmpeg)
                               ├── Output validation
                               └── Reporting / metadata
```

The repository has a Cobra CLI, the inherited `internal/downloader` package, and (Sprint 2, Issues #12 and #14) an `internal/recording` domain package for read-only local asset inventory and fixture-grounded parsing of selected Adobe Connect XML evidence. Media inspection and reconstruction remain future work; the remaining boxes are target architecture, not a statement that they all exist today.

## Target package boundaries

- `internal/connect`: Adobe Connect URL parsing, recording page discovery and supported response parsing.
- `internal/acquire`: HTTP transfers, authentication context, retries, safe temporary files, resume and asset manifests.
- `internal/archive`: safe archive inventory/extraction and raw asset indexing.
- `internal/recording`: domain types, a versioned read-only local asset manifest, and a versioned parser for observed `indexstream.xml`, `transcriptstream.xml`, `fttitle*.xml`, `ftfileshare*.xml` and the synthetic-test-observed `ftresource*.xml` resource-pod shape. Resource URLs are deliberately omitted. Timestamp values remain raw with unspecified units; no cross-file timeline or media-stream interpretation is performed.
- `internal/media/ffmpeg`: FFmpeg/FFprobe process adapters.
- `internal/media/reconstruct`: timeline-aware reconstruction strategies selected from inspected evidence.
- `internal/jobs`: job state machine, batch orchestration, cancellation and persistence.
- `internal/app`: application services shared by CLI and GUI.
- `cmd`: Cobra commands and CLI presentation only.
- `desktop`: Wails shell and React/TypeScript UI, introduced later.

Avoid premature package proliferation: extract boundaries when a tested use case requires them.

## Acquisition and processing pipeline

1. Validate the supplied recording URL and redact secrets from all diagnostic representations.
2. Discover recording metadata and available canonical media/caption URLs.
3. After acquisition, inventory the local recording directory with `internal/recording`; pre-transfer asset discovery and download planning remain acquisition responsibilities.
4. Download the canonical MP4 when available; separately preserve relevant raw ZIP and supporting assets.
5. Verify transfer completion (HTTP status, expected length when known, checksum where available).
6. Safely extract the archive, then inventory local assets. The manifest records file paths, conservative kinds, extensions and sizes. The XML evidence parser normalizes only fields observed in checked-in anonymized fixtures, records source-file provenance, and preserves timestamp strings without guessing units. It is not a timeline reconstruction or media-stream inspector.
7. Inspect media streams, timestamps, durations and source relationships with FFprobe.
8. Choose a supported processing strategy based on evidence. Prefer remuxing over transcoding when possible.
9. Reconstruct only when source structure and timing information are sufficient. Never concatenate arbitrary FLV chunks.
10. Validate final container, streams, duration and expected tracks.
11. Atomically promote the validated output and write a processing report.

## Job state model

Acquisition and processing are separate dimensions.

- Acquisition: queued, discovering, downloading, downloaded, failed, cancelled.
- Processing: not_requested, queued, inspecting, processing, validating, completed, failed, cancelled.
- Overall: queued, running, succeeded, partially_succeeded, failed, cancelled.

A downloaded job whose processing failed retains its source assets and can be reprocessed independently.

## Reliability and security

- Context cancellation must reach HTTP and FFmpeg/FFprobe processes.
- Retries are bounded and classify transient vs permanent errors.
- Resume requires validated range semantics and matching validators.
- Use temporary paths and atomic rename/promotion.
- Preserve existing outputs unless explicit overwrite is requested.
- Sanitize output names and enforce archive extraction path containment.
- Redact session tokens, cookies and signed query parameters in logs.
- Avoid storing credentials in plaintext; never put tokens in crash reports.
- Bound workers, queue sizes, file sizes, process duration and temporary storage.

## Media strategy

The canonical MP4 is preferred when supplied by Adobe Connect. Raw FLV/XML archives are treated as evidence and source material. Any reconstruction strategy must establish stream identity, timing, ordering and synchronization from metadata. If evidence is insufficient, report the limitation and retain the original assets. FFmpeg is the general media inspection/processing tool; MP4Box is optional and its licensing/redistribution must be audited separately.

## Delivery sequence

Stabilize the existing downloader and add tests first. Then add inspection, media processing, job orchestration and persistence. Add GUI only after application services have stable APIs.
