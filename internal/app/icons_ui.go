package app

import "github.com/egoist/mygo/ui"

// The design's stroke icons (24×24, 2 px stroke), from the mockups. ui.Icon
// draws them in the text color.
func strokeIcon(body string, width string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#000" stroke-width="` +
		width + `" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	icSync     = strokeIcon(`<path d="M21 12a9 9 0 0 1-15.5 6.2M3 12a9 9 0 0 1 15.5-6.2"/><path d="M18 2v4h-4M6 22v-4h4"/>`, "2")
	icFiles    = strokeIcon(`<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>`, "2")
	icCamera   = strokeIcon(`<rect x="2" y="6" width="15" height="12" rx="2"/><path d="M17 10l5-3v10l-5-3"/>`, "2")
	icSettings = strokeIcon(`<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-2.9 1.2V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-2.9-1.2l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0-1.2-2.9H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.2-2.9l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 2.9-1.2V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 2.9 1.2l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0 1.2 2.9H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>`, "2")
	icWiFi     = strokeIcon(`<path d="M5 12.5a10 10 0 0 1 14 0M8.5 16a5 5 0 0 1 7 0"/><circle cx="12" cy="19.5" r="1"/>`, "2")
	icEye      = strokeIcon(`<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>`, "1.6")
	icFolder   = strokeIcon(`<path d="M3 7h6l2 2h10v10H3z"/>`, "2")
	icSearch   = strokeIcon(`<circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/>`, "2")
	icCheck    = strokeIcon(`<path d="M5 12l5 5L20 7"/>`, "3.5")
	icVideo    = strokeIcon(`<path d="M4 6h11a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2zM17 10l5-3v10l-5-3"/>`, "1.8")
	icPhoto    = strokeIcon(`<path d="M4 7h3l2-3h6l2 3h3a1 1 0 0 1 1 1v11a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V8a1 1 0 0 1 1-1zM12 17a4 4 0 1 0 0-8 4 4 0 0 0 0 8z"/>`, "1.8")
	icDeclined = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M9 9l6 6M15 9l-6 6"/>`, "1.8")
	icCamLarge = strokeIcon(`<rect x="2" y="6" width="15" height="12" rx="2"/><path d="M17 10l5-3v10l-5-3"/>`, "1.6")
	icInfo     = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>`, "2")
	icClock    = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`, "1.8")
	// icLogo is the seedling lens of the sidebar (28×28 in the mockup).
	icLogo = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 28 28" fill="none" stroke="#000" stroke-width="1.8"><circle cx="14" cy="16" r="9"/><circle cx="14" cy="16" r="4"/><path d="M14 7c0-3 2-5 5-5 0 3-2 5-5 5z"/></svg>`))
)
