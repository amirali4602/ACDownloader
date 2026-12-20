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
- The repository's GitHub Issues feature was disabled at inspection time. Milestones and issues cannot be created until it is enabled in repository settings.
- No local Go tests were run through the GitHub connector. CI or a local checkout is required for executable verification.
- Embedded MP4Box binary version/build details and LGPL compliance materials require further audit.

## Tracking created after Issues were enabled

- [#2 — Go dependency license inventory](https://github.com/amirali4602/ACDownloader/issues/2)
- [#3 — MP4Box/GPAC binary audit](https://github.com/amirali4602/ACDownloader/issues/3)
- [#4 — Baseline Go tests and CI evidence](https://github.com/amirali4602/ACDownloader/issues/4)
- [#5 — Go module path migration (Sprint 1)](https://github.com/amirali4602/ACDownloader/issues/5)
- [#6 — Downloader characterization tests (Sprint 1)](https://github.com/amirali4602/ACDownloader/issues/6)
- [#7 — Acquisition interfaces and safe transfer lifecycle (Sprint 1)](https://github.com/amirali4602/ACDownloader/issues/7)

Repository metadata now confirms `has_issues: true`. The connected tools do not expose milestone creation, so no milestones have been created.

## Not yet completed

- Full direct/transitive dependency license inventory.
- Per-platform MP4Box binary provenance and redistribution review.
- GitHub Issues enablement, milestones and task issues.
- Module path migration decision and implementation.
- Local test execution and CI result review.
- Sprint 0 acceptance sign-off.

## Exit criteria

Sprint 0 is complete only after the remaining items are resolved or explicitly accepted with documented rationale. Sprint 1 must not be represented as started before that gate.
