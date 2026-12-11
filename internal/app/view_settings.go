package app

import (
	"os"
	"runtime"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	"github.com/Padomart/offshoot/internal/prefs"
	L "github.com/Padomart/offshoot/locales"
)

// loadSettings reads the shared settings and the known cameras into signals.
func (a *App) loadSettings() {
	a.dest.Set(a.client.Settings().DestOrDefault())
	a.known.Set(a.client.Known())
	a.cameraSel.Set(a.cameraLabel(a.prefs.Camera))
}

// cameraOptions are the choices of the camera picker: automatic, then the
// cameras osmo-sync paired with.
func (a *App) cameraOptions() []string {
	out := []string{L.CameraAuto()}
	for _, k := range a.known.Get() {
		out = append(out, cameraLabelOf(k))
	}
	return out
}

func cameraLabelOf(k osmo.KnownCamera) string {
	id := k.ID
	if len(id) > 8 {
		id = id[:8]
	}
	return L.CameraChoice(k.Name, id)
}

func (a *App) cameraLabel(id string) string {
	if id == "" {
		return L.CameraAuto()
	}
	for _, k := range a.known.Peek() {
		if k.ID == id {
			return cameraLabelOf(k)
		}
	}
	return L.CameraAuto()
}

// canSwitchCamera: a new client is made for another camera, so nothing may use
// the current one.
func (a *App) canSwitchCamera() bool {
	st := a.state.Get()
	return !a.busy.Get() && st.Op == nil && st.Link == osmo.LinkNone && st.Control == osmo.ControlClosed
}

// chooseCamera switches to the camera picked by its label.
func (a *App) chooseCamera() {
	label := a.cameraSel.Peek()
	id := ""
	for _, k := range a.known.Peek() {
		if cameraLabelOf(k) == label {
			id = k.ID
		}
	}
	if id == a.prefs.Camera {
		return
	}
	if a.op != nil || a.live != nil || a.ctl != nil || a.ctlCancel != nil || a.client.Connected() {
		a.cameraSel.Set(a.cameraLabel(a.prefs.Camera))
		a.settingErr.Set(L.CameraBusy())
		return
	}
	p := a.prefs
	p.Camera = id
	if err := p.Save(a.cfg.PrefsDir); err != nil {
		a.settingErr.Set(err.Error())
		return
	}
	a.prefs = p
	a.settingErr.Set("")
	if err := a.newClient(); err != nil {
		a.settingErr.Set(err.Error())
	}
}

// chooseDest asks for the destination folder and saves it where the osmo-sync
// command reads it too.
func (a *App) chooseDest() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win, Title: L.SetDest(), Directory: true, CreateDirectories: true, ButtonLabel: L.SetChoose(),
	})
	if err != nil || len(paths) == 0 {
		return
	}
	st := a.client.Settings()
	st.Dest = paths[0]
	if err := a.client.SaveSettings(st); err != nil {
		a.settingErr.Set(err.Error())
		return
	}
	a.settingErr.Set("")
	a.loadSettings()
}

func (a *App) setMenuBarOnly() {
	on := a.menuBar.Peek()
	p := a.prefs
	p.MenuBarOnly = on
	if err := p.Save(a.cfg.PrefsDir); err != nil {
		a.settingErr.Set(err.Error())
		a.menuBar.Set(!on)
		return
	}
	a.prefs = p
	policy := mygo.ActivationPolicyRegular
	if on {
		policy = mygo.ActivationPolicyAccessory
	}
	mygo.App.SetActivationPolicy(policy)
	a.showWindow()
}

// liveIdleOptions are the idle timeouts Settings offers.
func liveIdleOptions() []string {
	out := make([]string, len(prefs.LiveIdleChoices))
	for i, m := range prefs.LiveIdleChoices {
		out[i] = L.SetLiveIdleChoice(m)
	}
	return out
}

// chooseLiveIdle saves the idle timeout picked; it applies to the next live
// view (the core takes it as the live view starts).
func (a *App) chooseLiveIdle() {
	label := a.liveIdleSel.Peek()
	for _, m := range prefs.LiveIdleChoices {
		if L.SetLiveIdleChoice(m) != label || m == a.prefs.LiveIdleMins() {
			continue
		}
		p := a.prefs
		p.LiveIdleMinutes = m
		if err := p.Save(a.cfg.PrefsDir); err != nil {
			a.settingErr.Set(err.Error())
			a.liveIdleSel.Set(L.SetLiveIdleChoice(a.prefs.LiveIdleMins()))
			return
		}
		a.prefs = p
		a.liveIdle.Set(m)
		a.settingErr.Set("")
	}
}

func (a *App) setAtLogin() {
	on := a.atLogin.Peek()
	if err := mygo.App.SetOpenAtLogin(on); err != nil {
		a.settingErr.Set(L.LoginFailed(err.Error()))
		a.atLogin.Set(!on)
		return
	}
	a.settingErr.Set("")
}

var (
	fieldS  = s.Of(s.Height(40), s.Radius(9), s.FontSize(14))
	selectS = s.Of(fieldS, s.Width(s.Fill), s.Background(tBgSurface), s.BorderWidth(1), s.BorderColor(tBorderCtl), s.TextColor(tText),
		s.Disabled(s.Background(tDisabledBg), s.TextColor(tDisabledFg), s.Cursor(s.CursorNotAllowed)))
	switchS = s.Of(s.Width(44), s.Height(26), s.Radius(13), s.Padding(3), s.NoShrink(true),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start),
		s.Background(tSwitchOff), s.Cursor(s.CursorPointer),
		s.Checked(s.Background(tAccent), s.Justify(s.End)),
		s.Disabled(s.Opacity(0.5), s.Cursor(s.CursorNotAllowed)))
	knobS = s.Of(s.Width(20), s.Height(20), s.Radius(10), s.Background(s.Hex("#FFFFFF")),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.3)}))
)

