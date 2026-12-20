# Dependencies and External Tools

This inventory describes the Go module requirements declared by the inherited baseline's `go.mod`, plus CI evidence from Go 1.25.0. Versions and license texts below were checked against upstream tags or source commits where available. This is an engineering inventory, not a legal opinion.

**Declared scope:** 4 direct and 27 indirect requirements (31 declared modules). On 2026-12-20, GitHub Actions ran `go list -m all` with Go 1.25.0 and resolved **114 external modules** (plus the main module). The module graph therefore contains 83 additional transitives beyond the 31 requirements declared directly in `go.mod`. The `go-licenses` report for the default `./...` package build identified 17 external modules with imported Go packages and their license files. Historical `/go.mod` checksum entries in `go.sum` are not treated as proof that every historical version is active. The optional `embed_mp4box` build-tag path and non-Go bundled GPAC/MP4Box archives require separate treatment.

## Direct Go dependencies

| Module | Version | Purpose in inherited code | License (source evidence) |
|---|---:|---|---|
| `github.com/bodgit/sevenzip` | `v1.6.1` | Read the embedded 7-Zip archives | BSD-3-Clause — [LICENSE](https://github.com/bodgit/sevenzip/blob/v1.6.1/LICENSE) |
| `github.com/charmbracelet/log` | `v0.4.2` | CLI logging | MIT — [LICENSE](https://github.com/charmbracelet/log/blob/v0.4.2/LICENSE) |
| `github.com/spf13/cobra` | `v1.10.2` | CLI command framework | Apache-2.0 — [LICENSE.txt](https://github.com/spf13/cobra/blob/v1.10.2/LICENSE.txt) |
| `golang.org/x/net` | `v0.55.0` | Supplementary networking packages | BSD-3-Clause — [LICENSE](https://github.com/golang/net/blob/v0.55.0/LICENSE) |

## Indirect Go dependencies

| Module | Version | Purpose in dependency stack | License (source evidence) |
|---|---:|---|---|
| `github.com/andybalholm/brotli` | `v1.1.1` | Brotli compression/decompression | MIT — [LICENSE](https://github.com/andybalholm/brotli/blob/v1.1.1/LICENSE) |
| `github.com/aymanbagabas/go-osc52/v2` | `v2.0.1` | OSC 52 terminal clipboard support | MIT — [LICENSE](https://github.com/aymanbagabas/go-osc52/blob/v2.0.1/LICENSE) |
| `github.com/bodgit/plumbing` | `v1.3.0` | General-purpose I/O pipeline helpers | BSD-3-Clause — [LICENSE](https://github.com/bodgit/plumbing/blob/v1.3.0/LICENSE) |
| `github.com/bodgit/windows` | `v1.0.1` | Windows-specific support in the archive dependency stack | BSD-3-Clause — [LICENSE](https://github.com/bodgit/windows/blob/v1.0.1/LICENSE) |
| `github.com/charmbracelet/colorprofile` | `v0.2.3-0.20250311203215-f60798e515dc` | Terminal color-profile detection | MIT — [LICENSE at source commit](https://github.com/charmbracelet/colorprofile/blob/f60798e515dc/LICENSE) |
| `github.com/charmbracelet/lipgloss` | `v1.1.0` | Terminal styling | MIT — [LICENSE](https://github.com/charmbracelet/lipgloss/blob/v1.1.0/LICENSE) |
| `github.com/charmbracelet/x/ansi` | `v0.8.0` | ANSI terminal sequence utilities | MIT — [shared repository LICENSE](https://github.com/charmbracelet/x/blob/main/LICENSE) |
| `github.com/charmbracelet/x/cellbuf` | `v0.0.13-20250311204145-2c3ea96c31dd` | Terminal cell-buffer operations | MIT — [shared repository LICENSE](https://github.com/charmbracelet/x/blob/2c3ea96c31dd/LICENSE) |
| `github.com/charmbracelet/x/term` | `v0.2.1` | Terminal I/O and terminal capability helpers | MIT — [shared repository LICENSE](https://github.com/charmbracelet/x/blob/main/LICENSE) |
| `github.com/go-logfmt/logfmt` | `v0.6.0` | Logfmt encoding/decoding used by logging | MIT — [LICENSE](https://github.com/go-logfmt/logfmt/blob/v0.6.0/LICENSE) |
| `github.com/hashicorp/golang-lru/v2` | `v2.0.7` | LRU cache | MPL-2.0 — [LICENSE](https://github.com/hashicorp/golang-lru/blob/v2.0.7/LICENSE) |
| `github.com/inconshreveable/mousetrap` | `v1.1.0` | Windows console-launch helper used by Cobra | Apache-2.0 — [LICENSE](https://github.com/inconshreveable/mousetrap/blob/v1.1.0/LICENSE) |
| `github.com/klauspost/compress` | `v1.18.7` | Compression codecs | Apache-2.0 per the Go package license report — [LICENSE](https://github.com/klauspost/compress/blob/v1.18.7/LICENSE); package-level notices also identify BSD-3-Clause for `internal/snapref` and MIT for `zstd/internal/xxhash` |
| `github.com/lucasb-eyer/go-colorful` | `v1.2.0` | Terminal color conversion | MIT — [LICENSE](https://github.com/lucasb-eyer/go-colorful/blob/v1.2.0/LICENSE) |
| `github.com/mattn/go-isatty` | `v0.0.20` | Detect whether a file descriptor is a terminal | MIT — [LICENSE](https://github.com/mattn/go-isatty/blob/v0.0.20/LICENSE) |
| `github.com/mattn/go-runewidth` | `v0.0.16` | Unicode terminal display-width calculation | MIT — [LICENSE](https://github.com/mattn/go-runewidth/blob/v0.0.16/LICENSE) |
| `github.com/muesli/termenv` | `v0.16.0` | Terminal environment and color handling | MIT — [LICENSE](https://github.com/muesli/termenv/blob/v0.16.0/LICENSE) |
| `github.com/pierrec/lz4/v4` | `v4.1.22` | LZ4 compression/decompression | BSD-3-Clause — [LICENSE](https://github.com/pierrec/lz4/blob/v4.1.22/LICENSE) |
| `github.com/rivo/uniseg` | `v0.4.7` | Unicode grapheme segmentation | MIT — [LICENSE.txt](https://github.com/rivo/uniseg/blob/v0.4.7/LICENSE.txt) |
| `github.com/spf13/afero` | `v1.11.0` | Filesystem abstraction used by Cobra | Apache-2.0 — [LICENSE.txt](https://github.com/spf13/afero/blob/v1.11.0/LICENSE.txt) |
| `github.com/spf13/pflag` | `v1.0.9` | POSIX-style command-line flags | BSD-3-Clause — [LICENSE](https://github.com/spf13/pflag/blob/v1.0.9/LICENSE) |
| `github.com/ulikunitz/xz` | `v0.5.14` | XZ/LZMA decompression support | BSD-3-Clause — [LICENSE](https://github.com/ulikunitz/xz/blob/v0.5.14/LICENSE) |
| `github.com/xo/terminfo` | `v0.0.0-20220910002029-abceb7e1c41e` | Terminal capability database | MIT — [LICENSE at source commit](https://github.com/xo/terminfo/blob/abceb7e1c41e/LICENSE) |
| `go4.org` | `v0.0.0-20200411211856-f5505b9728dd` | Shared Go utility packages | Apache-2.0 — [LICENSE at source commit](https://github.com/go4org/go4/blob/f5505b9728dd/LICENSE) |
| `golang.org/x/exp` | `v0.0.0-20231006140011-7918f672742d` | Experimental Go packages | BSD-3-Clause — [LICENSE at source commit](https://github.com/golang/exp/blob/7918f672742d/LICENSE) |
| `golang.org/x/sys` | `v0.45.0` | OS-specific system calls and interfaces | BSD-3-Clause — [LICENSE](https://github.com/golang/sys/blob/v0.45.0/LICENSE) |
| `golang.org/x/text` | `v0.37.0` | Unicode and text-processing support | BSD-3-Clause — [LICENSE](https://github.com/golang/text/blob/v0.37.0/LICENSE) |

## License-review notes

- The license texts were inspected at the listed upstream tags or source commits. The table identifies each module's repository-level license; it does not assert that every source file in a module is necessarily under that single license.
- `golang.org/x/*` uses the Go Authors' BSD-style license. Preserve its copyright and redistribution conditions.
- `github.com/hashicorp/golang-lru/v2` contains MPL-2.0 code and a `simplelru` subpackage with a separate BSD-3-Clause notice. Preserve both notices if used in a redistributed artifact.
- `github.com/klauspost/compress` package-level reporting identifies Apache-2.0 at the module root, BSD-3-Clause for `internal/snapref`, and MIT for `zstd/internal/xxhash`. Preserve the relevant notices for any redistributed package.
- BSD-3-Clause, MIT and Apache-2.0 are permissive licenses but still carry notice/attribution obligations. Apache-2.0 also has NOTICE and patent provisions where applicable.
- MPL-2.0 has file-level source disclosure requirements for modifications to MPL-covered files; do not flatten this into a generic permissive-license statement.
- This inventory does not audit embedded MP4Box/GPAC or aria2. Those are tracked separately in [#3](https://github.com/amirali4602/ACDownloader/issues/3) and `BINARIES.md`.

## External and bundled tools

| Tool | Current role | Distribution status |
|---|---|---|
| MP4Box / GPAC | Optional subtitle track embedding; upstream embeds compressed platform binaries | Inherited binaries present; exact version/build/source and compliance audit pending |
| aria2 | Listed by upstream `BINARIES.md` as GPL v2 | Presence and actual usage/distribution scope require inspection; do not assume MIT coverage |
| FFmpeg | Planned inspection, remuxing and transcoding | Planned; initially prefer user-installed executable |
| FFprobe | Planned stream/container validation | Planned; initially prefer user-installed executable |

## Reproducibility and release gate

- [x] Enumerate all 31 direct and explicitly indirect requirements declared in the current `go.mod`.
- [x] Inspect repository-level license text at the selected upstream versions/source commits for the declared requirements.
- [ ] Run `go list -m all` with Go 1.25 and reconcile the resolved module graph against this table and `go.sum`.
- [ ] Inspect nested/file-level notices in modules where the repository-level license is not the only applicable notice.
- [ ] Record exact external tool versions and checksums.
- [ ] Audit all embedded binaries and archive contents.
- [ ] Add required notices and source/relinking information.
- [ ] Confirm the release artifact contains the required notices.
- [ ] Re-run the audit when dependency versions or build flags change.

**Status:** Partial source-level inventory. Issue #2 must remain open until the resolved module graph and nested notices are reconciled on an executable Go 1.25 environment.


## Go 1.25.0 CI inventory evidence — 2026-12-20

GitHub Actions on PR #8 ran the following commands with Go 1.25.0 on Ubuntu 26.04:

- `go list -m all`: succeeded; 114 external modules in the resolved build list (115 lines including the main module).
- `go run github.com/google/go-licenses@v1.6.0 report ./...`: succeeded for the default build. It reported the imported package dependencies below. The source URLs and license identifiers are the tool's output.

| Module/package | License |
|---|---|
| `github.com/aymanbagabas/go-osc52/v2` | MIT |
| `github.com/charmbracelet/colorprofile` | MIT |
| `github.com/charmbracelet/lipgloss` | MIT |
| `github.com/charmbracelet/log` | MIT |
| `github.com/charmbracelet/x/ansi` | MIT |
| `github.com/charmbracelet/x/cellbuf` | MIT |
| `github.com/charmbracelet/x/term` | MIT |
| `github.com/go-logfmt/logfmt` | MIT |
| `github.com/keanucz/AdobeConnectDL` | MIT (upstream project) |
| `github.com/lucasb-eyer/go-colorful` | MIT |
| `github.com/mattn/go-isatty` | MIT |
| `github.com/mattn/go-runewidth` | MIT |
| `github.com/muesli/termenv` | MIT |
| `github.com/rivo/uniseg` | MIT |
| `github.com/spf13/cobra` | Apache-2.0 |
| `github.com/spf13/pflag` | BSD-3-Clause |
| `github.com/xo/terminfo` | MIT |
| `golang.org/x/net/html` | BSD-3-Clause |

The full resolved module list is visible in the [Go quality-gates Actions run](https://github.com/amirali4602/ACDownloader/actions/runs/50642476926). The license report above is package-import based; it is not a blanket license assertion for every module in the module graph. The CI workflow also ran a second `go-licenses report` with `GOFLAGS=-tags=embed_mp4box` before the embedded implementation and archives were removed. That report found additional package-level notices: `github.com/bodgit/plumbing` (BSD-3-Clause), `github.com/bodgit/sevenzip` (BSD-3-Clause), `github.com/bodgit/windows` (BSD-3-Clause), `github.com/hashicorp/golang-lru/v2` (MPL-2.0) and `simplelru` (BSD-3-Clause), `github.com/klauspost/compress` (Apache-2.0) with `internal/snapref` (BSD-3-Clause) and `zstd/internal/xxhash` (MIT), `github.com/pierrec/lz4/v4` (BSD-3-Clause), `github.com/spf13/afero` (Apache-2.0), `github.com/ulikunitz/xz` (BSD-3-Clause), `go4.org/readerutil` (Apache-2.0), and `golang.org/x/text` (BSD-3-Clause). This was a package-level audit of the optional build configuration, not a GPAC binary audit.

**Remaining review:** confirm the current `go.mod`/`go.sum` are tidy after removal of the sevenzip dependency, review whether unused indirect requirements should be pruned, and preserve the package-level notices listed above. The GPAC/MP4Box binaries have been removed from the current source tree and release build configuration; they are not part of the planned distribution.
