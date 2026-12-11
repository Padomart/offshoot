package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/demo"
	"github.com/Padomart/offshoot/internal/model"
)

// These tests run the app's view and logic in a ui.Tester against the core and
// its simulated camera (osmotest), sped up. The core's goroutines post to the
// tester, whose frames run the posts on the test goroutine.

func newTestApp(t *testing.T, o demo.Options) (*App, *ui.Tester) {
	t.Helper()
	a, tt, _ := newTestAppWith(t, o, nil)
	return a, tt
}

// newTestAppWith is newTestApp with the config changed by set, and the demo.
func newTestAppWith(t *testing.T, o demo.Options, set func(*Config)) (*App, *ui.Tester, *demo.Demo) {
	t.Helper()
	if o.Scale == 0 {
		o.Scale = 0.02
	}
	d, err := demo.New(o)
	if err != nil {
		t.Fatal(err)
	}
	var a *App
	var ctx *ui.Context // the first tester's: another view made later must not take the posts
	post := func(fn func()) { ctx.Post(fn) }
	cfg := Config{
		Options:  osmo.Options{Transport: d.Transport, ConfigDir: d.ConfigDir},
		PrefsDir: d.PrefsDir, Demo: true, Version: "test", CoreVersion: "v0.4.0",
		IdleDisconnect: time.Minute,
		NewDecoder:     newFakeDecoder,
	}
	if set != nil {
		set(&cfg)
	}
	a, err = New(cfg, post)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 780, 1000)
	ctx = a.ui
	a.visible = true
	t.Cleanup(func() {
		done := false
		a.cleanup(func() { done = true })
		waitFor(t, tt, "cleanup", func() bool { return done })
		tt.Close()
		d.Close()
	})
	return a, tt, d
}

// waitFor runs frames until cond holds. The camera is simulated in real time
// (sped up), so this waits for its goroutines, not for the tester's clock; the
// limit only turns a hang into a failure.
func waitFor(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("waiting for %s; texts: %q", what, tt.Texts())
		}
		tt.Frame()
		time.Sleep(2 * time.Millisecond)
	}
	tt.Frame()
}

func (a *App) idle() bool {
	st := a.state.Peek()
	return !a.busy.Peek() && (st.Op == nil || st.Op.Kind == osmo.OpControl)
}

func TestSyncShowsTheEnd(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{})
	if err := tt.Click("Sync now"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the sync", func() bool { return a.syncEnd.Peek() != nil })
	for _, want := range []string{"Saved 13 files (214.7 MiB)", "Wi-Fi restored", "Not connected", "Sync new clips"} {
		if !tt.HasText(want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
	if st := a.state.Peek(); st.Link != osmo.LinkNone || st.WiFi != osmo.WiFiStateUsual || st.Op != nil {
		t.Errorf("after the sync: %+v", st)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding: %v", u)
	}
}

// A window opened in the middle of a sync draws it from the state.
func TestWindowOpenedMidSync(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{Scale: 0.2})
	a.syncNow(false)
	waitFor(t, tt, "downloading", func() bool {
		op := a.state.Peek().Op
		return op != nil && op.Phase == osmo.PhaseDownloading && op.Progress != nil && op.Progress.BytesPerSec > 0
	})
	late := ui.NewTester(a.view, 780, 1000)
	defer late.Close()
	late.Frame()
	for _, want := range []string{"SYNCING", "Wi-Fi session", "1 of 13 files", " MiB/s", " MiB of 214.7 MiB", "This computer is on the camera's Wi-Fi. Internet comes back as soon as the sync ends.", "+ 12 more"} {
		if !late.HasText(want) {
			t.Errorf("no %q in %q", want, late.Texts())
		}
	}
	a.cancel()
	waitFor(t, tt, "the cancel", func() bool { return a.syncEnd.Peek() != nil })
	if !tt.HasText("Canceled. Partial files resume next time.") || !tt.HasText("Wi-Fi restored") {
		t.Errorf("after cancel: %q", tt.Texts())
	}
}

// Control is suspended while a sync uses the camera's Wi-Fi, with the reason
// shown, and live again afterwards.
func TestControlSuspendedBySync(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{})
	a.tab.Set(TabCamera)
	waitFor(t, tt, "control", func() bool { return a.state.Peek().Control == osmo.ControlLive && a.state.Peek().Status != nil })
	if _, ok := tt.AccessByRole(ui.RoleButton, "Start recording"); !ok || !tt.HasText("Bluetooth · ready") {
		t.Fatalf("live control: %q", tt.Texts())
	}
	a.syncNow(false)
	waitFor(t, tt, "the suspension", func() bool { return a.state.Peek().Control == osmo.ControlSuspended })
	if !tt.HasText("Paused while Sync uses the camera's Wi-Fi") {
		t.Errorf("suspended: %q", tt.Texts())
	}
	if el, ok := tt.AccessByRole(ui.RoleButton, "Start recording"); !ok || !el.Disabled {
		t.Errorf("the shutter is not disabled while suspended: %+v", el)
	}
	if err := tt.Hover("Start recording"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if c := tt.Cursor(); c != s.CursorNotAllowed {
		t.Errorf("cursor over the disabled shutter: %v", c)
	}
	waitFor(t, tt, "the resume", func() bool { return a.idle() && a.state.Peek().Control == osmo.ControlLive })
	if el, ok := tt.AccessByRole(ui.RoleButton, "Start recording"); !ok || el.Disabled {
		t.Errorf("the shutter after the resume: %+v; texts %q", el, tt.Texts())
	}
	if tt.HasText("Last seen") {
		t.Errorf("a resumed link shows its status as old: %q", tt.Texts())
	}
}

func TestShutterAndMode(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{})
	a.tab.Set(TabCamera)
	waitFor(t, tt, "control", func() bool { return a.state.Peek().Control == osmo.ControlLive && a.state.Peek().Status != nil })
	if err := tt.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	// Until the camera's status confirms, the shutter says so and waits.
	if !a.state.Peek().Status.Recording {
		if el, ok := tt.AccessByRole(ui.RoleButton, "Starting…"); !ok || !el.Disabled || tt.HasText("Recording · press to stop") {
			t.Errorf("before the camera confirms: %+v; texts %q", el, tt.Texts())
		}
	}
	waitFor(t, tt, "recording", func() bool { s := a.state.Peek().Status; return s.Recording && !a.ctlPending.Peek() })
	if el, ok := tt.AccessByRole(ui.RoleRadio, "Photo"); !ok || !el.Disabled {
		t.Errorf("modes while recording: %+v", el)
	}
	if b := model.CanSync(a.state.Peek(), a.busy.Peek(), a.now.Peek()); b.Enabled || b.Reason != "The camera is recording — stop it first" {
		t.Errorf("sync while recording: %+v", b)
	}
	if !tt.HasText("REC 0:00:0") || !tt.HasText("Recording · press to stop") || !tt.HasText("Stop recording to change the mode") {
		t.Errorf("recording: %q", tt.Texts())
	}
	if err := tt.Click("Stop recording"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "stopped", func() bool { return !a.state.Peek().Status.Recording && !a.ctlPending.Peek() })
	if err := tt.Click("Photo"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "photo mode", func() bool { return a.state.Peek().Status.Mode == osmo.ModePhoto && !a.ctlPending.Peek() })
	if !tt.HasText("Take photo") {
		t.Errorf("photo mode: %q", tt.Texts())
	}
}

