# Lumio Startupwise

[![CI](https://github.com/lumiocraft/lumio-startupwise/actions/workflows/ci.yml/badge.svg)](https://github.com/lumiocraft/lumio-startupwise/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/lumiocraft/lumio-startupwise?color=555555)](https://github.com/lumiocraft/lumio-startupwise/releases/latest) [![License: MIT](https://img.shields.io/github/license/lumiocraft/lumio-startupwise?color=555555)](LICENSE) ![Platform](https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-555555)

**What slows my Windows start-up, by how many seconds, and how do I turn it off and still undo it?**

`lumio-startupwise` lists every program that starts when you sign in (Run keys and Startup folders, for you and for everyone), shows **the seconds Windows itself measured** for the slow ones, warns about the suspicious ones, and turns entries off and on with the same switch Task Manager uses. Nothing is deleted, every change has a backup, and `restore` puts everything back. One small console exe. No installer, no account, no network.

[**Download for Windows**](../../releases/latest) | [Use](#use) | [Build it yourself](#build-it-yourself)

## What it looks like

A simulated list (made-up programs, real code). `--demo` prints it without Windows:

![lumio-startupwise demo](assets/demo.png)

And the real list and self-test recorded by the Windows runner in this repo's CI:

![A real lumio-startupwise run on a Windows runner](assets/real-list.png)

The raw text is in [`assets/`](assets/) and the CI run that produced it is linked in the commit.

## The problem

Slow sign-ins come from programs that quietly add themselves to startup. The Task Manager Startup tab shows only part of the list, hides the command line, and says nothing when an entry points to a file that is gone or to a temp folder. Tools that cover the whole list are large installers, and several of them delete entries, which you cannot undo.

## What it does

| Command | What happens |
|---|---|
| `lumio-startupwise` | lists all entries with number, on/off, scope and command |
| `lumio-startupwise disable 4` | turns entry 4 off (a name part works too: `disable onedrive`) |
| `lumio-startupwise enable onedrive` | turns it back on |
| `lumio-startupwise restore lumio-startupwise-backup.json` | sets everything back as it was before your first disable |
| `lumio-startupwise boot` | the slow start-up items Windows logged, with measured seconds, and which of them are in your startup list |
| `--json` | machine-readable list |
| `--backup file` | where the backup goes |

Warnings: **program missing**, **runs from a temp or downloads folder**, **hidden or encoded PowerShell**, **script host** (`wscript`, `mshta`).

Safety: disabling only sets the on/off flag in `StartupApproved`, exactly like switching it in Task Manager. A backup is written first, and if the backup cannot be written nothing changes. A second disable keeps the oldest saved state, so `restore` always goes back to before you started. Changes take effect at the next sign-in. Machine-wide entries need an administrator terminal.

## Measured boot delay ("bootproof")

Task Manager shows a vague "Startup impact" and Autoruns shows no timing. Windows already records real numbers: the `Microsoft-Windows-Diagnostics-Performance/Operational` log holds **event 101** ("this application took longer than usual to start") with the total start time and the time it added, for every item it flagged on a slow boot. `lumio-startupwise` reads those events with `wevtutil` (read-only), groups them by program, and shows the average and worst delay and how many boots it was flagged in. The same number appears next to the entry in the normal list.

Limits you should know: Windows only logs items that were **slow**, so an item that is missing was not flagged, and a PC that never had a slow boot has an empty log. The numbers are what Windows measured on your PC, not a guess from a built-in list. The log needs no special rights on most PCs; if yours refuses, run an administrator terminal.

**Tested so far:** the parser is covered by unit tests on fixture XML built from the documented event fields. CI runs on a Windows Server image that has no such log (wevtutil error 15007), so the real-events path has **not** been run against a live log yet; the tool says so instead of failing.

## Install

1. Open the [latest release](../../releases/latest) and download `lumio-startupwise-0.2.0-windows-amd64.zip` (`arm64` for Windows on ARM).
2. Unzip it and open a terminal in that folder.
3. Run `lumio-startupwise.exe`.

> Windows SmartScreen may warn about a new, unsigned download. Choose **More info**, then **Run anyway**. You can also [build it yourself](#build-it-yourself) and read every line first.

Every release has a `SHA256SUMS.txt`. To check your download, run `Get-FileHash lumio-startupwise-0.2.0-windows-amd64.zip` in PowerShell and compare it with the matching line.

## Privacy

It reads the startup registry keys, the two Startup folders and the Diagnostics-Performance event log. It writes a backup file only when you run `disable`. Nothing leaves your PC.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/lumio-startupwise.git
cd lumio-startupwise
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o lumio-startupwise.exe ./cmd/lumio-startupwise
```

On Windows, `.\build.ps1` builds both architectures and a zip.

## How it works

- `internal/winstart` runs `reg query` and `reg add` for `Run` and `StartupApproved`, and reads the Startup folders.
- `internal/startup` parses that output, ranks and flags entries, and holds the list, disable, enable and restore flows behind a small interface. It has no Windows code, so the unit tests cover parsing, warnings, the backup rules and the failure paths on any OS.
- CI runs the real thing on Windows: it lists the runner's entries and flips a throw-away flag off and on again to prove the switch works.

## Known limits

- Windows 10 and 11 only. It covers Run keys and Startup folders, not scheduled tasks or services yet. Measured delays come from the event log and only exist for items Windows flagged as slow.
- It does not run on a physical PC in my tests, only on the GitHub Windows runner and in unit tests. Please open an issue with your Windows version and the output if something looks wrong.
- A program can add itself back, or start through a scheduled task, after you disable its Run entry.
- Not code-signed, so SmartScreen warns the first time.

## License

MIT, see [LICENSE](LICENSE).

---

Made by **Lumio**: small, useful and fun things for your desktop.
[Payhip](https://payhip.com/lumiodigitalshop) | [Redbubble](https://www.redbubble.com/people/LumioDesignsCo/shop) | [Ko-fi](https://ko-fi.com/lumiostudio)

---

Made by Lumiocraft - https://github.com/lumiocraft
