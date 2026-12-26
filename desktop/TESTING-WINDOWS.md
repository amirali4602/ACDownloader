# Windows preview testing

This is a pre-release test build of the ACDownloader Wails desktop app. It is not an official stable release.

## Requirements

- Windows 10 or Windows 11, x64.
- Microsoft Edge WebView2 Runtime. It is normally installed on supported Windows systems; install the Evergreen Runtime from Microsoft's official WebView2 page if the app reports that it is missing.
- Extract the ZIP before launching the application.

## Launch

1. Extract `ACDownloader-Windows-x64.zip` to a normal writable folder.
2. Optionally verify the executable against `SHA256SUMS.txt` using PowerShell:
   ```powershell
   Get-FileHash .\ACDownloader.exe -Algorithm SHA256
   ```
3. Double-click `ACDownloader.exe`.
4. Confirm the application window opens, renders the ACDownloader download workspace and remains responsive.
5. If there are no saved jobs, confirm the empty state is displayed.
6. Close and reopen the app; confirm it starts without a crash.

## Acceptance checks

- [ ] The window starts and renders; no blank/black WebView.
- [ ] The Jobs screen displays its loading state and then either jobs or the empty state.
- [ ] Refresh works and does not crash.
- [ ] Selecting a job (if history contains jobs) displays its details.
- [ ] Acquisition and processing statuses are shown separately.
- [ ] No recording URL, signed query string, local filesystem path or raw diagnostic text is exposed.
- [ ] A successful acquisition is not presented as completed media processing.
- [ ] Closing and reopening the app works.

## Report a problem

When reporting a failure, include Windows version, whether WebView2 is installed, the exact visible error, and the step that failed. Do not include recording URLs, session tokens, signed query values, local recording paths or private diagnostics.

The desktop app can start and cancel acquisition jobs. It does not yet provide processing/reconstruction, retry scheduling or resume.


## Acquisition smoke test (Sprint 8)

Use only a recording you are authorized to access. If the recording requires a session, paste its session-bearing URL directly into the form; do not copy it into reports or screenshots.

1. Enter an authorized Adobe Connect recording URL in **Add a recording** and choose **Start download**.
2. Confirm a new job appears immediately and its acquisition/processing states are separate.
3. Confirm the acquisition state changes from pending to running, then to succeeded or failed.
4. If the video transfer reports a content length, confirm byte progress advances. If the server does not provide a total, confirm the UI shows indeterminate progress rather than 0%.
5. While a job is running, choose **Cancel download** and confirm the acquisition state becomes cancelled.
6. Submit the same recording URL twice while its first job is running; confirm the second active duplicate is rejected without creating another running job.
7. Confirm downloaded files are written under your user Downloads/ACDownloader directory.
8. Close and reopen the app; confirm job history remains available and session query values are not displayed.
9. Confirm a successful acquisition still shows processing as pending.

Do not interpret a successful download as proof that media reconstruction is complete. No FLV/F4V segment ordering, clock mapping, stream identity or synchronization is inferred.
