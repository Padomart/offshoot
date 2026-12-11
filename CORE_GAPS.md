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
| P6 | [#9 Export the new-since-last-sync rule (`NewSince`)](https://github.com/Padomart/osmo-sync/issues/9) | No New badge or New only filter in Files; the Sync hero says "Sync new clips" without a count |
| P7 | [#10 The files a sync will download, in order (`PullPlanned.Files`)](https://github.com/Padomart/osmo-sync/issues/10) | The Sync view shows the current file and "+ N more" |
| P8 | [#11 Keep a list of recent syncs per camera (`Client.Syncs`)](https://github.com/Padomart/osmo-sync/issues/11) | No Recent syncs list; only "Last sync" from `History(id).LastSync` |
| P9 | [#12 Forget a camera (`Client.Forget`)](https://github.com/Padomart/osmo-sync/issues/12) | No Forget this camera in Settings |
| P10 | [#13 Thumbnails of the camera's files](https://github.com/Padomart/osmo-sync/issues/13) | A tinted placeholder with the kind's icon and the duration or extension |
| P11 | [#14 Say when the datalink could not send at all](https://github.com/Padomart/osmo-sync/issues/14) | On macOS every "datalink unavailable" error points to the Local Network permission; the bundle asks for it (`NSLocalNetworkUsageDescription`) |

Not core gaps, though the design has them:

- **Pair another camera** from Settings is app work: `Client.Scan` and `Client.Pair` exist, and Offshoot already recreates the client when the chosen camera changes (P4). Left out for now.
- **Live view** is tracked in the core's own research (it needs a protocol capture first). The Camera view shows its frame switched off.

Add new gaps as issues with the `core-gap` label, then list them here.
