package app

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/Padomart/osmo-sync/pkg/osmo/video"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/demo"
	"github.com/Padomart/offshoot/internal/model"
)

// fakeDecoder turns every frame into a small grey picture, on every system:
// the simulated camera's frames carry no picture a real decoder could take.
type fakeDecoder struct {
	mu      sync.Mutex
	decoded int
	closed  bool
}

func newFakeDecoder() (video.Decoder, error) { return &fakeDecoder{}, nil }

func (d *fakeDecoder) Decode(f osmo.Frame) (video.Picture, bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return video.Picture{}, false, errors.New("closed")
	}
	d.decoded++
	const w, h = 64, 36
	y, uv := make([]byte, w*h), make([]byte, w*h/2)
	for i := range y {
		y[i] = 120
	}
	for i := range uv {
		uv[i] = 128
	}
	return video.Picture{Width: w, Height: h, Format: video.NV12, Planes: [3][]byte{y, uv}, Strides: [3]int{w, w}, Seq: f.Seq}, true, nil
}

func (d *fakeDecoder) Latest() (video.Picture, bool) { return video.Picture{}, false }

func (d *fakeDecoder) Close() error {
	d.mu.Lock()
	d.closed = true
	d.mu.Unlock()
	return nil
}

func noDecoder() (video.Decoder, error) { return nil, video.ErrNoDecoder }

// cameraTab shows the Camera tab and waits for Bluetooth control.
func cameraTab(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	a.tab.Set(TabCamera)
	waitFor(t, tt, "control", func() bool { return a.state.Peek().Control == osmo.ControlLive && a.state.Peek().Status != nil })
}

// startLiveView clicks Start live view and waits for the picture.
func startLiveView(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("Start live view"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the picture", func() bool {
		return a.livePicture.Peek() && a.liveStatus.Peek() && a.state.Peek().LiveView == osmo.LiveRunning
	})
}

// liveOver waits until the live view ended and Wi-Fi is back.
func liveOver(t *testing.T, a *App, tt *ui.Tester, d *demo.Demo) {
	t.Helper()
	waitFor(t, tt, "the end of live view", func() bool {
		st := a.state.Peek()
		return a.live == nil && st.LiveView == osmo.LiveOff && st.WiFi == osmo.WiFiStateUsual && d.Transport.LiveSessions() == 0
	})
}

func hasAll(t *testing.T, tt *ui.Tester, what string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !tt.HasText(w) {
			t.Errorf("%s: no %q in %q", what, w, tt.Texts())
		}
	}
}

func TestLiveViewStartStop(t *testing.T) {
	a, tt, d := newTestAppWith(t, demo.Options{}, nil)
	cameraTab(t, a, tt)
	if d.Transport.LiveViews() != 0 {
		t.Fatal("live view started without the button")
	}
	hasAll(t, tt, "off", "Live view is off", "Start live view")
	startLiveView(t, a, tt)
	hasAll(t, tt, "on", "No internet while live view is on. It turns off after 2 minutes without use.",
		"Live · 36p", "Stop live view", "Wi-Fi · live view", "Video")
	if !d.Transport.OnCameraNetwork() || d.Transport.LiveSessions() != 1 {
		t.Errorf("camera network %v, sessions %d", d.Transport.OnCameraNetwork(), d.Transport.LiveSessions())
	}
	if s := model.TrayStatus(a.state.Peek(), "", time.Now()); s != "Live view on" {
		t.Errorf("tray: %q", s)
	}
	if el, ok := tt.AccessByRole(ui.RoleButton, "Start recording"); !ok || el.Disabled {
		t.Errorf("the shutter during live view: %+v %v", el, ok)
	}
	if err := tt.Click("Stop live view"); err != nil {
		t.Fatal(err)
	}
	liveOver(t, a, tt, d)
	hasAll(t, tt, "after Stop", "Live view is off")
	if tt.HasText("Live view stopped") || tt.HasText("No internet while live view is on.") {
		t.Errorf("after Stop: %q", tt.Texts())
	}
	waitFor(t, tt, "control back", func() bool { return a.state.Peek().Control == osmo.ControlLive })
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding: %v", u)
	}
}

