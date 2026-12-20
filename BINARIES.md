# Embedded Binaries

AdobeConnectDL embeds pre-compiled binaries for MP4Box (subtitle embedding). These are compressed with 7z ultra compression to minimize binary size.

## Compression Command

These are the compression settings used when compressing the MP4Box binaries:

```bash
7z a -t7z -mx=9 -mfb=273 -ms -md=31 output.7z input_binary
```

## MP4Box Binaries

| Platform | Source |
|----------|--------|
| macOS ARM64 | Self-compiled from [GPAC source](https://github.com/gpac/gpac) |
| macOS Intel | Self-compiled from [GPAC source](https://github.com/gpac/gpac) |
| Windows AMD64 | Self-compiled from [GPAC source](https://github.com/gpac/gpac) |
| Linux AMD64 | Self-compiled from [GPAC source](https://github.com/gpac/gpac) |

GPAC/MP4Box is licensed under LGPL v2.1: https://gpac.io/about-gpac/

aria2 is licensed under GPL v2: https://aria2.github.io/


## ACDownloader distribution decision — 2026-12-20

The four inherited compressed archives remain present in the source tree, but their exact GPAC versions, source revisions, build flags, checksums and per-platform linked components have not been established. The upstream statement "self-compiled from GPAC source" is insufficient provenance for a release audit.

**Distribution hold:** the ACDownloader GoReleaser configuration no longer sets the `embed_mp4box` build tag. Normal release builds therefore use the non-embedded stub and require a separately installed MP4Box if subtitle embedding is requested. Do not manually enable `embed_mp4box`, copy these archives into another artifact, or publish a release containing them until issue #3 is completed. This change prevents the configured release pipeline from embedding the archives; it does not retroactively remove the files from prior Git history or make the source-tree copy a completed license audit.

The project is moving toward FFmpeg/FFprobe for media processing. Reassess whether MP4Box is needed at all before re-enabling or redistributing it.
