package model

import (
	"fmt"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"

	L "github.com/Padomart/offshoot/locales"
)

// Control is the camera control view.
type Control struct {
	// Live: commands can be sent (the control link is live).
	Live bool
	// Notice says why control is not available, or what it waits for; "" when
	// it is live and nothing stands in the way.
	Notice Line
	// Connect: offer to open the control link (it is closed).
	Connect bool

	HaveStatus bool   // a status is known (live or seen earlier)
	StatusAge  string // "" while live, else how old the status is
	Mode       osmo.CameraMode
	ModeLine   string // "Video · 4K 60fps"
	StateLine  string // "idle", "capturing"
	Left       string // "12345 MB free · 0:21:14 of video left"
	Battery    int    // -1 if unknown
	Recording  bool
	// RecTime is the recording's length now: the camera's count, moved on by the
	// time since that status was seen (the camera reports it about once a second).
	RecTime  time.Duration
	Overheat bool // too hot to record

	Shutter Button
	Modes   Button // the mode picker
}

// ControlInput is what the control view depends on besides the core's state.
type ControlInput struct {
	State osmo.State
	Now   time.Time
	// Pending names the command the app is sending ("" if none): between the
	// click and the core's phase change, so that a second click cannot slip in.
	Pending bool
	// InUse is the message of a current ErrInUse ("" if none).
	InUse string
}

// MakeControl maps the state to the control view.
func MakeControl(in ControlInput) Control {
	st := in.State
	c := Control{Battery: -1, Live: st.Control == osmo.ControlLive}
	if s := st.Status; s != nil {
		c.HaveStatus = true
		c.Mode = s.Mode
		c.ModeLine = ModeName(s.Mode)
		if s.ModeParams != "" {
			c.ModeLine = L.ModeWithParams(ModeName(s.Mode), s.ModeParams)
		}
		c.StateLine = StateName(s.State)
		c.Left = L.FreeAndLeft(osmo.HumanBytes(int64(s.StorageFreeMB)<<20), s.Left())
		c.Battery = s.Battery
		c.Recording = s.Recording
		c.Overheat = s.Overheat >= 2
		if s.Recording {
			c.RecTime = s.RecordTime
			if s.Live && in.Now.After(s.Seen) {
				c.RecTime += in.Now.Sub(s.Seen)
			}
		}
		if !StatusLive(st) {
			c.StatusAge = L.LastSeen(Age(s.Seen, in.Now))
		}
	}

	c.Notice, c.Connect = controlNotice(in)
	reason := c.Notice.Text
	shutter := L.ShutterGeneric()
	if s := st.Status; s != nil {
		shutter = ShutterLabel(s.ShutterAction())
	}
	c.Shutter = Button{Label: shutter}
	c.Modes = Button{Label: L.ModeLabel()}
	if reason != "" {
		c.Shutter.Reason, c.Modes.Reason = reason, reason
		return c
	}
	s := st.Status
	switch {
	case s == nil:
		c.Shutter.Reason = L.ReasonNoStatus()
		c.Modes.Reason = c.Shutter.Reason
	case in.Pending || st.Op != nil && st.Op.Phase == osmo.PhaseCommand:
		c.Shutter.Reason, c.Modes.Reason = L.ReasonSending(), L.ReasonSending()
	case s.Asleep:
		c.Shutter.Reason, c.Modes.Reason = L.ReasonAsleep(), L.ReasonAsleep()
	default:
		c.Shutter.Enabled, c.Modes.Enabled = true, true
		switch {
		case s.Recording:
			c.Modes.Enabled, c.Modes.Reason = false, L.ReasonStopToChangeMode()
		case s.Busy():
			c.Shutter.Enabled, c.Shutter.Reason = false, L.ReasonCameraBusy()
			c.Modes.Enabled, c.Modes.Reason = false, L.ReasonCameraBusy()
		}
		if !s.Recording && c.Shutter.Enabled {
			switch {
			case s.Overheat >= 2:
				c.Shutter.Enabled, c.Shutter.Reason = false, L.ReasonTooHot()
			case s.CountsPhotos() && s.PhotosLeft <= 0 && s.StorageFreeMB <= 0,
				!s.CountsPhotos() && s.StorageFreeMB <= 0:
				c.Shutter.Enabled, c.Shutter.Reason = false, L.ReasonNoStorage()
			}
		}
	}
	return c
}

