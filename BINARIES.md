# Embedded Binaries

The upstream AdobeConnectDL baseline included pre-compiled MP4Box archives. ACDownloader has removed those archive files and the embedding implementation from the current source tree; MP4Box, if needed, must be installed separately.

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


## ACDownloader distribution decision — 2026-12-20

The four inherited compressed archives and the `embed_mp4box` implementation were removed from the current source tree in PR #8. The GoReleaser configuration no longer enables that build tag. The MP4Box adapter now searches only an explicit path, `ADOBECONNECTDL_MP4BOX`, or the system PATH.

The upstream `BINARIES.md` statement that the files were "self-compiled from GPAC source" did not identify exact versions, source revisions, build flags, checksums or linked components. Rather than redistribute binaries with unresolved LGPL v2.1 obligations, ACDownloader has chosen not to ship them. Historical Git commits in this fork still contain the inherited archives; no history rewrite was performed. Do not recover and bundle those historical files into a release. Reconsider MP4Box only if a future requirement justifies a fresh, reproducible, compliant build. FFmpeg/FFprobe remain the planned media toolchain.
