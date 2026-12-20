# Sprint 0 — Research, Licensing, Architecture and Repository Baseline

**Status:** Acceptance work complete on PR #8; awaiting explicit merge approval.  
**Repository:** [amirali4602/ACDownloader](https://github.com/amirali4602/ACDownloader)  
**Baseline PR:** [#1 — merged](https://github.com/amirali4602/ACDownloader/pull/1)  
**Completion PR:** [#8 — CI, dependency cleanup and distribution safety](https://github.com/amirali4602/ACDownloader/pull/8)  
**Work branch:** `chore/sprint-00-ci-acceptance`

## Sprint objective

Establish the product direction, repository baseline, architecture, dependency/license inventory, safe third-party distribution policy and reproducible Go CI checks before beginning application refactoring.

## Completed

### Project baseline and documentation

- Verified the repository is a public fork of `keanucz/AdobeConnectDL`.
- Preserved the upstream MIT license and original copyright notice.
- Documented product requirements, architecture, roadmap, retry/job lifecycle, testing strategy, licensing and project state.
- Modernized README to separate inherited current capabilities from future roadmap features and document authorized-use/security guidance.
- Updated `PROJECT_STATE.md`, this report and `docs/CHATGPT_HANDOFF.md` for continuity.

### Dependency and license inventory

- Reconciled the current module files to **3 direct + 17 indirect requirements** (20 declared modules).
- Removed the unused sevenzip direct dependency and the indirect requirements made unnecessary by removal of embedded MP4Box.
- Ran `go mod tidy -diff` successfully in CI; `go.mod` and `go.sum` match Go 1.25.0 tidy output.
- Ran `go list -m all`: 36 external modules in the resolved build list, plus the main module.
- Ran `go run github.com/google/go-licenses@v1.6.0 report ./...` successfully. The report identified package-level license files for the default build; `DEPENDENCIES.md` records the report and the module-level license inventory.
- Documented MIT, Apache-2.0 and BSD-3-Clause obligations and package-level notice distinctions.

### Embedded MP4Box / GPAC disposition

The upstream baseline contained four compressed MP4Box archives and a build-tagged extractor. The upstream note only said the binaries were self-compiled from GPAC; exact versions, source revisions, build flags, checksums and linked components were not documented.

Rather than carry an unresolved LGPL v2.1 redistribution risk:
- Removed the four compressed archives from the current source tree.
- Removed the embedded extraction implementation and its unused Go dependency.
- Updated the MP4Box adapter to use only an explicit path, `ADOBECONNECTDL_MP4BOX`, or system PATH.
- Removed `embed_mp4box` from GoReleaser build tags.
- Corrected GoReleaser's GitHub and GHCR destinations to this fork.
- Documented that historical Git commits still retain upstream blobs and they must not be restored into releases.

This resolves the distribution question by **not redistributing embedded GPAC/MP4Box binaries**. MP4Box remains external-only if required; FFmpeg/FFprobe are the planned media toolchain.

### CI and quality gates

Fixed the golangci-lint v2 configuration (`mapliteral` is the supported exhaustive map option) and pinned golangci-lint v2.16.0.

The GitHub Actions test workflow now runs:
1. `go mod download`
2. `go mod tidy -diff`
3. `go list -m all`
4. `go run github.com/google/go-licenses@v1.6.0 report ./...`
5. `go test -v -race -coverprofile=coverage.out ./...`
6. `go vet ./...`
7. `go build ./...`

## Verified CI results

Latest verified PR #8 head at completion: `f5d54177b1fabb198449370a8910030d97d082c2`.

- Platform: Ubuntu 26.04
- Go: 1.25.0
- golangci-lint: v2.16.0
- [Test / quality gates](https://github.com/amirali4602/ACDownloader/actions/runs/50643695666): **passed**
- [Lint](https://github.com/amirali4602/ACDownloader/actions/runs/50643695656): **passed**

Coverage reported by `go test -race`:
| Package | Statement coverage |
|---|---:|
| `cmd` | 25.7% |
| `internal/downloader` | 83.0% |
| `internal/mp4box` | 92.2% |
| `internal/version` | 100.0% |

These results verify Linux CI only. Windows/macOS CI and end-to-end testing against authorized real recordings remain future work.

## Sprint 0 issue disposition

- [#2 — Go dependency license inventory](https://github.com/amirali4602/ACDownloader/issues/2): current module files are tidy, resolved graph recorded and package-level license report passes.
- [#3 — MP4Box/GPAC audit](https://github.com/amirali4602/ACDownloader/issues/3): embedded archives/extractor removed from current tree and release build; no bundled binary distribution.
- [#4 — Baseline Go tests and CI evidence](https://github.com/amirali4602/ACDownloader/issues/4): tests, vet, build, module checks and lint pass.
- [#5 — Module path migration](https://github.com/amirali4602/ACDownloader/issues/5): Sprint 1.
- [#6 — Downloader characterization tests](https://github.com/amirali4602/ACDownloader/issues/6): Sprint 1.
- [#7 — Acquisition interfaces and safe transfer lifecycle](https://github.com/amirali4602/ACDownloader/issues/7): Sprint 1.

## Known limitations and deferred work

- The Go module path and CLI executable name used upstream identifiers at Sprint 0 close. The module path migration is Sprint 1 Issue #5; the inherited CLI command/executable name is intentionally separate and remains `adobeconnectdl`.
- Current downloader is inherited baseline code. It does not yet implement the complete job model, safe resume/retry policy, persistent history or timeline-aware media reconstruction.
- Only Ubuntu Linux CI was executed in Sprint 0; Windows/macOS integration coverage is planned later.
- No release or release tag was created. Do not publish until release packaging, third-party notices and cross-platform behavior are reviewed.
- GitHub milestone creation is not exposed by the connected repository tools; issues are used for sprint tracking.

## Exit criteria

**Acceptance work complete on PR #8; merge awaits explicit approval.**

- [x] Project requirements, architecture and roadmap documented.
- [x] Current inherited behavior and planned behavior distinguished in README.
- [x] Current Go dependencies inventoried and module files tidied.
- [x] Package-level Go license report executed.
- [x] Embedded MP4Box/GPAC archives removed from current source and release configuration.
- [x] Go tests, race detector, vet, build and lint pass in GitHub Actions.
- [x] Project state, handoff and sprint report updated.
- [ ] PR #8 merged after explicit user approval.

**Sprint 1 must not begin until PR #8 is merged and the user approves proceeding.**