// Every way live view ends by itself leaves a message on the panel.
func TestLiveViewEnds(t *testing.T) {
	for _, c := range []struct {
		name string
		o    demo.Options
		set  func(*Config)
		do   func(*demo.Demo)
		want []string
	}{
		{name: "camera_lost", do: func(d *demo.Demo) { d.Transport.StopVideo() },
			want: []string{"Lost the camera's picture", "Wi-Fi restored", "Start live view", "OK"}},
		{name: "wifi_lost", do: func(d *demo.Demo) { d.Transport.DropLive(errors.New("left the network")) },
			want: []string{"The camera's Wi-Fi dropped", "Wi-Fi restored"}},
		{name: "idle", set: func(c *Config) { c.LiveIdle = 400 * time.Millisecond },
			want: []string{"Live view turned off", "Nothing happened in the Camera tab for 2 minutes"}},
		{name: "max_duration", set: func(c *Config) { c.LiveMax = 600 * time.Millisecond },
			want: []string{"Live view turned off after 30 minutes"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, tt, d := newTestAppWith(t, c.o, c.set)
			cameraTab(t, a, tt)
			startLiveView(t, a, tt)
			if c.do != nil {
				c.do(d)
			}
			liveOver(t, a, tt, d)
			hasAll(t, tt, c.name, c.want...)
			if err := tt.Click("OK"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			hasAll(t, tt, c.name+" dismissed", "Live view is off")
		})
	}
}

func TestLiveViewStartFails(t *testing.T) {
	a, tt, d := newTestAppWith(t, demo.Options{LiveErr: errors.New("datalink refused")}, nil)
	cameraTab(t, a, tt)
	if err := tt.Click("Start live view"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the failure", func() bool { return a.live == nil && a.liveEnd.Peek() != nil && a.state.Peek().Op != nil })
	liveOver(t, a, tt, d)
	hasAll(t, tt, "start failed", "Couldn't start live view", "datalink refused", "Wi-Fi restored")
}

// Record, photo and mode go over the live view; a recording outlives it.
func TestControlDuringLiveView(t *testing.T) {
	a, tt, d := newTestAppWith(t, demo.Options{}, nil)
	cameraTab(t, a, tt)
	startLiveView(t, a, tt)
	before := len(d.Transport.Commands())
	if err := tt.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Starting…") {
		t.Errorf("no Starting… while the camera confirms: %q", tt.Texts())
	}
	waitFor(t, tt, "recording", func() bool { return !a.ctlPending.Peek() && a.state.Peek().Status.Recording })
	hasAll(t, tt, "recording in live view", "REC 0:00:0", "Stop recording to change the mode")
	if cmds := d.Transport.Commands()[before:]; !slices.Contains(cmds, "record start") {
		t.Errorf("commands: %q", cmds)
	}
	if b := model.CanSync(a.state.Peek(), a.busy.Peek(), time.Now()); b.Enabled {
		t.Errorf("Sync now while recording: %+v", b)
	}
	// Live view ends; the recording goes on, its status over Bluetooth again.
	d.Transport.StopVideo()
	liveOver(t, a, tt, d)
	hasAll(t, tt, "ended while recording", "Lost the camera's picture", "The camera is still recording. Stop it with the shutter.")
	waitFor(t, tt, "control back", func() bool {
		st := a.state.Peek()
		return st.Control == osmo.ControlLive && st.Status != nil && st.Status.Recording
	})
	if err := tt.Click("Stop recording"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "stopped", func() bool { return !a.ctlPending.Peek() && !a.state.Peek().Status.Recording })
	d.Transport.StartVideo()

	// A photo and a mode change during live view.
	startLiveView(t, a, tt)
	a.setMode(osmo.ModePhoto)
	waitFor(t, tt, "photo mode", func() bool { return !a.ctlPending.Peek() && a.state.Peek().Status.Mode == osmo.ModePhoto })
	if err := tt.Click("Take photo"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the photo", func() bool { return !a.ctlPending.Peek() })
	if p := a.ctlProblem.Peek(); p.Detail != "" {
		t.Fatalf("photo: %+v", p)
	}
	cmds := strings.Join(d.Transport.Commands(), ",")
	if !strings.Contains(cmds, "mode photo") || !strings.Contains(cmds, "photo") {
		t.Errorf("commands: %s", cmds)
	}
	waitFor(t, tt, "the preview again", func() bool { return a.state.Peek().LiveView == osmo.LiveRunning && a.live != nil })
}

// The preview pauses while the camera saves a photo: "Saving photo…", not lost.
func TestLiveViewSavingPhoto(t *testing.T) {
	a, tt, _ := newTestAppWith(t, demo.Options{Scale: 1}, nil)
	cameraTab(t, a, tt)
	a.setMode(osmo.ModePhoto)
	waitFor(t, tt, "photo mode", func() bool { return !a.ctlPending.Peek() && a.state.Peek().Status.Mode == osmo.ModePhoto })
	startLiveView(t, a, tt)
	a.shutter()
	waitFor(t, tt, "Saving photo…", func() bool { return tt.HasText("Saving photo…") })
	waitFor(t, tt, "the preview again", func() bool { return a.state.Peek().LiveView == osmo.LiveRunning && !a.ctlPending.Peek() })
	if a.live == nil || tt.HasText("Saving photo…") {
		t.Errorf("after the photo: live %v, %q", a.live != nil, tt.Texts())
	}
}

// Sync now and Files ask before ending live view; no ends it, yes has the
// operation end it.
func TestLiveViewConflicts(t *testing.T) {
	a, tt, d := newTestAppWith(t, demo.Options{}, nil)
	cameraTab(t, a, tt)
	startLiveView(t, a, tt)

	a.syncNow(false) // as the tray does
	tt.Frame()
	hasAll(t, tt, "sync asked", "Stop live view and sync?", "Stop and sync")
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.live == nil || a.op != nil || tt.HasText("Stop live view and sync?") {
		t.Fatalf("after Cancel: live %v op %v", a.live != nil, a.op != nil)
	}
	a.syncNow(false)
	tt.Frame()
	if err := tt.Click("Stop and sync"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the sync", func() bool { return a.syncEnd.Peek() != nil })
	if o := a.syncEnd.Peek(); o.Err != nil {
		t.Fatalf("sync: %v", o.Err)
	}
	if a.tab.Peek() != TabSync || a.live != nil || d.Transport.LiveSessions() != 0 {
		t.Errorf("after the sync: tab %d, live %v", a.tab.Peek(), a.live != nil)
	}
	if e := a.liveEnd.Peek(); e == nil || e.Reason != osmo.EndMediaOperation {
		t.Errorf("live view's end: %+v", e)
	}

	// Files: asks, and stays on Camera until yes.
	cameraTab(t, a, tt)
	startLiveView(t, a, tt)
	a.tab.Set(TabFiles)
	tt.Frame()
	tt.Frame()
	if a.tab.Peek() != TabCamera || a.live == nil {
		t.Fatalf("Files while live: tab %d, live %v", a.tab.Peek(), a.live != nil)
	}
	hasAll(t, tt, "files asked", "Stop live view and list files?")
	if err := tt.Click("Stop and list files"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the list", func() bool { return a.listed.Peek() && !a.busy.Peek() })
	if a.tab.Peek() != TabFiles || a.live != nil {
		t.Errorf("after the list: tab %d, live %v", a.tab.Peek(), a.live != nil)
	}
	if o := a.filesEnd.Peek(); o == nil || o.Err != nil {
		t.Errorf("list: %+v", o)
	}
}

// Leaving the Camera tab or hiding the window ends live view, with Wi-Fi back.
func TestLeavingEndsLiveView(t *testing.T) {
	a, tt, d := newTestAppWith(t, demo.Options{}, nil)
	cameraTab(t, a, tt)
	startLiveView(t, a, tt)
	a.tab.Set(TabSettings)
	liveOver(t, a, tt, d)
	a.tab.Set(TabCamera)
	tt.Frame()
	hasAll(t, tt, "back on Camera", "Live view stopped", "It stops when you leave the Camera tab")

	waitFor(t, tt, "control", func() bool { return a.state.Peek().Control == osmo.ControlLive })
	startLiveView(t, a, tt)
	a.hidden()
	liveOver(t, a, tt, d)
	a.shown()
	tt.Frame()
	hasAll(t, tt, "after hiding", "It stops when the window closes")
}

// Activity in the Camera tab keeps live view alive past its idle timeout.
func TestLiveViewKeptAlive(t *testing.T) {
	old := touchEvery
	touchEvery = 0
	t.Cleanup(func() { touchEvery = old })
	a, tt, _ := newTestAppWith(t, demo.Options{}, func(c *Config) { c.LiveIdle = 500 * time.Millisecond })
	cameraTab(t, a, tt)
	startLiveView(t, a, tt)
	for end := time.Now().Add(1500 * time.Millisecond); time.Now().Before(end); {
		if err := tt.Hover("Stop live view"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Hover("Battery"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		time.Sleep(50 * time.Millisecond)
	}
	if a.live == nil || a.state.Peek().LiveView != osmo.LiveRunning {
		t.Fatalf("live view ended while the pointer moved: %+v", a.liveEnd.Peek())
	}
	waitFor(t, tt, "the idle end", func() bool { e := a.liveEnd.Peek(); return e != nil && e.Reason == osmo.EndIdle })
}

// Without a decoder, Start live view is disabled and says why; Bluetooth
// control still works.
func TestNoDecoder(t *testing.T) {
	a, tt, d := newTestAppWith(t, demo.Options{}, func(c *Config) { c.NewDecoder = noDecoder })
	cameraTab(t, a, tt)
	el, ok := tt.AccessByRole(ui.RoleButton, "Start live view")
	if !ok || !el.Disabled {
		t.Errorf("Start live view: %+v %v", el, ok)
	}
	hasAll(t, tt, "no decoder", "Live view isn't available on this system yet")
	a.startLive()
	if a.live != nil || d.Transport.LiveViews() != 0 {
		t.Fatal("live view started without a decoder")
	}
	if err := tt.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "recording", func() bool { return !a.ctlPending.Peek() && a.state.Peek().Status.Recording })
	a.tab.Set(TabSettings)
	tt.Frame()
	hasAll(t, tt, "settings", "Turn off when unused for", "Live view isn't available on this system yet")
}

// The idle timeout is a setting, stored with the others and used by the next
// live view.
func TestLiveIdleSetting(t *testing.T) {
	a, tt, d := newTestAppWith(t, demo.Options{}, nil)
	a.tab.Set(TabSettings)
	tt.Frame()
	hasAll(t, tt, "settings", "Live view", "Turn off when unused for", "2 minutes")
	a.liveIdleSel.Set("10 minutes")
	a.chooseLiveIdle()
	if a.prefs.LiveIdleMinutes != 10 || a.liveIdle.Peek() != 10 {
		t.Fatalf("prefs: %+v", a.prefs)
	}
	cameraTab(t, a, tt)
	startLiveView(t, a, tt)
	hasAll(t, tt, "notice", "It turns off after 10 minutes without use.")
	_ = d
}

// Quitting ends live view and restores Wi-Fi before the app goes.
func TestQuitEndsLiveView(t *testing.T) {
	a, tt, d := newTestAppWith(t, demo.Options{}, nil)
	cameraTab(t, a, tt)
	startLiveView(t, a, tt)
	if !a.holdsCamera() {
		t.Fatal("live view does not hold the camera")
	}
	done := false
	a.cleanup(func() { done = true })
	waitFor(t, tt, "cleanup", func() bool { return done })
	if d.Transport.LiveSessions() != 0 || d.Transport.OnCameraNetwork() || a.live != nil {
		t.Errorf("after quit: sessions %d, on camera %v, live %v", d.Transport.LiveSessions(), d.Transport.OnCameraNetwork(), a.live != nil)
	}
	if e := a.liveEnd.Peek(); e == nil || e.Reason != osmo.EndUser || e.Cause != model.StopQuit {
		t.Errorf("end: %+v", e)
	}
}

// While the camera records, Sync now does not offer to end live view: the
// core would end it, then refuse the sync.
func TestNoSyncQuestionWhileRecording(t *testing.T) {
	a, tt, d := newTestAppWith(t, demo.Options{}, nil)
	cameraTab(t, a, tt)
	startLiveView(t, a, tt)
	if err := tt.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "recording", func() bool { return !a.ctlPending.Peek() && a.state.Peek().Status.Recording })
	a.syncNow(false)
	tt.Frame()
	if a.confirmOpen.Peek() || a.op != nil || a.live == nil || a.live.stopping || d.Transport.LiveSessions() != 1 {
		t.Fatalf("Sync now while recording in live view: asked %v, op %v, live %v", a.confirmOpen.Peek(), a.op != nil, a.live != nil)
	}
	// The question was open when the recording started: yes does nothing.
	if err := tt.Click("Stop recording"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "stopped", func() bool { return !a.ctlPending.Peek() && !a.state.Peek().Status.Recording })
	a.syncNow(false)
	tt.Frame()
	a.shutter() // the dialog covers the window; the camera's own button would do
	waitFor(t, tt, "recording again", func() bool { return !a.ctlPending.Peek() && a.state.Peek().Status.Recording })
	a.confirmed()
	tt.Frame()
	if a.op != nil || a.live == nil || a.live.stopping {
		t.Fatalf("yes while recording: op %v, live %v", a.op != nil, a.live != nil)
	}
}
