package model

import (
	"context"
	"errors"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"

	L "github.com/Padomart/offshoot/locales"
)

// LivePhase is what the Camera view's live view frame shows.
type LivePhase int

const (
	LiveOff         LivePhase = iota // the explainer and Start live view
	LiveUnavailable                  // no decoder on this system: Start is disabled
	LiveStarting                     // waking the camera, joining its Wi-Fi
	LiveWaiting                      // the datalink is up, no picture yet
	LiveOn                           // the picture
	LiveSaving                       // the preview pauses while the camera saves a photo
	LiveChanging                     // the preview pauses for a mode change
	LiveStalled                      // no picture for a second, for no known reason
	LiveEnding                       // closing the datalink, restoring Wi-Fi
	LiveEnded                        // how the last live view ended, and Start again
)

// StopCause is why the app stopped a live view (reason user).
type StopCause int

const (
	StopNone     StopCause = iota
	StopButton             // Stop live view
	StopLeftTab            // the user left the Camera tab
	StopHidden             // the window was hidden or closed
	StopQuit               // the app quits
	StopConflict           // a sync or the file list ends it (the user said yes)
)

// LiveEnd is how a live view ended, or why it did not start.
type LiveEnd struct {
	// StartErr: StartLiveView failed with Err.
	StartErr bool
	Reason   osmo.EndReason
	Err      error
	Cause    StopCause // set when the app stopped it
	// Recording: the camera was recording when it ended; it goes on.
	Recording bool
	// WiFiTouched: this computer joined the camera's Wi-Fi; WiFiErr is why
	// restoring it failed, "" if it worked.
	WiFiTouched bool
	WiFiErr     string
	IdleMinutes int // the idle timeout it ran with
}

// LiveInput is what the live view frame depends on besides the core's state.
type LiveInput struct {
	State osmo.State
	Now   time.Time
	// Available: this system has a decoder.
	Available bool
	// Running: the app runs a live view, from Start until it ended; Stopping:
	// the app asked it to end.
	Running, Stopping bool
	// Picture: a picture has been shown; Height is its height in pixels.
	Picture bool
	Height  int
	// End is how the last live view ended (nil: none, or dismissed).
	End *LiveEnd
	// Busy: the app runs an operation; InUse: another osmo-sync holds the
	// camera (its message).
	Busy  bool
	InUse string
	// PhotoAt and ModeAt are when the app last sent a photo or a mode
	// change: a stall soon after is the camera saving or switching.
	PhotoAt, ModeAt time.Time
	// IdleMinutes is the idle timeout of a live view started now.
	IdleMinutes int
}

// Live is the live view frame and what goes with it.
type Live struct {
	Phase LivePhase
	// Dark: the frame shows the picture area (dark), with Stop.
	Dark bool
	// Title, Body, Hint and Detail: the panel's text (off, unavailable,
	// ended); Tone colors the title.
	Title, Body, Hint, Detail string
	Tone                      Tone
	// Extra lines under an end: the recording goes on, Wi-Fi restored or not.
	Extra []Line
	Start Button
	// Dismiss: the end can be put away (back to the off panel).
	Dismiss bool
	// Status is said over the picture while it is not live ("Saving photo…"),
	// "" while it is.
	Status string
	// Quality ("Live · 720p") and Mode ("Video · 4K 60fps") label the picture.
	Quality, Mode string
}

// liveGrace: a stall this soon after a photo or a mode change is the camera
// saving or switching (the core allows 10 s for it before giving up).
const liveGrace = 10 * time.Second

// LiveControl reports whether a live view carries camera control: its
// datalink is up, from the first frame awaited until it ends. Record, photo
// and mode go over it then, while the Bluetooth link is suspended.
func LiveControl(st osmo.State) bool {
	if st.Op == nil || st.Op.Kind != osmo.OpLiveView {
		return false
	}
	switch st.LiveView {
	case osmo.LiveWaitingKeyframe, osmo.LiveRunning, osmo.LiveStalled:
		return true
	}
	return false
}

