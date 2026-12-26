# Sprint 9 — Desktop processing workflow

**Status:** In progress — Issue #40 / draft PR #41.

## Objective

Expose the existing evidence-driven recording inspection, plan-gated validation and byte-preserving MP4 publication workflow in the Wails desktop application. Keep acquisition and processing states separate and preserve all downloaded source assets.

## Implementation delivered in the current draft

### Shared-service integration
- Added `desktop/processing.Service` as a thin adapter over `internal/app.InspectService`, `ValidateService` and `PublishService`.
- Loads the persisted job internally and only enables operations after acquisition succeeded and the job has an asset directory.
- Keeps absolute recording and output paths out of frontend DTOs. The frontend supplies a job ID, candidate-relative path, explicit media expectations and a filename; output directory resolution remains inside Go.

### Desktop workflow
- Read-only inspection shows asset inventory, media container/stream facts, XML evidence count, evidence-based processing plan and safe diagnostics.
- Validation is available only for one candidate authorized by the current plan and requires explicit MP4 container/stream-count expectations.
- Publication re-runs the shared plan and source/output validation, then writes a byte-preserving copy beneath `Downloads/ACDownloader/Published/<job-id>/`.
- Existing outputs are preserved unless the user explicitly enables overwrite and confirms.
- Processing state is persisted independently from acquisition. Publication supports cancellation and shutdown cleanup; stale running state is recovered as interrupted before retry.

### Tests and CI
- Added desktop processing adapter tests for acquisition preconditions, separate processing lifecycle, publication failure, cancellation, safe output names and interrupted-attempt recovery.
- Added frontend behavior tests for blocked FLV/F4V reconstruction and explicit stream expectations before validation/publication.
- Desktop CI now runs processing package race tests and vet, alongside frontend tests/build, Wails bindings generation, Windows native build and preview packaging.

## Safety boundaries

- No arbitrary FLV/F4V concatenation or reconstruction.
- No inferred segment ordering, stream identity, clock mapping or audio/video synchronization.
- Shared planner is the only authority for candidate eligibility.
- Inspection and validation are read-only; publication preserves source bytes.
- No local absolute paths, raw stderr, secrets or recording URLs are exposed to the UI.
- Root CLI Go version remains unchanged; desktop remains a separate module.

## Acceptance still required

- [ ] Refresh and pass Desktop, Go quality-gates and lint on the exact final PR head.
- [ ] Review generated Wails bindings and all changed files.
- [ ] Verify Windows x64 preview ZIP and SHA-256 from the exact successful Desktop run.
- [ ] Manual Windows test: inspect completed recording; verify segmented FLV/F4V stays blocked; validate and publish supported single-MP4; verify source preservation, overwrite protection, cancellation and persisted stage separation.
- [ ] Obtain explicit project-owner approval before merging PR #41.

## Next steps

1. Fix any exact-head CI failures and rerun all workflows on the new head.
2. Review UI/adapter lifecycle and safety details.
3. Deliver the Windows preview for owner testing.
4. Do not merge until owner acceptance and explicit approval.

## Final Sprint 9 implementation validation — 2026-12-26

- Validated implementation commit: `0a898482dcb6480e111bd46762a995f2b8daef47`.
- Exact-commit workflows all passed: Desktop (Wails + React) run [52000932675](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675), Go quality gates [52000932658](https://github.com/amirali4602/ACDownloader/actions/runs/52000932658), and lint [52000932636](https://github.com/amirali4602/ACDownloader/actions/runs/52000932636).
- Desktop run passed Wails binding generation, 10 frontend behavior tests, TypeScript build, Go formatting, race tests for history/acquisition/processing, vet, dependency license audit, Windows x64 native build, packaged ZIP checksum verification and artifact upload.
- Windows preview artifact: `ACDownloader-Windows-x64`, artifact ID `17932707044`, 5,103,789 bytes, archive SHA-256 `992ec62e31d1c7759fddee71ef0d81a2b486a8cc5c2eeb8339276c9e1aa1ae8c`, expires 2027-01-25. Download from [successful Actions run](https://github.com/amirali4602/ACDownloader/actions/runs/52000932675).
- The desktop processing adapter now returns a deliberately narrow `InspectionView`: asset manifest, XML evidence count, allowlisted media facts, evidence plan and safe diagnostics. Raw XML evidence and correlation payloads remain inside Go and are not serialized to the frontend.
- PR #41 remains draft and unmerged. Issue #40 remains open until the project owner completes the manual Windows smoke test and explicitly approves merge.
- Manual Windows acceptance remains outstanding: inspect a completed download, verify unsupported FLV/F4V remains blocked, validate and publish a supported single-MP4 case with explicit stream expectations, verify source preservation, overwrite protection, cancellation and persisted stage separation.
