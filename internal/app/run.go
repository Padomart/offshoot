package app

import (
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	L "github.com/Padomart/offshoot/locales"
)

// Run starts the app and returns when it quits.
func Run(cfg Config) error {
	var a *App
	post := func(fn func()) {
		if a != nil && a.win != nil {
			a.win.Update(fn)
		} else {
			mygo.RunOnMain(fn)
		}
	}
	var err error
	if a, err = New(cfg, post); err != nil {
		return err
	}
	mygo.App.SetName(L.AppName())
	if runtime.GOOS == "darwin" && a.prefs.MenuBarOnly {
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	}
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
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
		if a.tray != nil {
			a.tray.destroy()
		}
	})
	// The app lives in the tray: closing the window does not quit it.
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			a.showWindow()
		}
	})
	mygo.App.WhenReady(func() {
		a.atLogin.Set(!cfg.Demo && mygo.App.OpenAtLogin())
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     L.AppName(),
			Width:     780,
			Height:    700,
			MinWidth:  660,
			MinHeight: 560,
			Hidden:    mygo.App.WasOpenedAtLogin(),
			Content:   ui.View(a.view),
		})
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if !a.quitting {
				e.PreventDefault()
				a.win.Hide()
			}
		})
		a.win.OnShow(a.shown)
		a.win.OnHide(a.hidden)
		a.tray = newTray(a)
		if a.win.IsVisible() {
			a.shown()
		}
		go a.clock()
		startScript(a)
	})
	return mygo.App.Run()
}

// clock ticks once a second for what counts time: the approval countdown, the
// REC timer, the age of the last status.
func (a *App) clock() {
	for t := range time.Tick(time.Second) {
		a.post(func() { a.tick(t) })
	}
}

// showWindow brings the window up, also from the tray of a menu bar app.
func (a *App) showWindow() {
	if a.win == nil {
		return
	}
	a.win.Show()
	a.win.Focus()
	mygo.App.Focus()
}
