# Sprint 3 — Evidence correlation

**Status:** Complete. [Issue #16](https://github.com/amirali4602/ACDownloader/issues/16) and [PR #16](https://github.com/amirali4602/ACDownloader/pull/16) are merged/closed.

## Objective

Investigate timestamp semantics in the existing Adobe Connect XML fixtures and local FFprobe inspection report, then implement a deterministic, versioned evidence-correlation report that only relates facts whose units and clock relationships are explicitly supported. Preserve unresolved observations and provenance. Do not reconstruct or modify media.

## Baseline

- Sprint 2 Issues #12, #14 and #15 are complete and merged.
- Latest main baseline: PR #16 merge commit `c3de48019be40bbfb81da298ce31911228308628`.
- Completed branch: `feat/sprint-03-evidence-correlation`.
- Issue #16: https://github.com/amirali4602/ACDownloader/issues/16.

## Fixture investigation (initial findings)

Inspected all six anonymized XML files used by `internal/recording/xml_evidence_test.go`:

| Fixture | Observed time-bearing fields | Raw sample values |
|---|---|---|
| `lecture1/indexstream.xml` | `Message@time`; `playEvent/Number` | `0`, `100`; `0.0` |
| `lecture1/transcriptstream.xml` | `Message@time`; chat `Object/time` | `0`, `5000`, `10000`, `15000`, `20000`; child values `10000`, `15000`, `20000` |
| `lecture1/fttitle2.xml` | `Message@time` | `0` |
| `lecture1/ftfileshare10.xml` | `Message@time` | `120000`, `240000` |
| `lecture2/fttitle0.xml` | `Message@time` | `0` |
| `lecture5/transcriptstream.xml` | `Message@time` | `0`, `5000`, `10000` |

### What is established

- The parser preserves XML `Message@time` and transcript/chat payload time as raw strings and labels their units `unspecified`.
- The XML examples include integer-looking values and one `playEvent/Number` value `0.0`; lexical appearance alone does not establish milliseconds, seconds, an epoch, or a shared clock.
- The parser preserves source path and source-order record ordinal, which are provenance, not proof of temporal ordering across files.
- FFprobe reports container/stream `start_time_seconds` and `duration_seconds` as source strings, plus rational `time_base`, `average_frame_rate` and `nominal_frame_rate`. These describe media inspection output; the current XML fixtures do not establish how XML clocks map to media clocks.
- The checked-in anonymized XML set contains no corresponding media stream sample that can establish a clock offset or timestamp mapping.

### What remains unknown

- Unit and epoch/zero-point for XML `Message@time`.
- Whether transcript child `Object/time` shares the enclosing message clock or a different clock.
- Whether `playEvent/Number` is a timestamp, duration, marker or another value.
- Whether title and file-share pod message times use the same origin and unit as transcript/indexstream messages.
- Offset/drift relationship between XML clocks and FFprobe media timestamps.
- Whether any of these assumptions generalize to other Adobe Connect versions or recording types.

**Conclusion:** No cross-file or XML-to-media time conversion/correlation is justified by the current checked-in fixtures alone. Do not normalize these values to milliseconds or compare them to FFprobe seconds. The first implementation may inventory evidence and emit explicit unresolved statuses; any stronger relationship needs authoritative format evidence or additional authorized, paired XML/media samples.

## Issue #16 implementation plan

- [x] Document exact source fields, raw formats, and known/unknown semantics.
- [x] Define typed, versioned correlation models with provenance.
- [x] Preserve unresolved observations and explicit reasons; do not infer unsupported relationships.
- [x] Deterministic output and regression tests over all six checked-in fixtures.
- [x] Add synthetic cases for missing media start-time candidates, unsupported schemas and invalid provenance.
- [x] Update architecture, testing, supported-recordings, project state and handoff.
- [x] Run Go quality gates and lint on the final PR head.

## Scope boundaries

No timeline reconstruction or synchronization decisions, FLV parsing/concatenation, demux/remux/transcode, FFmpeg invocation, archive extraction, downloading, remote URL access, CLI/UI, persistence or job orchestration.

## Validation log

Implemented `BuildEvidenceCorrelation` and table-driven tests covering all six checked-in XML fixtures, raw values/provenance, unknown XML clocks, unclassified `playEvent/Number`, deterministic JSON/order, absent media start times, schema mismatches and invalid/duplicate provenance. The synthetic multi-stream case deliberately retains unresolved relationships. PR head validated by final CI run `6d888d0c8ccbf57b02b2a4d9daecbc6abdd830b5`: [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50757006369) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50757006380). The Go workflow passed module download/tidy, dependency/license reporting, `go test -race`, Windows cross-compilation, `go vet`, build, and the Windows downloader runtime job. `internal/recording` coverage is 90.5%. All Issue #16 acceptance tasks are complete on the validated source revision. The CI run covered the branch's documentation state as well; only subsequent documentation synchronization commits remain. PR #16 merged on 2026-12-21 as `c3de48019be40bbfb81da298ce31911228308628`. Post-merge [Go quality gates passed](https://github.com/amirali4602/ACDownloader/actions/runs/50759040706) and [Lint passed](https://github.com/amirali4602/ACDownloader/actions/runs/50759040541); the Windows downloader runtime job passed.


## Completion

Sprint 3 is complete. PR #16 merged into `main` on 2026-12-21 as `c3de48019be40bbfb81da298ce31911228308628`. Post-merge Go quality gates and lint both passed; the Windows downloader runtime job passed. No media reconstruction or modification was introduced.

Next: Sprint 4 Issue #17 — [Build evidence-driven media processing planner](https://github.com/amirali4602/ACDownloader/issues/17). The planner must select only safe, evidence-supported actions and keep FLV/F4V reconstruction blocked until authoritative ordering/timing/synchronization evidence exists.
