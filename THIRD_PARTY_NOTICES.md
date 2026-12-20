# Third-Party Notices

## AdobeConnectDL upstream

This repository is derived from [keanucz/AdobeConnectDL](https://github.com/keanucz/AdobeConnectDL), Copyright (c) 2025 Keanu Czirjak, distributed under the MIT License. See the repository's `LICENSE` file for the full license text.

## GPAC / MP4Box

The upstream project documents its embedded MP4Box binaries as self-compiled from [GPAC](https://github.com/gpac/gpac) and identifies GPAC/MP4Box as LGPL v2.1. Exact binary versions, source revisions, build options and required corresponding-source/relinking materials remain to be verified before ACDownloader redistributes these binaries.

## Other dependencies

See `DEPENDENCIES.md`. This notice file must be expanded with exact license texts and acknowledgements when the audit identifies redistribution obligations. Do not treat this placeholder inventory as a completed compliance audit.


## Distribution hold — inherited MP4Box/GPAC archives

The repository still contains the four upstream 7z-compressed MP4Box archives described in `BINARIES.md`. Their exact build provenance and LGPL v2.1 compliance package are not verified. The GoReleaser configuration has been changed so release builds do not enable the `embed_mp4box` build tag. This is a precaution, not a declaration that the archives are cleared for redistribution. Do not ship them or manually enable the build tag until issue #3 is resolved. The original upstream MIT license remains in `LICENSE` and does not supersede GPAC's separate terms.