// MakeLive maps the live view for the Camera view.
func MakeLive(in LiveInput) Live {
	st := in.State
	l := Live{Start: Button{Label: L.LiveStart(), Enabled: true}}
	if !in.Running {
		l.Phase = LiveOff
		l.Title, l.Body = L.LiveOffTitle(), L.LiveOffBody()
		switch {
		case !in.Available:
			l.Phase = LiveUnavailable
			l.Start.Enabled, l.Start.Reason = false, L.LiveUnavailable()
		case in.InUse != "":
			l.Start.Enabled, l.Start.Reason = false, L.ErrInUse()
		case in.Busy || st.Op != nil && st.Op.Kind != osmo.OpControl:
			l.Start.Enabled, l.Start.Reason = false, L.ReasonOpRunning()
		case st.Link == osmo.LinkMedia:
			l.Start.Enabled, l.Start.Reason = false, L.ReasonSessionOpen()
		}
		if in.Available && in.End != nil {
			endLines(&l, *in.End, st)
		}
		return l
	}
	l.Dark = true
	if s := st.Status; s != nil && StatusLive(st) {
		l.Mode = ModeName(s.Mode)
		if s.ModeParams != "" {
			l.Mode = L.ModeWithParams(ModeName(s.Mode), s.ModeParams)
		}
	}
	if in.Picture && in.Height > 0 {
		l.Quality = L.LiveQuality(in.Height)
	}
	stalled := func() {
		switch {
		case in.Now.Sub(in.PhotoAt) < liveGrace:
			l.Phase, l.Status = LiveSaving, L.LiveSaving()
		case in.Now.Sub(in.ModeAt) < liveGrace:
			l.Phase, l.Status = LiveChanging, L.LiveChanging()
		default:
			l.Phase, l.Status = LiveStalled, L.LiveStalled()
		}
	}
	switch {
	case in.Stopping || st.LiveView == osmo.LiveEnding:
		l.Phase, l.Status = LiveEnding, L.LiveEnding()
	case st.Op == nil || st.Op.Kind != osmo.OpLiveView || st.LiveView == osmo.LiveStarting || st.LiveView == osmo.LiveOff || st.LiveView == "":
		l.Phase, l.Status = LiveStarting, L.LiveStarting()
		if op := st.Op; op != nil && op.Kind == osmo.OpLiveView && op.Phase != osmo.PhaseStarting {
			l.Status = L.LiveStartingPhase(PhaseName(op))
		}
	case st.LiveView == osmo.LiveWaitingKeyframe:
		l.Phase, l.Status = LiveWaiting, L.LiveWaiting()
		if in.Picture { // a mode change restarts the stream from a keyframe
			stalled()
		}
	case st.LiveView == osmo.LiveStalled:
		stalled()
	default:
		l.Phase = LiveOn
		if !in.Picture { // frames arrive, none decoded yet
			l.Phase, l.Status = LiveWaiting, L.LiveWaiting()
		}
	}
	return l
}

// endLines says how a live view ended and what to do. Stops the user asked
// for say nothing, but leaving the tab or the window, which ends it as a
// side effect.
func endLines(l *Live, e LiveEnd, st osmo.State) {
	set := func(title, body string, tone Tone) {
		l.Phase, l.Title, l.Body, l.Tone, l.Dismiss = LiveEnded, title, body, tone, true
	}
	if e.StartErr {
		if errors.Is(e.Err, context.Canceled) || osmo.ErrorKind(e.Err) == "canceled" || IsInUse(e.Err) {
			if e.Cause == StopLeftTab {
				set(L.LiveStoppedTitle(), L.LiveStoppedTab(), Neutral)
			}
			return // stopped while starting, or the in-use notice says it
		}
		p := Describe(e.Err)
		set(L.LiveStartFailed(), p.Title, Bad)
		l.Hint, l.Detail = p.Hint, p.Detail
	} else {
		switch e.Reason {
		case osmo.EndUser:
			switch e.Cause {
			case StopLeftTab:
				set(L.LiveStoppedTitle(), L.LiveStoppedTab(), Neutral)
			case StopHidden:
				set(L.LiveStoppedTitle(), L.LiveStoppedWindow(), Neutral)
			default:
				return
			}
		case osmo.EndCanceled:
			return
		case osmo.EndIdle:
			set(L.LiveIdleTitle(), L.LiveIdleBody(max(e.IdleMinutes, 1)), Neutral)
		case osmo.EndMaxDuration:
			set(L.LiveMaxTitle(), L.LiveMaxBody(), Neutral)
		case osmo.EndCameraLost:
			set(L.LiveLostTitle(), L.LiveLostBody(), Bad)
		case osmo.EndWiFiLost:
			set(L.LiveWifiLostTitle(), L.LiveWifiLostBody(), Bad)
		case osmo.EndMediaOperation:
			set(L.LiveStoppedTitle(), L.LiveStoppedMedia(), Neutral)
		default:
			set(L.LiveErrorTitle(), L.LiveErrorBody(), Bad)
			if e.Err != nil {
				if h := osmo.Hint(e.Err); h != "" {
					l.Hint = h
				}
			}
		}
		if e.Err != nil && l.Detail == "" {
			l.Detail = e.Err.Error()
		}
	}
	if e.Recording {
		l.Extra = append(l.Extra, Line{L.LiveStillRecording(), Warn})
	}
	switch {
	case e.WiFiErr != "" || e.WiFiTouched && st.WiFi == osmo.WiFiStateUnknown:
		msg := e.WiFiErr
		if msg == "" {
			msg = L.WifiUnknown()
		}
		l.Extra = append(l.Extra, Line{L.WifiNotRestored(msg), Bad})
	case e.WiFiTouched:
		l.Extra = append(l.Extra, Line{L.WifiRestored(), Good})
	}
}
