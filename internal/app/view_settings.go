package app

import (
	"runtime"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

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
	if a.op != nil || a.ctl != nil || a.ctlCancel != nil || a.client.Connected() {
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

func (a *App) setAtLogin() {
	on := a.atLogin.Peek()
	if err := mygo.App.SetOpenAtLogin(on); err != nil {
		a.settingErr.Set(L.LoginFailed(err.Error()))
		a.atLogin.Set(!on)
		return
	}
	a.settingErr.Set("")
}

// settingsPane: destination, camera, menu bar only, start at login.
func (a *App) settingsPane() {
	ui.Column().Style(pane).Children(func() {
		ui.Column().Style(card).Children(func() {
			ui.Text(L.SetDest()).Style(strong)
			ui.Row().Style(row).Children(func() {
				ui.Text(a.dest).Style(small, oneLine)
				button(L.SetChoose()).OnClick(a.chooseDest)
			})
			ui.Text(L.SetDestShared()).Style(muted)
		})
		ui.Column().Style(card).Children(func() {
			ui.Text(L.SetCamera()).Style(strong)
			ui.Select(a.cameraSel, a.cameraOptions).Label(L.SetCamera()).
				Disabled(func() bool { return !a.canSwitchCamera() }).OnChange(a.chooseCamera)
			ui.Text(func() string {
				if !a.canSwitchCamera() {
					return L.CameraBusy()
				}
				return L.SetCameraHint()
			}).Style(muted)
		})
		ui.Column().Style(card).Children(func() {
			ui.Show(func() bool { return runtime.GOOS == "darwin" }, func() {
				ui.Switch(a.menuBar, L.SetMenuBar()).OnChange(a.setMenuBarOnly)
				ui.Text(L.SetMenuBarHint()).Style(muted)
			})
			ui.Switch(a.atLogin, L.SetLogin()).Disabled(a.cfg.Demo).OnChange(a.setAtLogin)
			ui.Show(func() bool { return a.cfg.Demo }, func() { ui.Text(L.SetLoginDemo()).Style(muted) })
		})
		ui.Text(a.settingErr).Style(small, s.TextColor(s.Palette.Danger))
		a.aboutPane()
	})
}

// aboutPane: what Offshoot is, whose work it builds on, the licenses.
func (a *App) aboutPane() {
	ui.Column().Style(pane).Children(func() {
		ui.Column().Style(card).Children(func() {
			ui.Text(L.AppName()).Style(title)
			ui.Text(L.AboutVersion(a.cfg.Version)).Style(muted)
			ui.Text(L.AboutTagline()).Style(small)
			ui.Text(L.AboutUnofficial()).Style(strong)
		})
		ui.Column().Style(card).Children(func() {
			ui.Text(L.AboutCoreTitle()).Style(strong)
			ui.Text(L.AboutCore(a.cfg.CoreVersion)).Style(small)
			ui.Link(L.AboutCoreLink(), "https://github.com/Padomart/osmo-sync")
			ui.Text(L.AboutLicenses()).Style(small)
			ui.Link(L.AboutLicensesLink(), "https://github.com/Padomart/osmo-sync/blob/"+a.cfg.CoreVersion+"/THIRD_PARTY_LICENSES")
		})
		ui.Column().Style(card).Children(func() {
			ui.Text(L.AboutLicense()).Style(small)
			ui.Link(L.AboutSource(), "https://github.com/Padomart/offshoot")
		})
	})
}
