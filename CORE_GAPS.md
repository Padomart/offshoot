# Core gaps

What Offshoot needed from osmo-sync (`pkg/osmo`, `pkg/osmo/osmotest`, v0.3.0) and
did not find. Each entry has the use case, what the app does instead, and what
would remove the workaround. Found while building milestone G1 on the demo
camera; real-camera findings will be added after the A5P check.

## 1. `Status.Live` stays false after the control link resumes

**Use case.** The Camera view and the header show the battery without an age
while the control link reports live, and "as of 3 minutes ago" when the status
is old.

**What happens.** A media operation suspends the control link
(`RemoteDisconnected` sets `Status.Live = false`). When the link resumes,
`Control.connect`'s `show` emits a `StatusReport` only if the status differs
from the last one. A camera that did not change (the usual case after a sync)
reports nothing, so `State().Status.Live` stays false while
`State().Control == ControlLive`, and `Seen` keeps getting older.

**Workaround.** `model.StatusLive`: a status counts as current when
`Status.Live` or `Control == ControlLive`.

**Wanted.** On (re)connect, mark the status live again (emit the first
`StatusReport` unconditionally, or have the state reducer set `Live`/`Seen` on
`RemoteConnected` + first status).

## 2. The PID holding the camera is only in the error text

**Use case.** "In use by another osmo-sync" is shown as a notice with the
holder ("Another osmo-sync (PID 812) is using the camera"), not as an error.

**What happens.** `ErrInUse` is wrapped as `camera is busy: <held>`; the PID is
in the message only.

**Workaround.** `model.InUseDetail` strips the `camera is busy: ` prefix and
capitalizes the rest. It breaks if the wording changes.

**Wanted.** A typed error (`var h *osmo.InUseError; errors.As(err, &h)`) with
`PID` and, if known, what the holder is (CLI sync, TUI, another app).

## 3. No way to learn that the camera became free

**Use case.** While the CLI or TUI holds the camera, the app shows the notice
with **Try again**. It would rather clear the notice by itself when the other
process lets go.

**What happens.** The lock is only checked when an operation starts; nothing
in `State()` or the event stream says who holds the lock or that it was
released.

**Workaround.** A manual Try again (retries the last refused action).

**Wanted.** `State().InUse` (holder PID, since) kept current by the client,
with a `StateChanged` when it ends, or a `Client.WaitFree(ctx)`.

## 4. An open control link holds the process lock

**Use case.** The app keeps camera control open while its window shows the
Camera tab. Meanwhile the user may run `osmo-sync sync` in a terminal.

**What happens.** The CLI fails with "camera is busy" for as long as the
app's control link is open, even though the app is idle.

**Workaround.** The app opens control only while the Camera tab is visible and
closes it when the window is hidden. It also releases a Files media session on
leaving the view.

**Wanted.** A way to let another process take over: for example, the lock
holder gets an event when another process asks for the camera, and can step
aside (close control) so the CLI can proceed.

## 5. The camera choice is not shared with the CLI

**Use case.** Settings → Camera picks one of `Known()`. The CLI should use the
same camera without the user setting it twice.

**What happens.** `Settings` has `Dest`, `Storage` and `Debug`, but no camera.
`Options.Camera` applies to one `Client`, and the CLI uses "the one used
last". Changing the camera also requires a new `Client`.

**Workaround.** The choice is saved in Offshoot's own `settings.json`. The app
recreates the `Client` when the choice changes, and only when it is idle.

**Wanted.** `Settings.Camera` (default camera ID), honored by the CLI and the
library when `Options.Camera` is empty. Optionally `Client.UseCamera(id)`.

## 6. osmotest: the demo camera's configuration is not exposed

**Use case.** `--demo-approval` runs the demo camera with an approval step that
takes a while (the code and countdown screen).

**What happens.** `osmotest.Demo(scale)` returns a `*Transport` built from an
unexported `Camera` literal. There is no way to take the demo camera and change
one field (`ApprovalDelay`).

**Workaround.** `internal/demo` lists the demo files through a throwaway
`Client`, then copies the demo timings into a new `osmotest.Camera`.

**Wanted.** `osmotest.DemoCamera(scale) osmotest.Camera` (Demo would be
`New(DemoCamera(scale))`).

## 7. osmotest: approval can't end in a refusal or a timeout

**Use case.** Showing the approval code, then "declined" or "time is up", as
the real camera does when the user taps Reject or does nothing.

**What happens.** `SetRemoteErr`/`Camera.RemoteErr` fail the remote connection
right away, before `ApprovalNeeded`. With `Pair`, `ApprovalNeeded` always
announces 40 s, then the connection succeeds after `ApprovalDelay`, whatever its
length.

**Workaround.** `--demo-deny` shows the refusal without the code first. The
timeout text is covered by a unit test of the model only.

**Wanted.** `Camera.ApprovalResult error` (returned after `ApprovalDelay`, after
the prompt), and an approval window that `ApprovalDelay` can exceed so the core
times out as it would on the camera.

## 8. osmotest: `RecordTime` does not advance while recording

**Use case.** The REC timer in the Camera view.

**What happens.** The fake camera sets `Recording` on the shutter and resets
`RecordTime` to 0 on stop, but doesn't count up while recording. The
timer only moves because the app adds the time since `Status.Seen`.

**Workaround.** None needed in the app, which extrapolates between reports anyway.
Tests can't check the timer against the camera's own count.

**Wanted.** The fake camera counts `RecordTime` up with its `StatusEvery`
reports.
