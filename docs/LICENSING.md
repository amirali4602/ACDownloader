# Licensing and Attribution

## Upstream code

ACDownloader is currently a fork of [keanucz/AdobeConnectDL](https://github.com/keanucz/AdobeConnectDL). The upstream repository declares the MIT License and includes:

- Copyright (c) 2025 Keanu Czirjak

The existing `LICENSE` file must be preserved. The MIT notice and permission text must remain in copies or substantial portions of the upstream software. Do not replace the original copyright with an ACDownloader-only notice. Add separate notices for new contributions only where appropriate.

## Dependencies and bundled tools

The upstream Go module declares dependencies in `go.mod` and `go.sum`. Their licenses must be audited from authoritative project/license files before redistribution. The upstream `BINARIES.md` states that embedded MP4Box binaries were built from GPAC and identifies GPAC/MP4Box as LGPL v2.1. That file is a starting point, not a complete compliance determination.

Before distributing any binary:
- Identify exact binary version, build options, source revision and platform.
- Confirm applicable license and notices for GPAC/MP4Box and every bundled component.
- Determine whether corresponding source, relinking or replacement requirements apply to the actual distribution form.
- Preserve copyright and license texts.
- Record source URLs, versions, checksums and modifications in the third-party inventory.
- Do not assume the upstream MIT license covers bundled binaries or dependencies.

FFmpeg/FFprobe may be user-installed tools initially. If binaries are bundled later, audit the exact build configuration and enabled libraries; FFmpeg licensing depends on build options.

## Required repository records

Maintain:
- `LICENSE`: upstream MIT license plus separately identified project contributions as legally appropriate.
- `DEPENDENCIES.md`: Go modules and external tools with versions and license identifiers.
- `THIRD_PARTY_NOTICES.md`: redistributed third-party notices and required acknowledgements.
- This document: compliance workflow and distribution gate.

This is an engineering compliance checklist, not legal advice. Do not publish a release until the actual artifacts and licenses have been reviewed.
