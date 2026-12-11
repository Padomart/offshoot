# Screenshots

All images were taken on macOS against the simulated camera (demo mode, `--demo`), never a real camera.
Each screen exists as `NAME-light.png` and `NAME-dark.png`.

- `sync-idle` - Sync tab right after start, nothing running.
- `sync-progress` - Sync tab mid-download: the Wi-Fi notice, the "SYNCING" card with overall progress, speed and time left, and the current file.
- `sync-done` - Sync tab after a full sync: "Saved 13 files" summary and "Wi-Fi restored".
- `sync-canceled` - Sync tab after Cancel: "Canceled. Partial files resume next time."
- `files-empty` - Files tab before listing: "See what's on the camera" and "Connect and list files".
- `files-list` - Files tab with the camera's file list loaded and three files selected (selection bar with "Download").
- `files-downloading` - Files tab while the selected files download, with the progress card.
- `files-done` - Files tab after the download: "Saved 3 files" summary and "Downloaded ✓" marks.
- `camera-live` - Camera tab, Bluetooth control ready, video mode, not recording; the live view frame says "Live view is off" with the Start live view button.
- `camera-recording` - Camera tab while recording with live view off (REC badge, timer, stop button, red dot in the sidebar).
- `camera-photo` - Camera tab in photo mode ("Take photo").
- `camera-suspended` - Camera tab while a sync runs: control paused, amber Wi-Fi notice.
- `liveview-off` - Camera tab with live view off: "Live view is off" and the green Start live view button.
- `liveview-on` - Live view running: amber "No internet while live view is on" notice, the picture with grid, "Video" chip, "Live · 720p", Stop live view, and the "Wi-Fi · live view" pill.
- `liveview-recording` - Recording while live view runs: REC badge over the picture, stop button with timer, red dot in the sidebar.
- `liveview-saving` - Photo mode right after the shutter: "Saving photo..." with a spinner over the frozen picture.
- `liveview-confirm` - Sync now while live view runs: the "Stop live view and sync?" dialog with Cancel and Stop and sync.
- `liveview-ended` - After live view stopped on its own: "Live view turned off", the reason, "Wi-Fi restored", OK and Start live view.
- `liveview-nodecoder` - Live view not available on this system: Start live view greyed out with the explanation.
- `pair-waiting` - The camera is asked to accept this computer: sheet with the code and countdown.
- `pair-declined` - Pairing sheet: the camera declined this computer.
- `pair-timedout` - Pairing sheet: the camera didn't answer.
- `in-use` - Sync tab when another osmo-sync process holds the camera.
- `in-use-camera` - Camera tab in the same "in use" situation.
- `settings` - Settings tab (camera, downloads, app options, the Live view card with the idle timeout, about).
- `tray-idle` - Menu bar panel, nothing running (last sync, Sync now, Open, Quit).
- `tray-syncing` - Menu bar panel during a sync: progress bar, Sync now disabled.
- `tray-live` - Menu bar panel while live view runs (status line "Live view on").
- `tray-recording` - Menu bar panel while the camera records (red recording line with timer).

The images are the app's own rendering of its window or tray panel (`Window.CapturePage`), with the theme pinned, so each exists in light and dark.

`pair-declined` and `pair-timedout` are staged with the script's `sheet=` step, because the demo camera always answers.

`liveview-ended` and `liveview-nodecoder` are staged with the script's `liveend=` step. The demo camera's live picture is a synthetic gradient clip, not camera footage.
