# Offshoot — UI design spec

Source of truth: the mockups in `mockups/` (HTML, one file per screen). Open any of them in a text editor for exact values; this file is the summary. Light theme only is designed — derive dark mode from these tokens (same structure, inverted neutrals, same accent family).

## Screens

| File | Screen | States shown |
|---|---|---|
| `Main.dc.html` | Sync | idle (N new clips, big "Sync now", recent syncs) · syncing (overall + per-file progress, speed, ETA, queue, "no internet" notice, Cancel) |
| `Files.dc.html` | Files | grid of cards with thumbnail, type badge (duration / JPG), size · date, New / Downloaded ✓; multi-select with check box and ring; filters (All / Videos / Photos / New only); storage switch (All / SD card / Internal); bottom bar "N selected · size" + Clear + Download; Wi-Fi notice |
| `Camera.dc.html` | Camera + live view | live view off (explainer + "Start live view") · on (dark frame, rule-of-thirds grid, REC badge, "Live · 720p · 115 ms", Stop) · mode segmented control (6 modes) · record button (circle → rounded square while recording; black "Take photo" in Photo mode) · status list (battery, space left, mode, video format) |
| `Settings.dc.html` | Settings | Camera (select, pair another, forget), Downloads (destination, Change…), App (Menu bar only, Start at login switches), Live view (idle timeout: 2 / 5 / 10 min, stored in settings.json), About (versions, "Unofficial, not affiliated with DJI", Licenses, Source) |
| `Pairing.dc.html` | Pairing sheet over Sync | waiting (code, countdown bar, Cancel) · declined · timed out (with Try again) |

Layout: window with a left sidebar (220–260 px: logo, nav Sync / Files / Camera / Settings, camera card at the bottom with name, model, battery bar, free space, link state) and a content area.

## Tokens

### Colors
| Token | Value | Use |
|---|---|---|
| bg.window | #F7F7F5 | content background |
| bg.sidebar | #F1F1EE | sidebar, title bar |
| bg.surface | #FFFFFF | cards, inputs, buttons |
| bg.muted | #F1F1EE | read-only fields |
| bg.segmented | #E9E9E4 | segmented control track |
| bg.track | #ECECE8 | progress track |
| border | #E1E1DC | cards |
| border.control | #D9D9D4 | buttons, inputs |
| divider | #EFEFEB | rows inside cards |
| text | #1A1A1A | primary |
| text.secondary | #3C4043 | nav, list rows |
| text.muted | #5F6368 | captions, meta |
| accent | #2F6B3A | primary buttons, progress, active states, "New" |
| accent.hover | #1F4A27 | |
| notice.bg / notice.fg | #FFF4E0 / #7A4A00 | "no internet" / Wi-Fi notices |
| danger.fg | #A32820 | Forget, errors |
| record | #E5372C | record dot |
| live.frame | #15181B | live view background |
| switch.off | #C9C9C3 | switch track off |
Thumbnail placeholder tints (until real thumbnails): #DCE5DA #D8E0E6 #E6E0D4 #E3DCE2 #DDE3D2 #D6DEE3 #E5DED6 #DADFD8.

### Type (Inter; system font is fine if Inter isn't bundled)
| Role | Size / weight |
|---|---|
| Page title (h1) | 26 / 700, tracking -0.01em |
| Hero number ("1 of 13 clips", "13 new clips") | 34 / 700, tracking -0.02em |
| Eyebrow ("SYNCING") | 13 / 600, uppercase, tracking 0.06em, accent |
| Section title (h2) | 15 / 600 |
| Body / buttons | 14 (primary large button 16 / 600) |
| Small | 13 |
| Caption | 12 |
| Pairing code | 44 / 700, tracking 0.18em, tabular numbers |
Numbers that change (progress, timers): tabular figures.

### Shape and spacing
- Radii: window 12, cards 14, small cards / notices 10, buttons and inputs 9–10, large primary button 12, pills 15–18, switch 13.
- Content padding 28 × 36; gaps between blocks 18–20; card padding 20–24 (hero card 32).
- Heights: nav item 40, buttons 36–40, large primary 52, segmented items 30–34, progress bar 10 (overall), 4 (per file), 6 (battery, countdown).
- Touch/click targets ≥ 36 px; icons 16–18 px stroke icons, 2 px stroke.

