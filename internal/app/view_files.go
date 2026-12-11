package app

import (
	"slices"
	"strings"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

// The fade at the foot of the grid, above the selection bar: bands of the
// window's colour, ever more opaque (MyGo draws no gradients).
const fadeBands, fadeBand = 8, 3

var (
	// A card covers its whole cell, the padding GridView gives each cell
	// included: so the grid's edges line up with the toolbar's, the grid's
	// Gap is the space between cards, and every card of a row is as tall.
	// The chosen ring is inset, as the cell clips what goes past it.
	fileCardS = s.Of(s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Gap(0), s.Padding(0),
		s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Radius(12), s.BorderWidth(1), s.BorderColor(tBorder), s.Background(tBgSurface),
		s.Overflow(s.Clip), s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(tBorderCtl)),
		s.Checked(s.BorderColor(tAccent), s.Shadow(s.BoxShadow{Spread: 1, Color: tAccent, Inset: true})))
	thumbS = s.Of(s.Width(s.Fill), s.Height(112), s.NoShrink(true))
	checkS = s.Of(s.Position(s.Absolute), s.Top(8), s.Left(8), s.Width(20), s.Height(20), s.Radius(6), s.BorderWidth(2),
		s.BorderColor(s.RGBA(255, 255, 255, 0.95)), s.Background(s.RGBA(255, 255, 255, 0.55)), s.Align(s.Center), s.Justify(s.Center))
	checkOnS = s.Of(s.BorderColor(tAccent), s.Background(tAccent))
	badgeS   = s.Of(s.Position(s.Absolute), s.Right(8), s.Bottom(8), s.Padding(2, 6), s.Radius(5),
		s.Background(s.RGBA(20, 20, 20, 0.72)), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#FFFFFF")), fTabular)
	kindIconS = s.Of(s.Attach(s.AnchorCenter, s.AnchorCenter), s.Width(28), s.Height(28),
		s.TextColor(s.LightDark(s.RGBA(26, 26, 26, 0.45), s.RGBA(255, 255, 255, 0.4))))
	searchS = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Height(38), s.Padding(0, 12), s.Radius(9),
		s.BorderWidth(1), s.BorderColor(tBorderCtl), s.Background(tBgSurface), s.TextColor(tTextMuted),
		s.Grow(1), s.Basis(240), s.MinWidth(160), s.FocusWithin(s.BorderColor(tAccent)))
)

// filesPane: the camera's files as cards; a click chooses or leaves a file, and
// the chosen ones download. Listing joins the camera's Wi-Fi and keeps the
// session while the view shows.
func (a *App) filesPane() {
	tr := ui.NewMemo(func() model.SyncCard {
		return model.MakeSyncCard(a.state.Get(), osmo.OpList, osmo.OpPull, osmo.OpConnect)
	})
	active := func() bool { return tr.Get().Hero != "" }
	end := ui.NewMemoFunc(func() model.End {
		o := a.filesEnd.Get()
		if o != nil && o.Kind == osmo.OpList && o.Err == nil {
			return model.End{} // the list itself says it
		}
		return model.MakeEnd(o, a.state.Get())
	}, nil)
	canList := ui.NewMemo(func() model.Button { return model.CanList(a.state.Get(), a.busy.Get(), a.now.Get()) })
	canGet := ui.NewMemo(func() model.Button {
		return model.CanDownload(a.state.Get(), a.busy.Get(), a.sel.Len(), a.now.Get())
	})
	shown := ui.NewMemoFunc(func() []fileRow {
		kind, store, q := a.showKind.Get(), a.showStore.Get(), a.query.Get()
		var out []fileRow
		for _, r := range a.files.Get() {
			if model.FileMatches(r.File, kind, store, q) {
				out = append(out, r)
			}
		}
		return out
	}, nil)
	both := ui.NewMemo(func() bool { return model.BothStorages(a.filesOnlyOf(a.files.Get())) })
	summary := func() string {
		if !a.listed.Get() {
			return ""
		}
		rs := a.files.Get()
		return model.FilesSummary(len(rs), countDone(rs))
	}
	storage := func() {
		ui.Show(func() bool { return a.listed.Get() && both.Get() }, func() {
			segmented(a.showStore, L.StorageLabel(), []string{L.StorageAll(), L.StorageSD(), L.StorageInternal()}, segGroupS, segItemS, nil)
		})
	}
	a.pageWith(L.TabFiles(), summary, storage, false, func() {
		ui.Show(a.listed, func() { a.filesToolbar(canList.Get) })
		ui.Show(active, func() { transferStrip(tr.Get, a.cancel, func() bool { return !a.mediaRunning() }) })
		ui.Show(func() bool { return end.Get().Shown && !active() }, func() { endCard(end.Get, nil) })
		ui.Show(a.listed, func() {
			ui.Show(func() bool { return len(shown.Get()) > 0 }, func() {
				ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
					// No padding at the sides: the cards line up with the
					// toolbar, and the overlay scroll bar goes over their
					// edge. At the foot, room to scroll the last row clear
					// of the fade.
					ui.GridView(shown.Get, func(r fileRow) string { return r.Path }, a.fileCell).
						CellSize(184, 190).ItemLabel(func(r fileRow) string { return r.Name }).Label(L.TabFiles()).
						Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 0, fadeBands*fadeBand, 0), s.Gap(16))
					gridFade()
				})
			}, func() {
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Padding(40)).Children(func() {
					ui.Text(func() string {
						if len(a.files.Get()) == 0 {
							return L.FilesNone()
						}
						return L.FilesNoMatch()
					}).Style(tySmall)
				})
			})
			a.selectionBar(canGet.Get)
		}, func() {
			filesEmpty(canList.Get, a.listFiles)
		})
	})
}

