package catalog

import (
	"duckcat/internal/components/modal"
	"duckcat/internal/db"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (target dropTarget) qualifiedName() string {
	name := db.QuoteIdentifier(target.Database) + "." + db.QuoteIdentifier(target.Schema)
	if target.Kind == "TABLE" {
		name += "." + db.QuoteIdentifier(target.Name)
	}
	return name
}

func (target dropTarget) sql() string {
	return "DROP " + target.Kind + " " + target.qualifiedName()
}

func (a *Module) canMutate() bool {
	return a.DB != nil && !a.Busy && !a.Loading && (a.MainWindow != nil || a.DispatchOverride != nil)
}

// Invalidate metadata requests started before the mutation, including completion
// caches. Branch loads also reject old roots once Refresh replaces the tree.
func (a *Module) refreshAfterMutation() {
	a.schemaEpoch++
	a.SchemasByDB = make(map[string][]string)
	a.schemasLoading = make(map[string]bool)
	a.Refresh()
}

func (a *Module) detachDatabase(name string) {
	if !a.canMutate() || strings.EqualFold(name, "duckcat") {
		return
	}
	a.Busy = true
	window, database := a.MainWindow, a.DB
	go func() {
		err := database.Detach(name)
		a.DispatchFor(window, func() {
			a.Busy = false
			if err != nil {
				a.ToastPending = "Detach failed: " + err.Error()
				return
			}
			a.ToastPending = "Detached " + name
			a.refreshAfterMutation()
		})
	}()
}

func (a *Module) submitDrop() {
	dialog := &a.DropDialog
	if !dialog.Open || dialog.Busy || !a.canMutate() {
		return
	}
	target := dialog.Target
	if target.Kind != "TABLE" && target.Kind != "SCHEMA" {
		return
	}
	a.Busy, dialog.Busy, dialog.Err = true, true, nil
	window, database := a.MainWindow, a.DB
	go func() {
		_, err := database.Query(db.QueryParams{SQL: target.sql()})
		a.DispatchFor(window, func() {
			a.Busy, dialog.Busy, dialog.Err = false, false, err
			if err != nil {
				return
			}
			dialog.Open = false
			a.ToastPending = "Dropped " + target.qualifiedName()
			a.refreshAfterMutation()
		})
	}()
}

func (a *Module) DialogView(c *ui.Context) {
	dialog := &a.DropDialog
	if !dialog.Open {
		return
	}
	theme, palette := c.Theme(), a.CurrentPalette()
	width, _ := c.Size()
	kind := "Table"
	if dialog.Target.Kind == "SCHEMA" {
		kind = "Schema"
	}
	popup := ui.Modal(c.Key("catalog-drop-dialog"), &dialog.Open, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Text(c, "Drop "+kind).FontSize(17).Bold()
			ui.Text(c, "Drop "+dialog.Target.qualifiedName()+"? This cannot be undone.").FillWidth()
			ui.Text(c, dialog.Target.sql()+";").Font("monospace").FontSize(12).FillWidth().TextColor(theme.TextMuted)
			if dialog.Err != nil {
				ui.Text(c, dialog.Err.Error()).FillWidth().TextColor(theme.Danger).Role(ui.RoleAlert)
			}
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				button := ui.ButtonBase(c).FillWidth().Height(28).Radius(theme.Radius).Center().
					Background(palette.DangerFill).TextColor(palette.DangerText).Label("Confirm Drop " + kind).
					Disabled(dialog.Busy).OnClick(a.submitDrop)
				if button.Pressed() {
					button.Background(palette.DangerPressed)
				} else if button.Hovered() {
					button.Background(palette.DangerHover)
				}
				button.Children(func() { ui.Text(c, "Drop "+kind).FontSize(13).FontWeight(500) })
				ui.Button(c, "Cancel").FillWidth().Disabled(dialog.Busy).OnClick(func() { dialog.Open = false })
			})
		})
	})
	popup.Width(modal.Width(width, modal.Form)).Label("Drop " + kind + " dialog")
	if popup.Dismissed() && dialog.Busy {
		dialog.Open = true
	}
}
