package savedquery

import (
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/liststatus"
	"duckcat/internal/components/lucide"
	modalsize "duckcat/internal/components/modal"
	"fmt"

	"github.com/egoist/mygo/ui"
)

func (a *Module) View(c *ui.Context) {
	t := c.Theme()
	p := a.CurrentPalette()
	ui.Box(c).Fill().Clip().Label("Queries list").Children(func() {
		ui.Scroll(c).Fill().Gap(2).Padding(4, 8).Children(func() {
			if a.Err != nil || len(a.Items) == 0 {
				liststatus.View(c, 0, a.Loading, a.Err, !a.Loading, "No queries", a.Refresh)
			}
			for _, e := range a.Items {
				c.Key(e.Panel.Title)
				active := a.IsActive(e.Panel.Title)
				item := ui.Row(c).FillWidth().Padding(5, 8).Gap(6).AlignItems(ui.Center).
					Radius(6).Cursor(ui.CursorPointer).Label("Saved query " + e.Panel.Title)
				hovered := item.Hovered()
				item.Children(func() {
					iconCol := p.Muted
					if active {
						iconCol = p.Accent
					}
					ui.Icon(c, lucide.IconFileCode).FontSize(14).TextColor(iconCol).Shrink(0)
					ui.Text(c, e.Panel.Title).FontSize(13).TextColor(p.Text).SingleLine().Grow(1).MinWidth(0)
					deleteButton := iconbutton.Small(c, "Delete", lucide.IconTrash).TextColor(t.Danger).Disabled(a.Loading).OnClick(func() {
						a.Dialog = DialogState{Open: true, Removing: true, Panel: e.Panel}
					})
					if !hovered {
						deleteButton.Invisible()
					}
				}).OnClick(func() {
					a.OnOpen(e.Panel, true)
				})
				item.PopoverMenu(func(m *ui.Menu) {
					if m.Item("Rename…").Disabled(a.Loading).Chosen() {
						a.OnRename(e.Panel)
					}
					if m.Item("Delete…").Danger().Disabled(a.Loading).Chosen() {
						a.Dialog = DialogState{Open: true, Removing: true, Panel: e.Panel}
					}
				}, frosted.MenuOptions())
				if item.DoubleClicked() {
					a.OnOpen(e.Panel, false)
				}
				if active {
					item.Background(p.Active)
				} else if hovered {
					item.Background(p.Hover)
				}
			}
		})
		if a.Loading {
			ui.Progress(c.Key("queries-refresh-progress"), -1).Absolute().Top(0).Left(0).Right(0).Height(2).Label("Refreshing queries")
		}
	})
}

func (a *Module) DialogView(c *ui.Context) {
	d, t := &a.Dialog, c.Theme()
	windowWidth, _ := c.Size()
	c.Key("panel-dialog")
	modal := ui.Modal(c, &d.Open, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			label := "Create"
			if d.Removing {
				label = "Delete"
				ui.Text(c, "Delete Query").FontSize(18).Bold()
				ui.Text(c, fmt.Sprintf("Delete “%s”? This cannot be undone.", d.Panel.Title)).FillWidth()
			} else {
				ui.Text(c, "Add Query").FontSize(18).Bold()
				ui.TextInput(c, &d.name).Label("Query name").Placeholder("Query name").
					PlaceholderColor(a.CurrentPalette().Placeholder).FillWidth().
					AutoFocus().Disabled(d.Busy).OnSubmit(a.Submit)
			}
			if d.Err != nil {
				ui.Text(c, d.Err.Error()).FillWidth().TextColor(t.Danger).Role(ui.RoleAlert)
			}
			if d.Busy {
				ui.Text(c, "Working…").TextColor(t.TextMuted)
			}
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				ui.PrimaryButton(c, label).FillWidth().Disabled(d.Busy).OnClick(a.Submit)
				ui.Button(c, "Cancel").FillWidth().Disabled(d.Busy).OnClick(func() { d.Open = false })
			})
		})
	})
	modal.Width(modalsize.Width(windowWidth, modalsize.Compact)).Label("Panel dialog")
	// Keep the result visible while the file operation is in progress.
	if modal.Dismissed() && d.Busy {
		d.Open = true
	}
}
