package model

import (
	"strings"
	"testing"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
)

func liveStatus(s osmo.CameraStatus) *osmo.KnownStatus {
	return &osmo.KnownStatus{CameraStatus: s, Seen: now.Add(-3 * time.Second), Live: true}
}

func liveState(s osmo.CameraStatus) osmo.State {
	return osmo.State{Camera: cam(), Link: osmo.LinkControl, Control: osmo.ControlLive,
		Op: &osmo.Operation{ID: 2, Kind: osmo.OpControl, Phase: osmo.PhaseLive}, Status: liveStatus(s)}
}

var video = osmo.CameraStatus{Mode: osmo.ModeVideo, ModeParams: "4K 60fps", State: osmo.StateIdle, Battery: 87,
	StorageFreeMB: 12000, TimeLeft: time.Hour}

func TestControlLiveIdle(t *testing.T) {
	c := MakeControl(ControlInput{State: liveState(video), Now: now})
	if !c.Live || c.Notice.Text != "" || c.Connect {
		t.Errorf("live: %+v", c)
	}
	if c.ModeLine != "Video · 4K 60fps" || c.StateLine != "idle" || c.Battery != 87 || c.StatusAge != "" {
		t.Errorf("status lines: %+v", c)
	}
	if c.Shutter != (Button{"Start recording", true, ""}) || !c.Modes.Enabled {
		t.Errorf("buttons: %+v %+v", c.Shutter, c.Modes)
	}
}

// The REC timer moves on between the camera's reports (osmotest never moves
// RecordTime; the camera does about once a second).
func TestControlRecording(t *testing.T) {
	s := video
	s.State, s.Recording, s.RecordTime = osmo.StateCapturing, true, 65*time.Second
	c := MakeControl(ControlInput{State: liveState(s), Now: now})
	if !c.Recording || c.RecTime != 68*time.Second {
		t.Errorf("rec %v %v", c.Recording, c.RecTime)
	}
	if c.Shutter != (Button{"Stop recording", true, ""}) {
		t.Errorf("shutter while recording: %+v", c.Shutter)
	}
	if c.Modes.Enabled || c.Modes.Reason != "Stop recording to change the mode" {
		t.Errorf("modes while recording: %+v", c.Modes)
	}
}

func TestControlPhoto(t *testing.T) {
	s := video
	s.Mode, s.PhotosLeft = osmo.ModePhoto, 300
	c := MakeControl(ControlInput{State: liveState(s), Now: now})
	if c.Shutter != (Button{"Take photo", true, ""}) {
		t.Errorf("%+v", c.Shutter)
	}
	s.State = osmo.StateCapturing // a photo being taken
	c = MakeControl(ControlInput{State: liveState(s), Now: now})
	if c.Shutter.Enabled || c.Shutter.Reason != "The camera is busy" || c.Modes.Enabled {
		t.Errorf("capturing a photo: %+v %+v", c.Shutter, c.Modes)
	}
}

