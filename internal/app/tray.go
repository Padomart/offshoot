package app

import (
	"log"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

// tray is the menu bar (macOS) or notification area icon. On macOS and Windows
// a click opens a panel in the app's style: the status, the recording's time,
// a sync's progress, Sync now, Open Offshoot and Quit. The panel exists only
// while it shows. Linux's tray icons tell neither clicks nor where they are,
// so there the icon keeps a native menu with the same lines. While the camera
// records, the icon turns red.
type tray struct {
	a   *App
	t   *mygo.Tray
	fly *mygo.Window // the panel, while it shows

	// The native menu (Linux).
	status, rec, sync *mygo.MenuItem
	menu              *mygo.Menu

	lastStatus string // the status line shown
	lastSync   bool   // Sync now enabled in the menu
	lastRec    string
	recIcon    bool
}

// flyout: the panel rather than a menu, where the icon can anchor one.
var flyout = runtime.GOOS == "darwin" || runtime.GOOS == "windows"

func newTray(a *App) *tray {
	tr := &tray{a: a, lastSync: true}
	opts := mygo.TrayOptions{ID: "offshoot", Icon: trayPNG, IconIsTemplate: true, ToolTip: L.AppName()}
	if !flyout {
		tr.menu = mygo.NewMenu([]*mygo.MenuItem{
			{ID: "status", Label: L.AppName(), Disabled: true},
			{ID: "rec", Disabled: true, Hidden: true},
			mygo.Separator(),
			{ID: "sync", Label: L.TraySyncNow(), Click: func(*mygo.MenuItem, *mygo.Window) { tr.syncNow() }},
			{Label: L.TrayOpen(), Click: func(*mygo.MenuItem, *mygo.Window) { a.showWindow() }},
			mygo.Separator(),
			{Label: L.TrayQuit(), Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
		})
		tr.status, tr.rec, tr.sync = tr.menu.ItemByID("status"), tr.menu.ItemByID("rec"), tr.menu.ItemByID("sync")
		opts.Menu = tr.menu
	}
	t, err := mygo.NewTray(opts)
	if err != nil {
		log.Println("tray:", err)
		return tr
	}
	tr.t = t
	if flyout {
		t.OnClick(tr.toggle)
		t.OnRightClick(tr.toggle)
	}
	tr.update()
	return tr
}

func (tr *tray) syncNow() {
	if !tr.a.busy.Peek() {
		tr.a.syncNow(false)
	}
}

// update follows the state where the panel's view does not: the icon, the
// tooltip and the native menu.
func (tr *tray) update() {
	if tr.t == nil {
		return
	}
	a := tr.a
	m := model.MakeTray(a.state.Peek(), a.inUse.Peek(), a.busy.Peek(), time.Now())
	if m.Recording != tr.recIcon {
		tr.recIcon = m.Recording
		if m.Recording {
			_ = tr.t.SetIcon(trayRecPNG, false)
		} else {
			_ = tr.t.SetIcon(trayPNG, true)
		}
	}
	if m.Status != tr.lastStatus {
		tr.lastStatus = m.Status
		tr.t.SetToolTip(L.AppName() + " — " + m.Status)
		if tr.status != nil {
			tr.status.SetLabel(m.Status)
		}
	}
	if tr.menu == nil {
		return
	}
	if m.Sync.Enabled != tr.lastSync {
		tr.lastSync = m.Sync.Enabled
		tr.sync.SetEnabled(m.Sync.Enabled)
	}
	if m.RecLine != tr.lastRec {
		if (m.RecLine == "") != (tr.lastRec == "") {
			tr.rec.SetVisible(m.RecLine != "")
		}
		tr.lastRec = m.RecLine
		tr.rec.SetLabel(m.RecLine)
	}
}

// toggle opens the panel, or closes it if it shows.
func (tr *tray) toggle() {
	if tr.fly != nil {
		tr.fly.Close()
		return
	}
	a := tr.a
	w := mygo.NewFlyout(mygo.FlyoutOptions{
		Tray: tr.t, Placement: mygo.PlacementBottom, Gap: 6,
		Width: 300, Height: 220, FitContent: true, MinWidth: 300, MaxWidth: 300,
		Focusable: true, Shadow: true, CornerRadius: 12,
		Content: ui.View(func() { a.trayPanel(tr) }),
	})
	w.OnClosed(func() {
		if tr.fly == w {
			tr.fly = nil
		}
	})
	tr.fly = w
}

// closeFly closes the panel after one of its actions.
func (tr *tray) closeFly() {
	if tr.fly != nil {
		tr.fly.Close()
	}
}

func (tr *tray) destroy() {
	if tr.fly != nil {
		tr.fly.Destroy()
		tr.fly = nil
	}
	if tr.t != nil {
		tr.t.Destroy()
		tr.t = nil
	}
}

var (
	trayItemS = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Height(32), s.Padding(0, 10), s.Justify(s.Start),
		s.Radius(7), s.FontSize(14), s.TextColor(tText), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(tBgHover)), s.Pressed(s.Background(tBgPressed)),
		s.Disabled(s.TextColor(tDisabledFg), s.Cursor(s.CursorNotAllowed), s.Background(s.Transparent)))
)

// trayPanel is the panel's view, in the window's style.
func (a *App) trayPanel(tr *tray) {
	useThemes(ui.Current())
	m := ui.NewMemo(func() model.Tray { return model.MakeTray(a.state.Get(), a.inUse.Get(), a.busy.Get(), a.now.Get()) })
	item := func(label string, do func()) ui.Element {
		return ui.ButtonBase().Style(trayItemS).Label(label).OnClick(func() { tr.closeFly(); do() }).Children(func() { ui.Text(label) })
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(2), s.Background(tBgSurface)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Padding(8, 10, 6)).Children(func() {
			ui.Icon(icLogo).Style(s.Width(22), s.Height(22), s.TextColor(tAccentFg), s.NoShrink(true))
			ui.Column().Style(s.Gap(2), s.MinWidth(0), s.Grow(1)).Children(func() {
				ui.Text(L.AppName()).Style(tyStrong)
				ui.Text(func() string { return m.Get().Status }).Style(tyCap)
			})
		})
		ui.Show(func() bool { return m.Get().Recording }, func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(4, 10)).Children(func() {
				ui.Box().Style(recDotS, s.Background(tRecord))
				ui.Text(func() string { return m.Get().RecLine }).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(tRecord), fTabular)
			})
		})
		ui.Show(func() bool { return m.Get().Progress >= 0 }, func() {
			ui.Box().Style(s.Padding(4, 10, 6)).Children(func() {
				bar(func() float64 { return m.Get().Progress }, 4, tAccent)
			})
		})
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(tDivider), s.Margin(4, 0))
		item(L.TraySyncNow(), func() { a.syncNow(false) }).
			Disabled(func() bool { return !m.Get().Sync.Enabled }).
			Tooltip(func() string { return m.Get().Sync.Reason })
		ui.Show(func() bool { return !m.Get().Sync.Enabled && m.Get().Sync.Reason != "" }, func() {
			ui.Text(func() string { return m.Get().Sync.Reason }).Style(tyCap, s.Padding(0, 10, 4))
		})
		item(L.TrayOpen(), a.showWindow)
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(tDivider), s.Margin(4, 0))
		item(L.TrayQuit(), mygo.App.Quit)
	})
}
