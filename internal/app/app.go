// Package app is Offshoot's desktop app: one window of MyGo native UI, a tray
// icon, and the glue between them and the osmo-sync core.
//
// Threading: signals and every field marked "main thread" are read and written
// on the main thread only. Goroutines (the event pump, operations, the control
// link) reach it through post. The core's events are the only way the UI learns
// what happens; the state it draws is the latest osmo.State, from StateChanged
// events or Client.State().
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/Padomart/osmo-sync/pkg/osmo/video"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	"github.com/Padomart/offshoot/internal/prefs"
	L "github.com/Padomart/offshoot/locales"
)

// Config is how main sets the app up.
type Config struct {
	// Options for the core's client; Events and Camera are set by the app.
	Options osmo.Options
	// PrefsDir holds the app's own settings.
	PrefsDir string
	// Demo: the camera is simulated (no login item, a note in the window).
	Demo bool
	// Version of the app and of the core, for About.
	Version, CoreVersion string
	// IdleDisconnect ends a media session left open (see osmo.Options).
	IdleDisconnect time.Duration
	// NewDecoder makes the live view's decoder (nil: the platform's,
	// video.NewDecoder). Tests give their own.
	NewDecoder func() (video.Decoder, error)
	// FrameFilter changes each live view frame before it is decoded (the demo
	// camera's frames carry no picture); nil for none.
	FrameFilter func(osmo.Frame) osmo.Frame
	// LiveMax ends a live view after this long (0: the core's 30 minutes);
	// LiveIdle, when set, replaces the idle timeout of Settings (tests).
	LiveMax, LiveIdle time.Duration
}

// App is the running app.
type App struct {
	cfg Config

	// post runs fn on the main thread (Window.Update; the tester's own in tests).
	post func(fn func())

	// Main thread.
	prefs       prefs.Prefs
	client      *osmo.Client
	events      chan osmo.Event
	gen         int            // the client's generation: a pump of an older one is ignored
	win         *mygo.Window   // nil while closed; main thread only
	loggedState string         // the state last noted in the log
	lastBounds  mygo.Rectangle // where the last window was
	mq          *mainQueue     // nil in tests
	ui          *ui.Context    // the window's, once its view is made
	tray        *tray
	op          *running
	ctl         *osmo.Control
	ctlCancel   context.CancelFunc // stops OpenControl while it waits
	visible     bool
	releaseEnd  bool   // disconnect the held media session when the operation ends
	retry       func() // what "Try again" does after ErrInUse
	// The pairing sheet: when the approval the camera waits for was first
	// seen (for the countdown), which operation waits, whether one was seen
	// in this attempt, and what Try again does after it failed.
	apUntil, apSince time.Time
	apKind           osmo.OpKind
	apSeen           bool
	pairRetry        func()
	quitting         bool
	cleaned          bool
	live             *liveRun // the live view, nil when none runs
	liveOK           bool     // this system has a decoder
	confirmThen      func()   // what yes in the confirmation does

	// Signals (main thread).
	state       *ui.Signal[osmo.State]
	now         *ui.Signal[time.Time]
	busy        *ui.Signal[bool]   // the app runs an operation
	inUse       *ui.Signal[string] // another osmo-sync holds the camera: its message
	tab         *ui.Signal[int]
	syncEnd     *ui.Signal[*model.Outcome]
	filesEnd    *ui.Signal[*model.Outcome]
	files       *ui.Signal[[]fileRow]
	listed      *ui.Signal[bool]
	sel         *ui.Set[string]
	showKind    *ui.Signal[int]    // Files: all, videos, photos
	showStore   *ui.Signal[int]    // Files: all storage, SD card, internal
	query       *ui.Signal[string] // Files: the filter's text
	ctlPending  *ui.Signal[bool]
	ctlShooting *ui.Signal[osmo.ShutterAction] // the shutter's action being sent
	ctlProblem  *ui.Signal[model.Problem]
	modeSel     *ui.Signal[int]
	dest        *ui.Signal[string]
	known       *ui.Signal[[]osmo.KnownCamera]
	cameraSel   *ui.Signal[string]
	menuBar     *ui.Signal[bool]
	atLogin     *ui.Signal[bool]
	settingErr  *ui.Signal[string]
	sheetOpen   *ui.Signal[bool]        // the pairing sheet shows
	pairFail    *ui.Signal[model.Sheet] // how the last approval failed, SheetNone if it did not
	// Live view.
	liveRunning  *ui.Signal[bool] // from Start until it ended
	liveStopping *ui.Signal[bool]
	livePicture  *ui.Signal[bool] // a picture was shown
	liveStatus   *ui.Signal[bool] // the live view reported the camera's status
	liveHeight   *ui.Signal[int]  // the picture's height
	liveBitmap   *ui.Signal[*ui.Bitmap]
	liveEnd      *ui.Signal[*model.LiveEnd]
	liveIdle     *ui.Signal[int]       // the idle timeout setting, minutes
	liveIdleSel  *ui.Signal[string]    // its picker's label
	photoAt      *ui.Signal[time.Time] // the last photo command
	modeAt       *ui.Signal[time.Time] // the last mode command
	confirmOpen  *ui.Signal[bool]      // "Stop live view and …?" shows
	confirmKind  *ui.Signal[conflict]
}