func TestInUseByAnotherOsmoSync(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{BusyFor: time.Hour})
	if err := tt.Click("Sync now"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the refusal", func() bool { return a.inUse.Peek() != "" && !a.busy.Peek() })
	if !tt.HasText("In use by another osmo-sync") || !tt.HasText("Try again") || !tt.HasText("Another osmo-sync (PID") {
		t.Errorf("in use: %q", tt.Texts())
	}
	if tt.HasText("Something went wrong") || tt.HasText("camera is busy") {
		t.Errorf("an error dump: %q", tt.Texts())
	}
	a.tab.Set(TabCamera)
	waitFor(t, tt, "control refused", func() bool { return a.ctlCancel == nil })
	shutter := "Shutter"
	if st := a.state.Peek().Status; st != nil { // seen by the other osmo-sync
		shutter = model.ShutterLabel(st.ShutterAction())
	}
	if el, ok := tt.AccessByRole(ui.RoleButton, shutter); !ok || !el.Disabled {
		t.Errorf("shutter %q while in use: %+v; texts %q", shutter, el, tt.Texts())
	}
}

func TestApprovalShowsCode(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{Approval: time.Hour})
	a.tab.Set(TabCamera)
	waitFor(t, tt, "the approval", func() bool { return a.state.Peek().Op != nil && a.state.Peek().Op.Approval != nil })
	ap := a.state.Peek().Op.Approval
	a.now.Set(ap.Until.Add(-30 * time.Second))
	tt.Frame()
	if !tt.HasText("Confirm on your camera") || !tt.HasText("Waiting for the camera · 0:30") || !tt.HasText(fourDigits(ap.Code)) {
		t.Errorf("approval: %q", tt.Texts())
	}
	a.now.Set(ap.Until.Add(time.Second))
	tt.Frame()
	if !tt.HasText("Time is up") {
		t.Errorf("expired: %q", tt.Texts())
	}
}

func TestDenied(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{Deny: true})
	a.tab.Set(TabCamera)
	waitFor(t, tt, "the refusal", func() bool { return a.ctlProblem.Peek().Title != "" })
	if !tt.HasText("The camera declined") || !tt.HasText("Try again") || !a.sheetOpen.Peek() {
		t.Errorf("denied: %q", tt.Texts())
	}
	// Close leaves the Camera view's own reason and Connect.
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.sheetOpen.Peek() || !tt.HasText("The camera declined this computer") || !tt.HasText("Connect") {
		t.Errorf("after Close: %q", tt.Texts())
	}
}

