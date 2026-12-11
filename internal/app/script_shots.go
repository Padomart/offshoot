//go:build shots

package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/egoist/mygo"

	"github.com/Padomart/offshoot/internal/model"
)

// startScript runs the steps of OFFSHOOT_SCRIPT, a test hook that drives the
// window without synthetic input, for screenshots and checks on the demo camera:
//
//	wait=1.5        sleep
//	until=live      wait (up to a minute) for: idle, live, downloading, approval, recording, inuse
//	tab=2           select a tab
//	sync, syncall, list, select=3, download, cancel, release, connect, retry
//	shutter, mode=photo
//	live, livestop  start or stop live view (until=liveon: a picture shows)
//	liveend=idle    stage how a live view ended (any osmo.EndReason, or nodecoder)
//	syncask         Sync now from the tray while live view runs (asks first)
//	confirm=yes|no  answer that question
//	hide, show, tray (pop up the tray menu)
//	shot=name       write the window's content to $OFFSHOOT_SHOTS/name.png
//	exec=name       run $OFFSHOOT_EXEC name trayX trayY trayW trayH (a real capture)
//	menubar=1|0     menu bar only on or off, as the setting does
//	atlogin=1|0     start at login on or off, as the setting does
//	mem, mem=gc     print the Go runtime's memory (after freeing what it can)
//	log             print the state as the header and tray see it
//	quit
func startScript(a *App) {
	spec := os.Getenv("OFFSHOOT_SCRIPT")
	if spec == "" {
		return
	}
	go a.script(spec)
}