// switchRow is a row of the App card: a label with a hint, and a switch.
func switchRow(label string, hint func() string, on *ui.Signal[bool], disabled func() bool, change func()) {
	ui.Row().Style(rowS, s.Gap(16), s.Padding(12, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(tDivider)).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(label).Style(tyBody)
			ui.Text(hint).Style(tyCap)
		})
		sw := ui.SwitchBase(on).Style(switchS).Label(label).OnChange(change)
		if disabled != nil {
			sw.Disabled(disabled)
		}
		sw.Children(func() { ui.Box().Style(knobS) })
	})
}

// settingsPane: camera, downloads, the app's switches and About.
func (a *App) settingsPane() {
	home, _ := os.UserHomeDir()
	friendly := ui.NewMemo(func() string { return model.FriendlyPath(a.dest.Get(), home, os.TempDir()) })
	a.page(L.TabSettings(), nil, true, func() {
		ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(16), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Gap(16), s.MinWidth(0)).Children(func() {
				ui.Column().Style(cardS, s.Padding(20), s.Gap(14)).Children(func() {
					ui.Text(L.SetCamera()).Style(tyH2)
					ui.Column().Style(s.Gap(6)).Children(func() {
						ui.Text(L.SetCameraLabel()).Style(tySmall)
						ui.Select(a.cameraSel, a.cameraOptions).Label(L.SetCameraLabel()).Style(selectS).
							Disabled(func() bool { return !a.canSwitchCamera() }).OnChange(a.chooseCamera)
					})
					ui.Text(func() string {
						if !a.canSwitchCamera() {
							return L.CameraBusy()
						}
						return L.SetCameraHint()
					}).Style(tySmall)
				})
				ui.Column().Style(cardS, s.Padding(20), s.Gap(14)).Children(func() {
					ui.Text(L.SetDownloads()).Style(tyH2)
					ui.Row().Style(rowS).Children(func() {
						ui.Row().Style(fieldS, s.Background(tBgMuted), s.Padding(0, 12), s.Gap(8), s.Align(s.Center), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Icon(icFolder).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(tTextMuted))
							ui.Text(friendly).Style(tyBody, oneLine).Tooltip(a.dest)
						})
						ui.Button(L.SetChange()).Style(btnSecondary, s.Height(40)).OnClick(a.chooseDest)
					})
					ui.Column().Style(s.Gap(4)).Children(func() {
						ui.Text(L.SetResumes()).Style(tySmall)
						ui.Text(L.SetDestShared()).Style(tySmall)
					})
				})
			})
			ui.Column().Style(s.Gap(16), s.MinWidth(0)).Children(func() {
				ui.Column().Style(cardS, s.Padding(8, 20), s.Gap(0)).Children(func() {
					ui.Text(L.SetApp()).Style(tyH2, s.Margin(12, 0, 4, 0))
					if runtime.GOOS == "darwin" {
						switchRow(L.SetMenuBarTitle(), func() string { return L.SetMenuBarNote() }, a.menuBar, nil, a.setMenuBarOnly)
					}
					note := L.SetLoginNoteTray()
					if runtime.GOOS == "darwin" {
						note = L.SetLoginNoteMac()
					}
					switchRow(L.SetLogin(), func() string {
						if a.cfg.Demo {
							return L.SetLoginDemo()
						}
						return note
					}, a.atLogin, func() bool { return a.cfg.Demo }, a.setAtLogin)
					ui.Show(func() bool { return a.settingErr.Get() != "" }, func() {
						ui.Text(a.settingErr).Style(tyDanger, s.Padding(12, 0))
					})
				})
				ui.Column().Style(cardS, s.Padding(20), s.Gap(12)).Children(func() {
					ui.Text(L.SetLive()).Style(tyH2)
					ui.Row().Style(rowS, s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
						ui.Text(L.SetLiveIdle()).Style(tyBody, s.Grow(1), s.MinWidth(0))
						ui.Select(a.liveIdleSel, liveIdleOptions).Label(L.SetLiveIdle()).Style(selectS, s.Width(160), s.Height(36)).
							Disabled(func() bool { return !a.liveOK }).OnChange(a.chooseLiveIdle)
					})
					ui.Text(func() string {
						if !a.liveOK {
							return L.LiveUnavailable()
						}
						return L.SetLiveNote()
					}).Style(tySmall)
				})
				ui.Column().Style(cardS, s.Padding(20), s.Gap(6)).Children(func() {
					ui.Text(L.AboutTitle()).Style(tyH2, s.Margin(0, 0, 4, 0))
					ui.Text(L.AboutLine(a.cfg.Version, a.cfg.CoreVersion)).Style(tyBody)
					ui.Text(L.AboutUnofficial()).Style(tySmall)
					ui.Row().Style(s.Gap(6), s.FontSize(13), s.TextColor(tTextMuted)).Children(func() {
						ui.Link(L.LinkLicenses(), "https://github.com/Padomart/osmo-sync/blob/"+a.cfg.CoreVersion+"/THIRD_PARTY_LICENSES").Style(linkS)
						ui.Text("·")
						ui.Link(L.LinkSource(), "https://github.com/Padomart/offshoot").Style(linkS)
					})
				})
			})
		})
	})
}
