package extensions

import (
	"duckcat/internal/config"
	"duckcat/internal/db"
	"errors"
	"slices"
	"strings"

	"github.com/mengdu/mo"
)

func (a *Module) OpenAdd() {
	a.Dialog = DialogState{
		Open:    true,
		LoadNow: true,
	}
}

func (a *Module) Init() {
	if a.Config == nil || a.DB == nil {
		return
	}
	for _, raw := range a.Config.Extensions {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if err := a.DB.LoadExtension(name); err != nil {
			mo.Warnf("load startup extension %s fail: %s", name, err.Error())
		}
	}
}

func (a *Module) Refresh() {
	if a.DB == nil || a.Loading || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	a.Loading = true
	a.Err = nil
	window, database := a.MainWindow, a.DB
	a.Invalidate()

	go func() {
		items, err := database.GetExtensions()
		a.DispatchFor(window, func() {
			a.Loading = false
			a.Err = err
			if err == nil {
				a.Items = items
			}
		})
	}()
}

func (a *Module) isStartupExtension(name string) bool {
	if a.Config == nil {
		return false
	}
	for _, e := range a.Config.Extensions {
		if strings.EqualFold(strings.TrimSpace(e), strings.TrimSpace(name)) {
			return true
		}
	}
	return false
}

func (a *Module) addStartupExtension(name string, loadNow bool) error {
	trimmed := strings.ToLower(strings.TrimSpace(name))
	if err := db.ValidateExtensionName(trimmed); err != nil {
		return err
	}
	if a.isStartupExtension(trimmed) {
		return errors.New("Extension already in startup list.")
	}
	if a.Config == nil {
		a.Config = &config.Config{}
	}
	a.Config.Extensions = append(a.Config.Extensions, trimmed)
	if err := a.SaveConfig(); err != nil {
		a.Config.Extensions = a.Config.Extensions[:len(a.Config.Extensions)-1]
		return err
	}
	a.ToastPending = "Added startup extension " + trimmed
	if loadNow && a.DB != nil {
		a.loadExtension(trimmed, false)
	}
	return nil
}

func (a *Module) removeStartupExtension(name string) {
	if a.Config == nil {
		return
	}
	prev := slices.Clone(a.Config.Extensions)
	a.Config.Extensions = slices.DeleteFunc(a.Config.Extensions, func(e string) bool {
		return strings.EqualFold(strings.TrimSpace(e), strings.TrimSpace(name))
	})
	if err := a.SaveConfig(); err != nil {
		a.Config.Extensions = prev
		a.ToastPending = "Save failed: " + err.Error()
		return
	}
	a.ToastPending = "Removed startup extension " + strings.TrimSpace(name)
}

func (a *Module) loadExtension(name string, installFirst bool) {
	trimmed := strings.TrimSpace(name)
	if a.DB == nil || a.busyName != "" || trimmed == "" || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	a.busyName = trimmed
	window, database := a.MainWindow, a.DB
	a.Invalidate()

	go func() {
		var err error
		if installFirst {
			err = database.InstallExtension(trimmed)
		}
		if err == nil {
			err = database.LoadExtension(trimmed)
		}
		a.DispatchFor(window, func() {
			if strings.EqualFold(a.busyName, trimmed) {
				a.busyName = ""
			}
			if err != nil {
				a.ToastPending = "Extension failed: " + err.Error()
			} else if installFirst {
				a.ToastPending = "Installed & loaded " + trimmed
			} else {
				a.ToastPending = "Loaded " + trimmed
			}
			a.Refresh()
		})
	}()
}

func (a *Module) lookupExtension(name string) (db.Extension, bool) {
	for _, ext := range a.Items {
		if strings.EqualFold(ext.Name, strings.TrimSpace(name)) {
			return ext, true
		}
	}
	return db.Extension{}, false
}

func (a *Module) sortedFilteredExtensions() []db.Extension {
	q := strings.ToLower(strings.TrimSpace(a.Filter))
	out := make([]db.Extension, 0, len(a.Items))
	for _, ext := range a.Items {
		if q != "" {
			if !strings.Contains(strings.ToLower(ext.Name), q) &&
				!strings.Contains(strings.ToLower(ext.Description), q) {
				continue
			}
		}
		out = append(out, ext)
	}
	rank := func(ext db.Extension) int {
		if ext.Loaded {
			return 0
		}
		if ext.Installed {
			return 1
		}
		return 2
	}
	slices.SortStableFunc(out, func(x, y db.Extension) int {
		if rx, ry := rank(x), rank(y); rx != ry {
			return rx - ry
		}
		return strings.Compare(x.Name, y.Name)
	})
	return out
}

func (a *Module) submitExtensionDialog() {
	d := &a.Dialog
	if !d.Open {
		return
	}
	if err := a.addStartupExtension(d.Name, d.LoadNow); err != nil {
		d.Err = err
		return
	}
	d.Open = false
}