func (a *App) script(spec string) {
	logf := func(format string, args ...any) {
		fmt.Fprintf(os.Stderr, "script %s: "+format+"\n", append([]any{time.Now().Format("15:04:05.000")}, args...)...)
	}
	on := func(fn func()) {
		done := make(chan struct{})
		a.post(func() { defer close(done); fn() })
		<-done
	}
	for _, step := range strings.Split(spec, ",") {
		name, arg, _ := strings.Cut(strings.TrimSpace(step), "=")
		switch name {
		case "wait":
			f, _ := strconv.ParseFloat(arg, 64)
			time.Sleep(time.Duration(f * float64(time.Second)))
			continue
		case "until":
			deadline := time.Now().Add(time.Minute)
			for {
				var ok bool
				on(func() { ok = a.reached(arg) })
				if ok || time.Now().After(deadline) {
					logf("until %s: %v", arg, ok)
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			continue
		case "exec":
			time.Sleep(300 * time.Millisecond)
			var b mygo.Rectangle
			if a.tray != nil && a.tray.t != nil {
				b = a.tray.t.Bounds()
			}
			out, err := exec.Command(os.Getenv("OFFSHOOT_EXEC"), arg,
				fmt.Sprint(int(b.X)), fmt.Sprint(int(b.Y)), fmt.Sprint(int(b.Width)), fmt.Sprint(int(b.Height))).CombinedOutput()
			logf("exec %s: %v %s", arg, err, strings.TrimSpace(string(out)))
			continue
		case "shot":
			time.Sleep(300 * time.Millisecond) // let a frame land
			var w *mygo.Window
			on(func() {
				w = a.win
				if strings.HasPrefix(arg, "tray") && a.tray != nil && a.tray.fly != nil { // the tray's panel
					w = a.tray.fly
				}
			})
			if w == nil {
				logf("shot %s: no window", arg)
				continue
			}
			png, err := w.CapturePage()
			if err == nil {
				err = os.WriteFile(filepath.Join(os.Getenv("OFFSHOOT_SHOTS"), arg+".png"), png, 0o644)
			}
			logf("shot %s: %v", arg, err)
			continue
		}
		on(func() {
			switch name {
			case "tab":
				n, _ := strconv.Atoi(arg)
				a.tab.Set(n)
			case "sync":
				a.syncNow(false)
			case "syncall":
				a.syncNow(true)
			case "list":
				a.listFiles()
			case "select":
				n, _ := strconv.Atoi(arg)
				for i, r := range a.files.Peek() {
					if i < n && !r.Done {
						a.sel.Add(r.Path)
					}
				}
			case "download":
				a.download()
			case "cancel":
				a.cancel()
			case "release":
				a.release()
			case "connect":
				a.openControl()
			case "retry":
				if a.retry != nil {
					a.retry()
				}
			case "shutter":
				a.shutter()
			case "live":
				a.startLive()
			case "livestop":
				a.stopLive(model.StopButton)
			case "liveend": // how a live view ended, as the panel says it
				if arg == "nodecoder" {
					a.liveOK = false
					a.liveEnd.Set(nil)
					break
				}
				e := &model.LiveEnd{Reason: osmo.EndReason(arg), WiFiTouched: true, IdleMinutes: a.prefs.LiveIdleMins()}
				switch e.Reason {
				case osmo.EndCameraLost:
					e.Err = fmt.Errorf("no picture from the camera for 3s")
				case osmo.EndWiFiLost:
					e.Err = fmt.Errorf("the live-view datalink stopped")
				}
				a.liveEnd.Set(e)
			case "syncask":
				a.syncNow(false)
			case "confirm":
				if arg == "yes" {
					a.confirmed()
				} else {
					a.confirmOpen.Set(false)
				}
			case "mode":
				if m, err := osmo.ParseMode(arg); err == nil {
					a.setMode(m)
				}
			case "sheet": // the pairing sheet's end: sheet=timedout shows "didn't answer" (the demo camera always answers)
				f := model.SheetDeclined
				if arg == "timedout" {
					f = model.SheetTimedOut
				}
				a.pairFail.Set(f)
				a.pairRetry = func() { a.syncNow(false) }
				a.sheetOpen.Set(true)
			case "size": // size=WxH resizes the window, as the user would
				var w, h int
				if _, err := fmt.Sscanf(arg, "%dx%d", &w, &h); err == nil && a.win != nil {
					a.win.SetSize(w, h)
				}
			case "hide":
				a.closeWindow()
			case "show":
				a.showWindow()
			case "tray":
				if a.tray != nil && a.tray.t != nil {
					if flyout { // tray opens the panel, tray=close closes it
						if (a.tray.fly == nil) == (arg != "close") {
							a.tray.toggle()
						}
					} else {
						go a.tray.t.PopUpMenu()
					}
				}
			case "menubar": // menu bar only, as the setting does
				a.menuBar.Set(arg == "1")
				a.setMenuBarOnly()
				logf("menubar: %v err=%q", a.menuBar.Peek(), a.settingErr.Peek())
			case "atlogin": // start at login, as the setting does (also in demo mode)
				a.atLogin.Set(arg == "1")
				a.setAtLogin()
				logf("atlogin: asked=%v registered=%v packaged=%v err=%q", arg == "1", mygo.App.OpenAtLogin(), mygo.App.IsPackaged(), a.settingErr.Peek())
			case "mem": // the Go runtime's share of the process's memory; mem=gc frees what it can first
				if arg == "gc" {
					debug.FreeOSMemory()
				}
				var m runtime.MemStats
				runtime.ReadMemStats(&m)
				mb := func(n uint64) string { return fmt.Sprintf("%.1f", float64(n)/(1<<20)) }
				logf("mem: go sys=%s heapInuse=%s heapIdle=%s heapReleased=%s stacks=%s gcSys=%s otherSys=%s goroutines=%d (MiB)",
					mb(m.Sys), mb(m.HeapInuse), mb(m.HeapIdle), mb(m.HeapReleased), mb(m.StackSys), mb(m.GCSys), mb(m.OtherSys+m.MSpanSys+m.MCacheSys+m.BuckHashSys), runtime.NumGoroutine())
			case "log":
				st := a.state.Peek()
				h := model.MakeHeader(st, time.Now())
				logf("v%d link=%s wifi=%s control=%s op=%q battery=%s %s tray=%q inUse=%q",
					st.Version, st.Link, st.WiFi, st.Control, h.Op.Text, h.BatteryText, h.BatteryAge,
					model.TrayStatus(st, a.inUse.Peek(), time.Now()), a.inUse.Peek())
			case "quit":
				go mygo.App.Quit()
				go func() { // what quitting does, until the process ends
					for range time.Tick(150 * time.Millisecond) {
						a.post(func() {
							st := a.state.Peek()
							logf("quitting: v%d link=%s wifi=%s control=%s op=%v", st.Version, st.Link, st.WiFi, st.Control, st.Op != nil)
						})
					}
				}()
			default:
				logf("unknown step %q", name)
			}
		})
	}
}

// reached reports whether the app is in the named condition.
func (a *App) reached(what string) bool {
	st := a.state.Peek()
	switch what {
	case "idle":
		return !a.busy.Peek() && (st.Op == nil || st.Op.Kind == osmo.OpControl && st.Op.Phase == osmo.PhaseLive)
	case "live":
		return st.Control == osmo.ControlLive && st.Status != nil && !a.ctlPending.Peek()
	case "downloading":
		return st.Op != nil && st.Op.Phase == osmo.PhaseDownloading && st.Op.Progress != nil && st.Op.Progress.BytesDone > 0
	case "approval":
		return st.Op != nil && st.Op.Approval != nil
	case "recording":
		return st.Status != nil && st.Status.Recording
	case "inuse":
		return a.inUse.Peek() != ""
	case "listed":
		return a.listed.Peek() && !a.busy.Peek()
	case "liveon":
		return a.livePicture.Peek() && st.LiveView == osmo.LiveRunning
	case "liveoff":
		return a.live == nil && st.Op == nil || a.live == nil && st.Op.Kind == osmo.OpControl
	}
	return false
}
