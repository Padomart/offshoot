package app

import (
	"os"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

var (
	page    = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12))
	card    = s.Of(s.Width(s.Fill), s.Padding(14), s.Gap(8), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderStyle(s.Solid), s.BorderColor(s.Palette.Border))
	banner  = s.Of(s.Width(s.Fill), s.Padding(12, 14), s.Gap(6), s.Radius(10), s.BorderWidth(1), s.BorderStyle(s.Solid))
	row     = s.Of(s.Direction(s.Horizontal), s.Gap(10), s.Align(s.Center))
	pane    = s.Of(s.Width(s.Fill), s.Grow(1), s.Gap(12))
	title   = s.Of(s.FontSize(18), s.FontWeight(s.Bold))
	strong  = s.Of(s.FontWeight(s.Bold))
	small   = s.Of(s.FontSize(12))
	muted   = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	noWrap  = s.Of(s.NoWrap(true))
	oneLine = s.Of(s.MaxLines(1), s.Grow(1), s.Width(0)) // cut with "…" where the row has no room
	reasonS = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

	// A disabled button must read as disabled in both themes, not as a dimmer
	// accent: a primary one turns into a plain outlined button (its border
	// inside the padding, so it keeps its size), with muted text, and the
	// pointer says it can't be clicked.
	notAllowed = s.Disabled(s.Cursor(s.CursorNotAllowed), s.TextColor(s.Palette.TextMuted))
	primaryS   = s.Of(notAllowed, s.Disabled(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(5, 13)))
)

// toneColor colors text by its tone.
func toneColor(t model.Tone) s.Color {
	switch t {
	case model.Muted:
		return s.Palette.TextMuted
	case model.Good:
		return s.Palette.Success
	case model.Warn:
		return s.Palette.Warning
	case model.Bad:
		return s.Palette.Danger
	}
	return s.Palette.Text
}

// lineText shows a line that changes, in its tone.
func lineText(line func() model.Line, base s.Attr) ui.Element {
	return ui.Text(func() string { return line().Text }).Style(base, s.TextColor(func() s.Color { return toneColor(line().Tone) }))
}

// view is the window's content. It runs once; signals do the rest.
func (a *App) view() {
	c := ui.Current()
	a.ui = c
	switch os.Getenv("OFFSHOOT_THEME") { // screenshots only; unset: follow the system
	case "light":
		c.SetTheme(ui.LightTheme())
	case "dark":
		c.SetTheme(ui.DarkTheme())
	}
	ui.Watch(a.tab.Get, func(to, from int) { a.tabChanged(from, to) })
	ui.Column().Style(page).Children(func() {
		a.header()
		a.approvalBanner()
		a.inUseBanner()
		ui.Tabs(a.tab, L.TabSync(), L.TabFiles(), L.TabCamera(), L.TabSettings(), L.TabAbout())
		ui.TabPanels(a.tab, a.syncPane, a.filesPane, a.controlPane, a.settingsPane, a.aboutPane)
	})
}

// header is the camera card: name and model, battery, link, Wi-Fi, what runs,
// the last sync. Everything comes from the state.
func (a *App) header() {
	h := ui.NewMemo(func() model.Header { return model.MakeHeader(a.state.Get(), a.now.Get()) })
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(func() string { return h.Get().Name }).Style(title)
			ui.Text(func() string { return h.Get().Model }).Style(muted)
			ui.Spacer()
			ui.Text(L.Battery()).Style(muted)
			ui.Meter(func() float64 { return float64(max(h.Get().Battery, 0)) }, 0, 100, &ui.MeterLevels{Warning: 20, Critical: 10}).
				Label(L.Battery()).Style(s.Width(80))
			ui.Text(func() string { return h.Get().BatteryText }).Style(strong)
			ui.Text(func() string { return h.Get().BatteryAge }).Style(muted)
		})
		ui.Row().Style(row).Children(func() {
			ui.Badge(func() string { return h.Get().Link.Text })
			lineText(func() model.Line { return h.Get().WiFi }, small)
			ui.Spacer()
			ui.Text(func() string { return h.Get().LastSync }).Style(muted)
		})
		ui.Row().Style(row).Children(func() {
			ui.Show(func() bool { return a.busyOrOp() }, func() { ui.Spinner() })
			lineText(func() model.Line { return h.Get().Op }, small)
			ui.Spacer()
			ui.Show(func() bool { return h.Get().Progress >= 0 }, func() {
				ui.ProgressBar(func() float64 { return h.Get().Progress }).Label(L.OperationProgress()).Style(s.Width(200))
			})
		})
		ui.Show(func() bool { return a.cfg.Demo }, func() {
			ui.Text(L.DemoNote()).Style(muted)
		})
	})
}

