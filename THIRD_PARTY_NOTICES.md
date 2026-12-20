# Third-Party Notices

## AdobeConnectDL upstream

This repository is derived from [keanucz/AdobeConnectDL](https://github.com/keanucz/AdobeConnectDL), Copyright (c) 2025 Keanu Czirjak, distributed under the MIT License. See the repository's `LICENSE` file for the full license text.

## GPAC / MP4Box

The upstream project documents its embedded MP4Box binaries as self-compiled from [GPAC](https://github.com/gpac/gpac) and identifies GPAC/MP4Box as LGPL v2.1. Exact binary versions, source revisions, build options and required corresponding-source/relinking materials remain to be verified before ACDownloader redistributes these binaries.

## Other dependencies

See `DEPENDENCIES.md`. This notice file must be expanded with exact license texts and acknowledgements when the audit identifies redistribution obligations. Do not treat this placeholder inventory as a completed compliance audit.


## Distribution hold — inherited MP4Box/GPAC archives

The four upstream 7z-compressed MP4Box archives and their `embed_mp4box` implementation have been removed from the current source tree. No GPAC/MP4Box binary is included in configured release builds. Historical Git commits retain the inherited files, but they must not be reintroduced into release artifacts. MP4Box is external-only if needed. The original upstream MIT license remains in `LICENSE` and does not supersede GPAC's separate terms.
