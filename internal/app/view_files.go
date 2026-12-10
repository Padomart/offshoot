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

func fileCols() []ui.TableColumn {
	return []ui.TableColumn{
		{Title: L.ColName(), ID: "name", MinWidth: 220},
		{Title: L.ColType(), ID: "type", Width: 90},
		{Title: L.ColSize(), ID: "size", Width: 90, Align: s.End},
		{Title: L.ColDate(), ID: "date", Width: 150},
		{Title: L.ColSaved(), ID: "saved", Width: 70, Align: s.Center},
	}
}

// filesPane: the camera's files; several can be selected and downloaded.
// Listing joins the camera's Wi-Fi and keeps the session while the view shows.
func (a *App) filesPane() {
	tr := ui.NewMemo(func() model.Transfer {
		return model.MakeTransfer(a.state.Get(), osmo.OpList, osmo.OpPull, osmo.OpConnect)
	})
	end := ui.NewMemoFunc(func() model.End {
		o := a.filesEnd.Get()
		if o != nil && o.Kind == osmo.OpList && o.Err == nil {
			return model.End{} // the list itself says it
		}
		return model.MakeEnd(o, a.state.Get())
	}, nil)
	ui.Column().Style(pane).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Button(func() string {
				if a.listed.Get() {
					return L.FilesReload()
				}
				return L.FilesConnect()
			}).Disabled(a.busy).OnClick(a.listFiles)
			ui.PrimaryButton(func() string { return L.FilesDownload(a.sel.Len()) }).
				Disabled(func() bool { return a.busy.Get() || a.sel.Len() == 0 }).OnClick(a.download)
			ui.Button(L.Cancel()).Disabled(func() bool {
				return !a.busy.Get() || a.op == nil || !model.IsMedia(a.op.kind) && a.op.kind != osmo.OpPull
			}).OnClick(a.cancel)
			ui.Spacer()
			ui.Button(L.FilesRelease()).Disabled(func() bool {
				return a.busy.Get() || a.state.Get().Link != osmo.LinkMedia
			}).OnClick(a.release)
		})
		ui.Text(func() string {
			if n := len(a.files.Get()); a.listed.Get() {
				return L.FilesListed(n)
			}
			return L.FilesIntro()
		}).Style(muted)
		ui.Show(func() bool { return tr.Get().Active }, func() {
			ui.Row().Style(row).Children(func() {
				ui.Spinner()
				ui.Text(func() string { return tr.Get().Phase }).Style(small)
				ui.ProgressBar(func() float64 { return max(tr.Get().Overall, 0) }).Label(L.Overall()).Style(s.Grow(1))
				ui.Text(func() string {
					t := tr.Get()
					return strings.TrimSpace(t.OverallText + "  " + t.Speed)
				}).Style(muted)
			})
		})
		ui.Show(func() bool { return end.Get().Shown && !tr.Get().Active }, func() {
			endCard(end.Get, nil)
		})
		ui.Table(a.files, func(r fileRow) string { return r.Path }, fileCols(), func(r fileRow, col int) {
			switch col {
			case 0:
				ui.Text(r.Name).Style(noWrap)
			case 1:
				ui.Text(kindName(r.Kind))
			case 2:
				ui.Text(sizeText(r.File))
			case 3:
				ui.Text(takenText(r.File))
			case 4:
				if r.Done {
					ui.Text("✓").Style(s.TextColor(s.Palette.Success)).Label(L.Downloaded())
				}
			}
		}).SelectMany(a.sel).RowLabel(func(r fileRow) string { return r.Name }).Label(L.FilesTable()).Style(s.Grow(1))
	})
}

func kindName(k osmo.Kind) string {
	switch k {
	case osmo.KindPhoto:
		return L.KindPhoto()
	case osmo.KindVideo:
		return L.KindVideo()
	case osmo.KindPanorama:
		return L.KindPanorama()
	}
	return L.KindOther()
}

func sizeText(f osmo.File) string {
	switch {
	case f.Size > 0:
		return osmo.HumanBytes(f.Size)
	case f.SizeHint > 0:
		return "~" + osmo.HumanBytes(f.SizeHint)
	}
	return "?"
}

func takenText(f osmo.File) string {
	if f.Taken.IsZero() {
		return L.DateUnknown()
	}
	return L.Taken(f.Taken)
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
