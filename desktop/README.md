# ACDownloader Desktop

The desktop app is a Wails v3 + React/TypeScript client over shared Go application services. It provides persistent job history and desktop acquisition; media processing is a separate, not-yet-wired workflow.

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

The UI calls only the read-only `internal/app.JobHistoryService`. Its DTOs intentionally omit recording URLs, URL query values, fragments, local asset/output paths and raw diagnostic strings. Acquisition and processing are displayed as separate stages. A successful acquisition remains processing-pending until a future, independently scoped processing workflow changes that state.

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
