# Screenshots

All images were taken on macOS against the simulated camera (demo mode, `--demo`), never a real camera.
Each screen exists as `NAME-light.png` and `NAME-dark.png`.

- `sync-idle` - Sync tab right after start, nothing running.
- `sync-progress` - Sync tab mid-download: the Wi-Fi notice, the "SYNCING" card with overall progress, speed and time left, and the current file.
- `sync-done` - Sync tab after a full sync: "Saved 13 files" summary and "Wi-Fi restored".
- `sync-canceled` - Sync tab after Cancel: "Canceled. Partial files resume next time."
- `files-empty` - Files tab before listing: "See what's on the camera" and "Connect and list files".
- `files-list` - Files tab with the camera's file list loaded and three files selected (selection bar with "Download to Mac").
- `files-downloading` - Files tab while the selected files download, with the progress card.
- `files-done` - Files tab after the download: "Saved 3 files" summary and "On Mac" check marks.
- `camera-live` - Camera tab, Bluetooth control ready, video mode, not recording (live view frame is off).
- `camera-recording` - Camera tab while recording (REC timer, stop button, red dot in the sidebar).
- `camera-photo` - Camera tab in photo mode ("Take photo").
- `camera-suspended` - Camera tab while a sync runs: control paused, amber Wi-Fi notice.
- `pair-waiting` - The camera is asked to accept this computer: sheet with the code and countdown.
- `pair-declined` - Pairing sheet: the camera declined this computer.
- `pair-timedout` - Pairing sheet: the camera didn't answer.
- `in-use` - Sync tab when another osmo-sync process holds the camera.
- `in-use-camera` - Camera tab in the same "in use" situation.
- `settings` - Settings tab (camera, downloads, app options, about).
- `tray-idle` - Menu bar panel, nothing running (last sync, Sync now, Open, Quit).
- `tray-syncing` - Menu bar panel during a sync: progress bar, Sync now disabled.
- `tray-recording` - Menu bar panel while the camera records (red recording line with timer).

The images are the app's own rendering of its window or tray panel (`Window.CapturePage`), with the theme pinned, so each exists in light and dark.

`pair-declined` and `pair-timedout` are staged with the script's `sheet=` step, because the demo camera always answers.
