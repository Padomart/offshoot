# Core gaps

What Offshoot needs from osmo-sync (`pkg/osmo`, `pkg/osmo/osmotest`) and does not
find in v0.3.0. Each gap is an issue in osmo-sync, labeled
[`core-gap`](https://github.com/Padomart/osmo-sync/issues?q=label%3Acore-gap), with
the use case and a proposed API. The workaround in this repo is noted so it can
be removed once the core has the fix.

| Priority | Issue | Workaround in Offshoot |
| --- | --- | --- |
| P1 | [#3 Typed `ErrInUse` with the holder's PID and program](https://github.com/Padomart/osmo-sync/issues/3) | `model.InUseDetail` parses the error text |
| P2 | [#4 Event and state for when the camera lock is free again](https://github.com/Padomart/osmo-sync/issues/4) | A manual **Try again** on the in-use notice |
| P3 | [#5 `Status.Live` stays false after the control link resumes](https://github.com/Padomart/osmo-sync/issues/5) | `model.StatusLive` also counts a live control link |
| P4 | [#6 Share the default camera with the CLI](https://github.com/Padomart/osmo-sync/issues/6) | Camera choice in Offshoot's `settings.json`; the client is recreated on change |
| P5 | [#7 osmotest: demo camera config, approval refusal/timeout, `RecordTime`](https://github.com/Padomart/osmo-sync/issues/7) | `internal/demo` rebuilds the demo camera; refusal shown without a code; timeout only unit-tested |
| Discussion | [#8 An open control link holds the camera lock and blocks the CLI](https://github.com/Padomart/osmo-sync/issues/8) | Control opens with the Camera tab and closes when the window is hidden; Files releases its session on leave |

### Found in the redesign, not filed yet

The new design (docs/design/) has parts the core cannot feed. Offshoot leaves
them out or shows a neutral placeholder, never made-up data. They still need
issues in osmo-sync.

| Need | What the design shows | In Offshoot now |
| --- | --- | --- |
| Thumbnails (the camera's `.LRF`/JPEG previews, or a frame) per file | A picture on each Files card | A tinted panel with the kind's icon and the duration or extension |
| "New since the last sync" per file, exported (`newSince` is internal) | The "New" badge and the **New only** filter in Files; "13 new clips" on the Sync hero before syncing | No New badge or filter; the hero says "Sync new clips" and the last sync, without a count |
| The sync history as a list (time, files, bytes, result) | **Recent syncs** under the Sync hero | Left out; only the last sync's time (from `Client.History`) |
| The queue of a sync (the files still to come) | The next file names under the current one | The current file and "+ N more" |
| Forget a camera (drop its pairing from `config.json`) | **Forget this camera** in Settings | Left out |
| Pair another camera from the app (start a scan and pairing without a sync) | **Pair another camera** in Settings | Left out; pairing happens on the first sync or control |
| Live view (the stream over the camera's Wi-Fi, which needs a protocol capture first) | The Camera view's 16:9 frame with the picture, Stop, and a Settings card for its idle timeout | The frame shows "Live view is off", Start live view is disabled with "Live view is coming in a later version" |

Add new gaps as issues with the `core-gap` label, then list them here.
