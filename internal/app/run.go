package app

import (
	"log"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	L "github.com/Padomart/offshoot/locales"
)

// Run starts the app and returns when it quits.
func Run(cfg Config) error {
	mq := newMainQueue()
	a, err := New(cfg, mq.post)
	if err != nil {
		return err
	}
	a.mq = mq
	mygo.App.SetName(L.AppName())
	if runtime.GOOS == "darwin" && a.prefs.MenuBarOnly {
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	}
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		log.Printf("quit: asked (session ending: %v, holds the camera: %v)", e.SessionEnding, a.holdsCamera())
		if a.cleaned || e.SessionEnding || !a.holdsCamera() {
			a.quitting = true
			return
		}
		// Cancel, restore Wi-Fi and close the link first, then quit again.
		e.PreventDefault()
		if !a.quitting {
			a.cleanup(mygo.App.Quit)
		}
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		log.Printf("quit: now")
		if a.tray != nil {
			a.tray.destroy()
		}
	})
	// The app lives in the tray: closing the window does not quit it.
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnSecondInstance(func([]string, string) {
		log.Printf("second launch: showing the window")
		a.showWindow()
	})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			a.showWindow()
		}
	})
	mygo.App.WhenReady(func() {
		a.atLogin.Set(!cfg.Demo && mygo.App.OpenAtLogin())
		a.tray = newTray(a)
		if !mygo.App.WasOpenedAtLogin() { // started at login: the tray alone
			a.openWindow()
		}
		go a.clock()
		startScript(a)
	})
	return mygo.App.Run()
}

// The window exists only while it shows: closing it destroys it, and the tray
// or the Dock makes a new one. A tray-only app then holds no window buffers nor
// views. What the window shows comes from the app's signals, which outlive it,
// so a new window draws the current state, the tab included.

// openWindow makes the window, where the last one was.
func (a *App) openWindow() {
	o := mygo.WindowOptions{
		Title:     L.AppName(),
		Width:     1040,
		Height:    740,
		MinWidth:  860,
		MinHeight: 600,
		Content:   ui.View(a.view),
	}
	if b := a.lastBounds; b.Width > 0 {
		o.Width, o.Height = b.Width, b.Height
		o.Position = &mygo.Point{X: b.X, Y: b.Y}
	}
	w := mygo.NewWindow(o)
	log.Printf("window: open")
	setWindowIcon(w)
	w.OnClose(func(*mygo.CloseEvent) {
		x, y := w.Position()
		wd, ht := w.Size()
		a.lastBounds = mygo.Rectangle{X: x, Y: y, Width: wd, Height: ht}
	})
	w.OnClosed(func() { a.windowClosed(w) })
	w.OnShow(a.shown)
	w.OnHide(a.hidden)
	a.win = w
	a.mq.window(w)
	if w.IsVisible() {
		a.shown()
	}
}

// windowClosed forgets the window: what it showed lets go of the camera as when
// hidden, and toasts wait for the next one.
func (a *App) windowClosed(w *mygo.Window) {
	if a.win != w {
		return
	}
	log.Printf("window: closed")
	a.win, a.ui = nil, nil
	a.mq.window(nil)
	a.hidden()
}

// closeWindow closes the window as its close button does.
func (a *App) closeWindow() {
	if a.win != nil {
		a.win.Close()
	}
}

// mainQueue runs functions on the main thread in the order they are posted,
// without making the poster wait: the event pump must never block on the main
// thread, which may itself be waiting for the core. While a window exists the
// functions go through its Update, which redraws it after them.
type mainQueue struct {
	mu   sync.Mutex
	fns  []func()
	wake chan struct{}
	win  atomic.Pointer[mygo.Window]
}

func newMainQueue() *mainQueue {
	q := &mainQueue{wake: make(chan struct{}, 1)}
	go q.run()
	return q
}

func (q *mainQueue) window(w *mygo.Window) { q.win.Store(w) }

func (q *mainQueue) post(fn func()) {
	q.mu.Lock()
	q.fns = append(q.fns, fn)
	q.mu.Unlock()
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

// run hands what was posted to the main thread, a batch at a time, and waits
// for each batch so that order holds whichever way it goes.
func (q *mainQueue) run() {
	for range q.wake {
		for {
			q.mu.Lock()
			batch := q.fns
			q.fns = nil
			q.mu.Unlock()
			if len(batch) == 0 {
				break
			}
			all := func() {
				for _, fn := range batch {
					fn()
				}
			}
			if w := q.win.Load(); w != nil {
				done := make(chan struct{})
				w.Update(func() { defer close(done); all() })
				<-done
			} else {
				mygo.RunOnMain(all)
			}
		}
	}
}

// clock ticks once a second for what counts time: the approval countdown, the
// REC timer, the age of the last status.
func (a *App) clock() {
	for t := range time.Tick(time.Second) {
		a.post(func() { a.tick(t) })
	}
}

// showWindow brings the window up, making it if there is none, also from the
// tray of a menu bar app.
func (a *App) showWindow() {
	if a.win == nil {
		a.openWindow()
	}
	a.win.Show()
	a.win.Focus()
	mygo.App.Focus()
}
