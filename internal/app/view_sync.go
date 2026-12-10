package app

import (
	"github.com/Padomart/osmo-sync/pkg/osmo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
	L "github.com/Padomart/offshoot/locales"
)

// syncPane: Sync now, the transfer's progress, and how the last sync ended.
func (a *App) syncPane() {
	can := ui.NewMemo(func() model.Button { return model.CanSync(a.state.Get(), a.busy.Get(), a.now.Get()) })
	tr := ui.NewMemo(func() model.Transfer { return model.MakeTransfer(a.state.Get(), osmo.OpSync) })
	end := ui.NewMemoFunc(func() model.End { return model.MakeEnd(a.syncEnd.Get(), a.state.Get()) }, nil)
	ui.Column().Style(pane).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.PrimaryButton(L.SyncNow()).Disabled(func() bool { return !can.Get().Enabled }).OnClick(func() { a.syncNow(false) })
			ui.Button(L.Cancel()).Disabled(func() bool { return !a.syncing() }).OnClick(a.cancel)
			reason(can.Get, func() string { return "" })
		})
		ui.Text(func() string { return L.DestinationShort(a.dest.Get()) }).Style(muted, s.MaxLines(1))
		ui.Show(func() bool { return tr.Get().Active || !end.Get().Shown }, func() { transferCard(tr.Get) })
		ui.Show(func() bool { return end.Get().Shown && !tr.Get().Active }, func() {
			endCard(end.Get, func() { a.syncNow(true) })
		})
	})
}

// syncing: the app's sync runs.
func (a *App) syncing() bool {
	return a.busy.Get() && a.op != nil && a.op.kind == osmo.OpSync
}

// transferCard shows the overall and the current file's progress, the speed.
func transferCard(tr func() model.Transfer) {
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(L.Overall()).Style(strong)
			ui.Show(func() bool { return tr().Active }, func() { ui.Spinner() })
			ui.Text(func() string {
				if t := tr(); t.Active {
					return t.Phase
				}
				return L.TransferIdle()
			}).Style(muted)
			ui.Spacer()
			ui.Text(func() string { return tr().Speed }).Style(strong)
		})
		ui.ProgressBar(func() float64 { return max(tr().Overall, 0) }).Label(L.Overall())
		ui.Row().Style(row).Children(func() {
			ui.Text(func() string { return tr().OverallText }).Style(muted)
			ui.Spacer()
			ui.Text(func() string { return tr().FilesText }).Style(muted)
		})
		ui.Text(L.CurrentFile()).Style(strong, s.MarginTop(6))
		ui.ProgressBar(func() float64 { return tr().FileFrac }).Label(L.CurrentFile())
		ui.Row().Style(row).Children(func() {
			ui.Text(func() string { return tr().File }).Style(muted, oneLine)
			ui.Text(func() string { return tr().FileText }).Style(muted)
		})
	})
}

// endCard shows how a transfer ended: saved, canceled or failed, and Wi-Fi.
func endCard(end func() model.End, all func()) {
	ui.Column().Style(card).Children(func() {
		lineText(func() model.Line { return end().Title }, s.Of(s.FontSize(15), s.FontWeight(s.Bold)))
		ui.For(func() []string { return end().Lines }, func(l string) string { return l }, func(l string) {
			ui.Text(l).Style(small)
		})
		problemView(func() model.Problem { return end().Problem }, model.Neutral, false)
		ui.Show(func() bool { return end().OfferAll }, func() {
			ui.Row().Style(row).Children(func() {
				ui.PrimaryButton(L.SyncAll()).OnClick(all)
				ui.Text(L.SyncAllHint()).Style(muted)
			})
		})
		ui.Show(func() bool { return end().WiFi.Text != "" }, func() {
			lineText(func() model.Line { return end().WiFi }, strong)
		})
	})
}
