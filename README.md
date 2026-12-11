# RunDeck

English | [简体中文](README-zh.md)

A **launcher for web apps that lives in the Windows tray**. Pure Go with [MyGo](https://mygo.egoist.dev)'s native UI (drawn on the GPU with Direct3D — no WebView, no frontend build, no cgo), one executable.

The problem it solves: a machine full of Python / Go / Node / whatever-else web apps, each started by double-clicking a `.bat` that flashes a black console window. Starting and stopping is scattered, status is invisible, and a crash goes unnoticed.

![RunDeck](docs/images/UI-en.webp)

Project home: <https://github.com/tabortao/RunDeck> · Changelog: [docs/ChangeLog.md](docs/ChangeLog.md)

## Features

- **Start and stop without windows** — children run with `CREATE_NO_WINDOW`, and `.bat` / `.cmd` / `.ps1` files get their interpreter wrapped, so nothing flashes on screen.
- **The whole process tree** — every app gets its own Windows job object (`KILL_ON_JOB_CLOSE`): stopping it takes its children and grandchildren down too, and RunDeck crashing leaves no orphans.
- **A title bar of its own** — no system frame; the title bar and its minimize / maximize / close buttons are native UI. The buttons follow Windows 11: 46px wide, the full height of the bar, 10–11px vector glyphs, close hovering to `#C42B1C` with a white cross. Dragging, double-click maximize, the shadow, rounded corners and resizing edges all still work.
- **Tray resident** — the close button hides the window; **a left click on the tray icon brings it back**, a right click opens the menu (start all / stop all / one app). One instance: launching again focuses the window already open.
- **Start at login** — a per-user Run entry, straight into the tray, and it starts the apps flagged to come up with it.
- **Status and logs** — the table shows state, PID, uptime, autostart and restart policy; the log pane appends lines live and follows the tail. ANSI colors are stripped, `\r` progress lines rewrite themselves, and **GBK (cp936) output is decoded to UTF-8 line by line**, so Chinese logs read correctly. A log left in the old encoding is rotated to `.log.1` on the next write.
- **A URL per app** — fill one in and open the project's page in the default browser from the table with one click.
- **Crash restart** — never / on failure / always, with a delay and a cap.
- **Config backups** — Settings writes a copy of `config.json` wherever you like, and restores one: running apps stop first, then the backup replaces the list.
- **Chinese and English** — the globe at the top right switches the whole interface; the choice is saved, and Settings offers it too.
- **Themes** — light, dark, or follow the system; settings rows read "title + hint + control"; chosen rows use a soft tint so text stays readable in both themes.
- **An About page** — icon, version, one line, and the project link, without config paths or other implementation details.

## Build

```powershell
.\build.ps1              # dist\RunDeck.exe (no console, icon and version stamped)
.\build.ps1 -Installer   # also dist\RunDeck-<version>-x64.msi (per-user, no admin)
.\build.ps1 -Console     # debug build that keeps a console for panics
.\build.ps1 -TestApps    # also build the demo app into dev\bin\
.\build.ps1 -All         # all of it
```

Output goes to `dist\` only; `installer\obj\` holds WiX intermediates, both git-ignored.

Requirements:

- Go 1.27+ (`build.ps1` sets `GOTOOLCHAIN=go1.27.4`, so an incomplete local install still fetches the official toolchain)
- [WiX Toolset 3.14](https://wixtoolset.org/) (looked up in `D:\Code-E\WixTools314`; only for the MSI, and `light` runs with `-sval` to skip the ICE checks that need a working Windows Installer service)
- `go-winres` (`go install github.com/tc-hib/go-winres@latest`, writes the `.syso` that carries the exe icon and version; `build.ps1` regenerates it when missing)

During development: `go run ./src`; tests: `dev\test.ps1`.

## Adding an app

Click "+ New app":

| Field | Meaning |
| --- | --- |
| Name | What the list shows |
| Executable | An exe path, or a `.bat` / `.cmd` / `.ps1` that RunDeck runs through cmd or PowerShell without a window |
| Arguments | e.g. `-m backend.app.cli serve` or `--port 8080`; quotes are honored |
| Working directory | Empty inherits RunDeck's own |
| URL | Opened from the table with one click once the app runs, e.g. `http://127.0.0.1:8000`; `http://` may be omitted |
| Environment | One `KEY=VALUE` per line, appended after the system environment |
| Start with RunDeck | Also start at login, or whenever RunDeck starts |
| Restart policy | Never / on failure / always, with a delay and a cap |

Example (GreenDesk on this machine):

```
Executable   D:\Code\Python\GreenDesk\.venv\Scripts\python.exe
Arguments    -m backend.app.cli serve
Directory    D:\Code\Python\GreenDesk
URL          http://127.0.0.1:8000
```

Using the virtualenv's `python.exe` is cleaner than `start.bat`: no cmd layer, and no `pause` waiting for a key.

## Data and logs

- Config: `%APPDATA%\RunDeck\config.json` (`RUNDECK_HOME` moves it, for a portable copy)
- Logs: `%APPDATA%\RunDeck\logs\<name>-<id>.log`, rotated to `.log.1` past 4 MB
- Each app keeps its last N lines in memory (2000 by default, adjustable in Settings)

## Layout

```
src/                 the program (package main)
  main.go            entry: single instance, window, tray, login item, quit
  config.go          config types, JSON, argument splitting, URL normalization
  manager.go         app lifecycle: start, stop, restart, snapshots, persistence
  proc_windows.go    hidden process start, job objects, process tree cleanup
  logbuf.go          ring of log lines, ANSI stripping, progress lines, GBK, files
  i18n.go            Chinese and English strings, language switching
  theme.go           light and dark themes
  styles.go          shared styles: title bar, caption buttons, language button
  view.go            the window: title bar, toolbar, table, log pane
  dialogs.go         form, settings, about, delete confirmation
  tray.go            tray menu
internal/icon/       the mark: tray template, exe icon, ICO packing
assets/              rundeck.ico, icon.png (made by dev/icongen)
installer/           RunDeck.wxs, build-msi.ps1 (WiX MSI)
dev/                 demo app, icon generator, memory baseline, crop and test scripts
dist/                output (exe / msi, ignored)
```

## Performance

Measured on this machine (Windows 11, 1180×820 window):

| Metric | Value |
| --- | --- |
| Idle CPU | 0.2%–0.4% (12s average) |
| Working set | ~80 MB; an empty MyGo window is 76 MB, so RunDeck adds ~5 MB |
| Window appears in | ~0.18 s |
| Size | 14 MB exe (`-s -w`), 6 MB MSI |

How: the state poll runs on the window's own clock (`Context.After`) instead of writing signals from another goroutine; the app list is compared by identity so an unchanged snapshot wakes nothing; logs are copied only when their version moves, and a hidden window polls once a second and stops reading logs; the tray menu is rebuilt only when the state really changed.

## Tests

```powershell
dev\test.ps1            # or: go test ./src
```

Covered: log buffer (lines, ANSI, progress, capacity, sequence numbers, GBK), process start/stop with tree cleanup, crash restart and its cap, config persistence and ordering, rendering (offscreen snapshots in light, dark and English), language switching.

## Notes

- Stopping **ends the process tree** (a console-less process never sees Ctrl+C); a service that needs a graceful shutdown should handle it itself.
- The MSI installs per user under `%LOCALAPPDATA%\Programs\RunDeck` without admin; start at login is the app's own setting, and the installer writes no startup entry.
- Quit RunDeck from the tray before uninstalling or upgrading, or Windows will want a restart to replace the file.
