package app

import (
	"os"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

// syncPane: where files go, the running sync or Sync now, and how the last
// sync ended.
func (a *App) syncPane() {
	can := ui.NewMemo(func() model.Button { return model.CanSync(a.state.Get(), a.busy.Get(), a.now.Get()) })
	card := ui.NewMemo(func() model.SyncCard { return model.MakeSyncCard(a.state.Get(), osmo.OpSync) })
	active := func() bool { return a.syncing() || card.Get().Hero != "" }
	hero := ui.NewMemo(func() model.SyncHero { return model.MakeSyncHero(a.state.Get(), a.now.Get()) })
	end := ui.NewMemoFunc(func() model.End { return model.MakeEnd(a.syncEnd.Get(), a.state.Get()) }, nil)
	a.page(L.TabSync(), a.destination_, true, func() {
		ui.Show(active, func() {
			syncCard(card.Get, a.cancel, func() bool { return !a.syncing() })
			fileCard(card.Get)
		}, func() {
			ui.Show(func() bool { return end.Get().Shown }, func() {
				endCard(end.Get, func() { a.syncNow(true) })
			})
			ui.Row().Style(cardS, s.Padding(32), s.Gap(24), s.Wrap(true), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Column().Style(s.Gap(6), s.Grow(1), s.Basis(320), s.MinWidth(0)).Children(func() {
					ui.Text(func() string { return hero.Get().Title }).Style(tyHero)
					ui.Text(func() string { return hero.Get().Sub }).Style(s.FontSize(15), s.TextColor(tTextMuted))
				})
				ui.Column().Style(s.Gap(8), s.Align(s.End)).Children(func() {
					ui.Button(L.SyncNow()).Style(btnPrimary, btnLarge).
						Disabled(func() bool { return !can.Get().Enabled }).OnClick(func() { a.syncNow(false) })
					reason(can.Get, func() string { return "" }).Style(s.TextAlign(s.End), s.MaxWidth(260))
				})
			})
		})
	})
}

// destination_ is the header of Sync: where files go, and a button that shows
// the folder.
func (a *App) destination_() {
	home, _ := os.UserHomeDir()
	friendly := ui.NewMemo(func() string { return model.FriendlyPath(a.dest.Get(), home, os.TempDir()) })
	exists := ui.NewMemo(func() bool {
		a.syncEnd.Get() // a download may have made it
		a.filesEnd.Get()
		p, err := osmo.ExpandHome(a.dest.Get())
		if err != nil {
			return false
		}
		fi, err := os.Stat(p)
		return err == nil && fi.IsDir()
	})
	ui.Row().Style(s.Gap(5), s.FontSize(13), s.TextColor(tTextMuted)).Children(func() {
		ui.Text(L.SavingTo())
		ui.Text(friendly).Style(tyStrong, oneLine).Tooltip(a.dest)
	})
	ui.Button(revealLabel()).Style(btnSecondary, s.Height(32), s.Padding(0, 12), s.Radius(8), s.FontSize(13)).
		Disabled(func() bool { return !exists.Get() }).
		Tooltip(func() string {
			if exists.Get() {
				return ""
			}
			return L.ReasonNoFolder()
		}).
		OnClick(a.revealDest)
}

// revealDest shows the destination folder in the system's file manager.
func (a *App) revealDest() {
	if p, err := osmo.ExpandHome(a.dest.Peek()); err == nil {
		if err := mygo.Shell.OpenPath(p); err != nil {
			a.toast(err.Error())
		}
	}
}

// syncing: the app's sync runs.
func (a *App) syncing() bool {
	return a.busy.Get() && a.op != nil && a.op.kind == osmo.OpSync
}

// syncCard is the running sync: what it does, how far it is, Cancel.
func syncCard(c func() model.SyncCard, cancel func(), cantCancel func() bool) {
	ui.Column().Style(cardS, s.Padding(24), s.Gap(18)).Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.End), s.Wrap(true), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Column().Style(s.Gap(4), s.MinWidth(0)).Children(func() {
				ui.Text(func() string { return c().Eyebrow }).Style(tyEyebrow)
				ui.Text(func() string { return c().Hero }).Style(tyHero).Label(L.Overall())
			})
			ui.Button(L.Cancel()).Style(btnSecondary, btnMedium).Disabled(cantCancel).OnClick(cancel)
		})
		bar(func() float64 { return c().Overall }, 10, tAccent).Label(L.Overall())
		ui.Row().Style(s.Wrap(true), s.GapX(24), s.GapY(8), s.FontSize(14), s.TextColor(tTextMuted)).Children(func() {
			ui.Show(func() bool { return c().Done != "" }, func() {
				numberText(func() string { return c().Done }, func(rest string) string { return rest + " " + L.OfTotal(c().Total) })
			})
			ui.Show(func() bool { return c().Speed != "" }, func() {
				numberText(func() string { return c().Speed }, nil)
			})
			ui.Text(func() string { return c().ETA }).Style(fTabular)
		})
	})
}

// numberText shows "33.1 MiB of 214.7 MiB" with the number set apart. more
// writes what follows the number ("" keeps the unit).
func numberText(v func() string, more func(rest string) string) {
	ui.Row().Style(s.Gap(0), fTabular).Children(func() {
		ui.Text(func() string { n, _ := model.SplitNumber(v()); return n }).Style(tyStrong)
		ui.Text(func() string {
			_, rest := model.SplitNumber(v())
			if more != nil {
				return more(rest)
			}
			return rest
		}).Style(noWrap)
	})
}

// fileCard is the file being downloaded, and how many come after it.
func fileCard(c func() model.SyncCard) {
	ui.Show(func() bool { return c().File != "" }, func() {
		ui.Column().Style(listCardS).Children(func() {
			ui.Row().Style(listRowS).Children(func() {
				ui.Column().Style(s.Gap(6), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(func() string { return c().File }).Style(s.FontSize(14), tyStrong, oneLine)
					bar(func() float64 { return c().FileFrac }, 4, tAccent).Label(L.CurrentFile())
				})
				ui.Text(func() string { return c().FileSize }).Style(s.FontSize(13), s.TextColor(tTextMuted), s.Width(110), s.TextAlign(s.End), fTabular)
				ui.Text(func() string { return c().FileState }).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(tAccentFg),
					s.Width(140), s.TextAlign(s.End), fTabular)
			})
			ui.Show(func() bool { return c().More > 0 }, func() {
				ui.Text(func() string { return L.MoreFiles(c().More) }).Style(tySmall, s.Padding(12, 20))
			})
		})
	})
}

// endCard shows how a transfer ended: saved, canceled or failed, and Wi-Fi.
func endCard(end func() model.End, all func()) {
	ui.Column().Style(cardS, s.Gap(8)).Children(func() {
		lineText(func() model.Line { return end().Title }, s.Of(s.FontSize(15), s.FontWeight(s.Semibold)))
		ui.For(func() []string { return end().Lines }, func(l string) string { return l }, func(l string) {
			ui.Text(l).Style(tyBody2, s.FontSize(13))
		})
		problemView(func() model.Problem { return end().Problem }, model.Neutral, false)
		ui.Show(func() bool { return end().OfferAll && all != nil }, func() {
			ui.Row().Style(rowS, s.MarginTop(4)).Children(func() {
				primaryButton(L.SyncAll()).OnClick(all)
				ui.Text(L.SyncAllHint()).Style(tySmall)
			})
		})
		ui.Show(func() bool { return end().WiFi.Text != "" }, func() {
			lineText(func() model.Line { return end().WiFi }, s.Of(s.FontSize(13), s.FontWeight(s.Semibold)))
		})
	})
}
