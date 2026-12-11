# Manual tests

What the automated tests can't cover: real hardware, installers, and each
system's tray, login items and permissions. Each list takes about 20 minutes.
Report a failure with the step, what you saw, and the app's version (Settings → About).

## Testing the approval code with a fresh identity

The camera asks to approve a computer (code and countdown) only the first
time it sees its remote identity. That identity lives in osmo-sync's
`config.json`, shared with the CLI. To test approval without touching your
real pairing, point the app at an empty config directory:

```sh
# macOS (the bundle's executable, so it runs as the app)
OSMO_SYNC_CONFIG_DIR="$(mktemp -d)" /Applications/Offshoot.app/Contents/MacOS/Offshoot
```

```powershell
# Windows (PowerShell)
$env:OSMO_SYNC_CONFIG_DIR = New-Item -ItemType Directory -Path "$env:TEMP\offshoot-fresh-$(Get-Random)"
& "$env:LOCALAPPDATA\Programs\Offshoot\Offshoot.exe"
```

Quit any running Offshoot first, because a second launch only opens the first
one's window. Then:

1. Open the Camera tab. Offshoot pairs as a new remote, and the pairing sheet
   appears: "Confirm on your camera", a code and a countdown bar. Check that
   the camera shows the same code.
2. Accept on the camera: the sheet closes by itself and control becomes live
   ("Bluetooth · ready").
3. Run it again with a new empty directory, and this time reject on the camera:
   the sheet says "The camera declined", with Close and Try again.
4. Run it once more and let the countdown run out: the sheet says "The camera
   didn't answer", with Try again. (Which error the core gives here was never
   seen on hardware; if the Camera view shows an error instead of the sheet,
   note its text.)
5. Once more, and press Cancel on the sheet while the camera asks: the sheet
   closes, nothing connects, and Connect is offered again.

Nothing needs restoring: your real `config.json` was never used. Quit, and run
Offshoot normally. The camera now remembers up to three extra remotes. How many
it keeps is unknown (osmo-sync README, "Known risks"). If it forgets this
computer, the next connection asks for approval again, and osmo-sync handles
that by itself.

The other way is to move your config aside. This also hides your sync history
and destination for the duration:

```sh
# macOS; on Linux the directory is ~/.config/osmo-sync, on Windows %AppData%\osmo-sync
mv ~/Library/Application\ Support/osmo-sync/config.json ~/osmo-sync-config.backup.json
# … test …
mv ~/osmo-sync-config.backup.json ~/Library/Application\ Support/osmo-sync/config.json
```

## macOS bundle

1. Open the dmg, drag Offshoot to Applications, and open it. It is blocked
   because it isn't notarized. Go to System Settings → Privacy & Security →
   Open Anyway.
2. On first use of the camera, macOS asks for Bluetooth. Allow it. Offshoot
   appears in Privacy & Security → Bluetooth.
   On the first list or sync, macOS asks to let Offshoot find devices on the
   local network (the question names the camera's Wi-Fi use). Allow it:
   Offshoot appears in Privacy & Security → Local Network. Then turn it off
   there and list again: Files says the camera couldn't be reached and
   points to that setting. Turn it back on, quit and reopen Offshoot, and
   list: it works.
3. The Dock, the menu bar and Finder show the seedling-lens icon.
4. Settings → Start at login, on. Log out and back in: Offshoot is in the menu
   bar, with no window. System Settings → General → Login Items lists it. Turn
   it off and log in again: it doesn't start.
5. Settings → Menu bar only, on: the Dock icon goes. Quit and reopen: still
   no Dock icon. Turn it off: the Dock icon comes back.
6. Close the window. The app stays in the menu bar. Activity Monitor's
   "Memory" for Offshoot (the process's physical footprint) should settle at
   about 45–50 MB within seconds; with the window open and idle it is about
   45–60 MB. Measured on 0.1.0 (Apple silicon, macOS 26, demo camera, idle on
   the Sync tab) with `footprint <pid>` every 5 s: 44–62 MB open (it varies
   between runs), 45–48 MB after the window closed. Before the redesign the
   same measurement gave 43–45 MB open and 41–42 MB closed. Report anything
   well above 60 MB that stays there.
   Tray → Open Offshoot: it reopens where it was, on the same tab, showing the
   current state.
7. Launch Offshoot again from Applications while it runs: the window of the
   running one comes up, and no second icon appears in the menu bar.
8. A rebuilt app (a new version) may ask for Bluetooth again. Ad-hoc
   signatures change with every build.

## Windows 11

After the core's Windows Wi-Fi fix (osmo-sync v0.3.1), with that version
pinned:

1. Run `Offshoot-<ver>-windows-<arch>-setup.exe`. SmartScreen shows "Windows
   protected your PC": More info → Run anyway. It installs without admin into
   `%LOCALAPPDATA%\Programs\Offshoot`, with a Start menu shortcut.
2. The window, taskbar and Start menu show the icon. The tray icon is visible
   on a dark taskbar, and on a light one (Settings → Personalization →
   Colors).
3. If Wi-Fi details are blocked (24H2 and later), the error says so with its
   hint. Settings → Privacy & security → Location → Location services and "Let
   desktop apps access your location" on, then try again.
4. Camera tab: control goes live (Bluetooth LE), and shutter and modes work.
5. Sync now: Windows joins the camera's Wi-Fi, files arrive, and your Wi-Fi
   comes back. Also cancel mid-sync, and quit mid-sync from the tray.
6. Files: list, download a few. Leaving the tab restores Wi-Fi.
7. Close the window: Offshoot stays in the tray (the ^ overflow if hidden).
   Tray → Open Offshoot brings it back. Tray → Quit ends it, and Task Manager
   shows no Offshoot left.
8. Start Offshoot again from the Start menu while it runs: the running one's
   window comes up.
9. Settings → Start at login, on, then sign out and in: Offshoot is in the
   tray. Turn it off again. (The Menu bar only setting is macOS only, so it
   is absent.)
10. While Offshoot shows the Camera tab, run `osmo-sync sync` in a terminal:
    "camera is busy". Close Offshoot's window and run it again: it works.
    During that sync, Offshoot shows "In use by another osmo-sync".
11. The portable zip: unzip it and run `Offshoot.exe`. It behaves the same,
    without the Start menu entry.
12. Settings → Apps → Offshoot → Uninstall removes it. Your osmo-sync config
    and downloads stay.

## Linux (Ubuntu 24.04 or Fedora 40, GNOME or KDE)

1. Install the `.deb` (`sudo apt install ./offshoot_<ver>_amd64.deb`) or the
   `.rpm`, or unpack the tar.gz and run `./install.sh`. "Offshoot" appears in
   the application menu with the icon.
2. BlueZ runs (`systemctl status bluetooth`) and NetworkManager manages
   Wi-Fi (`nmcli dev`).
3. The tray icon shows (GNOME needs the AppIndicator extension, which Ubuntu
   ships). Its menu has the status line, Sync now, Open Offshoot and Quit (and the
   recording's time while the camera records).
4. Run steps 4–8 and 10 of the Windows list: camera control, sync with
   cancel and quit, Files, close to tray and reopen, a second launch, and the
   CLI while the window shows.
5. Settings → Start at login, on: an autostart entry is written
   (`~/.config/autostart/`). Log out and in: Offshoot runs in the tray. Turn
   it off.
6. Light/dark: switch the desktop's style (GNOME Settings → Appearance). The
   window follows.
7. Uninstall (`sudo apt remove offshoot`): the menu entry goes, while your
   config and downloads stay.
