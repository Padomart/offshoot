package app

import (
	"log"
	"time"

	"github.com/egoist/mygo"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

// tray is the menu bar (macOS) or notification area icon and its menu: a status
// line, Sync now, Open window, Quit.
type tray struct {
	a      *App
	t      *mygo.Tray
	status *mygo.MenuItem
	sync   *mygo.MenuItem
	last   string
	lastOK bool
}

func newTray(a *App) *tray {
	tr := &tray{a: a}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{ID: "status", Label: L.AppName(), Disabled: true},
		mygo.Separator(),
		{ID: "sync", Label: L.TraySyncNow(), Click: func(*mygo.MenuItem, *mygo.Window) {
			if !a.busy.Peek() {
				a.syncNow(false)
			}
		}},
		{Label: L.TrayOpen(), Click: func(*mygo.MenuItem, *mygo.Window) { a.showWindow() }},
		mygo.Separator(),
		{Label: L.TrayQuit(), Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
	tr.status, tr.sync = menu.ItemByID("status"), menu.ItemByID("sync")
	t, err := mygo.NewTray(mygo.TrayOptions{
		ID: "offshoot", Icon: trayPNG, IconIsTemplate: true, ToolTip: L.AppName(), Menu: menu,
	})
	if err != nil {
		log.Println("tray:", err)
		return tr
	}
	tr.t = t
	tr.update()
	return tr
}

// update shows the state in the status line and enables Sync now.
func (tr *tray) update() {
	if tr.t == nil {
		return
	}
	a := tr.a
	line := model.TrayStatus(a.state.Peek(), a.inUse.Peek(), a.now.Peek())
	if line != tr.last {
		tr.last = line
		tr.status.SetLabel(line)
		tr.t.SetToolTip(L.AppName() + " — " + line)
	}
	ok := model.CanSync(a.state.Peek(), a.busy.Peek(), time.Now()).Enabled
	if ok != tr.lastOK {
		tr.lastOK = ok
		tr.sync.SetEnabled(ok)
	}
}

func (tr *tray) destroy() {
	if tr.t != nil {
		tr.t.Destroy()
		tr.t = nil
	}
}
