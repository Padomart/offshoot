package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The design's tokens (docs/design/DESIGN.md), each a light and dark pair.
// Only the light theme is designed; dark keeps the structure with the
// neutrals turned over and the same green, lifted to read on dark.
var (
	tBgWindow    = s.LightDark(s.Hex("#F7F7F5"), s.Hex("#18191B"))
	tBgSidebar   = s.LightDark(s.Hex("#F1F1EE"), s.Hex("#1F2022"))
	tBgSurface   = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#242528"))
	tBgHover     = s.LightDark(s.Hex("#F4F4F1"), s.Hex("#2C2D30"))
	tBgPressed   = s.LightDark(s.Hex("#ECECE8"), s.Hex("#333437"))
	tBgMuted     = s.LightDark(s.Hex("#F1F1EE"), s.Hex("#2A2B2E"))
	tBgSegmented = s.LightDark(s.Hex("#E9E9E4"), s.Hex("#2E2F32"))
	tSegChosen   = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#45464A"))
	tBgTrack     = s.LightDark(s.Hex("#ECECE8"), s.Hex("#36373A"))
	tBorder      = s.LightDark(s.Hex("#E1E1DC"), s.Hex("#34353A"))
	tBorderCtl   = s.LightDark(s.Hex("#D9D9D4"), s.Hex("#46474C"))
	tDivider     = s.LightDark(s.Hex("#EFEFEB"), s.Hex("#2E2F33"))
	tText        = s.LightDark(s.Hex("#1A1A1A"), s.Hex("#ECECEA"))
	tText2       = s.LightDark(s.Hex("#3C4043"), s.Hex("#C9CBCD"))
	tTextMuted   = s.LightDark(s.Hex("#5F6368"), s.Hex("#9AA0A6"))
	tAccent      = s.LightDark(s.Hex("#2F6B3A"), s.Hex("#3F8A4C")) // fills: buttons, bars
	tAccentHover = s.LightDark(s.Hex("#1F4A27"), s.Hex("#4C9C5A"))
	tAccentPress = s.LightDark(s.Hex("#173A1E"), s.Hex("#357A41"))
	tAccentFg    = s.LightDark(s.Hex("#2F6B3A"), s.Hex("#7CC48A")) // accent as text
	tOnAccent    = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#FFFFFF"))
	tNoticeBg    = s.LightDark(s.Hex("#FFF4E0"), s.Hex("#3A2C12"))
	tNoticeFg    = s.LightDark(s.Hex("#7A4A00"), s.Hex("#F2C57C"))
	tDanger      = s.LightDark(s.Hex("#A32820"), s.Hex("#FF7B72"))
	tRecord      = s.LightDark(s.Hex("#E5372C"), s.Hex("#FF453A"))
	tLiveFrame   = s.LightDark(s.Hex("#15181B"), s.Hex("#0E1012"))
	tSwitchOff   = s.LightDark(s.Hex("#C9C9C3"), s.Hex("#4A4B4F"))
	tDisabledBg  = s.LightDark(s.Hex("#ECECE8"), s.Hex("#2E2F32"))
	tDisabledFg  = s.LightDark(s.Hex("#8E9196"), s.Hex("#73777C"))
	tChipOn      = s.LightDark(s.Hex("#1A1A1A"), s.Hex("#ECECEA")) // a chosen filter chip
	tChipOnFg    = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1A1A1A"))
	tScrim       = s.LightDark(s.RGBA(26, 26, 26, 0.28), s.RGBA(0, 0, 0, 0.5))
)

// Thumbnail placeholder tints (until the core gives thumbnails).
var tTints = []s.Color{
	s.LightDark(s.Hex("#DCE5DA"), s.Hex("#2B332A")),
	s.LightDark(s.Hex("#D8E0E6"), s.Hex("#283037")),
	s.LightDark(s.Hex("#E6E0D4"), s.Hex("#36312A")),
	s.LightDark(s.Hex("#E3DCE2"), s.Hex("#342C33")),
	s.LightDark(s.Hex("#DDE3D2"), s.Hex("#2E3427")),
	s.LightDark(s.Hex("#D6DEE3"), s.Hex("#273036")),
	s.LightDark(s.Hex("#E5DED6"), s.Hex("#352F29")),
	s.LightDark(s.Hex("#DADFD8"), s.Hex("#2C302B")),
}

