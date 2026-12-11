package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

// The old styles, for the screens not restyled yet. Removed with the last one.
var (
	card   = cardS
	banner = s.Of(s.Width(s.Fill), s.Padding(12, 14), s.Gap(6), s.Radius(10), s.BorderWidth(1), s.BorderStyle(s.Solid))
	row    = rowS
	pane   = s.Of(s.Width(s.Fill), s.Grow(1), s.Gap(12), s.Padding(28, 36))
	title  = s.Of(s.FontSize(18), s.FontWeight(s.Bold))
	strong = tyStrong
	small  = s.Of(s.FontSize(12))
	muted  = tyCap
)

// approvalBanner shows the code the camera shows, and how long it waits.
func (a *App) approvalBanner() {
	ap := ui.NewMemo(func() model.Approval { return model.MakeApproval(a.state.Get(), a.now.Get()) })
	ui.Show(func() bool { return ap.Get().Shown }, func() {
		ui.Column().Style(banner, s.BorderColor(tNoticeFg), s.Background(tBgSurface)).Children(func() {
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

// pairingSheet: the approval shows as a banner until the sheet is built.
func (a *App) pairingSheet() {}