// mediaRunning: the app lists, downloads or connects; Cancel stops it.
func (a *App) mediaRunning() bool {
	return a.busy.Get() && a.op != nil && (model.IsMedia(a.op.kind) || a.op.kind == osmo.OpPull)
}

func countDone(rs []fileRow) int {
	n := 0
	for _, r := range rs {
		if r.Done {
			n++
		}
	}
	return n
}

func (a *App) filesOnlyOf(rs []fileRow) []osmo.File {
	out := make([]osmo.File, len(rs))
	for i, r := range rs {
		out[i] = r.File
	}
	return out
}

// filesToolbar: the filter's text, the kinds, and Reload.
func (a *App) filesToolbar(can func() model.Button) {
	ui.Row().Style(s.Gap(10), s.Wrap(true)).Children(func() {
		ui.Row().Style(searchS).Children(func() {
			ui.Icon(icSearch).Style(s.Width(16), s.Height(16), s.NoShrink(true))
			ui.TextInput(a.query).Placeholder(L.FilterPlaceholder()).Label(L.FilterLabel()).
				Style(s.Grow(1), s.MinWidth(0), s.BorderWidth(0), s.Background(s.Transparent), s.Padding(0), s.FontSize(14),
					s.TextColor(tText), s.Focused(s.Shadow([]s.BoxShadow(nil))))
		})
		segmented(a.showKind, L.ShowAll(), []string{L.ShowAll(), L.ShowVideos(), L.ShowPhotos()}, chipGroupS, chipS, nil)
		ui.Button(L.FilesReload()).Style(btnSecondary, s.Height(38)).
			Disabled(func() bool { return !can().Enabled }).Tooltip(func() string { return can().Reason }).
			OnClick(a.listFiles)
	})
}

// filesEmpty: before the list, what listing does and the button that does it.
func filesEmpty(can func() model.Button, list func()) {
	ui.Column().Style(cardS, s.Padding(40), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Icon(icFiles).Style(s.Width(36), s.Height(36), s.TextColor(tTextMuted))
		ui.Text(L.FilesEmptyTitle()).Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(tText))
		ui.Text(L.FilesIntro()).Style(s.FontSize(14), s.LineHeight(1.5), s.TextColor(tTextMuted), s.TextAlign(s.Center), s.MaxWidth(440))
		ui.Button(L.FilesConnect()).Style(btnPrimary, btnMedium, s.MarginTop(4)).
			Disabled(func() bool { return !can().Enabled }).OnClick(list)
		reason(can, func() string { return "" })
	})
}

// transferStrip: a list or download that runs, with Cancel.
func transferStrip(c func() model.SyncCard, cancel func(), cantCancel func() bool) {
	ui.Column().Style(cardS, s.Padding(16, 20), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Gap(16), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return c().Hero }).Style(s.FontSize(15), tyStrong, fTabular)
			ui.Row().Style(s.Grow(1), s.GapX(20), s.FontSize(13), s.TextColor(tTextMuted)).Children(func() {
				ui.Show(func() bool { return c().Done != "" }, func() {
					numberText(func() string { return c().Done }, func(rest string) string { return rest + " " + L.OfTotal(c().Total) })
				})
				ui.Text(func() string { return c().Speed }).Style(fTabular)
				ui.Text(func() string { return c().ETA }).Style(fTabular)
			})
			ui.Button(L.Cancel()).Style(btnSecondary).Disabled(cantCancel).OnClick(cancel)
		})
		bar(func() float64 { return c().Overall }, 6, tAccent).Label(L.Overall())
	})
}