// themes are the window's light and dark themes, from the tokens. Disabled
// controls draw their own look (DisableAutoDimming), so they read as disabled
// and not as a faded accent.
func themes() (light, dark *ui.Theme) {
	mk := func(base *ui.Theme, side func(s.Color) s.Color) *ui.Theme {
		t := *base
		t.DisableAutoDimming = true
		t.Background = side(tBgWindow)
		t.Surface = side(tBgSurface)
		t.SurfaceHover = side(tBgHover)
		t.SurfacePressed = side(tBgPressed)
		t.Border = side(tBorderCtl)
		t.BorderStrong = side(tBorderCtl)
		t.Text = side(tText)
		t.TextMuted = side(tTextMuted)
		t.Accent = side(tAccent)
		t.AccentHover = side(tAccentHover)
		t.AccentPressed = side(tAccentPress)
		t.AccentText = side(tOnAccent)
		t.Danger = side(tDanger)
		t.Warning = side(tNoticeFg)
		t.Success = side(tAccentFg)
		t.Selection = side(tAccent).Alpha(0.25)
		t.Focus = side(tAccentFg).Alpha(0.6)
		t.Radius = 9
		return &t
	}
	light = mk(ui.LightTheme(), func(c s.Color) s.Color { return ui.LightTheme().Resolve(c) })
	dark = mk(ui.DarkTheme(), func(c s.Color) s.Color { return ui.DarkTheme().Resolve(c) })
	return light, dark
}

// Type.
var (
	fTabular  = s.FontFeatures("tnum")
	tyH1      = s.Of(s.FontSize(26), s.FontWeight(s.Bold), s.LetterSpacing(-0.26), s.TextColor(tText))
	tyHero    = s.Of(s.FontSize(34), s.FontWeight(s.Bold), s.LetterSpacing(-0.68), s.TextColor(tText), fTabular)
	tyEyebrow = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.LetterSpacing(0.78), s.TextColor(tAccentFg))
	tyH2      = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(tText))
	tyBody    = s.Of(s.FontSize(14), s.TextColor(tText))
	tyBody2   = s.Of(s.FontSize(14), s.TextColor(tText2))
	tySmall   = s.Of(s.FontSize(13), s.TextColor(tTextMuted))
	tyCap     = s.Of(s.FontSize(12), s.TextColor(tTextMuted))
	tyStrong  = s.Of(s.FontWeight(s.Semibold), s.TextColor(tText))
	tyDanger  = s.Of(s.FontSize(13), s.TextColor(tDanger))
	oneLine   = s.Of(s.SingleLine(true), s.MinWidth(0)) // cut with "…" where the row has no room
	noWrap    = s.Of(s.NoWrap(true))
)

// Layout and surfaces.
var (
	rowS  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10))
	colS  = s.Of(s.Direction(s.Vertical), s.Gap(6))
	pageS = s.Of(s.Width(s.Fill), s.Padding(28, 36), s.Gap(20))
	cardS = s.Of(s.Background(tBgSurface), s.BorderWidth(1), s.BorderColor(tBorder), s.Radius(14), s.Padding(20), s.Gap(14))
	// listCard holds rows separated by dividers, edge to edge.
	listCardS = s.Of(s.Background(tBgSurface), s.BorderWidth(1), s.BorderColor(tBorder), s.Radius(14), s.Overflow(s.Clip))
	listRowS  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Padding(14, 20), s.BorderWidth(0, 0, 1, 0), s.BorderColor(tDivider))
	noticeS   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(10, 14), s.Radius(10),
		s.Background(tNoticeBg), s.TextColor(tNoticeFg), s.FontSize(13))
	infoS = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(12, 14), s.Radius(10),
		s.Background(tBgSurface), s.BorderWidth(1), s.BorderColor(tBorder), s.FontSize(13))
	pillS = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Height(30), s.Padding(0, 12), s.Radius(15),
		s.Background(tBgSurface), s.BorderWidth(1), s.BorderColor(tBorder), s.FontSize(13), s.TextColor(tText2))
)