// Tabs, in the order the window shows them.
const (
	TabSync = iota
	TabFiles
	TabCamera
	TabSettings
)

// fileRow is a line of the file list; Path is its key.
type fileRow struct {
	osmo.File
	Done bool // already in the destination folder
}

// running is the operation the app runs (at most one).
type running struct {
	kind    osmo.OpKind
	cancel  context.CancelFunc
	done    chan struct{}
	outcome *model.Outcome
}

// opDone is the app's own message on the event channel: an operation it ran
// returned. It goes through the channel so that it reaches the main thread after
// every event the operation sent.
type opDone struct {
	r      *running
	result any
	err    error
}

func (opDone) Type() string { return "offshoot_op_done" }

// New makes the app and its client. It needs no running MyGo app: tests use it
// with a ui.Tester and post running callbacks in line.
func New(cfg Config, post func(func())) (*App, error) {
	p, err := prefs.Load(cfg.PrefsDir)
	if err != nil {
		return nil, err
	}
	a := &App{cfg: cfg, post: post, prefs: p}
	a.state = ui.NewSignalFunc(osmo.State{}, nil)
	a.now = ui.NewSignal(time.Now())
	a.busy = ui.NewSignal(false)
	a.inUse = ui.NewSignal("")
	a.tab = ui.NewSignal(TabSync)
	a.syncEnd = ui.NewSignalFunc[*model.Outcome](nil, nil)
	a.filesEnd = ui.NewSignalFunc[*model.Outcome](nil, nil)
	a.files = ui.NewSignalFunc([]fileRow(nil), nil)
	a.listed = ui.NewSignal(false)
	a.sel = ui.NewSet[string]()
	a.showKind = ui.NewSignal(model.ShowAll)
	a.showStore = ui.NewSignal(model.StorageAll)
	a.query = ui.NewSignal("")
	a.ctlPending = ui.NewSignal(false)
	a.ctlShooting = ui.NewSignal(osmo.ShutterAction(0))
	a.ctlProblem = ui.NewSignal(model.Problem{})
	a.modeSel = ui.NewSignal(-1)
	a.dest = ui.NewSignal("")
	a.known = ui.NewSignalFunc([]osmo.KnownCamera(nil), nil)
	a.cameraSel = ui.NewSignal("")
	a.menuBar = ui.NewSignal(p.MenuBarOnly)
	a.atLogin = ui.NewSignal(false)
	a.settingErr = ui.NewSignal("")
	a.sheetOpen = ui.NewSignal(false)
	a.pairFail = ui.NewSignal(model.SheetNone)
	a.liveRunning = ui.NewSignal(false)
	a.liveStopping = ui.NewSignal(false)
	a.livePicture = ui.NewSignal(false)
	a.liveStatus = ui.NewSignal(false)
	a.liveHeight = ui.NewSignal(0)
	a.liveBitmap = ui.NewSignalFunc[*ui.Bitmap](nil, nil)
	a.liveEnd = ui.NewSignalFunc[*model.LiveEnd](nil, nil)
	a.liveIdle = ui.NewSignal(p.LiveIdleMins())
	a.liveIdleSel = ui.NewSignal(L.SetLiveIdleChoice(p.LiveIdleMins()))
	a.photoAt = ui.NewSignal(time.Time{})
	a.modeAt = ui.NewSignal(time.Time{})
	a.confirmOpen = ui.NewSignal(false)
	a.confirmKind = ui.NewSignal(conflictNone)
	a.liveOK = a.liveAvailable()
	if err := a.newClient(); err != nil {
		return nil, err
	}
	return a, nil
}

