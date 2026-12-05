package app

import (
	"github.com/egoist/mygo/ui"
)

func (a *App) View(c *ui.Context) {
	defer a.Query.RememberSession()
	p := a.ApplyTheme(c, &a.themeFade)
	a.Palette = p
	t := c.Theme()
	if a.ToastPending != "" {
		c.Toast(a.ToastPending)
		a.ToastPending = ""
	}
	a.handleGlobalShortcuts(c)

	ui.Column(c).Fill().Background(p.Chrome).Children(func() {
		a.titleBarView(c)
		ui.Row(c).Grow(1).MinHeight(0).FillWidth().AlignItems(ui.Stretch).Children(func() {
			ui.Box(c).Width(a.SidebarWidth).FillHeight().Shrink(0).
				BorderWidth(0, a.BorderWidth(), 0, 0).
				BorderColor(t.Border).
				Background(p.Chrome).
				Children(func() {
					a.sidebar(c)
				}).Hidden(a.SidebarHidden)
			ui.Box(c).Grow(1).MinWidth(0).FillHeight().Clip().Background(p.Editor).Children(func() {
				a.Query.View(c)
			})
		})
	})

	a.QuickOpen.View(c)
	a.SavedQueries.DialogView(c)
	a.Attach.DialogView(c)
	a.Catalog.DialogView(c)
	a.Extensions.DialogView(c)
	a.Query.CloseDialogView(c)
	a.Query.SaveAsDialogView(c)
	a.Query.RenameDialogView(c)
	a.QueryLogs.View(c)
}
