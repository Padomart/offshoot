package app

import (
	"github.com/Padomart/osmo-sync/pkg/osmo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

var (
	shutterS = s.Of(s.Width(80), s.Height(80), s.Radius(40), s.BorderWidth(4), s.BorderColor(tText), s.Background(tBgSurface),
		s.Padding(0), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Pressed(s.Background(tBgPressed)),
		s.Disabled(s.BorderColor(tDisabledFg), s.Cursor(s.CursorNotAllowed)))
	recBadgeS = s.Of(s.Position(s.Absolute), s.Top(12), s.Left(12), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		s.Padding(5, 10), s.Radius(6), s.Background(s.RGBA(0, 0, 0, 0.6)), s.FontSize(13), s.FontWeight(s.Semibold),
		s.TextColor(s.Hex("#FFFFFF")), fTabular)
	modeGroupS = s.Of(segGroupS, s.Width(s.Fill))
	modeItemS  = s.Of(segItemS, s.Height(34), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(0, 4))
)

// controlPane: the live view frame, the mode picker, the shutter and the
// camera's status. Control goes over Bluetooth, through the control link that
// opens while this view shows, or during live view over its Wi-Fi datalink.
func (a *App) controlPane() {
	ctl := ui.NewMemo(func() model.Control {
		return model.MakeControl(model.ControlInput{
			State: a.state.Get(), Now: a.now.Get(), Pending: a.ctlPending.Get(), Shooting: a.ctlShooting.Get(), InUse: a.inUse.Get(),
			LiveStatus: a.liveStatus.Get(),
		})
	})
	live := ui.NewMemoFunc(func() model.Live {
		return model.MakeLive(model.LiveInput{
			State: a.state.Get(), Now: a.now.Get(), Available: a.liveOK,
			Running: a.liveRunning.Get(), Stopping: a.liveStopping.Get(), Picture: a.livePicture.Get(), Height: a.liveHeight.Get(),
			End: a.liveEnd.Get(), Busy: a.busy.Get(), InUse: a.inUse.Get(),
			PhotoAt: a.photoAt.Get(), ModeAt: a.modeAt.Get(), IdleMinutes: a.liveIdle.Get(),
		})
	}, nil)
	notice := func() string { return ctl.Get().Notice.Text }
	labels := make([]string, len(modes))
	for i, m := range modes {
		labels[i] = model.ModeName(m)
	}
	pill := func() {
		ui.Row().Style(pillS).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(func() s.Color { return pillDot(ctl.Get().Pill.Tone) }))
			ui.Text(func() string { return ctl.Get().Pill.Text }).Style(noWrap)
		})
	}
	a.page(L.TabCamera(), pill, true, func() {
		// Why control can't take commands, and Connect when it is closed.
		ui.Show(func() bool { return notice() != "" }, func() {
			ui.Row().Style(infoS).Children(func() {
				lineText(func() model.Line { return ctl.Get().Notice }, s.Of(s.FontSize(13), s.Grow(1), s.MinWidth(0)))
				ui.Show(func() bool { return ctl.Get().Connect }, func() {
					button(L.ControlConnect()).Style(s.Height(30), s.FontSize(13)).
						Disabled(func() bool { return a.inUse.Get() != "" && a.busy.Get() }).OnClick(a.openControl)
				})
			})
		})
		problemView(a.ctlProblem.Get, model.Bad, true)
		// Anything the user does here keeps a live view from going idle.
		ui.Row().Style(s.Gap(20), s.Wrap(true), s.Align(s.Start)).
			OnPointerMove(func(float32, float32) { a.touchLive() }).
			OnPointer(func(ui.PointerEvent) { a.touchLive() }).
			OnKey(func(ui.KeyEvent) bool { a.touchLive(); return false }).Children(func() {
			ui.Column().Style(s.Grow(999), s.Basis(420), s.MinWidth(0), s.Gap(14)).Children(func() {
				a.liveFrame(live.Get, func() {
					ui.Show(func() bool { return ctl.Get().Recording }, func() {
						ui.Row().Style(recBadgeS).Children(func() {
							ui.Box().Style(recDotS, s.Background(s.Hex("#FF453A")))
							ui.Text(func() string { return L.RecBadge(osmo.Clock(ctl.Get().RecTime)) })
						})
					})
				})
				segmented(a.modeSel, L.ModeLabel(), labels, modeGroupS, modeItemS, func() bool { return !ctl.Get().Modes.Enabled }).
					Group.OnChange(func() {
					if i := a.modeSel.Peek(); i >= 0 && i < len(modes) {
						a.setMode(modes[i])
					}
				})
				reason(func() model.Button { return ctl.Get().Modes }, notice)
			})
			ui.Column().Style(s.Grow(1), s.Basis(240), s.MinWidth(220), s.MaxWidth(280), s.Gap(14)).Children(func() {
				a.shutterCard(ctl.Get)
				statusCard(ctl.Get)
			})
		})
		ui.Text(L.ControlFootnote()).Style(tyCap, s.MaxWidth(640))
	})
}

func pillDot(t model.Tone) s.Color {
	switch t {
	case model.Good:
		return tAccent
	case model.Warn:
		return tNoticeFg
	case model.Bad:
		return tDanger
	}
	return tSwitchOff
}

// shutterCard: the shutter as the camera's own (a red disc to record, a
// rounded square while recording, a dark disc for a photo), what it says and
// what pressing it does.
func (a *App) shutterCard(c func() model.Control) {
	dotSize := func() float32 {
		if c().Dot == model.DotRecording {
			return 28
		}
		return 60
	}
	ui.Column().Style(cardS, s.Padding(22, 16), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.ButtonBase().Style(shutterS).Label(func() string { return c().Shutter.Label }).
			Disabled(func() bool { return !c().Shutter.Enabled }).OnClick(a.shutter).Children(func() {
			ui.Box().Style(
				s.Width(dotSize), s.Height(dotSize),
				s.Radius(func() float32 {
					if c().Dot == model.DotRecording {
						return 6
					}
					return 30
				}),
				s.Background(func() s.Color {
					switch {
					case !c().Shutter.Enabled:
						return tSwitchOff
					case c().Dot == model.DotPhoto:
						return tText
					}
					return tRecord
				}))
		})
		ui.Text(func() string { return c().ShootTitle }).Style(s.FontSize(15), tyStrong, fTabular)
		ui.Text(func() string { return c().ShootHint }).Style(tyCap, s.TextAlign(s.Center))
	})
}

// statusCard: battery, space left, mode and video format, from the camera's
// status; a dash for what is not known.
func statusCard(c func() model.Control) {
	ui.Column().Style(cardS, s.Padding(6, 16), s.Gap(0)).Children(func() {
		statRow(L.StatBattery(), func() string { return c().BatteryText }, false)
		statRow(L.StatSpace(), func() string { return c().SpaceLeft }, false)
		statRow(L.StatMode(), func() string { return c().ModeText }, false)
		statRow(L.StatVideo(), func() string { return c().VideoText }, true)
	})
	ui.Show(func() bool { return c().StatusAge != "" }, func() {
		ui.Text(func() string { return c().StatusAge }).Style(tyCap, s.TextAlign(s.Center))
	})
}