func TestControlDisabledReasons(t *testing.T) {
	suspended := osmo.State{Camera: cam(), Link: osmo.LinkMedia, Control: osmo.ControlSuspended,
		Op: &osmo.Operation{ID: 9, Kind: osmo.OpSync, Phase: osmo.PhaseDownloading}, Status: &osmo.KnownStatus{CameraStatus: video, Seen: now}}
	held := osmo.State{Camera: cam(), Link: osmo.LinkMedia, Control: osmo.ControlSuspended, Status: &osmo.KnownStatus{CameraStatus: video, Seen: now}}
	opening := osmo.State{Camera: cam(), Control: osmo.ControlOpening, Op: &osmo.Operation{ID: 3, Kind: osmo.OpControl, Phase: osmo.PhaseConnectingRemote}}
	resuming := osmo.State{Camera: cam(), Control: osmo.ControlOpening, Op: &osmo.Operation{ID: 3, Kind: osmo.OpControl, Phase: osmo.PhaseResumingControl}}
	approval := opening
	approval.Op = &osmo.Operation{ID: 3, Kind: osmo.OpControl, Phase: osmo.PhaseConnectingRemote, Approval: &osmo.Approval{Code: 1234, Until: now.Add(30 * time.Second)}}
	asleep := video
	asleep.Asleep = true
	hot := video
	hot.Overheat = 2
	full := video
	full.StorageFreeMB = 0
	command := liveState(video)
	command.Op.Phase = osmo.PhaseCommand

	for _, c := range []struct {
		name    string
		in      ControlInput
		reason  string
		connect bool
	}{
		{"suspended for a sync", ControlInput{State: suspended}, "Paused while Sync uses the camera's Wi-Fi", false},
		{"held session", ControlInput{State: held}, "Paused while the Files view holds the camera's Wi-Fi", false},
		{"opening", ControlInput{State: opening}, "Connecting to the camera…", false},
		{"resuming", ControlInput{State: resuming}, "Reconnecting after the transfer…", false},
		{"approval", ControlInput{State: approval}, "Confirm on the camera's screen to continue", false},
		{"closed", ControlInput{State: osmo.State{Camera: cam(), Control: osmo.ControlClosed}}, "Camera control is not connected", true},
		{"no camera", ControlInput{State: osmo.State{Control: osmo.ControlClosed}}, "No camera paired yet: run a sync first", true},
		{"in use", ControlInput{State: osmo.State{Camera: cam(), Control: osmo.ControlClosed}, InUse: "another osmo-sync (PID 1)"}, "In use by another osmo-sync", true},
		{"pending click", ControlInput{State: liveState(video), Pending: true}, "Sending…", false},
		{"command phase", ControlInput{State: command}, "Sending…", false},
		{"asleep", ControlInput{State: liveState(asleep)}, "The camera is asleep", false},
		{"no status yet", ControlInput{State: osmo.State{Camera: cam(), Control: osmo.ControlLive}}, "Waiting for the camera's status", false},
	} {
		in := c.in
		in.Now = now
		got := MakeControl(in)
		if got.Shutter.Enabled || got.Shutter.Reason != c.reason || got.Modes.Enabled || got.Modes.Reason != c.reason || got.Connect != c.connect {
			t.Errorf("%s: shutter %+v modes %+v connect %v; want reason %q connect %v", c.name, got.Shutter, got.Modes, got.Connect, c.reason, c.connect)
		}
	}
	// The shutter alone is off when the camera cannot record; the mode can change.
	for name, s := range map[string]osmo.CameraStatus{"too hot": hot, "no storage": full} {
		got := MakeControl(ControlInput{State: liveState(s), Now: now})
		if got.Shutter.Enabled || got.Shutter.Reason == "" || !got.Modes.Enabled {
			t.Errorf("%s: %+v %+v", name, got.Shutter, got.Modes)
		}
	}
	// A status seen earlier says how old it is.
	old := MakeControl(ControlInput{State: suspended, Now: now.Add(2 * time.Minute)})
	if old.StatusAge != "Last seen 2 minutes ago" {
		t.Errorf("age %q", old.StatusAge)
	}
}

func TestApproval(t *testing.T) {
	st := osmo.State{Camera: cam(), Control: osmo.ControlOpening,
		Op: &osmo.Operation{ID: 3, Kind: osmo.OpControl, Phase: osmo.PhaseConnectingRemote, Approval: &osmo.Approval{Code: 42, Until: now.Add(95 * time.Second)}}}
	a := MakeApproval(st, now)
	if !a.Shown || a.Code != "0042" || a.For != "Camera control" || a.LeftText != "1:35 left" || a.Expired {
		t.Errorf("%+v", a)
	}
	a = MakeApproval(st, now.Add(2*time.Minute))
	if !a.Expired || a.Left != 0 || !strings.Contains(a.LeftText, "still waiting") {
		t.Errorf("expired: %+v", a)
	}
	pair := osmo.State{Op: &osmo.Operation{Kind: osmo.OpSync, Phase: osmo.PhasePairing, Approval: &osmo.Approval{Until: now.Add(time.Minute)}}}
	if a := MakeApproval(pair, now); !a.Shown || a.Code != "" || a.For != "Sync" {
		t.Errorf("pairing for a sync: %+v", a)
	}
	if a := MakeApproval(osmo.State{}, now); a.Shown {
		t.Errorf("idle: %+v", a)
	}
}

func TestApprovalOutcomes(t *testing.T) {
	for err, want := range map[error]string{
		osmo.ErrPairingTimeout:  "The camera was not confirmed in time",
		osmo.ErrRemoteRejected:  "The camera declined this computer",
		osmo.ErrPairingRejected: "Pairing was declined on the camera",
		osmo.ErrNoRemoteReply:   "The camera did not answer",
	} {
		if p := Describe(err); p.Title != want || p.Detail == "" {
			t.Errorf("%v: %+v", err, p)
		}
	}
}

func TestTrayStatus(t *testing.T) {
	idle := osmo.State{Camera: cam()}
	if s := TrayStatus(idle, "", now); !strings.HasPrefix(s, "Last sync: ") {
		t.Errorf("idle: %q", s)
	}
	syncing := osmo.State{Camera: cam(), Op: &osmo.Operation{Kind: osmo.OpSync, Phase: osmo.PhaseDownloading, Progress: &osmo.Progress{BytesDone: 1, BytesTotal: 4}}}
	if s := TrayStatus(syncing, "", now); s != "Sync: 25%" {
		t.Errorf("syncing: %q", s)
	}
	joining := osmo.State{Camera: cam(), Op: &osmo.Operation{Kind: osmo.OpSync, Phase: osmo.PhaseJoiningWiFi}}
	if s := TrayStatus(joining, "", now); s != "Sync: joining the camera's Wi-Fi…" {
		t.Errorf("joining: %q", s)
	}
	if s := TrayStatus(idle, "another osmo-sync (PID 3)", now); s != "In use by another osmo-sync" {
		t.Errorf("in use: %q", s)
	}
	rec := liveState(osmo.CameraStatus{Recording: true})
	if s := TrayStatus(rec, "", now); s != "The camera is recording" {
		t.Errorf("recording: %q", s)
	}
	if s := TrayStatus(osmo.State{WiFi: osmo.WiFiStateUnknown}, "", now); s != "Wi-Fi not restored" {
		t.Errorf("wifi: %q", s)
	}
}

