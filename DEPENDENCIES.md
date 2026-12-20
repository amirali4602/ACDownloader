# Dependencies and External Tools

This file is an inventory to maintain as the project changes. Verify license metadata against upstream license files before each release.

## Direct Go dependencies in the inherited baseline

| Module | Version | Purpose | License review |
|---|---:|---|---|
| github.com/bodgit/sevenzip | v1.6.1 | Read embedded 7z MP4Box archives | Verify upstream license |
| github.com/charmbracelet/log | v0.4.2 | Structured CLI logging | Verify upstream license |
| github.com/spf13/cobra | v1.10.2 | CLI command framework | Verify upstream license |
| golang.org/x/net | v0.55.0 | Networking helpers | Verify upstream license |

Indirect dependencies are recorded in `go.mod` and `go.sum`; generate a complete license inventory before release rather than treating this short table as exhaustive.

## External and bundled tools

| Tool | Current role | Distribution status |
|---|---|---|
| MP4Box / GPAC | Optional subtitle track embedding; upstream embeds compressed platform binaries | Inherited binaries present; exact version/build/source and compliance audit pending |
| FFmpeg | Planned inspection, remuxing and transcoding | Planned; initially prefer user-installed executable |
| FFprobe | Planned stream/container validation | Planned; initially prefer user-installed executable |

## Release gate

- [ ] Enumerate all direct and transitive Go modules and their licenses.
- [ ] Record exact external tool versions and checksums.
- [ ] Audit all embedded binaries and archive contents.
- [ ] Add required notices and source/relinking information.
- [ ] Confirm the release artifact contains the required notices.
- [ ] Re-run the audit when dependency versions or build flags change.