// controlNotice says why the control link cannot take commands, and whether to
// offer opening it.
func controlNotice(in ControlInput) (Line, bool) {
	st := in.State
	if a := approvalOf(st); a != nil && st.Op.Kind == osmo.OpControl {
		return Line{L.ReasonApproval(), Warn}, false
	}
	switch st.Control {
	case osmo.ControlLive:
		return Line{}, false
	case osmo.ControlOpening:
		if st.Op != nil && st.Op.Kind == osmo.OpControl && st.Op.Phase == osmo.PhaseResumingControl {
			return Line{L.ReasonResuming(), Muted}, false
		}
		return Line{L.ReasonOpening(), Muted}, false
	case osmo.ControlSuspended:
		if st.Op != nil && st.Op.Kind != osmo.OpControl {
			return Line{L.ReasonSuspendedFor(OpKindName(st.Op.Kind)), Warn}, false
		}
		if st.Link == osmo.LinkMedia {
			return Line{L.ReasonSuspendedSession(), Warn}, false
		}
		return Line{L.ReasonSuspended(), Warn}, false
	}
	// Closed.
	switch {
	case in.InUse != "":
		return Line{L.ErrInUse(), Muted}, true // the banner above says the rest
	case st.Camera == nil:
		return Line{L.ReasonNoCamera(), Muted}, true
	}
	return Line{L.ReasonClosed(), Muted}, true
}

// ShutterLabel names what the shutter does.
func ShutterLabel(a osmo.ShutterAction) string {
	switch a {
	case osmo.ShutterTakePhoto:
		return L.ShutterPhoto()
	case osmo.ShutterStartRecording:
		return L.ShutterStart()
	case osmo.ShutterStopRecording:
		return L.ShutterStop()
	}
	return L.ShutterGeneric()
}

// Approval is the confirmation the camera waits for on its screen.
type Approval struct {
	Shown bool
	// Code is the number the camera shows, "" when it shows none (pairing for a
	// sync).
	Code string
	For  string        // the operation that waits: "Camera control", "Sync"
	Left time.Duration // until the camera gives up; 0 once that passed
	// LeftText is the countdown, or that the time is up and the app still waits
	// for the camera's answer.
	LeftText string
	Expired  bool
}

func approvalOf(st osmo.State) *osmo.Approval {
	if st.Op == nil {
		return nil
	}
	return st.Op.Approval
}

// MakeApproval maps a pending confirmation on the camera's screen.
func MakeApproval(st osmo.State, now time.Time) Approval {
	a := approvalOf(st)
	if a == nil {
		return Approval{}
	}
	out := Approval{Shown: true, For: OpKindName(st.Op.Kind)}
	if a.Code > 0 {
		out.Code = Code(a.Code)
	}
	out.Left = a.Until.Sub(now)
	if out.Left <= 0 {
		out.Left, out.Expired = 0, true
		out.LeftText = L.ApprovalExpired()
	} else {
		out.LeftText = L.ApprovalLeft(MinSec(out.Left))
	}
	return out
}

// Code writes a verification code as the camera shows it: four digits.
func Code(n int) string { return fmt.Sprintf("%04d", n) }

// MinSec writes a short duration as m:ss.
func MinSec(d time.Duration) string {
	sec := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

// TrayStatus is the first, disabled line of the tray menu.
func TrayStatus(st osmo.State, inUse string, now time.Time) string {
	switch {
	case inUse != "" && (st.Op == nil || st.Op.Kind == osmo.OpControl):
		return L.TrayInUse()
	case approvalOf(st) != nil:
		return L.TrayApproval()
	case st.WiFi == osmo.WiFiStateUnknown:
		return L.TrayWifiUnknown()
	}
	if op := st.Op; op != nil && !(op.Kind == osmo.OpControl && (op.Phase == osmo.PhaseLive || op.Phase == osmo.PhaseCommand)) {
		if p := OverallProgress(op.Progress); p >= 0 && op.Phase == osmo.PhaseDownloading {
			return L.TrayProgress(OpKindName(op.Kind), int(p*100))
		}
		return L.TrayBusy(OpKindName(op.Kind), PhaseName(op))
	}
	if s := st.Status; s != nil && s.Recording && (StatusLive(st) || now.Sub(s.Seen) <= time.Minute) {
		return L.TrayRecording()
	}
	if st.Camera == nil {
		return L.NoCamera()
	}
	return LastSync(st, now)
}
