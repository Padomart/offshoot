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

Add new gaps as issues with the `core-gap` label, then list them here.
