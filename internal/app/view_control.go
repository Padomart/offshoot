package app

import (
	"github.com/Padomart/osmo-sync/pkg/osmo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

// controlPane: the camera's live mode, the REC timer, battery, the shutter and
// the mode picker. The control link opens while this view shows.
func (a *App) controlPane() {
	ctl := ui.NewMemo(func() model.Control {
		return model.MakeControl(model.ControlInput{
			State: a.state.Get(), Now: a.now.Get(), Pending: a.ctlPending.Get(), InUse: a.inUse.Get(),
		})
	})
	notice := func() string { return ctl.Get().Notice.Text }
	labels := make([]string, len(modes))
	for i, m := range modes {
		labels[i] = model.ModeName(m)
	}
	ui.Column().Style(pane).Children(func() {
		a.approvalBanner()
		ui.Column().Style(card).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Badge(func() string {
					if ctl.Get().Live {
						return L.ControlLive()
					}
					return L.ControlNotLive()
				})
				ui.Text(func() string { return ctl.Get().ModeLine }).Style(title)
				ui.Text(func() string { return ctl.Get().StateLine }).Style(muted)
				ui.Spacer()
				ui.Text(func() string { return ctl.Get().StatusAge }).Style(muted)
			})
			ui.Text(func() string {
				c := ctl.Get()
				if c.Recording {
					return L.RecTimer(osmo.Clock(c.RecTime))
				}
				return L.NotRecording()
			}).Style(s.FontSize(40), s.FontWeight(s.Bold), s.TextColor(func() s.Color {
				if ctl.Get().Recording {
					return s.Palette.Danger
				}
				return s.Palette.TextMuted
			})).Label(L.RecTimerLabel())
			ui.Row().Style(row).Children(func() {
				ui.Text(func() string {
					if b := ctl.Get().Battery; b >= 0 {
						return L.BatteryLine(b)
					}
					return L.BatteryUnknown()
				}).Style(small)
				ui.Spacer()
				ui.Text(func() string { return ctl.Get().Left }).Style(muted)
			})
		})
		lineText(func() model.Line { return ctl.Get().Notice }, small)
		ui.Row().Style(row).Children(func() {
			primaryButton(func() string { return ctl.Get().Shutter.Label }).
				Disabled(func() bool { return !ctl.Get().Shutter.Enabled }).OnClick(a.shutter)
			ui.Show(a.ctlPending, func() { ui.Spinner() })
			reason(func() model.Button { return ctl.Get().Shutter }, notice)
			ui.Spacer()
			ui.Show(func() bool { return ctl.Get().Connect }, func() {
				button(L.ControlConnect()).Disabled(func() bool { return a.inUse.Get() != "" && a.busy.Get() }).OnClick(a.openControl)
			})
		})
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text(L.ModeLabel()).Style(strong)
			ui.Segmented(a.modeSel, labels...).Disabled(func() bool { return !ctl.Get().Modes.Enabled }).
				OnChange(func() {
					if i := a.modeSel.Peek(); i >= 0 && i < len(modes) {
						a.setMode(modes[i])
					}
				})
			reason(func() model.Button { return ctl.Get().Modes }, notice)
		})
		problemView(a.ctlProblem.Get, model.Bad, true)
		ui.Text(L.ControlFootnote()).Style(muted)
	})
}
