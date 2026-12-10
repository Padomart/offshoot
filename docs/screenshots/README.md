# Screenshots

All images were taken on macOS against the simulated camera (demo mode, `--demo`), never a real camera.
Each screen exists as `NAME-light.png` and `NAME-dark.png`.

- `main-idle` - Sync tab right after start, nothing running.
- `sync-progress` - Sync tab mid-download: overall and current-file progress, speed, Cancel enabled.
- `sync-done` - Sync tab after a full sync: "Saved 13 files" summary and "Wi-Fi restored".
- `sync-canceled` - Sync tab after Cancel: "Canceled. Partial files resume next time."
- `files-list` - Files tab with the camera's file list loaded and three files selected.
- `files-downloading` - Files tab while the selected files download, with the progress row.
- `files-done` - Files tab after the download: saved summary and check marks in the Saved column.
- `control-live` - Camera tab, live Bluetooth control, video mode, not recording.
- `control-recording` - Camera tab while recording (REC timer, Stop recording).
- `control-photo` - Camera tab in photo mode ("Take photo").
- `control-suspended` - Camera tab while a sync runs: control paused, "Not live".
- `approval` - Camera asks to approve this computer: code and countdown.
- `denied` - The camera declined this computer.
- `in-use` - Sync tab when another osmo-sync process holds the camera.
- `in-use-control` - Camera tab in the same "in use" situation.
- `settings` - Settings tab.
- `about` - About tab.

- `tray-menu-dark.png`: the menu bar menu (status line, Sync now, Open window, Quit), captured from the real menu window. It follows the system theme, so it is dark only.

The other images are the window's content rendered by the app itself (`Window.CapturePage`), with the theme pinned, so each exists in light and dark.
