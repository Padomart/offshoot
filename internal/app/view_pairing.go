package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

var (
	sheetPanelS = s.Of(s.Width(s.Fill), s.MaxWidth(420), s.Padding(28), s.Gap(14), s.Align(s.Center), s.Radius(16),
		s.Background(tBgSurface), s.Shadow(s.BoxShadow{Y: 20, Blur: 50, Color: s.RGBA(0, 0, 0, 0.18)}))
	sheetTitleS = s.Of(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(tText), s.TextAlign(s.Center))
	sheetBodyS  = s.Of(s.FontSize(14), s.LineHeight(1.5), s.TextColor(tText2), s.TextAlign(s.Center))
	sheetCodeS  = s.Of(s.FontSize(44), s.FontWeight(s.Bold), s.LetterSpacing(8), s.Padding(0, 0, 0, 8), s.TextColor(tText), fTabular)
	sheetBtnS   = s.Of(s.Height(40), s.Padding(0, 18), s.Radius(10), s.FontSize(14))
)

// pairingSheet: over the window while the camera asks, on its screen, to
// accept this computer (with the code it shows and how long it waits), and
// after it declined or did not answer, with Try again. Closing it while the
// camera waits cancels what waits.
func (a *App) pairingSheet() {
	sheet := ui.NewMemo(func() model.PairSheet {
		return model.MakePairSheet(a.state.Get(), a.pairFail.Get(), a.apSince, a.now.Get())
	})
	// Every way the sheet closes (Cancel, Close, Escape, a click beside it)
	// goes through here; the app closing it as the approval ends is a no-op.
	ui.Watch(a.sheetOpen.Get, func(open, was bool) {
		if was && !open {
			a.sheetClosed()
		}
	})
	ui.DialogBase(a.sheetOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(tScrim), s.Align(s.Center), s.Justify(s.Center), s.Padding(24))
		panel.Style(sheetPanelS).Label(func() string { return sheet.Get().Title })
		ui.Show(func() bool { return sheet.Get().State == model.SheetWaiting }, func() {
			ui.Icon(icCamLarge).Style(s.Width(40), s.Height(40), s.TextColor(tAccentFg))
			ui.Text(func() string { return sheet.Get().Title }).Style(sheetTitleS).Role(ui.RoleHeading)
			ui.Text(func() string { return sheet.Get().Body }).Style(sheetBodyS)
			ui.Show(func() bool { return sheet.Get().Code != "" }, func() {
				ui.Text(func() string { return sheet.Get().Code }).Style(sheetCodeS).Label(L.PairCodeLabel())
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
				bar(func() float64 { return sheet.Get().Left }, 6, tAccent)
				ui.Text(func() string { return sheet.Get().LeftText }).Style(tyCap, fTabular)
			})
			button(L.Cancel()).Style(sheetBtnS).OnClick(func() { a.sheetOpen.Set(false) })
		}, func() {
			ui.Icon(func() *ui.SVG {
				if sheet.Get().State == model.SheetTimedOut {
					return icClock
				}
				return icDeclined
			}).Style(s.Width(40), s.Height(40), s.TextColor(func() s.Color {
				if sheet.Get().State == model.SheetTimedOut {
					return tNoticeFg
				}
				return tDanger
			}))
			ui.Text(func() string { return sheet.Get().Title }).Style(sheetTitleS).Role(ui.RoleHeading)
			ui.Text(func() string { return sheet.Get().Body }).Style(sheetBodyS)
			ui.Row().Style(s.Gap(8)).Children(func() {
				button(L.Close()).Style(sheetBtnS).OnClick(func() { a.sheetOpen.Set(false) })
				primaryButton(L.TryAgain()).Style(sheetBtnS, s.FontWeight(s.Semibold)).OnClick(a.pairAgain)
			})
		})
	})
}
