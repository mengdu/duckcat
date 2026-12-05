package attach

import (
	"duckcat/internal/config"
	"duckcat/internal/db"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/mengdu/mo"
)

func toDBAttach(att config.Attach) db.Attach {
	return db.Attach{
		Id:       att.Id,
		Title:    att.Title,
		Type:     att.Type,
		Path:     att.Path,
		Alias:    att.Alias,
		Manual:   att.Manual,
		Readonly: att.Readonly,
	}
}

func attachDisplayName(att config.Attach) string {
	if t := strings.TrimSpace(att.Title); t != "" {
		return t
	}
	if alias := db.ResolveAttachAlias(toDBAttach(att)); alias != "" {
		return alias
	}
	return att.Path
}

func (a *Module) Init() error {
	if a.Config == nil || a.DB == nil {
		return nil
	}
	for _, e := range a.Config.Attachs {
		if e.Manual {
			continue
		}
		if err := a.DB.Attach(toDBAttach(e)); err != nil {
			mo.Warnf("attach %d fail: %s", e.Id, err.Error())
			continue
		}
	}
	return nil
}

func (a *Module) isAttachConnected(att config.Attach) (string, bool) {
	alias := db.ResolveAttachAlias(toDBAttach(att))
	if alias == "" {
		return "", false
	}
	for _, node := range a.Catalog.Databases {
		if strings.EqualFold(node.Label, alias) {
			return node.Label, true
		}
	}
	return alias, false
}

func (a *Module) OpenAdd() {
	a.Dialog = DialogState{
		Open:   true,
		dbType: "duckdb",
	}
}

func (a *Module) OpenEdit(att config.Attach) {
	dbType := strings.ToLower(strings.TrimSpace(att.Type))
	if dbType == "" {
		dbType = "duckdb"
	}
	a.Dialog = DialogState{
		Open:     true,
		Editing:  true,
		id:       att.Id,
		Title:    att.Title,
		dbType:   dbType,
		Path:     att.Path,
		Alias:    att.Alias,
		Manual:   att.Manual,
		readonly: att.Readonly,
	}
}

func (a *Module) OpenDelete(att config.Attach) {
	a.Dialog = DialogState{
		Open:     true,
		Removing: true,
		id:       att.Id,
		Title:    attachDisplayName(att),
		dbType:   att.Type,
		Path:     att.Path,
		Alias:    att.Alias,
	}
}

func (a *Module) attachEntry(att config.Attach) {
	if a.DB == nil || a.BusyID != 0 || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	a.BusyID = att.Id
	window, database := a.MainWindow, a.DB
	name := attachDisplayName(att)
	target := toDBAttach(att)
	a.Invalidate()

	go func() {
		err := database.Attach(target)
		a.DispatchFor(window, func() {
			if a.BusyID == att.Id {
				a.BusyID = 0
			}
			if err != nil {
				a.ToastPending = "Attach failed: " + err.Error()
				return
			}
			a.ToastPending = "Attached " + name
			a.OnCatalogChanged()
		})
	}()
}

func (a *Module) detachEntry(att config.Attach, alias string) {
	if a.DB == nil || a.BusyID != 0 || alias == "" || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	a.BusyID = att.Id
	window, database := a.MainWindow, a.DB
	name := attachDisplayName(att)
	a.Invalidate()

	go func() {
		err := database.Detach(alias)
		a.DispatchFor(window, func() {
			if a.BusyID == att.Id {
				a.BusyID = 0
			}
			if err != nil {
				a.ToastPending = "Detach failed: " + err.Error()
				return
			}
			a.ToastPending = "Detached " + name
			a.OnCatalogChanged()
		})
	}()
}

func (a *Module) nextAttachID() int64 {
	id := time.Now().UnixMilli()
	if a.Config != nil {
		for _, att := range a.Config.Attachs {
			if att.Id >= id {
				id = att.Id + 1
			}
		}
	}
	return id
}

func (a *Module) browseAttachPath() {
	if a.MainWindow == nil {
		return
	}
	window := a.MainWindow
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: window,
			Title:  "Select Database File",
		})
		if err == nil && len(paths) > 0 {
			a.DispatchFor(window, func() {
				a.Dialog.Path = paths[0]
			})
		}
	}()
}

func (a *Module) submitAttachDialog() {
	d := &a.Dialog
	if d.busy || !d.Open {
		return
	}

	if d.Removing {
		if a.Config == nil {
			d.Open = false
			return
		}
		var removed *config.Attach
		for _, att := range a.Config.Attachs {
			if att.Id == d.id {
				cAtt := att
				removed = &cAtt
				break
			}
		}
		a.Config.Attachs = slices.DeleteFunc(a.Config.Attachs, func(att config.Attach) bool {
			return att.Id == d.id
		})
		if err := a.SaveConfig(); err != nil {
			d.Err = err
			if removed != nil {
				a.Config.Attachs = append(a.Config.Attachs, *removed)
			}
			return
		}
		d.Open = false
		a.ToastPending = "Deleted attach " + d.Title
		if removed != nil {
			if alias, connected := a.isAttachConnected(*removed); connected && alias != "" && !strings.EqualFold(alias, "duckcat") {
				a.detachEntry(*removed, alias)
			}
		}
		return
	}

	dbType := strings.ToLower(strings.TrimSpace(d.dbType))
	if dbType == "" {
		dbType = "duckdb"
	}
	pathVal := strings.TrimSpace(d.Path)
	if pathVal == "" {
		d.Err = errors.New("Path or connection string is required.")
		return
	}
	alias := strings.TrimSpace(d.Alias)
	if dbType != "duckdb" && alias == "" {
		d.Err = fmt.Errorf("Alias is required for attach type %q.", dbType)
		return
	}
	title := strings.TrimSpace(d.Title)
	if title == "" {
		if alias != "" {
			title = alias
		} else {
			title = filepath.Base(pathVal)
		}
	}

	if a.Config == nil {
		a.Config = &config.Config{}
	}

	if d.Editing {
		idx := slices.IndexFunc(a.Config.Attachs, func(att config.Attach) bool { return att.Id == d.id })
		if idx < 0 {
			d.Err = errors.New("Attach entry not found.")
			return
		}
		prev := a.Config.Attachs[idx]
		updated := config.Attach{
			Id:       d.id,
			Title:    title,
			Type:     dbType,
			Path:     pathVal,
			Alias:    alias,
			Manual:   d.Manual,
			Readonly: d.readonly,
		}
		a.Config.Attachs[idx] = updated
		if err := a.SaveConfig(); err != nil {
			a.Config.Attachs[idx] = prev
			d.Err = err
			return
		}
		d.Open = false
		a.ToastPending = "Attach updated"
		return
	}

	created := config.Attach{
		Id:       a.nextAttachID(),
		Title:    title,
		Type:     dbType,
		Path:     pathVal,
		Alias:    alias,
		Manual:   d.Manual,
		Readonly: d.readonly,
	}
	a.Config.Attachs = append(a.Config.Attachs, created)
	if err := a.SaveConfig(); err != nil {
		a.Config.Attachs = a.Config.Attachs[:len(a.Config.Attachs)-1]
		d.Err = err
		return
	}
	d.Open = false
	if !created.Manual && a.DB != nil {
		a.attachEntry(created)
	} else {
		a.ToastPending = "Added attach " + created.Title
	}
}
