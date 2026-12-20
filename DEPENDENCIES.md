# Dependencies and External Tools

This inventory describes the Go dependencies remaining after Sprint 0 removed the inherited embedded MP4Box implementation and archives. Versions are taken from the current `go.mod`; license identifiers are based on upstream license files and the Go 1.25.0 CI package-license report. This is an engineering inventory, not a legal opinion.

**Current scope:** 3 direct and 17 indirect Go module requirements (20 declared modules). `go mod tidy -diff` is part of CI so the committed `go.mod` and `go.sum` remain reproducible. The full resolved module graph is recorded by `go list -m all` in CI; the graph includes modules' own module metadata that are not necessarily imported into the final application.

## Direct Go dependencies

| Module | Version | Purpose | License |
|---|---:|---|---|
| `github.com/charmbracelet/log` | `v0.4.2` | CLI logging | MIT — [LICENSE](https://github.com/charmbracelet/log/blob/v0.4.2/LICENSE) |
| `github.com/spf13/cobra` | `v1.10.2` | CLI command framework | Apache-2.0 — [LICENSE.txt](https://github.com/spf13/cobra/blob/v1.10.2/LICENSE.txt) |
| `golang.org/x/net` | `v0.55.0` | HTTP/HTML and supplementary networking packages | BSD-3-Clause — [LICENSE](https://github.com/golang/net/blob/v0.55.0/LICENSE) |

## Indirect Go dependencies

| Module | Version | Purpose | License |
|---|---:|---|---|
| `github.com/aymanbagabas/go-osc52/v2` | `v2.0.1` | OSC 52 terminal clipboard support | MIT — [LICENSE](https://github.com/aymanbagabas/go-osc52/blob/v2.0.1/LICENSE) |
| `github.com/charmbracelet/colorprofile` | `v0.2.3-0.20250311203215-f60798e515dc` | Terminal color-profile detection | MIT — [LICENSE at source commit](https://github.com/charmbracelet/colorprofile/blob/f60798e515dc/LICENSE) |
| `github.com/charmbracelet/lipgloss` | `v1.1.0` | Terminal styling | MIT — [LICENSE](https://github.com/charmbracelet/lipgloss/blob/v1.1.0/LICENSE) |
| `github.com/charmbracelet/x/ansi` | `v0.8.0` | ANSI terminal sequence utilities | MIT — [LICENSE](https://github.com/charmbracelet/x/blob/ansi/v0.8.0/ansi/LICENSE) |
| `github.com/charmbracelet/x/cellbuf` | `v0.0.13-20250311204145-2c3ea96c31dd` | Terminal cell-buffer operations | MIT — [LICENSE at source commit](https://github.com/charmbracelet/x/blob/2c3ea96c31dd/cellbuf/LICENSE) |
| `github.com/charmbracelet/x/term` | `v0.2.1` | Terminal I/O and capability helpers | MIT — [LICENSE](https://github.com/charmbracelet/x/blob/term/v0.2.1/term/LICENSE) |
| `github.com/go-logfmt/logfmt` | `v0.6.0` | Logfmt encoding/decoding | MIT — [LICENSE](https://github.com/go-logfmt/logfmt/blob/v0.6.0/LICENSE) |
| `github.com/inconshreveable/mousetrap` | `v1.1.0` | Windows console-launch helper used by Cobra | Apache-2.0 — [LICENSE](https://github.com/inconshreveable/mousetrap/blob/v1.1.0/LICENSE) |
| `github.com/lucasb-eyer/go-colorful` | `v1.2.0` | Terminal color conversion | MIT — [LICENSE](https://github.com/lucasb-eyer/go-colorful/blob/v1.2.0/LICENSE) |
| `github.com/mattn/go-isatty` | `v0.0.20` | Terminal detection | MIT — [LICENSE](https://github.com/mattn/go-isatty/blob/v0.0.20/LICENSE) |
| `github.com/mattn/go-runewidth` | `v0.0.16` | Unicode terminal display-width calculation | MIT — [LICENSE](https://github.com/mattn/go-runewidth/blob/v0.0.16/LICENSE) |
| `github.com/muesli/termenv` | `v0.16.0` | Terminal environment and color handling | MIT — [LICENSE](https://github.com/muesli/termenv/blob/v0.16.0/LICENSE) |
| `github.com/rivo/uniseg` | `v0.4.7` | Unicode grapheme segmentation | MIT — [LICENSE.txt](https://github.com/rivo/uniseg/blob/v0.4.7/LICENSE.txt) |
| `github.com/spf13/pflag` | `v1.0.9` | POSIX-style command-line flags | BSD-3-Clause — [LICENSE](https://github.com/spf13/pflag/blob/v1.0.9/LICENSE) |
| `github.com/xo/terminfo` | `v0.0.0-20220910002029-abceb7e1c41e` | Terminal capability database | MIT — [LICENSE at source commit](https://github.com/xo/terminfo/blob/abceb7e1c41e/LICENSE) |
| `golang.org/x/exp` | `v0.0.0-20231006140011-7918f672742d` | Experimental Go packages | BSD-3-Clause — [LICENSE at source commit](https://github.com/golang/exp/blob/7918f672742d/LICENSE) |
| `golang.org/x/sys` | `v0.45.0` | OS-specific system calls and interfaces | BSD-3-Clause — [LICENSE](https://github.com/golang/sys/blob/v0.45.0/LICENSE) |

## CI license evidence

GitHub Actions uses Go 1.25.0 and runs:

- `go mod tidy -diff` — verifies that `go.mod` and `go.sum` match Go's module tidy calculation.
- `go list -m all` — records the full resolved module build list.
- `go run github.com/google/go-licenses@v1.6.0 report ./...` — reports package-level license files for the default application build.

The default-build package report on 2026-12-20 identified the imported project/dependency packages and licenses shown below:

| Package/module | License |
|---|---|
| `github.com/aymanbagabas/go-osc52/v2` | MIT |
| `github.com/charmbracelet/colorprofile` | MIT |
| `github.com/charmbracelet/lipgloss` | MIT |
| `github.com/charmbracelet/log` | MIT |
| `github.com/charmbracelet/x/ansi` | MIT |
| `github.com/charmbracelet/x/cellbuf` | MIT |
| `github.com/charmbracelet/x/term` | MIT |
| `github.com/go-logfmt/logfmt` | MIT |
| `github.com/lucasb-eyer/go-colorful` | MIT |
| `github.com/mattn/go-isatty` | MIT |
| `github.com/mattn/go-runewidth` | MIT |
| `github.com/muesli/termenv` | MIT |
| `github.com/rivo/uniseg` | MIT |
| `github.com/spf13/cobra` | Apache-2.0 |
| `github.com/spf13/pflag` | BSD-3-Clause |
| `github.com/xo/terminfo` | MIT |
| `golang.org/x/net/html` | BSD-3-Clause |
| `golang.org/x/sys/unix` | BSD-3-Clause |

This package report complements, rather than replaces, the module-level table. Go's build tags and target OS can change the set of imported packages; run the report for any new release build configuration.

## External tools and distribution

| Tool | Current role | Distribution status |
|---|---|---|
| MP4Box / GPAC | Optional external subtitle-track tool in the inherited adapter | Embedded archives and extraction code removed from current source tree; external installation only |
| FFmpeg | Planned inspection, remuxing and transcoding | Planned; initially prefer user-installed executable |
| FFprobe | Planned stream/container validation | Planned; initially prefer user-installed executable |
| aria2 | Mentioned by upstream `BINARIES.md` as GPL v2 | No use or bundled copy identified in the current Go application; do not bundle without a separate audit |

## License-review notes

- Preserve the original upstream MIT notice in `LICENSE`; it does not replace third-party license obligations.
- Apache-2.0 dependencies require their license/NOTICE and patent-related terms to be respected where applicable.
- BSD-3-Clause and MIT dependencies require preservation of copyright and license notices.
- The previous optional `embed_mp4box` path brought in extra packages, including MPL-2.0 `github.com/hashicorp/golang-lru/v2` with a separate BSD-3-Clause notice for `simplelru`, and `github.com/klauspost/compress` package-level notices (Apache-2.0 root, BSD-3-Clause `internal/snapref`, MIT `zstd/internal/xxhash`). That optional implementation and its binary archives have now been removed, and the related unused Go requirements were pruned.
- Historical commits in the fork still contain the original upstream archives. They are not part of the current source tree or configured release builds; do not restore them into a distribution.

This inventory is not legal advice. Re-run the CI reports whenever dependencies, build tags, platforms or distribution contents change.
