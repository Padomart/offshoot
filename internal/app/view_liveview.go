package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

var (
	fillS     = s.Of(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0))
	overlayS  = s.Of(s.Position(s.Absolute), s.Padding(5, 10), s.Radius(6), s.Background(s.RGBA(0, 0, 0, 0.6)), s.FontSize(12), s.TextColor(s.Hex("#E4E6E8")))
	thirdLine = s.RGBA(255, 255, 255, 0.12)
	liveStopS = s.Of(s.Position(s.Absolute), s.Bottom(10), s.Right(10), s.Height(32), s.Padding(0, 12), s.Radius(8),
		s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.3)), s.Background(s.RGBA(0, 0, 0, 0.6)), s.TextColor(s.Hex("#FFFFFF")),
		s.FontSize(13), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.RGBA(0, 0, 0, 0.75))), s.Pressed(s.Background(s.RGBA(0, 0, 0, 0.85))),
		s.Disabled(s.TextColor(s.RGBA(255, 255, 255, 0.5)), s.Cursor(s.CursorNotAllowed)))
	liveStatusS = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(8, 14), s.Radius(8),
		s.Background(s.RGBA(0, 0, 0, 0.6)), s.FontSize(14), s.TextColor(s.Hex("#FFFFFF")))
)

// liveFrame is the Camera view's 16:9 frame: off (what live view does, and
// Start), the picture with its overlays and Stop while on, and how the last
// live view ended. overlay draws over the picture what the Camera view adds
// (the REC badge).
func (a *App) liveFrame(l func() model.Live, overlay func()) {
	ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Radius(14), s.Overflow(s.Clip), s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if l().Dark {
				return tLiveFrame
			}
			return tBorder
		}),
		s.Background(func() s.Color {
			if l().Dark {
				return tLiveFrame
			}
			return tBgSurface
		})).Label(L.SetLive()).Children(func() {
		ui.Show(func() bool { return l().Dark }, func() {
			ui.Show(a.livePicture.Get, func() {
				ui.Image(func() ui.ImageSource { return a.liveBitmap.Get() }).Fit(ui.Contain).Style(fillS, s.Width(s.Fill), s.Height(s.Fill)).
					Label(L.SetLive())
			})
			thirds()
			ui.Show(func() bool { return l().Status != "" }, func() {
				ui.Column().Style(fillS, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Row().Style(liveStatusS).Children(func() {
						ui.Spinner().Style(s.Width(16), s.Height(16), s.TextColor(s.Hex("#FFFFFF")))
						ui.Text(func() string { return l().Status })
					})
				})
			})
			ui.Show(func() bool { return l().Mode != "" }, func() {
				ui.Text(func() string { return l().Mode }).Style(overlayS, s.Top(12), s.Right(12))
			})
			ui.Show(func() bool { return l().Quality != "" }, func() {
				ui.Text(func() string { return l().Quality }).Style(overlayS, s.Bottom(12), s.Left(12), fTabular)
			})
			if overlay != nil {
				overlay()
			}
			ui.Button(L.LiveStop()).Style(liveStopS).Disabled(func() bool { return l().Phase == model.LiveEnding }).
				OnClick(func() { a.stopLive(model.StopButton) })
		}, func() {
			a.livePanel(l)
			if overlay != nil {
				overlay()
			}
		})
	})
}

// thirds is the rule-of-thirds grid over the picture.
func thirds() {
	ui.Row().Style(fillS, s.Gap(0), s.Align(s.Stretch)).Children(func() {
		for i := range 3 {
			ui.Box().Style(s.Grow(1), s.Basis(0), s.When(i < 2, s.BorderWidth(0, 1, 0, 0)), s.BorderColor(thirdLine))
		}
	})
	ui.Column().Style(fillS, s.Gap(0), s.Align(s.Stretch)).Children(func() {
		for i := range 3 {
			ui.Box().Style(s.Grow(1), s.Basis(0), s.When(i < 2, s.BorderWidth(0, 0, 1, 0)), s.BorderColor(thirdLine))
		}
	})
}

