package app

import (
	"os"
	"runtime"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

// toneColor colors text by its tone.
func toneColor(t model.Tone) s.Color {
	switch t {
	case model.Muted:
		return tTextMuted
	case model.Good:
		return tAccentFg
	case model.Warn:
		return tNoticeFg
	case model.Bad:
		return tDanger
	}
	return tText
}

// lineText shows a line that changes, in its tone.
func lineText(line func() model.Line, base s.Attr) ui.Element {
	return ui.Text(func() string { return line().Text }).Style(base, s.TextColor(func() s.Color { return toneColor(line().Tone) }))
}

// view is the window's content: the sidebar and the chosen section. It runs
// once; signals do the rest.
func (a *App) view() {
	c := ui.Current()
	a.ui = c
	useThemes(c)
	ui.Watch(a.tab.Get, func(to, from int) { a.tabChanged(from, to) })
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Gap(0), s.Background(tBgWindow)).Children(func() {
		a.sidebar()
		ui.TabPanels(a.tab, a.syncPane, a.filesPane, a.controlPane, a.settingsPane).
			Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))
	})
	a.pairingSheet()
	a.confirmDialog()
}

// useThemes gives a window the app's light and dark themes, which follow the
// system's appearance.
func useThemes(c *ui.Context) {
	light, dark := themes()
	switch os.Getenv("OFFSHOOT_THEME") { // screenshots only; unset: follow the system
	case "light":
		c.SetTheme(light)
	case "dark":
		c.SetTheme(dark)
	default:
		c.SetThemes(light, dark)
	}
}

// navItem is a section of the sidebar.
type navItem struct {
	icon  *ui.SVG
	label string
}

var (
	sidebarS = s.Of(s.Width(232), s.NoShrink(true), s.Height(s.Fill), s.Padding(20, 14), s.Gap(4),
		s.Background(tBgSidebar), s.BorderWidth(0, 1, 0, 0), s.BorderColor(tBorder))
	navS = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Height(40), s.Padding(0, 10), s.Radius(8),
		s.FontSize(14), s.TextColor(tText2), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(tBgHover)),
		s.Checked(s.Background(tBgSurface), s.FontWeight(s.Semibold), s.TextColor(tText),
			s.Shadow(s.BoxShadow{Spread: 1, Color: tBorder})))
	recDotS = s.Of(s.Width(8), s.Height(8), s.Radius(4), s.Background(tRecord), s.NoShrink(true))
)

// sidebar: the logo, the sections, and the camera at the bottom.
func (a *App) sidebar() {
	items := []navItem{{icSync, L.TabSync()}, {icFiles, L.TabFiles()}, {icCamera, L.TabCamera()}, {icSettings, L.TabSettings()}}
	card := ui.NewMemo(func() model.CameraCard { return model.MakeCameraCard(a.state.Get(), a.now.Get()) })
	ui.Column().Style(sidebarS).Children(func() {
		ui.Row().Style(s.Gap(10), s.Padding(0, 8, 18, 8)).Children(func() {
			ui.Icon(icLogo).Style(s.Width(28), s.Height(28), s.TextColor(tAccentFg))
			ui.Text(L.AppName()).Style(s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(tText))
		})
		nav := ui.TabsBase(a.tab)
		nav.List.Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(4)).Label(L.NavLabel()).Children(func() {
			for i, it := range items {
				nav.Tab().Style(navS).Label(it.label).Children(func() {
					ui.Icon(it.icon).Style(s.Width(18), s.Height(18))
					ui.Text(it.label).Style(s.Grow(1))
					if i == TabCamera { // recording shows everywhere
						ui.Show(func() bool { return card.Get().Recording }, func() {
							ui.Box().Style(recDotS).Label(L.TrayRecording())
						})
					}
				})
			}
		})
		ui.Spacer()
		ui.Show(func() bool { return a.cfg.Demo }, func() {
			ui.Text(L.DemoBadge()).Style(tyCap, s.Padding(0, 8, 6, 8)).Tooltip(L.DemoNote())
		})
		cameraCard(card.Get)
	})
}

