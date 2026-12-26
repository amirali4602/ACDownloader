# ACDownloader Desktop

The desktop app is a Wails v3 + React/TypeScript client over shared Go application services. It provides persistent job history, desktop acquisition, and an evidence-driven processing workflow for validating and publishing existing canonical MP4 files.

## Requirements

- Go 1.26.0 or later (Wails v3.1.0 requirement).
- Node.js 22 and npm.
- Wails v3 native prerequisites for your operating system:
  - Windows 10/11: WebView2 runtime (normally present on supported Windows installations).
  - macOS: Xcode Command Line Tools.
  - Linux: GCC, GTK 4 and WebKitGTK 6 development packages.

The desktop module is intentionally separate from the CLI module. The CLI remains on its existing Go 1.25 toolchain; the desktop submodule pins Wails v3.1.0 and its Go 1.26 requirement.

## Develop and run

From this directory:

```sh
go mod download
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 generate bindings -ts -i
cd frontend
npm install
npm run dev
```

For a native window, build the frontend and run the Go application from this directory:

```sh
wails3 generate bindings -ts -i
cd frontend
npm install
npm run build
cd ..
go run .
```

The Vite development server is available at http://127.0.0.1:9245 for browser-only frontend work. Native window development and packaging require the platform prerequisites above.

## Safety and data boundary

The UI uses narrow history, acquisition and processing adapters over shared Go services. History DTOs omit recording URLs, query values, fragments, local asset/output paths and raw diagnostic strings. Processing reports expose only recording-relative asset paths, allowlisted FFprobe facts and safe diagnostics; absolute source and destination paths remain inside the Go adapter. Acquisition and processing are persisted and displayed as separate stages. A successful acquisition remains processing-pending until validated MP4 publication succeeds.

## Dependency and license review

- Wails v3.1.0 and `@wailsio/runtime` 3.1.0: MIT.
- React and React DOM 18.3.1: MIT.
- Vite 8.2.4 and `@vitejs/plugin-react` 6.0.0: MIT.
- TypeScript 5.9.3: Apache-2.0.
- Testing Library packages, Vitest and jsdom: MIT.

Versions are pinned in `go.mod` and `frontend/package.json`. Go transitive dependency license reporting is part of the desktop CI job. The frontend is intentionally kept small and does not add a component framework, icon pack, remote font or analytics SDK.


## Windows preview build

The desktop CI builds a Windows x64 executable and publishes a 30-day GitHub Actions artifact named `ACDownloader-Windows-x64` for pull-request testing. The artifact ZIP contains `ACDownloader.exe`, `SHA256SUMS.txt` and `TESTING-WINDOWS.md`. Download it from the successful **Desktop (Wails + React)** workflow run associated with the PR head. This is a preview artifact, not a versioned GitHub Release.

The Windows workflow verifies the ZIP by extracting it and comparing the executable SHA-256 with the packaged checksum. This proves packaging integrity and native compilation, not interactive GUI startup. Complete the manual checks in `TESTING-WINDOWS.md` before accepting the desktop shell.


## Desktop acquisition workflow (Sprint 8)

The desktop app now provides an **Add a recording** form. Submitting an authorized Adobe Connect recording URL creates a pending record in the same JSON job store used by the CLI, then starts acquisition through the shared `internal/app.DownloadService`. The UI does not implement a second downloader.

By default, desktop downloads are written under the current user's `Downloads/ACDownloader` directory, with a unique job-ID subdirectory per acquisition to avoid accidental collisions or overwrites between recordings. The raw URL is retained only in memory for the active request; persisted job URLs, `metadata.json` source URLs and UI DTOs omit userinfo, query values and fragments. Do not paste a session-bearing URL into screenshots or issue reports.

The Jobs screen refreshes active acquisition state, shows video-transfer byte progress when the downloader can report it, and offers cancellation while a job is running. The downloader does not currently expose a meaningful percentage for every acquisition phase, so the UI must show an indeterminate state when the total byte count is unavailable. Desktop concurrency is intentionally capped at two active recording jobs.

Cancellation is context-based and persisted by the shared acquisition lifecycle. On normal application shutdown, active jobs are cancelled and the service waits for their acquisition goroutines to finish. A forced process termination cannot guarantee a final persisted state; a job left running after an abnormal termination must be treated as interrupted and recovered in a future lifecycle task.

This is still an acquisition workflow, not the finished media pipeline. Successful acquisition leaves processing pending. Media processing, reconstruction, retry scheduling and resume are not added by Sprint 8. FLV/F4V segment ordering, clock mapping, stream identity and synchronization must never be guessed.


## Desktop processing workflow (Sprint 9 — in progress)

The selected completed job now has an **Inspect recording** workflow. It calls the existing shared `internal/app.InspectService` and displays discovered assets, allowlisted FFprobe media facts, parsed XML evidence counts, the evidence-based processing plan, and safe diagnostics. It does not modify the downloaded recording.

The processing plan is authoritative. Only a plan with status `validation_required`, strategy `validate_existing_mp4`, and exactly one selected input enables MP4 validation. The user must enter explicit expected video/audio/subtitle stream counts; the UI does not infer expectations from filenames or stream metadata. The shared validator re-inspects the current recording and plan before validating.

After validation succeeds, **Publish MP4** delegates to the shared `internal/app.PublishService`. It makes a byte-for-byte copy, independently validates source and staged output, verifies SHA-256 and size, and atomically publishes the result. The desktop adapter accepts a filename only and writes beneath `Downloads/ACDownloader/Published/<job-id>/`. An explicit overwrite option and confirmation protect existing published files. Source assets are retained.

Acquisition and processing remain separate persisted stages. Processing is marked running during publication and transitions to succeeded, failed or cancelled. Active publication can be cancelled; normal shutdown cancels and waits. An interrupted running state from a previous application lifetime is marked interrupted and can be retried.

FLV/F4V-only or ambiguous structures remain blocked with the planner's documented reasons. The desktop does not concatenate segments or infer ordering, clock mapping, stream identity or synchronization. No media transformation is currently enabled.
