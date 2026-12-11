package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	L "github.com/Padomart/offshoot/locales"
)

// liveFrame is the Camera view's 16:9 frame. Live view is not in this version
// (it needs core work and a protocol capture), so the frame shows only its
// "off" panel, with Start live view disabled and why. It is a view of its own
// so that the stream, its overlays (rule of thirds, resolution and latency)
// and Stop drop in here without touching the rest of the Camera view.
//
// overlay draws over the frame whatever it shows (the REC badge).
func liveFrame(overlay func()) {
	ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Radius(14), s.Overflow(s.Clip),
		s.BorderWidth(1), s.BorderColor(tBorder), s.Background(tBgSurface)).Children(func() {
		liveOffPanel()
		if overlay != nil {
			overlay()
		}
	})
}

// liveOffPanel: what live view would do, and that it comes later.
func liveOffPanel() {
	ui.Column().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(24)).Children(func() {
		ui.Icon(icEye).Style(s.Width(36), s.Height(36), s.TextColor(tTextMuted))
		ui.Text(L.LiveOffTitle()).Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(tText))
		ui.Text(L.LiveOffBody()).Style(s.FontSize(14), s.LineHeight(1.5), s.TextColor(tTextMuted), s.TextAlign(s.Center), s.MaxWidth(400))
		ui.Button(L.LiveStart()).Style(btnPrimary, s.Height(44), s.Padding(0, 22), s.Radius(10), s.FontSize(15)).
			Disabled(true).Tooltip(L.LiveLater())
		ui.Text(L.LiveLater()).Style(tyCap)
	})
}
