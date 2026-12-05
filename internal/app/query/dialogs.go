package query

import (
	modalsize "duckcat/internal/components/modal"
	"fmt"

	"github.com/egoist/mygo/ui"
)

func (a *Module) CloseDialogView(c *ui.Context) {
	tab := a.FindTab(a.ClosingTabID)
	if tab == nil {
		a.ClosingTabID = ""
		return
	}
	t := c.Theme()
	windowWidth, _ := c.Size()
	open := true
	c.Key("close-tab-dialog")
	modal := ui.Modal(c, &open, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Text(c, "Unsaved changes").FontSize(17).Bold()
			ui.Text(c, fmt.Sprintf("Save changes to “%s” before closing?", tab.Title)).FillWidth()
			if tab.saveError != nil {
				ui.Text(c, "Save failed: "+tab.saveError.Error()).FillWidth().TextColor(t.Danger).Role(ui.RoleAlert)
			}
			if tab.saving {
				ui.Text(c, "Saving…").TextColor(t.TextMuted)
			}
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				ui.PrimaryButton(c, "Save").FillWidth().Disabled(tab.saving).OnClick(func() {
					a.SaveTab(a.ClosingTabID, true)
				})
				ui.Button(c, "Discard").FillWidth().Disabled(tab.saving).OnClick(func() {
					id := a.ClosingTabID
					a.ClosingTabID = ""
					a.RemoveTab(id)
					a.continuePendingCloses()
				})
				ui.Button(c, "Cancel").FillWidth().Disabled(tab.saving).OnClick(func() {
					a.ClosingTabID = ""
					a.pendingCloseIDs = nil
				})
			})
		})
	})
	modal.Width(modalsize.Width(windowWidth, modalsize.Compact)).Label("Close tab dialog")
	if !open && !tab.saving {
		a.ClosingTabID = ""
		a.pendingCloseIDs = nil
	}
}

func (a *Module) SaveAsDialogView(c *ui.Context) {
	d, t := &a.SaveAsDialog, c.Theme()
	windowWidth, _ := c.Size()
	c.Key("save-as-dialog")
	modal := ui.Modal(c, &d.Open, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Text(c, "Save Query").FontSize(17).Bold()
			ui.TextInput(c, &d.Name).Label("Query name").Placeholder("Query name").
				PlaceholderColor(a.CurrentPalette().Placeholder).FillWidth().
				AutoFocus().Disabled(d.busy).OnSubmit(a.SubmitSaveAs)
			if d.err != nil {
				ui.Text(c, d.err.Error()).FillWidth().TextColor(t.Danger).Role(ui.RoleAlert)
			}
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				ui.PrimaryButton(c, "Save").FillWidth().Disabled(d.busy).OnClick(a.SubmitSaveAs)
				ui.Button(c, "Cancel").FillWidth().Disabled(d.busy).OnClick(func() {
					d.Open = false
					a.pendingCloseIDs = nil
				})
			})
		})
	})
	modal.Width(modalsize.Width(windowWidth, modalsize.Compact)).Label("Save query dialog")
	if modal.Dismissed() && d.busy {
		d.Open = true
	}
}

func (a *Module) RenameDialogView(c *ui.Context) {
	d, t := &a.RenameDialog, c.Theme()
	windowWidth, _ := c.Size()
	c.Key("rename-tab-dialog")
	modal := ui.Modal(c, &d.Open, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Text(c, "Rename Query").FontSize(17).Bold()
			ui.TextInput(c, &d.Name).Label("Query name").Placeholder("Query name").
				PlaceholderColor(a.CurrentPalette().Placeholder).FillWidth().
				AutoFocus().Disabled(d.Busy).OnSubmit(a.SubmitRename)
			if d.Err != nil {
				ui.Text(c, d.Err.Error()).FillWidth().TextColor(t.Danger).Role(ui.RoleAlert)
			}
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				ui.PrimaryButton(c, "Rename").FillWidth().Disabled(d.Busy).OnClick(a.SubmitRename)
				ui.Button(c, "Cancel").FillWidth().Disabled(d.Busy).OnClick(func() { d.Open = false })
			})
		})
	})
	modal.Width(modalsize.Width(windowWidth, modalsize.Compact)).Label("Rename query dialog")
	if modal.Dismissed() && d.Busy {
		d.Open = true
	}
}
