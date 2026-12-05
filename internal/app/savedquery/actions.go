package savedquery

import (
	"slices"
	"strings"

	"github.com/mengdu/mo"
)

func (a *Module) Refresh() {
	if (a.MainWindow == nil && a.DispatchOverride == nil) || a.Loading || a.Dialog.Busy {
		return
	}
	a.Loading, a.Err = true, nil
	window := a.MainWindow
	a.Invalidate()
	go func() {
		arr, err := a.Store.List()
		a.DispatchFor(window, func() {
			a.Loading, a.Err = false, err
			if err != nil {
				mo.Errorf("load panels fail: %s", err.Error())
				return
			}
			panels := make([]Item, 0, len(arr))
			for _, panel := range arr {
				panels = append(panels, Item{Panel: panel})
			}
			a.Items = panels
			a.OnLoaded(panels)
		})
	}()
}

func (a *Module) Submit() {
	d := &a.Dialog
	if d.Busy || !d.Open {
		return
	}
	if !d.Removing {
		d.name = strings.TrimSpace(d.name)
		if err := ValidateName(d.name); err != nil {
			d.Err = err
			return
		}
	}
	if a.MainWindow == nil && a.DispatchOverride == nil {
		return
	}
	d.Busy, d.Err = true, nil
	window, name, panel, removing := a.MainWindow, d.name, d.Panel, d.Removing
	go func() {
		var err error
		if removing {
			err = a.Store.Delete(panel)
		} else {
			panel = Panel{Title: name}
			err = a.Store.Save(panel)
		}
		a.DispatchFor(window, func() {
			a.Dialog.Busy, a.Dialog.Err = false, err
			if err != nil {
				return
			}
			a.Dialog.Open = false
			if removing {
				a.Items = slices.DeleteFunc(a.Items, func(item Item) bool { return item.Panel.Title == panel.Title })
				a.OnDelete(panel.Title)
			} else {
				a.OnOpen(panel, false)
				a.Refresh()
			}
		})
	}()
}

// RecordSaved publishes a successful file operation to the list on the UI thread.
func (a *Module) RecordSaved(panel Panel) {
	for i := range a.Items {
		if a.Items[i].Panel.Title == panel.Title {
			a.Items[i].Panel = panel
			return
		}
	}
	a.Items = append(a.Items, Item{Panel: panel})
	slices.SortFunc(a.Items, func(x, y Item) int { return strings.Compare(x.Panel.Title, y.Panel.Title) })
}

func (a *Module) RecordRenamed(oldTitle string, panel Panel) {
	a.Items = slices.DeleteFunc(a.Items, func(item Item) bool { return item.Panel.Title == oldTitle })
	a.RecordSaved(panel)
}
