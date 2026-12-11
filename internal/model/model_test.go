package model

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
)

var now = time.Date(2026, 12, 10, 15, 0, 0, 0, time.Local)

func cam() *osmo.CameraInfo {
	return &osmo.CameraInfo{ID: "AB12CD", Name: "OsmoAction", Model: "OsmoAction5Pro", Paired: true,
		LastSync: now.Add(-2 * time.Hour)}
}

func TestNewer(t *testing.T) {
	cur := osmo.State{Version: 5}
	for _, c := range []struct {
		v        uint64
		snapshot bool
		want     bool
	}{
		{4, false, false}, {5, false, false}, {6, false, true},
		{4, true, false}, {5, true, true}, {6, true, true},
	} {
		if got := Newer(cur, osmo.State{Version: c.v}, c.snapshot); got != c.want {
			t.Errorf("Newer(5, %d, snapshot %v) = %v", c.v, c.snapshot, got)
		}
	}
}

func TestPrettyModel(t *testing.T) {
	for in, want := range map[string]string{
		"OsmoAction5Pro": "Osmo Action 5 Pro",
		"OsmoPocket3":    "Osmo Pocket 3",
		"":               "",
	} {
		if got := PrettyModel(in); got != want {
			t.Errorf("PrettyModel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAge(t *testing.T) {
	for d, want := range map[time.Duration]string{
		10 * time.Second: "just now",
		time.Minute:      "1 minute ago",
		5 * time.Minute:  "5 minutes ago",
		3 * time.Hour:    "3 hours ago",
		72 * time.Hour:   "3 days ago",
	} {
		if got := Age(now.Add(-d), now); got != want {
			t.Errorf("Age(%v) = %q, want %q", d, got, want)
		}
	}
}

// The header of a window opened with no link: the camera and the battery
// another run saw, with its age.
func TestHeaderIdleWithOldStatus(t *testing.T) {
	st := osmo.State{Version: 3, Camera: cam(), Link: osmo.LinkNone, WiFi: osmo.WiFiStateUsual, Control: osmo.ControlClosed,
		Status: &osmo.KnownStatus{CameraStatus: osmo.CameraStatus{Battery: 64}, Seen: now.Add(-5 * time.Minute)}}
	h := MakeHeader(st, now)
	if h.Name != "OsmoAction" || h.Model != "Osmo Action 5 Pro" {
		t.Errorf("name %q model %q", h.Name, h.Model)
	}
	if h.Battery != 64 || h.BatteryText != "64%" || h.BatteryAge != "as of 5 minutes ago" {
		t.Errorf("battery %d %q %q", h.Battery, h.BatteryText, h.BatteryAge)
	}
	if h.Link.Text != "Not connected" || h.WiFi.Text != "Wi-Fi: your network" || h.Op.Text != "Idle" || h.Progress != -1 {
		t.Errorf("link %q wifi %q op %q progress %v", h.Link.Text, h.WiFi.Text, h.Op.Text, h.Progress)
	}
	if !strings.HasPrefix(h.LastSync, "Last sync: ") || !strings.HasSuffix(h.LastSync, "(2 hours ago)") {
		t.Errorf("last sync %q", h.LastSync)
	}
}

func TestHeaderNoCamera(t *testing.T) {
	h := MakeHeader(osmo.State{}, now)
	if h.Name != "No camera paired yet" || h.Battery != -1 || h.BatteryText != "unknown" || h.LastSync != "Last sync: never" {
		t.Errorf("%+v", h)
	}
}

// A window opened in the middle of a sync draws it from the state alone.
func TestHeaderAndTransferMidSync(t *testing.T) {
	st := osmo.State{Version: 21, Camera: cam(), Link: osmo.LinkMedia, WiFi: osmo.WiFiStateCamera, Control: osmo.ControlSuspended,
		Op: &osmo.Operation{ID: 7, Kind: osmo.OpSync, Phase: osmo.PhaseDownloading, Progress: &osmo.Progress{
			FilesDone: 2, FilesTotal: 5, BytesDone: 100 << 20, BytesTotal: 400 << 20,
			File: "DJI_0003.MP4", FileDone: 10 << 20, FileSize: 40 << 20, BytesPerSec: 55 << 20,
		}},
		Status: &osmo.KnownStatus{CameraStatus: osmo.CameraStatus{Battery: 80}, Seen: now.Add(-time.Minute)}}
	h := MakeHeader(st, now)
	if h.Op.Text != "Sync: downloading" || h.Progress != 0.25 {
		t.Errorf("op %q progress %v", h.Op.Text, h.Progress)
	}
	if h.Link.Text != "Wi-Fi session" || h.WiFi.Tone != Warn || !strings.Contains(h.WiFi.Text, "no internet") {
		t.Errorf("link %q wifi %+v", h.Link.Text, h.WiFi)
	}
	tr := MakeTransfer(st, osmo.OpSync)
	want := Transfer{Active: true, Phase: "downloading", Overall: 0.25, OverallText: "100.0 MiB of 400.0 MiB",
		FilesText: "File 3 of 5", File: "DJI_0003.MP4", FileFrac: 0.25, FileText: "10.0 MiB of 40.0 MiB", Speed: "55.0 MiB/s"}
	if tr != want {
		t.Errorf("transfer\n got %+v\nwant %+v", tr, want)
	}
	if other := MakeTransfer(st, osmo.OpPull); other.Active {
		t.Errorf("a pull view shows the sync: %+v", other)
	}
}

func TestTransferBeforePlan(t *testing.T) {
	st := osmo.State{Op: &osmo.Operation{Kind: osmo.OpSync, Phase: osmo.PhaseJoiningWiFi}}
	tr := MakeTransfer(st, osmo.OpSync)
	if !tr.Active || tr.Phase != "joining the camera's Wi-Fi…" || tr.Overall != -1 || tr.Speed != "" {
		t.Errorf("%+v", tr)
	}
}

func TestOpLine(t *testing.T) {
	live := &osmo.Operation{Kind: osmo.OpControl, Phase: osmo.PhaseLive}
	if l, p := OpLine(live); l.Text != "Idle" || p != -1 {
		t.Errorf("a live control link is shown as %q", l.Text)
	}
	appr := &osmo.Operation{Kind: osmo.OpControl, Phase: osmo.PhaseConnectingRemote, Approval: &osmo.Approval{Code: 42}}
	if l, _ := OpLine(appr); l.Text != "Camera control: waiting for you to confirm on the camera" {
		t.Errorf("approval: %q", l.Text)
	}
	unknown := &osmo.Operation{Kind: "thumbnail", Phase: "rendering"}
	if l, _ := OpLine(unknown); l.Text != "thumbnail: rendering" {
		t.Errorf("unknown kind and phase (open enums): %q", l.Text)
	}
}

func TestWiFiLine(t *testing.T) {
	if l := WiFiLine(osmo.WiFiStateUnknown); l.Tone != Bad || !strings.Contains(l.Text, "not restored") {
		t.Errorf("%+v", l)
	}
	if l := WiFiLine("teleporting"); l.Text != "Wi-Fi: teleporting" {
		t.Errorf("open enum: %+v", l)
	}
}

func TestEndSuccess(t *testing.T) {
	o := &Outcome{Kind: osmo.OpSync, WiFiTouched: true, Summary: osmo.PullSummary{Saved: 5, SavedBytes: 214 << 20, Skipped: 3}}
	e := MakeEnd(o, osmo.State{WiFi: osmo.WiFiStateUsual})
	if !e.Shown || e.Title != (Line{"Saved 5 files (214.0 MiB)", Good}) || e.WiFi != (Line{"Wi-Fi restored", Good}) {
		t.Errorf("%+v", e)
	}
	if len(e.Lines) != 1 || e.Lines[0] != "3 files were already there" {
		t.Errorf("lines %q", e.Lines)
	}
	inUse := fmt.Errorf("camera is busy: another osmo-sync (PID 3) is using the camera: %w", osmo.ErrInUse)
	if e := MakeEnd(&Outcome{Kind: osmo.OpSync, Err: inUse}, osmo.State{}); e.Shown {
		t.Errorf("a sync refused as in use shows an end: %+v", e)
	}
	if e := MakeEnd(&Outcome{Kind: osmo.OpSync}, osmo.State{}); e.Title.Text != "Nothing new to download" || e.WiFi.Text != "" {
		t.Errorf("nothing new, Wi-Fi untouched: %+v", e)
	}
}

func TestEndFailures(t *testing.T) {
	restore := fmt.Errorf("leaving the camera network: %w", osmo.ErrWiFiRestore)
	e := MakeEnd(&Outcome{Kind: osmo.OpSync, Err: restore, WiFiTouched: true, WiFiErr: "networksetup failed"}, osmo.State{WiFi: osmo.WiFiStateUnknown})
	if e.Title.Tone != Bad || e.Problem.Title != "Could not restore your Wi-Fi" || e.Problem.Hint == "" {
		t.Errorf("restore failure: %+v", e)
	}
	if e.WiFi != (Line{"Wi-Fi was not restored: networksetup failed", Bad}) {
		t.Errorf("wifi %+v", e.WiFi)
	}

	e = MakeEnd(&Outcome{Kind: osmo.OpSync, Err: fmt.Errorf("sync: %w", osmo.ErrNoSyncHistory)}, osmo.State{})
	if !e.OfferAll || e.Title.Tone != Warn || e.WiFi.Text != "" {
		t.Errorf("no history: %+v", e)
	}

	e = MakeEnd(&Outcome{Kind: osmo.OpSync, Err: fmt.Errorf("x: %w", osmo.ErrIncomplete), WiFiTouched: true,
		Summary: osmo.PullSummary{Saved: 1, Failed: []string{"A.MP4", "B.MP4"}}}, osmo.State{WiFi: osmo.WiFiStateUsual})
	if e.Problem.Title != "Some files did not finish" || len(e.Lines) != 1 || !strings.Contains(e.Lines[0], "2 files did not finish (A.MP4, B.MP4)") || e.WiFi.Tone != Good {
		t.Errorf("incomplete: %+v", e)
	}
}

func TestEndCanceled(t *testing.T) {
	e := MakeEnd(&Outcome{Kind: osmo.OpSync, Err: fmt.Errorf("sync: %w", context.Canceled), WiFiTouched: true}, osmo.State{WiFi: osmo.WiFiStateUsual})
	if e.Title.Text != "Canceled. Partial files resume next time." || e.WiFi.Text != "Wi-Fi restored" {
		t.Errorf("%+v", e)
	}
}

func TestDescribeInUse(t *testing.T) {
	err := fmt.Errorf("camera is busy: another osmo-sync (PID 812) is using the camera: %w", osmo.ErrInUse)
	if !IsInUse(err) {
		t.Fatal("not in use")
	}
	p := Describe(fmt.Errorf("sync: %w", err))
	if p.Title != "In use by another osmo-sync" || !strings.HasPrefix(p.Detail, "Another osmo-sync (PID 812)") {
		t.Errorf("%+v", p)
	}
}

func TestCanSync(t *testing.T) {
	idle := osmo.State{Camera: cam(), Control: osmo.ControlLive, Op: &osmo.Operation{Kind: osmo.OpControl, Phase: osmo.PhaseLive}}
	if b := CanSync(idle, false, now); !b.Enabled {
		t.Errorf("idle with a live control link: %+v", b)
	}
	if b := CanSync(idle, true, now); b.Enabled || b.Reason == "" {
		t.Errorf("busy: %+v", b)
	}
	rec := idle
	rec.Status = &osmo.KnownStatus{CameraStatus: osmo.CameraStatus{Recording: true}, Seen: now, Live: true}
	if b := CanSync(rec, false, now); b.Enabled || b.Reason != "The camera is recording — stop it first" {
		t.Errorf("recording: %+v", b)
	}
	old := osmo.State{Camera: cam(), Control: osmo.ControlClosed}
	old.Status = &osmo.KnownStatus{CameraStatus: osmo.CameraStatus{Recording: true}, Seen: now.Add(-10 * time.Minute)}
	if b := CanSync(old, false, now); !b.Enabled {
		t.Errorf("a recording seen 10 minutes ago does not block: %+v", b)
	}
	held := idle
	held.Link = osmo.LinkMedia
	if b := CanSync(held, false, now); b.Enabled {
		t.Errorf("a held session: %+v", b)
	}
}

func TestDescribeDatalinkLocalNetwork(t *testing.T) {
	err := fmt.Errorf("datalink: no handshake on udp/9004: %w", osmo.ErrDatalink)
	defer func(g string) { goos = g }(goos)
	goos = "darwin"
	p := Describe(err)
	if p.Kind != "datalink_unavailable" || !strings.Contains(p.Hint, "Local Network") || p.Title == "" {
		t.Errorf("macOS: %+v", p)
	}
	goos = "linux"
	if p := Describe(err); strings.Contains(p.Hint, "Local Network") {
		t.Errorf("Linux hint: %q", p.Hint)
	}
}
