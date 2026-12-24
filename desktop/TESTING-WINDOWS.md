# Windows preview testing

This is a pre-release test build of the ACDownloader Wails desktop shell from the Sprint 7 pull request. It is not an official stable release.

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
4. Confirm the application window opens, renders the ACDownloader Jobs screen and remains responsive.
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

This build is a read-only history viewer. It does not start downloads, retries or media processing.
