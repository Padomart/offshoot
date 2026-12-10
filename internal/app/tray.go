package app

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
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
		ID: "offshoot", Icon: trayIcon(), IconIsTemplate: true, ToolTip: L.AppName(), Menu: menu,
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

// trayIcon draws a camera, black on transparent, for macOS to tint.
func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	ink := color.NRGBA{A: 255}
	fill := func(x0, y0, x1, y1 int) {
		draw.Draw(img, image.Rect(x0, y0, x1, y1), image.NewUniform(ink), image.Point{}, draw.Src)
	}
	fill(3, 9, 29, 11)         // top
	fill(3, 25, 29, 27)        // bottom
	fill(3, 11, 5, 25)         // left
	fill(27, 11, 29, 25)       // right
	fill(20, 6, 27, 9)         // shutter
	for y := 12; y < 25; y++ { // lens
		for x := 9; x < 24; x++ {
			dx, dy := float64(x-16)+0.5, float64(y-18)+0.5
			if d := dx*dx + dy*dy; d < 30 && d > 12 {
				img.Set(x, y, ink)
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