// busyOrOp: something runs that the user waits for.
func (a *App) busyOrOp() bool {
	line, _ := model.OpLine(a.state.Get().Op)
	return a.busy.Get() || line.Text != L.OpIdle()
}

// approvalBanner shows the code the camera shows, and how long it waits.
func (a *App) approvalBanner() {
	ap := ui.NewMemo(func() model.Approval { return model.MakeApproval(a.state.Get(), a.now.Get()) })
	ui.Show(func() bool { return ap.Get().Shown }, func() {
		ui.Column().Style(banner, s.BorderColor(s.Palette.Warning), s.Background(s.Palette.Surface)).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Text(L.ApprovalTitle()).Style(title)
				ui.Spacer()
				ui.Text(func() string { return ap.Get().LeftText }).Style(strong)
			})
			ui.Show(func() bool { return ap.Get().Code != "" }, func() {
				ui.Row().Style(row).Children(func() {
					ui.Text(L.ApprovalCodeLabel()).Style(muted)
					ui.Text(func() string { return ap.Get().Code }).Style(s.FontSize(32), s.FontWeight(s.Bold)).Label(L.ApprovalCodeLabel())
				})
				ui.Text(L.ApprovalBodyCode()).Style(small)
			}, func() {
				ui.Text(L.ApprovalBody()).Style(small)
			})
			ui.Text(func() string { return L.ApprovalFor(ap.Get().For) }).Style(muted)
		})
	})
}

// inUseBanner: another osmo-sync (the command or its terminal UI) holds the
// camera. Not an error: the app waits until the user tries again.
func (a *App) inUseBanner() {
	ui.Show(func() bool { return a.inUse.Get() != "" }, func() {
		ui.Column().Style(banner, s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface)).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Text(L.ErrInUse()).Style(strong)
				ui.Spacer()
				button(L.TryAgain()).Disabled(a.busy).OnClick(func() {
					if f := a.retry; f != nil {
						f()
					}
				})
			})
			ui.Text(func() string { return L.InUseBody(a.inUse.Get()) }).Style(small)
		})
	})
}

// problemView shows a Problem: its title (unless the caller shows it), the
// core's message and the hint.
func problemView(p func() model.Problem, tone model.Tone, withTitle bool) {
	ui.Show(func() bool { return p().Detail != "" }, func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			if withTitle {
				ui.Text(func() string { return p().Title }).Style(strong, s.TextColor(toneColor(tone)))
			}
			ui.Show(func() bool { return p().Hint != "" }, func() {
				ui.Text(func() string { return L.HintLine(p().Hint) }).Style(small)
			})
			// What the core said: for the record, under the plain words.
			ui.Text(func() string { return p().Detail }).Style(muted, s.FontSize(12))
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
	}).Style(reasonS, noWrap)
}

// primaryButton and button are MyGo's, with the disabled look above.
func primaryButton[V ui.StringValue](label V) ui.Element {
	return ui.PrimaryButton(label).Style(primaryS)
}

func button[V ui.StringValue](label V) ui.Element { return ui.Button(label).Style(notAllowed) }
