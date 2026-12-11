package model

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
)

// liveViewState is a running live view: Bluetooth control suspended, the
// datalink up, the status from it.
func liveViewState(lv osmo.LiveState, s osmo.CameraStatus) osmo.State {
	return osmo.State{Camera: cam(), Link: osmo.LinkLive, WiFi: osmo.WiFiStateCamera, Control: osmo.ControlSuspended,
		Op: &osmo.Operation{ID: 5, Kind: osmo.OpLiveView, Phase: osmo.PhaseLive}, LiveView: lv, Status: liveStatus(s)}
}

func TestLiveOff(t *testing.T) {
	l := MakeLive(LiveInput{State: liveState(video), Now: now, Available: true})
	if l.Phase != LiveOff || l.Dark || !l.Start.Enabled || l.Title != "Live view is off" || l.Dismiss {
		t.Errorf("off: %+v", l)
	}
	l = MakeLive(LiveInput{State: liveState(video), Now: now})
	if l.Phase != LiveUnavailable || l.Start.Enabled || l.Start.Reason != "Live view isn't available on this system yet" {
		t.Errorf("no decoder: %+v", l)
	}
	sync := liveState(video)
	sync.Op = &osmo.Operation{Kind: osmo.OpSync, Phase: osmo.PhaseDownloading}
	if l := MakeLive(LiveInput{State: sync, Now: now, Available: true}); l.Start.Enabled || l.Start.Reason == "" {
		t.Errorf("during a sync: %+v", l.Start)
	}
	if l := MakeLive(LiveInput{State: liveState(video), Now: now, Available: true, InUse: "Another osmo-sync"}); l.Start.Enabled {
		t.Errorf("in use: %+v", l.Start)
	}
}

func TestLiveRunning(t *testing.T) {
	starting := liveState(video)
	starting.Op = &osmo.Operation{Kind: osmo.OpLiveView, Phase: osmo.PhaseJoiningWiFi}
	starting.LiveView = osmo.LiveStarting
	l := MakeLive(LiveInput{State: starting, Now: now, Available: true, Running: true})
	if l.Phase != LiveStarting || !l.Dark || l.Status != "Starting live view: joining the camera's Wi-Fi…" {
		t.Errorf("starting: %+v", l)
	}
	l = MakeLive(LiveInput{State: liveViewState(osmo.LiveWaitingKeyframe, video), Now: now, Available: true, Running: true})
	if l.Phase != LiveWaiting || l.Status != "Waiting for the picture…" {
		t.Errorf("waiting: %+v", l)
	}
	l = MakeLive(LiveInput{State: liveViewState(osmo.LiveRunning, video), Now: now, Available: true, Running: true, Picture: true, Height: 720})
	if l.Phase != LiveOn || l.Status != "" || l.Quality != "Live · 720p" || l.Mode != "Video · 4K 60fps" {
		t.Errorf("on: %+v", l)
	}
	// Frames come, none decoded yet.
	if l := MakeLive(LiveInput{State: liveViewState(osmo.LiveRunning, video), Now: now, Available: true, Running: true}); l.Phase != LiveWaiting {
		t.Errorf("no picture yet: %+v", l)
	}
	l = MakeLive(LiveInput{State: liveViewState(osmo.LiveRunning, video), Now: now, Available: true, Running: true, Picture: true, Stopping: true})
	if l.Phase != LiveEnding || !strings.HasPrefix(l.Status, "Stopping live view") {
		t.Errorf("stopping: %+v", l)
	}
}

// A stall is the camera saving a photo, or switching mode, when one was just
// sent; otherwise trouble.
func TestLiveStalled(t *testing.T) {
	st := liveViewState(osmo.LiveStalled, video)
	in := LiveInput{State: st, Now: now, Available: true, Running: true, Picture: true, Height: 720}
	in.PhotoAt = now.Add(-2 * time.Second)
	if l := MakeLive(in); l.Phase != LiveSaving || l.Status != "Saving photo…" {
		t.Errorf("saving: %+v", l)
	}
	in.PhotoAt, in.ModeAt = time.Time{}, now.Add(-time.Second)
	if l := MakeLive(in); l.Phase != LiveChanging || l.Status != "Changing mode…" {
		t.Errorf("mode: %+v", l)
	}
	in.ModeAt = now.Add(-time.Minute)
	if l := MakeLive(in); l.Phase != LiveStalled || l.Status == "" {
		t.Errorf("stalled: %+v", l)
	}
	// After a mode change the stream restarts from a keyframe.
	in.State, in.ModeAt = liveViewState(osmo.LiveWaitingKeyframe, video), now.Add(-time.Second)
	if l := MakeLive(in); l.Phase != LiveChanging {
		t.Errorf("waiting for the keyframe after a mode change: %+v", l)
	}
}

