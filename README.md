# Offshoot

Offshoot is a desktop app (macOS, Windows, Linux) for wireless footage transfer and remote control of the DJI Osmo Action 5 Pro.

Unofficial, not affiliated with DJI.

It is built with the [MyGo](https://github.com/egoist/mygo) native UI framework, pinned at exactly `v1.0.0-beta.10`, on the [osmo-sync](https://github.com/Padomart/osmo-sync) core, pinned at `v0.4.0`. osmo-sync is the open-source library and CLI/TUI that talks to the camera over Bluetooth LE and the camera's Wi-Fi.

MyGo is a pre-1.0 framework, so the version is pinned on purpose: a beta upgrade can change the API and is done deliberately, not by a routine `go get -u`.

## Status

Milestone G1 is done: built and tested against the simulated camera (`osmotest`, from the core) and checked on an Osmo Action 5 Pro with macOS, except the first-pairing approval flow. Milestone G2 (installable builds for macOS, Windows and Linux) is in progress; Windows and Linux are not tested on hardware yet. Milestone G3 (live view with camera control, macOS) is done and checked on an Osmo Action 5 Pro with macOS. Version 0.1.0 is the first release. The manual test lists are in [docs/TESTING.md](docs/TESTING.md). See also [Known gaps](#known-gaps).

## Install

Downloads come from the repository's GitHub releases. The repository is private, so only people with access to it can see them.

- macOS: the `.dmg` or the `.zip` (universal, Apple silicon and Intel).
- Windows: the installer (`-setup.exe`) or the portable `.zip`, for x64 (amd64) or arm64.
- Linux: the `.tar.gz` (unpack it and run `install.sh`), the `.deb` or the `.rpm`, for amd64 or arm64.

Requirements:

- macOS 13 or later.
- Windows 10 or 11 with a Bluetooth LE adapter.
- Linux with GTK 4.14 or later (Ubuntu 24.04 or later, Fedora 40 or later), BlueZ and NetworkManager.

### Opening an unsigned build

The builds are not signed or notarized yet, so the system warns about them.

- macOS: open the app once. It is blocked. Go to System Settings → Privacy & Security, scroll to the message about Offshoot, click Open Anyway and confirm. From a terminal you can instead run `xattr -dr com.apple.quarantine /Applications/Offshoot.app`.
- Windows: SmartScreen shows "Windows protected your PC". Click More info, then Run anyway.

### Permissions

- macOS: on first use, macOS asks to let Offshoot use Bluetooth. Allow it. If you dismissed the question, turn it on in System Settings → Privacy & Security → Bluetooth. Location is not needed.
- macOS: the first time Offshoot reaches the camera over its Wi-Fi (listing files or a sync), macOS asks to let it find devices on your local network. Allow it, or nothing can be listed or downloaded ("no handshake on udp/9004"). If you dismissed the question, turn Offshoot on in System Settings → Privacy & Security → Local Network, then quit and reopen Offshoot.
- Linux: the core uses BlueZ over D-Bus and `nmcli`. The logged-in desktop user normally has access to both.

## Features

The look follows the design in [docs/design](docs/design/) (DESIGN.md and the HTML mockups): a sidebar with Sync, Files, Camera and Settings, and the camera's card (battery, free space, link) at its foot.

- **Sync**: one large Sync now, where files go (a friendly path with Show in Finder), and while syncing the files done of the total, the bytes, speed, time left and the current file. The end says either "Wi-Fi restored" or the error with a hint on what to do.
- **Files**: the camera's files as cards (kind, duration, size, date, Downloaded ✓), search, All / Videos / Photos, the storage when the camera has both, and a selection bar with Download. The camera's Wi-Fi is held while the view is open and released when you leave it.
- **Camera**: control over Bluetooth: the shutter (Record, the REC timer from the camera, Take photo), six modes, battery, space left, mode and video format.
- **Live view** (macOS): Start live view shows the camera's 720p preview in the Camera tab, with REC, the mode and Stop; record, photo and mode work meanwhile. It starts only from that button, stops when you leave the tab or the window, after the idle time from Settings (2 minutes by default) and after 30 minutes at most, and always restores your Wi-Fi. A sync or the file list asks before ending it. Windows and Linux have no decoder yet: the button says so.
- **Recording rules**: the shutter says Starting… until the camera confirms; modes, Sync and downloads are disabled while it records; a red dot by Camera in the sidebar, a red tray icon and the time in the tray show it anywhere.
- **Pairing sheet**: when the camera asks you to accept this computer, a sheet shows the code and a countdown, with Cancel; if the camera declines or does not answer, the sheet says so with Try again.
- **Amber notice** whenever this computer is on the camera's Wi-Fi.
- **Disabled controls say why**, and unknown values show "—".
- **Tray / menu bar**: on macOS and Windows a panel in the app's style (status, the recording's time, a sync's progress, Sync now, Open Offshoot, Quit); on Linux a native menu with the same lines. On macOS there is a menu-bar-only mode (no Dock icon).
- **Settings**: camera choice, destination folder, menu-bar-only mode, start at login, live view's idle time, and About.
- **Light and dark** follow the system.
- **"In use by another osmo-sync"** is shown as a notice when the osmo-sync CLI or TUI holds the camera.

## Important: Wi-Fi

While syncing, browsing files or watching live view, this computer joins the camera's Wi-Fi and has no internet until your network is restored. Offshoot restores it when the operation ends, on cancel, and on quit. If restoring fails, the app says so and you pick your network by hand.

## Sharing with the osmo-sync command

Offshoot uses the same pairing and history as the `osmo-sync` command:

- Pairing, sync history and the destination folder live in osmo-sync's `config.json` (in the `osmo-sync` folder of the user config directory). They are shared: the CLI downloads to the same folder, and a sync in one continues from where the other stopped.
- Offshoot's own settings (camera choice, menu-bar-only, live view's idle time) are in `settings.json` in the app's data directory.
- Only one osmo-sync process (the app, the CLI or the TUI) can use the camera at a time. The others are told the camera is in use.

## Build and run

Requirements:

- Go 1.27.3 or later.
- macOS: cgo enabled (Xcode Command Line Tools), for the core's Bluetooth backend.
- Linux and Windows: build with `CGO_ENABLED=0`.

Run with the simulated camera (no Bluetooth, your Wi-Fi is untouched, files go to a temporary folder that is deleted at exit; its live view shows a synthetic moving gradient, decoded like the camera's stream):

```sh
go run . --demo
```

Demo flags:

| Flag | Effect |
| ---- | ------ |
| `-demo-scale` | Multiply the camera's delays by this number (1 is real time). |
| `-demo-approval 15s` | The camera waits this long for you to accept this computer as a remote. |
| `-demo-deny` | The camera declines the remote connection. |
| `-demo-busy 20s` | Another osmo-sync holds the camera for this long. |

Tests:

```sh
go test ./...
```

Packaging uses the MyGo CLI, which is a pinned Go tool of this module. `mygo build` defaults to `CGO_ENABLED=0`, so on macOS the variable must be set. The output goes to `build/<os>-<arch>/`:

```sh
# macOS: universal app and dmg
CGO_ENABLED=1 go tool mygo build -platform darwin/universal

# Windows and Linux: exe and installer, tar.gz, deb and rpm
CGO_ENABLED=0 go tool mygo build -platform windows/amd64,windows/arm64
CGO_ENABLED=0 go tool mygo build -platform linux/amd64,linux/arm64
```

Pushing a tag that starts with `v` runs the release workflow (`.github/workflows/release.yml`). It tests, builds for all three systems and creates a draft GitHub release with the files and a `checksums.txt` (SHA-256); it is published by hand once its files are checked.

The macOS app is one universal build (Apple silicon and Intel) made on GitHub's Intel macOS runner, because the Apple-silicon runners are often unavailable. To try the Apple-silicon runner without a release: `gh workflow run release.yml -f macos=arm64` (the files are the run's artifacts). GitHub shows the `~` of a pre-release deb or rpm name as `.` (`offshoot_0.1.0.rc.2_amd64.deb`); the package's own version is `0.1.0~rc.2`, so it upgrades to 0.1.0.

### Developing against a local core

To work against a checkout of the core, create a `go.work` next to `go.mod`:

```
go 1.27.3

use .
use ../dji
```

(or `go work init . ../dji`). `go.work` is in `.gitignore` and is never committed.

## Screenshots

More in [docs/screenshots](docs/screenshots/).

![Sync in progress](docs/screenshots/sync-progress-light.png)

![Camera while recording](docs/screenshots/camera-recording-dark.png)

## Translations

UI strings are in `locales/en.json` (MyGo catalogs, ICU MessageFormat). A translation is another `locales/<lang>.json` with the same keys. After changing a catalog, regenerate the Go code:

```sh
go tool mygo generate
```

## Known gaps

What the core is missing for Offshoot is listed in [CORE_GAPS.md](CORE_GAPS.md).

## Credits and licenses

Offshoot is MIT licensed, see [LICENSE](LICENSE).

Offshoot is built on [osmo-sync](https://github.com/Padomart/osmo-sync), which does the real work of talking to the camera: Bluetooth LE, the camera's Wi-Fi, pairing, downloads and camera control. The licenses of osmo-sync and the libraries it uses are in its [THIRD_PARTY_LICENSES](https://github.com/Padomart/osmo-sync/blob/v0.4.0/THIRD_PARTY_LICENSES) file.

The UI is built with [MyGo](https://github.com/egoist/mygo) (MIT).

DJI and Osmo are trademarks of SZ DJI Technology Co., Ltd. Offshoot is not affiliated with or endorsed by DJI.
