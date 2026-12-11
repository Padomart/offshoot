# Offshoot — UI design spec

Source of truth: the mockups in `mockups/` (HTML, one file per screen). Open any of them in a text editor for exact values; this file is the summary. Light theme only is designed — derive dark mode from these tokens (same structure, inverted neutrals, same accent family).

## Screens

| File | Screen | States shown |
|---|---|---|
| `Main.dc.html` | Sync | idle (N new clips, big "Sync now", recent syncs) · syncing (overall + per-file progress, speed, ETA, queue, "no internet" notice, Cancel) |
| `Files.dc.html` | Files | grid of cards with thumbnail, type badge (duration / JPG), size · date, New / Downloaded ✓; multi-select with check box and ring; filters (All / Videos / Photos / New only); storage switch (All / SD card / Internal); bottom bar "N selected · size" + Clear + Download; Wi-Fi notice |
| `Camera.dc.html` | Camera + live view | live view off (explainer + "Start live view") · on (dark frame, rule-of-thirds grid, REC badge, "Live · 720p · 115 ms", Stop) · mode segmented control (6 modes) · record button (circle → rounded square while recording; black "Take photo" in Photo mode) · status list (battery, space left, mode, video format) |
| `Settings.dc.html` | Settings | Camera (select, pair another, forget), Downloads (destination, Change…), App (Menu bar only, Start at login switches), Live view (idle timeout), About (versions, "Unofficial, not affiliated with DJI", Licenses, Source) |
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

## Live view in this version
Not implemented yet (it needs core work and a protocol capture). Keep the Camera tab layout from the mockup: the 16:9 frame shows the "off" panel with the "Start live view" button disabled and the text "Live view is coming in a later version". No fake video, no Wi-Fi switching. Record, photo and modes work over Bluetooth as today. Build the frame as its own view so the real stream can be dropped in later.

## Not in the core yet (design ahead of the API)
Real thumbnails, storage filter, "New only" filter, live view and control during live view, recent-syncs history list. Build the layout with placeholders and wire them up as the core gains them.