func TestModeNamesCoverSwitchable(t *testing.T) {
	modes := osmo.SwitchableModes()
	if len(modes) != 6 {
		t.Fatalf("the core offers %d modes, the picker is laid out for 6", len(modes))
	}
	for _, m := range modes {
		if n := ModeName(m); strings.HasPrefix(n, "mode_") || n == m.String() && m != osmo.ModeVideo {
			t.Errorf("mode %v has no name: %q", m, n)
		}
	}
}

// After a media operation the control link resumes; the core does not report an
// unchanged status again, so Status.Live stays false while the link is live.
func TestStatusLiveAfterResume(t *testing.T) {
	st := liveState(video)
	st.Status.Live = false
	st.Status.Seen = now.Add(-3 * time.Minute)
	if c := MakeControl(ControlInput{State: st, Now: now}); c.StatusAge != "" || !c.Shutter.Enabled {
		t.Errorf("resumed link: %+v", c)
	}
	if h := MakeHeader(st, now); h.BatteryAge != "" {
		t.Errorf("header: %q", h.BatteryAge)
	}
	st.Control = osmo.ControlClosed
	if h := MakeHeader(st, now); h.BatteryAge != "as of 3 minutes ago" {
		t.Errorf("closed link: %q", h.BatteryAge)
	}
}

// The shutter says "Starting…" and waits until the camera's status confirms
// the recording; only then does it show the recording look and the timer.
func TestShutterWaitsForTheCamera(t *testing.T) {
	c := MakeControl(ControlInput{State: liveState(video), Now: now, Pending: true, Shooting: osmo.ShutterStartRecording})
	if c.Shutter.Enabled || c.Shutter.Label != "Starting…" || c.ShootTitle != "Starting…" || c.Dot != DotRecord || c.Recording {
		t.Errorf("starting: %+v", c)
	}
	s := video
	s.State, s.Recording, s.RecordTime = osmo.StateCapturing, true, 12*time.Second
	c = MakeControl(ControlInput{State: liveState(s), Now: now})
	if c.Dot != DotRecording || c.ShootTitle != "0:00:15" || c.ShootHint != "Recording · press to stop" {
		t.Errorf("recording: %+v", c)
	}
	c = MakeControl(ControlInput{State: liveState(s), Now: now, Pending: true, Shooting: osmo.ShutterStopRecording})
	if c.ShootTitle != "Stopping…" || c.Shutter.Enabled {
		t.Errorf("stopping: %+v", c)
	}
}

func TestControlUnknownShowsDash(t *testing.T) {
	c := MakeControl(ControlInput{State: osmo.State{Camera: cam()}, Now: now})
	if c.BatteryText != "—" || c.SpaceLeft != "—" || c.ModeText != "—" || c.VideoText != "—" || c.Pill.Text != "Not connected" {
		t.Errorf("no status: %+v", c)
	}
	c = MakeControl(ControlInput{State: liveState(video), Now: now})
	if c.SpaceLeft != "1 h 0 m" || c.VideoText != "4K 60fps" || c.Pill.Text != "Bluetooth · ready" {
		t.Errorf("live: %+v", c)
	}
}

func TestPairSheet(t *testing.T) {
	st := osmo.State{Camera: cam(), Control: osmo.ControlOpening, Op: &osmo.Operation{ID: 3, Kind: osmo.OpSync,
		Phase: osmo.PhaseConnectingRemote, Approval: &osmo.Approval{Code: 4821, Until: now.Add(34 * time.Second)}}}
	p := MakePairSheet(st, SheetNone, now.Add(-26*time.Second), now)
	if p.State != SheetWaiting || p.Code != "4821" || p.LeftText != "Waiting for the camera · 0:34" || p.Left < 0.56 || p.Left > 0.57 {
		t.Errorf("waiting: %+v", p)
	}
	if p := MakePairSheet(osmo.State{Camera: cam()}, SheetDeclined, now, now); p.Title != "The camera declined" {
		t.Errorf("declined: %+v", p)
	}
	if p := MakePairSheet(osmo.State{Camera: cam()}, SheetTimedOut, now, now); p.Title != "The camera didn't answer" {
		t.Errorf("timed out: %+v", p)
	}
	if PairFailure(osmo.ErrRemoteRejected) != SheetDeclined || PairFailure(osmo.ErrInUse) != SheetNone {
		t.Error("PairFailure")
	}
}
