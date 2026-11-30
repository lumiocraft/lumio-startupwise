# Changelog

## 0.2.0

- New: `boot` command and a measured-delay note in the list, from Diagnostics-Performance event 101 (real milliseconds Windows logged for slow start-up items).
- The tool is now called lumio-startupwise.

## 0.1.0 (internal, not released)

- Lists Run keys and Startup folders (user and machine) with a warning for missing programs, temp-folder programs and hidden PowerShell.
- `disable` and `enable` flip the same flag Task Manager uses. Nothing is deleted.
- Every disable saves a backup; the oldest saved state is kept. `restore <file>` puts it all back.