// Cancel on the sheet while the camera waits cancels what waits.
func TestApprovalCancel(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{Approval: time.Hour})
	a.tab.Set(TabCamera)
	waitFor(t, tt, "the approval", func() bool { return a.sheetOpen.Peek() })
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the cancel", func() bool { return a.ctlCancel == nil && a.state.Peek().Op == nil })
	if a.sheetOpen.Peek() || a.pairFail.Peek() != model.SheetNone {
		t.Errorf("sheet after Cancel: open %v, fail %v", a.sheetOpen.Peek(), a.pairFail.Peek())
	}
}

// Leaving the Files view gives the camera's Wi-Fi back.
func TestFilesReleaseOnLeave(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{})
	a.tab.Set(TabFiles)
	tt.Frame()
	if err := tt.Click("Connect and list files"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the list", func() bool { return a.listed.Peek() && !a.busy.Peek() })
	if st := a.state.Peek(); st.Link != osmo.LinkMedia || st.WiFi != osmo.WiFiStateCamera {
		t.Fatalf("held session: %+v", st)
	}
	if !tt.HasText("49 on the camera") {
		t.Errorf("list: %q", tt.Texts())
	}
	a.tab.Set(TabSync)
	waitFor(t, tt, "the release", func() bool { st := a.state.Peek(); return st.Link == osmo.LinkNone && st.WiFi == osmo.WiFiStateUsual })
}

func TestDownloadSelected(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{})
	a.tab.Set(TabFiles)
	a.listFiles()
	waitFor(t, tt, "the list", func() bool { return a.listed.Peek() && !a.busy.Peek() })
	var want []string
	for _, r := range a.files.Peek() {
		if !r.Done && len(want) < 2 {
			want = append(want, r.Path)
			a.sel.Add(r.Path)
		}
	}
	tt.Frame()
	if !tt.HasText("2 selected") {
		t.Errorf("selection: %q", tt.Texts())
	}
	if err := tt.Click("Download"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "the download", func() bool { return a.filesEnd.Peek() != nil })
	if !tt.HasText("Saved 2 files") {
		t.Errorf("download: %q", tt.Texts())
	}
	for _, r := range a.files.Peek() {
		for _, p := range want {
			if r.Path == p && !r.Done {
				t.Errorf("%s not marked downloaded", r.Name)
			}
		}
	}
	if n := len(a.sel.PeekKeys()); n != 0 || tt.HasText("2 selected") {
		t.Errorf("saved files still selected: %d", n)
	}
	if st := a.state.Peek(); st.Link != osmo.LinkMedia {
		t.Errorf("the session was not kept for the view: %+v", st)
	}
}

func fourDigits(n int) string {
	s := "0000" + itoa(n)
	return s[len(s)-4:]
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// Settings shows its cards, and the login switch is disabled in demo.
func TestSettingsPane(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{})
	a.tab.Set(TabSettings)
	tt.Frame()
	for _, want := range []string{"Camera to use", "Temporary demo folder", "Start at login", "Unofficial, not affiliated with DJI."} {
		if !tt.HasText(want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
	if el, ok := tt.AccessByRole(ui.RoleSwitch, "Start at login"); !ok || !el.Disabled {
		t.Errorf("login switch in demo: %+v, %v", el, ok)
	}
}

// The tray's panel says what the app does and why Sync now can't.
func TestTrayPanel(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{})
	pt := ui.NewTester(func() { a.trayPanel(&tray{a: a}) }, 300, 400)
	pt.Frame()
	if el, ok := pt.AccessByRole(ui.RoleButton, "Sync now"); !ok || el.Disabled || !pt.HasText("Open Offshoot") || !pt.HasText("Quit Offshoot") {
		t.Errorf("idle panel: %+v %q", el, pt.Texts())
	}
	a.syncNow(false)
	waitFor(t, tt, "the download", func() bool { op := a.state.Peek().Op; return op != nil && op.Phase == osmo.PhaseDownloading })
	pt.Frame()
	if el, ok := pt.AccessByRole(ui.RoleButton, "Sync now"); !ok || !el.Disabled || !pt.HasText("Sync: ") {
		t.Errorf("syncing panel: %+v %q", el, pt.Texts())
	}
}

// A sync the camera declined after asking: the sheet's Try again syncs again.
func TestPairTryAgainRepeats(t *testing.T) {
	a, tt := newTestApp(t, demo.Options{})
	again := false
	r := &running{kind: osmo.OpSync, done: make(chan struct{}), outcome: &model.Outcome{}}
	a.op, a.retry, a.apSeen = r, func() { again = true }, true
	a.busy.Set(true)
	a.finish(opDone{r: r, err: fmt.Errorf("pairing: %w", osmo.ErrRemoteRejected)})
	tt.Frame()
	if !a.sheetOpen.Peek() || !tt.HasText("The camera declined") {
		t.Fatalf("no sheet: %q", tt.Texts())
	}
	if err := tt.Click("Try again"); err != nil {
		t.Fatal(err)
	}
	if !again || a.sheetOpen.Peek() {
		t.Errorf("Try again: repeated %v, sheet open %v", again, a.sheetOpen.Peek())
	}
}
