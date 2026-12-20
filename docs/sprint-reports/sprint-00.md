# Sprint 0 — Research, Licensing, Architecture and Repository Baseline

**Status:** In progress  
**Repository:** [amirali4602/ACDownloader](https://github.com/amirali4602/ACDownloader)  
**Work branch:** `docs/sprint-00-project-baseline`

## Completed during baseline inspection

- Verified the repository is a public fork of `keanucz/AdobeConnectDL`.
- Confirmed the upstream project uses Go 1.25.0 and Cobra.
- Inspected repository structure: CLI, downloader, MP4Box adapter, version package and GitHub Actions workflows.
- Confirmed the upstream MIT license and original copyright notice are present.
- Confirmed the existing implementation prioritizes direct MP4/VTT retrieval and uses the raw archive for supporting assets.
- Identified embedded MP4Box/GPAC licensing and provenance as a release-blocking audit item.
- Added initial project-state, requirements, architecture, roadmap, licensing, dependency, third-party notice, retry lifecycle and testing documents.

## Findings and risks

- Existing `go.mod` module path still points to `github.com/keanucz/AdobeConnectDL`. Migrate imports and module path deliberately with tests before publishing ACDownloader as an independent module.
- Existing downloader is a useful baseline but does not yet implement the full planned job model, safe resume/retry policy or media reconstruction pipeline.
- The current CLI uses a hard-coded worker count and has distinct sequential/concurrent batch paths; a unified job orchestration layer is a later engineering task.
- GitHub Issues are enabled. Six tracking issues #2–#7 exist and are currently open.
- No local Go tests have been executed through the GitHub connector. CI or a local checkout is required for executable verification.
- Embedded MP4Box binary version/build details and LGPL compliance materials require further audit.

## Dependency inventory progress — Issue #2

The current `go.mod` declares **31 modules: 4 direct and 27 indirect**. `DEPENDENCIES.md` now lists every declared requirement with its pinned version, role, repository-level license classification and a link to the corresponding upstream license text at the selected tag/source commit.

The source-level review identified permissive MIT, BSD-3-Clause and Apache-2.0 modules, plus the MPL-2.0 HashiCorp LRU module. The inventory also flags additional component/file-level notices in `klauspost/compress` and `golang-lru/v2`; these require a nested-notice review before distribution.

**Not complete:** `go list -m all` has not been run with Go 1.25, so the resolved module graph has not yet been reconciled against the 31 declared requirements and `go.sum`. Historical `/go.mod` checksum entries in `go.sum` are not treated as proof of active dependencies. Issue #2 remains open.

## CI / workflow evidence

The repository has `.github/workflows/test.yaml` and `lint.yaml` configured for pull requests. The test workflow was updated to include `workflow_dispatch` (commit `c55aafd41f880211346aacd1ae753227fa7989b3`). After the commit, GitHub returned zero workflow runs for the PR head for both `pull_request` and `push`, zero runs for the branch/repository, and no commit status checks. The connected integration's workflow endpoints returned 404 despite the Contents API reading the workflow files, and it exposes no dispatch action. It is not yet possible to determine whether Actions is disabled in repository settings or the connected app lacks Actions API permission. No CI pass is claimed.

## Tracking created after Issues were enabled

- [#2 — Go dependency license inventory](https://github.com/amirali4602/ACDownloader/issues/2) — source-level inventory added; resolved module graph and nested notices pending.
- [#3 — MP4Box/GPAC binary audit](https://github.com/amirali4602/ACDownloader/issues/3)
- [#4 — Baseline Go tests and CI evidence](https://github.com/amirali4602/ACDownloader/issues/4)
- [#5 — Go module path migration (Sprint 1)](https://github.com/amirali4602/ACDownloader/issues/5)
- [#6 — Downloader characterization tests (Sprint 1)](https://github.com/amirali4602/ACDownloader/issues/6)
- [#7 — Acquisition interfaces and safe transfer lifecycle (Sprint 1)](https://github.com/amirali4602/ACDownloader/issues/7)

Repository metadata confirms `has_issues: true`. The connected tools do not expose milestone creation, so no milestones have been created.

## Not yet completed

- Reconcile the dependency inventory with `go list -m all` using Go 1.25 and inspect nested/file-level notices.
- Per-platform MP4Box/GPAC and aria2 provenance and redistribution review.
- Local test execution and CI result review.
- README modernization to clearly separate verified current capabilities from planned features.
- Sprint 0 acceptance sign-off.

## Exit criteria

Sprint 0 is complete only after the remaining items are resolved or explicitly accepted with documented rationale. Sprint 1 must not be represented as started before that gate.


## Local execution environment check

- The available container reports `go version go1.23.2 linux/amd64`, below the repository's `go 1.25.0` requirement.
- A shallow clone of the working branch was attempted with Git; it failed because this runtime could not resolve `github.com` (`Could not resolve host: github.com`).
- Consequently, `go list -m all`, `go test ./...`, `go vet ./...` and `go build` were **not run**. No pass/fail result is inferred.
- The GitHub connector can inspect and edit repository files, but it does not provide a local Go toolchain. A Go 1.25-capable local checkout or successful GitHub Actions run is required to complete Issues #2 and #4.
