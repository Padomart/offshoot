package model

import (
	"testing"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
)

func TestFriendlyPath(t *testing.T) {
	for _, c := range []struct{ path, want string }{
		{"~/Movies/Osmo", "Movies › Osmo"},
		{"/Users/ann/Movies/Osmo", "Movies › Osmo"},
		{"/Users/ann", "ann"},
		{"/Users/ann/a/b/c/d", "a › … › c › d"},
		{"/Volumes/SSD/Footage/Osmo", "Footage › Osmo"},
		{"/tmp/x/offshoot-demo-1/dest", "Temporary demo folder"},
		{"", "—"},
	} {
		if got := FriendlyPath(c.path, "/Users/ann", "/tmp/x"); got != c.want {
			t.Errorf("FriendlyPath(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}

func TestWiFiNotice(t *testing.T) {
	sync := &osmo.Operation{Kind: osmo.OpSync, Phase: osmo.PhaseDownloading}
	for _, c := range []struct {
		name string
		st   osmo.State
		want string
	}{
		{"usual", osmo.State{WiFi: osmo.WiFiStateUsual}, ""},
		{"sync", osmo.State{WiFi: osmo.WiFiStateCamera, Link: osmo.LinkMedia, Op: sync}, "This computer is on the camera's Wi-Fi. Internet comes back as soon as the sync ends."},
		{"files", osmo.State{WiFi: osmo.WiFiStateCamera, Link: osmo.LinkMedia}, "This computer stays on the camera's Wi-Fi until you leave Files or 2 minutes pass."},
		{"joining", osmo.State{WiFi: osmo.WiFiStateJoining, Op: sync}, "This computer is joining the camera's Wi-Fi. No internet until it's back on your network."},
		{"restoring", osmo.State{WiFi: osmo.WiFiStateRestoring}, "This computer is going back to your Wi-Fi network…"},
		{"unknown", osmo.State{WiFi: osmo.WiFiStateUnknown}, "This computer may still be on the camera's Wi-Fi. If there's no internet, pick your network in the system's Wi-Fi settings."},
	} {
		if got := WiFiNotice(c.st, 2*time.Minute, 5*time.Minute); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCameraCardUnknownShowsDash(t *testing.T) {
	c := MakeCameraCard(osmo.State{Camera: cam()}, now)
	if c.BatteryText != "—" || c.Battery != -1 || c.Free != "— free" || c.Link != "Not connected" {
		t.Errorf("no status: %+v", c)
	}
	st := osmo.State{Camera: cam(), Control: osmo.ControlLive, Status: &osmo.KnownStatus{
		CameraStatus: osmo.CameraStatus{Battery: 78, StorageFreeMB: 42189, Recording: true}, Seen: now, Live: true}}
	c = MakeCameraCard(st, now)
	if c.BatteryText != "78%" || c.Free != "41.2 GiB free" || c.Link != "Bluetooth" || !c.Recording || c.Stale {
		t.Errorf("live: %+v", c)
	}
}

func TestSyncCard(t *testing.T) {
	st := osmo.State{Op: &osmo.Operation{Kind: osmo.OpSync, Phase: osmo.PhaseJoiningWiFi}}
	if c := MakeSyncCard(st, osmo.OpSync); c.Downloading || c.Hero == "" || c.Overall != -1 {
		t.Errorf("joining: %+v", c)
	}
	st.Op = &osmo.Operation{Kind: osmo.OpSync, Phase: osmo.PhaseDownloading, Progress: &osmo.Progress{
		FilesDone: 0, FilesTotal: 13, BytesDone: 33 << 20, BytesTotal: 214 << 20,
		File: "DJI_0133_D.MP4", FileDone: 30 << 20, FileSize: 150 << 20, BytesPerSec: 27 << 20,
	}}
	c := MakeSyncCard(st, osmo.OpSync)
	if c.Hero != "1 of 13 files" || c.Done != "33.0 MiB" || c.Total != "214.0 MiB" || c.Speed != "27.0 MiB/s" ||
		c.ETA != "About 7 s left" || c.FileState != "Downloading 20%" || c.More != 12 || c.FileSize != "150.0 MiB" {
		t.Errorf("downloading: %+v", c)
	}
	if c := MakeSyncCard(osmo.State{}, osmo.OpSync); c.Hero != "" {
		t.Errorf("idle: %+v", c)
	}
}

func TestETA(t *testing.T) {
	for d, want := range map[time.Duration]string{
		200 * time.Millisecond:         "About 1 s left",
		42 * time.Second:               "About 42 s left",
		3*time.Minute + 20*time.Second: "About 3 min left",
		2*time.Hour + 5*time.Minute:    "About 2 h 5 min left",
	} {
		if got := ETA(d); got != want {
			t.Errorf("ETA(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestSyncHero(t *testing.T) {
	if h := MakeSyncHero(osmo.State{}, now); h.Title != "No camera paired yet" {
		t.Errorf("no camera: %+v", h)
	}
	c := cam()
	c.LastSync = time.Time{}
	if h := MakeSyncHero(osmo.State{Camera: c}, now); h.Title != "Sync new clips" || h.Sub != "Not synced from this computer yet" {
		t.Errorf("never synced: %+v", h)
	}
}

func TestFileFilters(t *testing.T) {
	v := osmo.File{Name: "DJI_1_D.MP4", Kind: osmo.KindVideo, Storage: osmo.StorageSD, Ext: "MP4", Duration: 42 * time.Second, Size: 3 << 20, Taken: now}
	p := osmo.File{Name: "DJI_2_D.JPG", Kind: osmo.KindPhoto, Storage: osmo.StorageInternal, Ext: "JPG"}
	if !FileMatches(v, ShowVideos, StorageSD, "dji_1") || FileMatches(v, ShowPhotos, StorageAll, "") || FileMatches(p, ShowAll, StorageSD, "") {
		t.Error("filters")
	}
	if !FileMatches(v, ShowAll, StorageAll, "dec 10") {
		t.Errorf("date filter: %q", FileDate(v))
	}
	if !BothStorages([]osmo.File{v, p}) || BothStorages([]osmo.File{v}) {
		t.Error("both storages")
	}
	if FileBadge(v) != "0:42" || FileBadge(p) != "JPG" || FileSize(p) != "—" {
		t.Errorf("badge %q %q size %q", FileBadge(v), FileBadge(p), FileSize(p))
	}
	if n, sz := SelectionText([]osmo.File{v, v}); n != "2 selected" || sz != "6.0 MiB" {
		t.Errorf("selection %q %q", n, sz)
	}
	rec := osmo.State{Control: osmo.ControlLive, Status: &osmo.KnownStatus{CameraStatus: osmo.CameraStatus{Recording: true}, Seen: now, Live: true}}
	if b := CanDownload(rec, false, 2, now); b.Enabled || b.Reason != "The camera is recording — stop it first" {
		t.Errorf("download while recording: %+v", b)
	}
	if b := CanDownload(osmo.State{}, false, 0, now); b.Enabled || b.Reason == "" {
		t.Errorf("nothing chosen: %+v", b)
	}
}

func TestTrayRecording(t *testing.T) {
	st := osmo.State{Camera: cam(), Link: osmo.LinkControl, Control: osmo.ControlLive,
		Status: &osmo.KnownStatus{CameraStatus: osmo.CameraStatus{Mode: osmo.ModeVideo, Recording: true, RecordTime: 70 * time.Second}, Seen: now.Add(-2 * time.Second), Live: true}}
	tr := MakeTray(st, "", false, now)
	if !tr.Recording || tr.RecLine != "Recording · 0:01:12" || tr.Sync.Enabled || tr.Sync.Reason != "The camera is recording — stop it first" {
		t.Errorf("recording: %+v", tr)
	}
	st.Status.Recording = false
	if tr := MakeTray(st, "", false, now); tr.Recording || tr.RecLine != "" || tr.Progress != -1 {
		t.Errorf("not recording: %+v", tr)
	}
}

func TestFileCardMeta(t *testing.T) {
	f := osmo.File{Size: 154_250_000, Taken: time.Date(2026, 12, 10, 15, 28, 0, 0, time.UTC)}
	if got := FileCardMeta(f, 24); got != "147 MiB · Dec 10 · 15:28" {
		t.Errorf("24-hour: %q", got)
	}
	if got := FileCardMeta(f, 12); got != "147 MiB · Dec 10 · 3:28 PM" {
		t.Errorf("12-hour: %q", got)
	}
	small := osmo.File{Size: 2_900_000, SizeHint: 0, Taken: f.Taken}
	if got := FileCardMeta(small, 24); got != "2.8 MiB · Dec 10 · 15:28" {
		t.Errorf("small: %q", got)
	}
	if got := compactSize("~4.2 GiB"); got != "~4.2 GiB" {
		t.Errorf("approx small: %q", got)
	}
	if got := compactSize("~153.9 MiB"); got != "~154 MiB" {
		t.Errorf("approx big: %q", got)
	}
}

func TestFilterFindsEitherClock(t *testing.T) {
	f := osmo.File{Name: "DJI_1.MP4", Taken: time.Date(2026, 12, 10, 15, 28, 0, 0, time.UTC)}
	for _, q := range []string{"15:28", "3:28 pm", "dec 10"} {
		if !FileMatches(f, ShowAll, StorageAll, q) {
			t.Errorf("%q not found", q)
		}
	}
}
