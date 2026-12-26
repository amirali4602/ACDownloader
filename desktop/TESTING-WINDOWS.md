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

The desktop app supports acquisition plus inspection, validation and publication of an existing canonical MP4. It does not reconstruct FLV/F4V recordings, and retry scheduling or byte-range resume remain out of scope.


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


## Processing workflow smoke test (Sprint 9 — draft)

Use a recording you are authorized to access and which has completed acquisition in the Jobs list.

1. Select the completed job and choose **Inspect recording**.
2. Confirm the UI shows discovered assets, media container/stream facts, XML evidence count, processing plan and safe diagnostics. Confirm no absolute local path is shown.
3. For an FLV/F4V-only recording, confirm the plan remains reconstruction-blocked, shows reasons about unknown segment order/clock mapping/synchronization, and does not offer MP4 validation or publication.
4. For a fixture/recording with exactly one canonical MP4, confirm the plan enables validation for that one candidate only.
5. Enter explicit expected video/audio/subtitle stream counts from independent knowledge of the recording. Do not copy the counts automatically from the inspection display.
6. Choose **Validate selected MP4**. Confirm the result shows container, duration and stream counts; a failure must not change source assets or mark processing succeeded.
7. After validation succeeds, enter an output filename and choose **Publish MP4**. Confirm the processing stage transitions through running to succeeded and the published copy appears under Downloads/ACDownloader/Published/<job-id>/.
8. Verify the published file is byte-identical to the authorized MP4 using SHA-256 and size; confirm all downloaded source files remain unchanged.
9. If the destination already exists, confirm the default behavior preserves it. Enable overwrite only deliberately and accept the confirmation prompt.
10. During a long publication, choose **Cancel processing** and confirm the stage becomes cancelled and no partial final output is published.
11. Close/reopen the app and confirm acquisition and processing statuses remain separate and persisted.

This workflow validates/publishes an existing canonical MP4 only. It does not reconstruct FLV/F4V segments.