// selectionBar: how many files are chosen and their size, Clear, Download.
func (a *App) selectionBar(can func() model.Button) {
	chosen := ui.NewMemoFunc(func() []osmo.File {
		var out []osmo.File
		for _, r := range a.files.Get() {
			if a.sel.Has(r.Path) {
				out = append(out, r.File)
			}
		}
		return out
	}, nil)
	ui.Row().Style(s.Gap(12), s.Wrap(true), s.Padding(12, 16), s.Radius(12), s.Background(tBgSurface),
		s.BorderWidth(1), s.BorderColor(tBorder), s.NoShrink(true)).Children(func() {
		ui.Row().Style(s.Gap(0), s.Grow(1), s.FontSize(14), s.TextColor(tText2)).Children(func() {
			ui.Text(func() string { n, _ := model.SelectionText(chosen.Get()); return n }).Style(tyStrong)
			ui.Text(func() string { _, b := model.SelectionText(chosen.Get()); return " · " + b }).Style(fTabular)
		})
		ui.Text(func() string {
			if b := can(); !b.Enabled && len(chosen.Get()) > 0 {
				return b.Reason
			}
			return ""
		}).Style(tySmall)
		ui.Button(L.ClearSelection()).Style(btnSecondary, s.Height(38)).
			Disabled(func() bool { return a.sel.Len() == 0 }).OnClick(func() { a.sel.Clear() })
		ui.Button(L.DownloadSelected()).Style(btnPrimary, s.Height(38), s.Padding(0, 18)).
			Disabled(func() bool { return !can().Enabled }).Tooltip(func() string { return can().Reason }).
			OnClick(a.download)
	})
}

// fileCell is a file's card: a placeholder thumbnail (the core gives no
// thumbnails yet) with its kind, the check box and the length or type, then
// the name, size, date and whether it is on this computer.
func (a *App) fileCell(r fileRow, _ ui.ListRow) {
	on := func() bool { return a.sel.Has(r.Path) }
	region := ui.Current().Region() // the system's formats: 12- or 24-hour time
	icon := icPhoto
	if r.Kind == osmo.KindVideo {
		icon = icVideo
	}
	ui.ButtonBase().Style(fileCardS).Checked(on).Label(L.ChooseFile(r.Name)).
		OnClick(func() { a.sel.Toggle(r.Path) }).Children(func() {
		ui.Box().Style(thumbS, s.Background(tTints[model.Tint(r.Name, len(tTints))])).Children(func() {
			ui.Icon(icon).Style(kindIconS)
			ui.Box().Style(checkS, s.When(on, checkOnS)).Children(func() {
				ui.Show(on, func() {
					ui.Icon(icCheck).Style(s.Width(12), s.Height(12), s.TextColor(s.Hex("#FFFFFF")))
				})
			})
			ui.Text(model.FileBadge(r.File)).Style(badgeS)
		})
		ui.Column().Style(s.Gap(3), s.Padding(10, 12, 12, 12)).Children(func() {
			ui.Text(r.Name).Style(s.FontSize(13), tyStrong, oneLine)
			// One line, short enough for the narrowest card: "147 MiB ·
			// Dec 10 · 15:28", the hours as the system's settings say.
			ui.Text(func() string { return model.FileCardMeta(r.File, region.Get().HourCycle) }).
				Style(s.FontSize(12), s.TextColor(tTextMuted), oneLine)
			if r.Done {
				ui.Text(L.DownloadedMark()).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(tTextMuted), noWrap).Label(L.Downloaded())
			}
		})
	})
}

// gridFade fades the grid's last visible row into the selection bar below it.
func gridFade() {
	ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Gap(0)).PassThrough(true).Children(func() {
		for i := 1; i <= fadeBands; i++ {
			a := float32(i) / fadeBands
			a = a * a // eases in, as a gradient seen on screen
			ui.Box().Style(s.Height(fadeBand), s.Width(s.Fill), s.Background(s.LightDark(s.RGBA(0xF7, 0xF7, 0xF5, a), s.RGBA(0x18, 0x19, 0x1B, a))))
		}
	}).Role(ui.RoleNone)
}

// sortRows puts the newest first, a series in its order.
func sortRows(rs []fileRow) {
	slices.SortStableFunc(rs, func(x, y fileRow) int {
		if c := y.Taken.Compare(x.Taken); c != 0 {
			return c
		}
		return strings.Compare(x.Name, y.Name)
	})
}