## Behaviour rules shown in the mockups
- Disabled buttons: grey fill, muted text, not-allowed cursor, never just a dimmer accent.
- Any state where this computer is on the camera's Wi-Fi shows the amber notice (sync, Files tab, live view).
- Live view never starts by itself: explicit "Start live view", auto-off after the idle timeout (default 2 min), hard cap 30 min.
- Destination shown as a friendly path ("Videos › Osmo") with a reveal button named per system ("Show in Finder" on macOS, "Show in Explorer" on Windows, "Open folder" on Linux), never a raw temp path.
- Unknown values (battery before the first status) show "—", not an empty bar with "unknown".
- File cards: the meta line is one line on every card width: "147 MiB · Dec 10 · 15:28" (sizes of 100 and more without a decimal, as Finder writes them; the time in the system's 12- or 24-hour setting: "3:28 PM"). "Downloaded ✓" is its own line under it. Every card in a row is the same height. The grid's left and right edges line up with the toolbar above it, and its last visible row fades into the selection bar below. The filter finds a file by the time in either hour format.

## Wording across systems
The app runs on macOS, Windows and Linux: the UI says "this computer", not "your Mac", and names system things per system (Finder / Explorer / folder). macOS-only wording stays where the feature is macOS-only (Menu bar only, the Dock). The mockups were drawn on a Mac and still say "On Mac ✓", "Download to Mac" and "Show in Finder": the shipped strings are "Downloaded ✓", "Download" and the per-system reveal button.

## Recording (not drawn in the mockups — follow these rules)
- Press Record → the button is disabled with "Starting…" until the camera's status says it is recording; only then switch to the recording look (rounded square, timer). If the camera doesn't confirm, show the error with its hint. The UI never claims recording the camera didn't confirm.
- The REC timer comes from the camera's status, so reopening the window mid-recording shows the right time.
- While recording: the mode picker is disabled ("Stop recording to change mode"); Sync now and Files downloads are disabled with "The camera is recording — stop it first".
- Recording is visible everywhere: a red dot next to Camera in the sidebar, a red tray icon, and the elapsed time in the tray menu.

## Live view (milestone G3, osmo-sync v0.4.0)
The Camera tab's 16:9 frame (`view_liveview.go`), as `Camera.dc.html` draws it, on the core's `Client.StartLiveView` and `pkg/osmo/video` (VideoToolbox on macOS).

- **Explicit start only.** "Start live view" starts it; opening the tab or the window never does. Commands, pointer moves and keys in the Camera tab keep it from going idle; the idle timeout comes from Settings → Live view (2, 5 or 10 minutes, default 2); the core ends it after 30 minutes in any case.
- **While on:** the amber notice "No internet while live view is on. It turns off after N minutes without use.", the dark frame (`live.frame`) with the picture fitted (contain), the rule-of-thirds grid, the REC badge with the timer from the camera's status (top left), the mode (top right), "Live · 720p" (bottom left) and Stop live view (bottom right). The pill says "Wi-Fi · live view"; the sidebar card says "Live view"; the tray says "Live view on".
- **Over the picture** while it is not live, with a spinner: "Starting live view: <what the core does>", "Waiting for the picture…", "Saving photo…" (the camera pauses the preview ~2 s to save a photo: not an error), "Changing mode…", "The picture stopped. Waiting for the camera…" (no picture for a second, no known cause), "Stopping live view and going back to your Wi-Fi…". The last picture stays, frozen, meanwhile.
- **Ends.** Leaving the Camera tab, hiding or closing the window, or quitting stops it, with Wi-Fi restored. Every end the user didn't ask for leaves the frame (light again) with a title, what to do, the core's message, "The camera is still recording…" when it was, and "Wi-Fi restored" (or not, with the reason), then OK (back to off) and Start live view: idle, 30 minutes, camera lost, Wi-Fi lost, an error, a failed start, and a stop by leaving the tab or the window. Stop live view and quitting say nothing.
- **Control during live view.** Record, Take photo and the modes work as over Bluetooth (the core sends them over the camera's Wi-Fi); the same rules hold: Starting… until the camera confirms, the timer from its status, modes disabled while recording, Sync disabled while recording, the red dot and tray. They wait for the live view's first status ("Waiting for the camera's status"). A recording outlives live view; its status comes back over Bluetooth.
- **Conflicts.** Sync now while live view is on (from the tray: the window comes up) asks "Stop live view and sync?"; going to Files asks "Stop live view and list files?" and stays on Camera until yes. Yes calls the sync or list with `EndLiveView`; live view never ends silently for them.
- **No decoder** (Windows and Linux for now): Start live view is disabled with "Live view isn't available on this system yet"; the Settings card says the same; Bluetooth control works as before.
- **Frames.** Decoded off the main thread, in order; only the newest picture is kept, and at most one post to the main thread waits, which shows it with `Bitmap.UpdateYUV` (NV12, BT.709, video range; no copy, no RGB conversion). The window never buffers frames.

Deviations from the mockup:
- "Live · 720p · 115 ms": no latency. The stream's clock is the camera's, so the app can't measure glass-to-glass delay; the label is "Live · 720p" (the picture's height).
- The mode chip says "4K · 60 fps · Video" in the mockup; during live view the camera's status carries no format, so it says "Video" (core gap P15).
- Not drawn in the mockup and added: the status line over the picture (starting, saving, stalled, ending), the end messages, the confirmation dialog, the no-decoder state and OK on an end.
- The off panel's text says "This computer", not "Your Mac", and adds that there is no internet while it's on.

## Not in the core yet (design ahead of the API)
Real thumbnails, storage filter, "New only" filter, recent-syncs history list, live view on Windows and Linux (a decoder). Build the layout with placeholders and wire them up as the core gains them.