// newClient makes the client for the chosen camera and starts its event pump.
// Nothing may use the previous client any more.
func (a *App) newClient() error {
	opts := a.cfg.Options
	opts.Camera = a.prefs.Camera
	opts.IdleDisconnect = a.cfg.IdleDisconnect
	events := make(chan osmo.Event, 16)
	opts.Events = events
	c, err := osmo.New(opts)
	if err != nil {
		return err
	}
	a.gen++
	a.client, a.events = c, events
	go a.pump(a.gen, c, events)
	a.state.Set(c.State()) // a new client starts its versions again
	a.loadSettings()
	return nil
}

// pump forwards the core's events to the main thread. The core blocks on every
// send, so it never stops reading.
func (a *App) pump(gen int, c *osmo.Client, events <-chan osmo.Event) {
	for e := range events {
		switch e := e.(type) {
		case osmo.StateChanged:
			a.post(func() { a.apply(gen, e.State, false) })
		case osmo.FileProgress, osmo.ListPage:
			// Progress changes the state without a StateChanged; State() has it.
			st := c.State()
			a.post(func() { a.apply(gen, st, true) })
		case osmo.WiFiConnecting:
			a.post(func() { a.wifiEvent(gen, true, "") })
		case osmo.WiFiRestored:
			a.post(func() { a.wifiEvent(gen, false, e.Err) })
		case osmo.Warning:
			log.Printf("core warning: %s", e.Message)
			a.post(func() { a.toast(e.Message) })
		case opDone:
			a.post(func() { a.finish(e) })
		case liveDone:
			a.post(func() { a.liveEnded(e) })
		case osmo.StatusReport:
			if osmo.OriginOf(e).OpKind == osmo.OpLiveView { // commands over the live view need its status
				a.post(func() { a.liveStatusSeen(gen) })
			}
		}
	}
}

// apply shows st if it is newer than what is shown.
func (a *App) apply(gen int, st osmo.State, snapshot bool) {
	if gen != a.gen || !model.Newer(a.state.Peek(), st, snapshot) {
		return
	}
	a.state.Set(st)
	a.logState(st)
	if s := st.Status; s != nil && !a.ctlPending.Peek() {
		a.modeSel.Set(modeIndex(s.Mode))
	}
	a.followApproval(st)
	if a.tray != nil {
		a.tray.update()
	}
}

// logState notes the state's coarse changes (not progress) in the log.
func (a *App) logState(st osmo.State) {
	op := "-"
	if st.Op != nil {
		op = fmt.Sprintf("%s/%s", st.Op.Kind, st.Op.Phase)
		if st.Op.Approval != nil {
			op += "/approval"
		}
	}
	s := fmt.Sprintf("link=%s wifi=%s control=%s op=%s", st.Link, st.WiFi, st.Control, op)
	if s != a.loggedState {
		a.loggedState = s
		log.Printf("state: %s", s)
	}
}

// refresh reads the client's state again: as the window shows, and after a
// status another osmo-sync saw (which changes State() without an event).
func (a *App) refresh() { a.apply(a.gen, a.client.State(), true) }

func (a *App) wifiEvent(gen int, joining bool, restoreErr string) {
	if gen != a.gen {
		return
	}
	if a.op == nil {
		if r := a.live; r != nil {
			if joining {
				r.wifiTouched = true
			} else {
				r.wifiErr = restoreErr
			}
		}
		return
	}
	o := a.op.outcome
	if joining {
		o.WiFiTouched = true
	} else {
		o.WiFiErr = restoreErr
	}
}

