# Changelog

## 0.3.0

Renamed from lumio-startupwise to startupwise everywhere: repository, Go module path, `cmd/startupwise`, the binary `startupwise.exe`, the ZIP names `startupwise-<version>-windows-<arch>.zip`, and every command in the README. No behaviour change.

- README: the two missing `assets/` pictures are gone. The demo picture is regenerated from a real `--demo` run, and the real-Windows evidence now points at the CI artifact instead of a picture that did not exist.

## 0.2.0

- New: `boot` command and a measured-delay note in the list, from Diagnostics-Performance event 101 (real milliseconds Windows logged for slow start-up items).
- The tool is now called startupwise.

## 0.1.0 (internal, not released)

- Lists Run keys and Startup folders (user and machine) with a warning for missing programs, temp-folder programs and hidden PowerShell.
- `disable` and `enable` flip the same flag Task Manager uses. Nothing is deleted.
- Every disable saves a backup; the oldest saved state is kept. `restore <file>` puts it all back.