// livePanel: live view off (what it does, and Start), not available on this
// system, or how the last one ended and what to do.
func (a *App) livePanel(l func() model.Live) {
	ended := func() bool { return l().Phase == model.LiveEnded }
	ui.Column().Style(fillS, s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(24)).Children(func() {
		ui.Icon(func() *ui.SVG {
			if ended() {
				switch l().Tone {
				case model.Bad:
					return icDeclined
				}
				return icInfo
			}
			return icEye
		}).Style(s.Width(36), s.Height(36), s.TextColor(func() s.Color {
			if ended() && l().Tone == model.Bad {
				return tDanger
			}
			return tTextMuted
		}))
		ui.Text(func() string { return l().Title }).Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(tText), s.TextAlign(s.Center)).
			Role(ui.RoleHeading)
		ui.Text(func() string { return l().Body }).Style(s.FontSize(14), s.LineHeight(1.5), s.TextColor(tTextMuted), s.TextAlign(s.Center), s.MaxWidth(440))
		ui.Show(func() bool { return l().Hint != "" }, func() {
			ui.Text(func() string { return L.HintLine(l().Hint) }).Style(tyBody2, s.FontSize(13), s.TextAlign(s.Center), s.MaxWidth(440))
		})
		ui.Show(func() bool { return l().Detail != "" }, func() {
			ui.Text(func() string { return l().Detail }).Style(tyCap, s.TextAlign(s.Center), s.MaxWidth(440))
		})
		ui.For(func() []model.Line { return l().Extra }, func(ln model.Line) string { return ln.Text }, func(ln model.Line) {
			ui.Text(ln.Text).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextAlign(s.Center), s.TextColor(toneColor(ln.Tone)))
		})
		ui.Row().Style(s.Gap(8), s.Margin(4, 0, 0, 0)).Children(func() {
			ui.Show(func() bool { return l().Dismiss }, func() {
				button(L.LiveDismiss()).Style(s.Height(44), s.Padding(0, 18), s.Radius(10), s.FontSize(15)).
					OnClick(func() { a.liveEnd.Set(nil) })
			})
			ui.Button(L.LiveStart()).Style(btnPrimary, s.Height(44), s.Padding(0, 22), s.Radius(10), s.FontSize(15)).
				Disabled(func() bool { return !l().Start.Enabled }).Tooltip(func() string { return l().Start.Reason }).
				OnClick(a.startLive)
		})
		ui.Show(func() bool { return !l().Start.Enabled && l().Start.Reason != "" }, func() {
			ui.Text(func() string { return l().Start.Reason }).Style(tyCap, s.TextAlign(s.Center))
		})
	})
}

// confirmDialog asks before a sync or the file list ends live view: "Stop
// live view and sync?". Live view never ends for them silently.
func (a *App) confirmDialog() {
	title := func() string {
		if a.confirmKind.Get() == conflictFiles {
			return L.ConfirmFilesTitle()
		}
		return L.ConfirmSyncTitle()
	}
	ui.Watch(a.confirmOpen.Get, func(open, was bool) {
		if was && !open {
			a.confirmClosed()
		}
	})
	ui.DialogBase(a.confirmOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(tScrim), s.Align(s.Center), s.Justify(s.Center), s.Padding(24))
		panel.Style(sheetPanelS).Label(title)
		ui.Icon(icEye).Style(s.Width(40), s.Height(40), s.TextColor(tAccentFg))
		ui.Text(title).Style(sheetTitleS).Role(ui.RoleHeading)
		ui.Text(L.ConfirmBody()).Style(sheetBodyS)
		ui.Row().Style(s.Gap(8)).Children(func() {
			button(L.Cancel()).Style(sheetBtnS).OnClick(func() { a.confirmOpen.Set(false) })
			primaryButton(func() string {
				if a.confirmKind.Get() == conflictFiles {
					return L.ConfirmFiles()
				}
				return L.ConfirmSync()
			}).Style(sheetBtnS, s.FontWeight(s.Semibold)).OnClick(a.confirmed)
		})
	})
}