// Every way a live view ends says what happened and what to do; stops the
// user asked for say nothing.
func TestLiveEnds(t *testing.T) {
	idle := liveState(video)
	for _, c := range []struct {
		name  string
		end   LiveEnd
		title string
		body  string
	}{
		{"idle", LiveEnd{Reason: osmo.EndIdle, IdleMinutes: 5, WiFiTouched: true}, "Live view turned off", "Nothing happened in the Camera tab for 5 minutes"},
		{"max", LiveEnd{Reason: osmo.EndMaxDuration, WiFiTouched: true}, "Live view turned off after 30 minutes", "It never stays on longer"},
		{"camera_lost", LiveEnd{Reason: osmo.EndCameraLost, Err: errors.New("no picture from the camera for 3s"), WiFiTouched: true}, "Lost the camera's picture", "Check that the camera is on"},
		{"wifi_lost", LiveEnd{Reason: osmo.EndWiFiLost, Err: errors.New("the live-view datalink stopped"), WiFiTouched: true}, "The camera's Wi-Fi dropped", "Move closer"},
		{"error", LiveEnd{Reason: osmo.EndError, Err: errors.New("boom"), WiFiTouched: true}, "Live view stopped because of an error", "Start it again"},
		{"media", LiveEnd{Reason: osmo.EndMediaOperation, Cause: StopConflict, WiFiTouched: true}, "Live view stopped", "sync or list its files"},
		{"tab", LiveEnd{Reason: osmo.EndUser, Cause: StopLeftTab, WiFiTouched: true}, "Live view stopped", "leave the Camera tab"},
		{"window", LiveEnd{Reason: osmo.EndUser, Cause: StopHidden, WiFiTouched: true}, "Live view stopped", "the window closes"},
		{"start", LiveEnd{StartErr: true, Err: fmt.Errorf("join: %w", osmo.ErrWiFiJoin)}, "Couldn't start live view", "Could not join the camera's Wi-Fi"},
	} {
		l := MakeLive(LiveInput{State: idle, Now: now, Available: true, End: &c.end})
		if l.Phase != LiveEnded || l.Title != c.title || !strings.Contains(l.Body, c.body) || !l.Dismiss || !l.Start.Enabled {
			t.Errorf("%s: %+v", c.name, l)
		}
		if c.end.Err != nil && l.Detail == "" {
			t.Errorf("%s: no detail", c.name)
		}
		if c.end.WiFiTouched && (len(l.Extra) == 0 || l.Extra[len(l.Extra)-1].Text != "Wi-Fi restored") {
			t.Errorf("%s: extra %+v", c.name, l.Extra)
		}
	}
	for _, e := range []LiveEnd{
		{Reason: osmo.EndUser, Cause: StopButton},
		{Reason: osmo.EndCanceled, Cause: StopQuit},
		{StartErr: true, Err: fmt.Errorf("x: %w", context.Canceled), Cause: StopButton},
	} {
		if l := MakeLive(LiveInput{State: idle, Now: now, Available: true, End: &e}); l.Phase != LiveOff {
			t.Errorf("%+v: %+v", e, l)
		}
	}
	// The recording goes on, and a failed restore says so.
	e := LiveEnd{Reason: osmo.EndCameraLost, Recording: true, WiFiTouched: true, WiFiErr: "no network"}
	l := MakeLive(LiveInput{State: idle, Now: now, Available: true, End: &e})
	if len(l.Extra) != 2 || !strings.Contains(l.Extra[0].Text, "still recording") || l.Extra[1].Tone != Bad || !strings.Contains(l.Extra[1].Text, "no network") {
		t.Errorf("recording and restore: %+v", l.Extra)
	}
}

// During live view the controls work over its datalink, while the
// Bluetooth link is suspended.
func TestControlDuringLiveView(t *testing.T) {
	st := liveViewState(osmo.LiveRunning, video)
	if c := MakeControl(ControlInput{State: st, Now: now}); c.Shutter.Enabled || c.Shutter.Reason != "Waiting for the camera's status" {
		t.Errorf("before the live view's status: %+v", c.Shutter)
	}
	c := MakeControl(ControlInput{State: st, Now: now, LiveStatus: true})
	if !c.Live || c.Notice.Text != "" || !c.Shutter.Enabled || !c.Modes.Enabled || c.Pill.Text != "Wi-Fi · live view" {
		t.Errorf("control during live view: %+v", c)
	}
	starting := liveState(video)
	starting.Control = osmo.ControlSuspended
	starting.Op = &osmo.Operation{Kind: osmo.OpLiveView, Phase: osmo.PhaseJoiningWiFi}
	starting.LiveView = osmo.LiveStarting
	if c := MakeControl(ControlInput{State: starting, Now: now}); c.Shutter.Enabled || c.Notice.Text == "" {
		t.Errorf("control while live view starts: %+v", c)
	}
	if b := CanSync(st, false, now); !b.Enabled {
		t.Errorf("Sync now during live view (it asks): %+v", b)
	}
	rec := video
	rec.Recording = true
	if b := CanSync(liveViewState(osmo.LiveRunning, rec), false, now); b.Enabled {
		t.Errorf("Sync now while recording in live view: %+v", b)
	}
	if s := TrayStatus(st, "", now); s != "Live view on" {
		t.Errorf("tray: %q", s)
	}
	if n := WiFiNotice(st, time.Minute, 5*time.Minute); n != "No internet while live view is on. It turns off after 5 minutes without use." {
		t.Errorf("notice: %q", n)
	}
	if l := CardLink(st); l != "Live view" {
		t.Errorf("card: %q", l)
	}
}