// cameraCard is the camera in the sidebar: name, model, battery, free space and
// how this computer is connected to it. Unknown values show "—".
func cameraCard(c func() model.CameraCard) {
	ui.Column().Style(s.Background(tBgSurface), s.BorderWidth(1), s.BorderColor(tBorder), s.Radius(10), s.Padding(14), s.Gap(10)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(func() string { return c().Name }).Style(s.FontSize(14), tyStrong, oneLine)
			ui.Show(func() bool { return c().Model != "" }, func() {
				ui.Text(func() string { return c().Model }).Style(tyCap, oneLine)
			})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			bar(func() float64 { return float64(max(c().Battery, 0)) / 100 }, 6, tAccent).Style(s.Grow(1), s.Width(s.Auto)).
				Label(L.Battery())
			ui.Text(func() string { return c().BatteryText }).Style(s.FontSize(12), tyStrong, fTabular, noWrap)
		})
		// The link goes under the free space when both don't fit ("Bluetooth paused").
		ui.Row().Style(s.Wrap(true), s.Justify(s.SpaceBetween), s.GapX(8), s.GapY(2), s.FontSize(12), s.TextColor(tTextMuted)).Children(func() {
			ui.Text(func() string { return c().Free }).Style(noWrap)
			ui.Text(func() string { return c().Link }).Style(noWrap)
		})
		ui.Show(func() bool { return c().Recording }, func() {
			ui.Row().Style(s.Gap(6), s.FontSize(12), s.TextColor(tRecord), s.FontWeight(s.Semibold)).Children(func() {
				ui.Box().Style(recDotS)
				ui.Text(L.TrayRecording())
			})
		})
	})
}

// page is a section: its title with what goes beside it, the notices every
// section shows, and its content. A section that scrolls as a whole puts its
// content in a scroll view; Files scrolls its grid only.
func (a *App) page(title string, trailing func(), scroll bool, body func()) {
	a.pageWith(title, nil, trailing, scroll, body)
}

// pageWith is page with a line beside the title (sub, nil for none).
func (a *App) pageWith(title string, sub func() string, trailing func(), scroll bool, body func()) {
	content := func(grow bool) {
		ui.Column().Style(pageS, s.When(grow, s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Row().Style(s.Gap(12), s.Wrap(true), s.Justify(s.SpaceBetween), s.MinHeight(36)).Children(func() {
				ui.Row().Style(s.Gap(12), s.Align(s.Baseline)).Children(func() {
					ui.Text(title).Style(tyH1).Role(ui.RoleHeading)
					if sub != nil {
						ui.Text(sub).Style(s.FontSize(14), s.TextColor(tTextMuted))
					}
				})
				if trailing != nil {
					ui.Row().Style(s.Gap(10)).Children(trailing)
				}
			})
			a.notices()
			body()
		})
	}
	if scroll {
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() { content(false) })
		return
	}
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() { content(true) })
}

// notices: the amber Wi-Fi notice whenever this computer is (or may be) on the
// camera's Wi-Fi, and the one saying another osmo-sync holds the camera.
func (a *App) notices() {
	wifi := ui.NewMemo(func() string {
		return model.WiFiNotice(a.state.Get(), a.cfg.IdleDisconnect, time.Duration(a.liveIdle.Get())*time.Minute)
	})
	ui.Show(func() bool { return wifi.Get() != "" }, func() {
		notice(wifi.Get, func() {
			// The Files view's session can be ended from anywhere it shows.
			ui.Show(func() bool { st := a.state.Get(); return st.Link == osmo.LinkMedia && !a.busy.Get() }, func() {
				ui.Button(L.LeaveCameraWifi()).Style(btnSecondary, s.Height(28), s.FontSize(13)).OnClick(a.release)
			})
		})
	})
	ui.Show(func() bool { return a.inUse.Get() != "" }, func() {
		ui.Row().Style(infoS).Children(func() {
			ui.Icon(icInfo).Style(s.Width(16), s.Height(16), s.TextColor(tTextMuted), s.NoShrink(true))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(L.ErrInUse()).Style(tyStrong, s.FontSize(14))
				ui.Text(func() string { return L.InUseBody(a.inUse.Get()) }).Style(tySmall)
			})
			button(L.TryAgain()).Disabled(a.busy).OnClick(func() {
				if f := a.retry; f != nil {
					f()
				}
			})
		})
	})
}

// problemView shows a Problem: its title (unless the caller shows it), the
// hint, and the core's message for the record.
func problemView(p func() model.Problem, tone model.Tone, withTitle bool) {
	ui.Show(func() bool { return p().Detail != "" }, func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			if withTitle {
				ui.Text(func() string { return p().Title }).Style(tyStrong, s.FontSize(14), s.TextColor(toneColor(tone)))
			}
			ui.Show(func() bool { return p().Hint != "" }, func() {
				ui.Text(func() string { return L.HintLine(p().Hint) }).Style(tyBody2, s.FontSize(13))
			})
			ui.Text(func() string { return p().Detail }).Style(tyCap)
		})
	})
}

// reason shows why a control is disabled, next to it, unless the notice
// above says it already ("" for none).
func reason(b func() model.Button, notice func() string) ui.Element {
	return ui.Text(func() string {
		if bt := b(); !bt.Enabled && bt.Reason != notice() {
			return bt.Reason
		}
		return ""
	}).Style(tySmall)
}

// revealLabel is what the system's file manager is called.
func revealLabel() string {
	switch runtime.GOOS {
	case "darwin":
		return L.ShowInFinder()
	case "windows":
		return L.ShowInExplorer()
	}
	return L.OpenFolder()
}