// start runs fn as the app's operation, unless one runs. fn runs on a goroutine
// of its own with the client of the moment; its result reaches finish.
func (a *App) start(kind osmo.OpKind, fn func(ctx context.Context, c *osmo.Client) (any, error)) bool {
	if a.op != nil || a.quitting {
		return false
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &running{kind: kind, cancel: cancel, done: make(chan struct{}), outcome: &model.Outcome{Kind: kind}}
	a.op = r
	a.busy.Set(true)
	log.Printf("op start: %s", kind)
	c, events := a.client, a.events
	go func() {
		defer close(r.done)
		res, err := fn(ctx, c)
		cancel()
		events <- opDone{r: r, result: res, err: err}
	}()
	return true
}

// finish ends the app's operation.
func (a *App) finish(d opDone) {
	r := d.r
	if a.op != r {
		return
	}
	a.op = nil
	a.busy.Set(false)
	if d.err != nil {
		log.Printf("op end: %s: %s: %v", r.kind, osmo.ErrorKind(d.err), d.err)
	} else {
		log.Printf("op end: %s: ok", r.kind)
	}
	o := r.outcome
	o.Err = d.err
	switch res := d.result.(type) {
	case osmo.PullSummary:
		o.Summary = res
	case pullDone:
		o.Summary = res.sum
		a.files.Set(res.rows)
		for _, r := range res.rows { // what was saved leaves the selection
			if r.Done && a.sel.PeekHas(r.Path) {
				a.sel.Delete(r.Path)
			}
		}
	case []fileRow:
		o.Files = len(res)
		a.files.Set(res)
		a.listed.Set(true)
		a.keepSelection(res)
	}
	retry := a.retry // noteInUse forgets it after other errors
	a.noteInUse(d.err, retry)
	a.pairEnded(d.err, retry)
	switch r.kind {
	case osmo.OpSync:
		a.syncEnd.Set(o)
	case osmo.OpList, osmo.OpPull:
		a.filesEnd.Set(o)
	}
	if a.releaseEnd {
		a.releaseEnd = false
		a.release()
	}
	a.liveSurvived()
	a.refresh()
	if a.tray != nil {
		a.tray.update()
	}
}

// noteInUse keeps the in-use notice as current as the last attempt: set by an
// ErrInUse, cleared by anything that got past the lock.
func (a *App) noteInUse(err error, retry func()) {
	switch {
	case model.IsInUse(err):
		a.inUse.Set(model.InUseDetail(err))
		a.retry = retry
	case errors.Is(err, osmo.ErrBusy):
	default:
		a.inUse.Set("")
		a.retry = nil
	}
}

// cancel stops the app's operation.
func (a *App) cancel() {
	if a.op != nil {
		a.op.cancel()
	}
}

// ---- Sync ----

// syncNow syncs what is new; all takes every file (the first sync). While
// live view runs it asks first, and a yes has the sync end it.
func (a *App) syncNow(all bool) {
	if a.liveConflict() {
		// Not while the camera records: the core would end live view, then
		// refuse the sync (osmo-sync#22). Sync now says why it is disabled.
		canSync := func() bool { return model.CanSync(a.state.Peek(), a.busy.Peek(), time.Now()).Enabled }
		if !canSync() {
			return
		}
		a.ask(conflictSync, func() {
			if a.op != nil || !canSync() || !a.endLiveFor() {
				return
			}
			a.syncWith(all, true)
			a.tab.Set(TabSync)
		})
		return
	}
	a.syncWith(all, false)
}

func (a *App) syncWith(all, endLive bool) {
	dest := a.destination()
	a.retry = func() { a.syncNow(all) }
	if a.start(osmo.OpSync, func(ctx context.Context, c *osmo.Client) (any, error) {
		return c.Sync(ctx, osmo.SyncOptions{Dest: dest, All: all, EndLiveView: endLive})
	}) {
		a.syncEnd.Set(nil)
	}
}

func (a *App) destination() string { return a.client.Settings().DestOrDefault() }

// ---- Files ----

// listFiles joins the camera's Wi-Fi (the session stays open while the Files
// view is shown) and reads its file list.
func (a *App) listFiles() { a.listWith(false) }

// listWith lists; endLive ends a live view first (the user said yes), in the
// list's own session, which the core does not hold open afterwards.
func (a *App) listWith(endLive bool) {
	dest := a.destination()
	a.retry = a.listFiles
	if a.start(osmo.OpList, func(ctx context.Context, c *osmo.Client) (any, error) {
		if endLive {
			files, err := c.List(ctx, osmo.ListOptions{EndLiveView: true})
			if err != nil && len(files) == 0 {
				return nil, err
			}
			return rows(files, dest), err
		}
		if !c.Connected() {
			if err := c.Connect(ctx); err != nil {
				return nil, err
			}
		}
		files, err := c.List(ctx, osmo.ListOptions{})
		if err != nil && len(files) == 0 {
			return nil, err
		}
		return rows(files, dest), err
	}) {
		a.filesEnd.Set(nil)
	}
}

// rows makes the file list, newest first, with what is already downloaded.
func rows(files []osmo.File, dest string) []fileRow {
	out := make([]fileRow, len(files))
	for i, f := range files {
		out[i] = fileRow{File: f, Done: osmo.Downloaded(dest, f)}
	}
	sortRows(out)
	return out
}

// download fetches the selected files over the open session (or a new one).
func (a *App) download() {
	var pick []osmo.File
	for _, r := range a.files.Peek() {
		if a.sel.PeekHas(r.Path) {
			pick = append(pick, r.File)
		}
	}
	if len(pick) == 0 {
		return
	}
	dest := a.destination()
	all := a.filesOnly()
	a.retry = a.download
	if a.start(osmo.OpPull, func(ctx context.Context, c *osmo.Client) (any, error) {
		sum, err := c.Pull(ctx, osmo.PullOptions{Dest: dest, Files: pick})
		return pullDone{sum, rows(all, dest)}, err
	}) {
		a.filesEnd.Set(nil)
	}
}

type pullDone struct {
	sum  osmo.PullSummary
	rows []fileRow
}

func (a *App) filesOnly() []osmo.File {
	rs := a.files.Peek()
	out := make([]osmo.File, len(rs))
	for i, r := range rs {
		out[i] = r.File
	}
	return out
}

// keepSelection drops selected keys that are no longer listed.
func (a *App) keepSelection(rs []fileRow) {
	keep := map[string]bool{}
	for _, r := range rs {
		keep[r.Path] = true
	}
	for _, k := range a.sel.PeekKeys() {
		if !keep[k] {
			a.sel.Delete(k)
		}
	}
}

// release ends the media session held for the Files view, so that this
// computer gets its Wi-Fi back and camera control resumes. A transfer that runs
// is left to finish first.
func (a *App) release() {
	if a.op != nil {
		if model.IsMedia(a.op.kind) {
			a.releaseEnd = true
		}
		return
	}
	c := a.client
	if c.Connected() {
		go c.Disconnect()
	}
}

// ---- Camera control ----

// wantControl opens the control link when the camera view shows.
func (a *App) wantControl() {
	if a.visible && a.tab.Peek() == TabCamera {
		a.openControl()
	}
}

// openControl opens the control link, unless it is open or opening. The first
// time, the camera asks the user to accept this computer on its screen.
func (a *App) openControl() {
	if a.ctl != nil || a.ctlCancel != nil || a.quitting {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.ctlCancel = cancel
	a.ctlProblem.Set(model.Problem{})
	c, gen := a.client, a.gen
	go func() {
		k, err := c.OpenControl(ctx)
		a.post(func() { a.controlOpened(gen, k, err) })
		if k != nil {
			<-k.Done()
			a.post(func() { a.controlClosed(k) })
		}
	}()
}

func (a *App) controlOpened(gen int, k *osmo.Control, err error) {
	a.ctlCancel = nil
	if err != nil {
		log.Printf("control: open: %s: %v", osmo.ErrorKind(err), err)
		a.noteInUse(err, a.openControl)
		if !errors.Is(err, context.Canceled) && !model.IsInUse(err) {
			a.ctlProblem.Set(model.Describe(err))
		}
		a.pairEnded(err, a.openControl)
		return
	}
	a.noteInUse(nil, nil)
	a.pairEnded(nil, nil)
	if gen != a.gen || !a.visible || a.quitting {
		go k.Close() // no longer wanted
		return
	}
	a.ctl = k
}

func (a *App) controlClosed(k *osmo.Control) {
	if a.ctl != k {
		return
	}
	a.ctl = nil
	if err := k.Err(); err != nil {
		log.Printf("control: closed: %s: %v", osmo.ErrorKind(err), err)
		a.ctlProblem.Set(model.Describe(err))
		a.noteInUse(err, a.openControl)
	}
}

// closeControl closes the control link: the camera keeps doing what it does.
func (a *App) closeControl() {
	if a.ctlCancel != nil {
		a.ctlCancel()
		a.ctlCancel = nil
	}
	if k := a.ctl; k != nil {
		a.ctl = nil
		go k.Close()
	}
}

// command sends one control command; shooting is the shutter's action it
// sends (0 for none). The client sends it over the open control link, or
// during live view over its Wi-Fi datalink, which the command also keeps from
// going idle.
func (a *App) command(shooting osmo.ShutterAction, fn func(ctx context.Context, c *osmo.Client) error) {
	live := a.live != nil && a.live.v != nil && !a.live.stopping
	if a.ctl == nil && !live || a.ctlPending.Peek() {
		return
	}
	if live {
		a.live.v.Touch()
	}
	k := a.client
	a.ctlPending.Set(true)
	a.ctlShooting.Set(shooting)
	a.ctlProblem.Set(model.Problem{})
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := fn(ctx, k)
		a.post(func() {
			a.ctlPending.Set(false)
			a.ctlShooting.Set(0)
			if err != nil {
				a.ctlProblem.Set(model.Describe(err))
			}
			if s := a.state.Peek().Status; s != nil {
				a.modeSel.Set(modeIndex(s.Mode)) // the picker follows the camera
			}
			if shooting == osmo.ShutterTakePhoto && err == nil {
				a.photoAt.Set(time.Now()) // the camera saves it now: the preview pauses
			}
		})
	}()
}

// shutter does what the camera's shutter button does in the state shown: the
// view says "Starting…" until the core returns, which for a recording is once
// the camera's status confirms it.
func (a *App) shutter() {
	act := osmo.ShutterStartRecording
	if s := a.state.Peek().Status; s != nil {
		act = s.ShutterAction()
	}
	if act == osmo.ShutterTakePhoto {
		a.photoAt.Set(time.Now())
	}
	a.command(act, func(ctx context.Context, k *osmo.Client) error {
		var err error
		switch act {
		case osmo.ShutterTakePhoto:
			_, err = k.Photo(ctx)
		case osmo.ShutterStopRecording:
			_, err = k.Record(ctx, osmo.RecordStop)
		default:
			_, err = k.Record(ctx, osmo.RecordStart)
		}
		return err
	})
}

func (a *App) setMode(m osmo.CameraMode) {
	if s := a.state.Peek().Status; s != nil && s.Mode == m {
		return
	}
	a.modeAt.Set(time.Now())
	a.command(0, func(ctx context.Context, k *osmo.Client) error {
		_, err := k.SetMode(ctx, m)
		return err
	})
}

// modes are the modes the picker offers, in its order.
var modes = osmo.SwitchableModes()

func modeIndex(m osmo.CameraMode) int {
	for i, x := range modes {
		if x == m {
			return i
		}
	}
	return -1
}

// ---- Pairing ----

// followApproval opens the pairing sheet as the camera starts asking, and
// closes it as it stops (accepted, or the operation ended).
func (a *App) followApproval(st osmo.State) {
	if op := st.Op; op != nil && op.Approval != nil {
		if !op.Approval.Until.Equal(a.apUntil) {
			a.apUntil, a.apSince = op.Approval.Until, a.now.Peek()
		}
		a.apKind, a.apSeen = op.Kind, true
		a.pairFail.Set(model.SheetNone)
		a.sheetOpen.Set(true)
		return
	}
	if a.pairFail.Peek() == model.SheetNone && a.sheetOpen.Peek() {
		a.sheetOpen.Set(false)
	}
}

// pairEnded: the attempt that may have waited for an approval ended. If the
// camera declined (asked or not), or did not answer an approval the user saw,
// the sheet says so and offers to try again.
func (a *App) pairEnded(err error, retry func()) {
	seen := a.apSeen
	a.apSeen = false
	if err == nil {
		return
	}
	if s := model.PairFailure(err); s == model.SheetDeclined || s == model.SheetTimedOut && seen {
		a.pairFail.Set(s)
		a.pairRetry = retry
		a.sheetOpen.Set(true)
	}
}

// sheetClosed: the user closed the sheet (Cancel, Close, Escape or a click
// beside it). Closing it while the camera waits cancels what waits.
func (a *App) sheetClosed() {
	if a.pairFail.Peek() != model.SheetNone {
		a.pairFail.Set(model.SheetNone)
		return
	}
	if op := a.state.Peek().Op; op != nil && op.Approval != nil {
		if a.apKind == osmo.OpControl {
			a.closeControl()
		} else {
			a.cancel()
		}
	}
}

// pairAgain: Try again on the sheet.
func (a *App) pairAgain() {
	retry := a.pairRetry
	a.pairFail.Set(model.SheetNone)
	a.sheetOpen.Set(false)
	if retry != nil {
		retry()
	}
}

// ---- Window ----

// shown: the window became visible.
func (a *App) shown() {
	a.visible = true
	a.refresh()
	a.now.Set(time.Now())
	a.wantControl()
}

// hidden: the window was hidden. The app lets go of the camera: the media
// session of the Files view and the control link (so that the osmo-sync
// command can use the camera).
func (a *App) hidden() {
	a.visible = false
	a.stopLive(model.StopHidden)
	a.release()
	a.closeControl()
}

// tabChanged follows the selected tab: leaving Files releases its session, the
// camera view opens the control link.
func (a *App) tabChanged(from, to int) {
	if from == TabCamera && to != TabCamera {
		if to == TabFiles && a.liveConflict() {
			// Files lists the camera: ask, and stay here meanwhile.
			a.tab.Set(TabCamera)
			a.ask(conflictFiles, func() {
				if a.op != nil || !a.endLiveFor() {
					return
				}
				a.tab.Set(TabFiles)
				a.listWith(true)
			})
			return
		}
		a.stopLive(model.StopLeftTab)
	}
	if from == TabFiles && to != TabFiles {
		a.release()
	}
	if to == TabSettings {
		a.loadSettings()
	}
	a.wantControl()
}

// tick moves the clock of the countdown, the REC timer and the ages on.
func (a *App) tick(t time.Time) {
	a.now.Set(t)
	if a.tray != nil {
		a.tray.update()
	}
}

func (a *App) toast(msg string) {
	if a.ui != nil {
		a.ui.Toast(msg)
	}
}

// ---- Quitting ----

// holdsCamera: quitting must first cancel, restore Wi-Fi, close the link.
func (a *App) holdsCamera() bool {
	return a.op != nil || a.live != nil || a.ctl != nil || a.ctlCancel != nil || a.client.Connected()
}

// cleanup cancels what runs and lets go of the camera, then calls done on the
// main thread. Events keep flowing meanwhile: the pump runs until the end.
func (a *App) cleanup(done func()) {
	a.quitting = true
	log.Printf("quit: letting go of the camera (op running: %v)", a.op != nil)
	r := a.op
	if r != nil {
		r.cancel()
	}
	lv := a.live
	a.stopLive(model.StopQuit)
	if lv != nil && lv.cause == model.StopConflict { // the operation canceled above may not have ended it
		if lv.v != nil {
			go lv.v.Stop()
		} else {
			lv.cancel()
		}
	}
	a.closeControl()
	c := a.client
	go func() {
		if lv != nil { // its end restores Wi-Fi
			select {
			case <-lv.ended:
			case <-time.After(90 * time.Second):
			}
		}
		if r != nil {
			select {
			case <-r.done:
			case <-time.After(90 * time.Second):
			}
		}
		if c.Connected() {
			c.Disconnect()
		}
		a.post(func() {
			log.Printf("quit: camera released")
			a.cleaned = true
			done()
		})
	}()
}