// Buttons. Disabled: grey fill, muted text, the not-allowed pointer; never a
// dimmer accent.
var (
	btnBase = s.Of(s.Height(36), s.Padding(0, 14), s.Radius(9), s.FontSize(14), s.Gap(8),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Disabled(s.Background(tDisabledBg), s.BorderColor(tDisabledBg), s.TextColor(tDisabledFg), s.Cursor(s.CursorNotAllowed)))
	btnSecondary = s.Of(btnBase, s.Background(tBgSurface), s.BorderWidth(1), s.BorderColor(tBorderCtl), s.TextColor(tText),
		s.Hover(s.Background(tBgHover)), s.Pressed(s.Background(tBgPressed)))
	btnPrimary = s.Of(btnBase, s.Background(tAccent), s.BorderWidth(1), s.BorderColor(tAccent), s.TextColor(tOnAccent), s.FontWeight(s.Semibold),
		s.Hover(s.Background(tAccentHover), s.BorderColor(tAccentHover)), s.Pressed(s.Background(tAccentPress), s.BorderColor(tAccentPress)))
	btnLarge  = s.Of(s.Height(52), s.Padding(0, 28), s.Radius(12), s.FontSize(16))
	btnMedium = s.Of(s.Height(40), s.Padding(0, 18), s.Radius(10))
	btnDanger = s.Of(btnSecondary, s.TextColor(tDanger))
	linkS     = s.Of(s.FontSize(13), s.TextColor(tAccentFg), s.Underline(true), s.UnderlineOffset(2), s.Cursor(s.CursorPointer), s.Hover(s.TextColor(tAccentHover)))
)

// button is a plain button of the design.
func button[V ui.StringValue](label V) ui.Element {
	return ui.Button(label).Style(btnSecondary)
}

// primaryButton is the green one.
func primaryButton[V ui.StringValue](label V) ui.Element {
	return ui.Button(label).Style(btnPrimary)
}

// bar is a progress bar of the design: a track and a fill, h high. frac is
// 0..1; below 0 the track shows empty (no total known yet).
func bar(frac func() float64, h float32, fill s.Color) ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(h), s.Radius(h/2), s.Background(tBgTrack), s.Overflow(s.Clip)).Children(func() {
		ui.Box().Style(s.Height(s.Fill), s.Radius(h/2), s.Background(fill),
			s.Width(func() s.Length { return s.Percent(float32(min(max(frac(), 0), 1) * 100)) }))
	})
}

// notice is the amber line of the design (the Mac is on the camera's Wi-Fi).
func notice(text func() string, trailing func()) {
	ui.Row().Style(noticeS).Children(func() {
		ui.Icon(icWiFi).Style(s.Width(16), s.Height(16), s.NoShrink(true))
		ui.Text(text).Style(s.Grow(1), s.MinWidth(0))
		if trailing != nil {
			trailing()
		}
	})
}

// statRow is a "label … value" row of a status list.
func statRow(label string, value func() string, last bool) {
	st := s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(10, 0), s.FontSize(14))
	if !last {
		st = s.Of(st, s.BorderWidth(0, 0, 1, 0), s.BorderColor(tDivider))
	}
	ui.Row().Style(st).Children(func() {
		ui.Text(label).Style(s.TextColor(tTextMuted), s.Grow(1))
		ui.Text(value).Style(tyStrong, fTabular, noWrap)
	})
}

// Segmented controls and chips.
var (
	segGroupS = s.Of(s.Direction(s.Horizontal), s.Padding(3), s.Radius(10), s.Background(tBgSegmented), s.Gap(0))
	segItemS  = s.Of(s.Height(30), s.Padding(0, 12), s.Radius(8), s.FontSize(13), s.TextColor(tText2), s.Cursor(s.CursorPointer),
		s.Justify(s.Center), s.NoWrap(true),
		s.Hover(s.TextColor(tText)),
		s.Checked(s.Background(tSegChosen), s.FontWeight(s.Semibold), s.TextColor(tText),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.08)})),
		s.Disabled(s.TextColor(tDisabledFg), s.Cursor(s.CursorNotAllowed)))
	chipGroupS = s.Of(s.Direction(s.Horizontal), s.Gap(10))
	chipS      = s.Of(s.Height(38), s.Padding(0, 14), s.Radius(9), s.BorderWidth(1), s.BorderColor(tBorderCtl), s.Background(tBgSurface),
		s.FontSize(13), s.TextColor(tText), s.Cursor(s.CursorPointer), s.Justify(s.Center), s.NoWrap(true),
		s.Hover(s.Background(tBgHover)),
		s.Checked(s.Background(tChipOn), s.BorderColor(tChipOn), s.TextColor(tChipOnFg), s.FontWeight(s.Medium)))
)

// segmented is the design's segmented control over sel: a track with the
// chosen segment raised; disabled (nil for never) disables every segment.
func segmented(sel *ui.Signal[int], label string, labels []string, group, item s.Attr, disabled func() bool) *ui.SegmentedParts {
	seg := ui.SegmentedBase(sel)
	seg.Group.Style(group).Label(label).Children(func() {
		for _, l := range labels {
			it := seg.Segment().Style(item).Label(l)
			if disabled != nil {
				it.Disabled(disabled)
			}
			it.Children(func() { ui.Text(l) })
		}
	})
	return seg
}
