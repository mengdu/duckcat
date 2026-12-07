package app

import (
	"duckcat/internal/app/quickopen"

	"github.com/egoist/mygo/ui"
)

func (a *App) activeQuickQueryKey() string {
	tab := a.Query.ActiveTab()
	if tab == nil {
		return ""
	}
	if tab.SavedName != "" {
		return "saved:" + tab.SavedName
	}
	return "tab:" + tab.ID
}

func (a *App) quickOpenItems() []quickopen.Item {
	openSaved := make(map[string]bool, len(a.Query.Tabs))
	for _, tab := range a.Query.Tabs {
		if tab.SavedName != "" {
			openSaved[tab.SavedName] = true
		}
	}
	activeKey := a.activeQuickQueryKey()

	items := make([]quickopen.Item, 0, len(a.SavedQueries.Items)+len(a.Query.Tabs))
	for _, entry := range a.SavedQueries.Items {
		p := entry.Panel
		key := "saved:" + p.Title
		sub := quickopen.FormatDBContext(p.Database, p.Schema)
		if sub == "" {
			sub = quickopen.FirstNonEmptyLine(p.Content)
		}
		items = append(items, quickopen.Item{
			Key:      key,
			Kind:     quickopen.Saved,
			Title:    p.Title,
			Subtitle: sub,
			Panel:    p,
			Open:     openSaved[p.Title],
			Active:   key == activeKey,
		})
	}

	for _, tab := range a.Query.Tabs {
		if tab.SavedName != "" {
			continue
		}
		key := "tab:" + tab.ID
		dbCtx := quickopen.FormatDBContext(tab.Database, tab.Schema)
		sub := "Unsaved"
		if dbCtx != "" {
			sub = dbCtx + " · Unsaved"
		}
		items = append(items, quickopen.Item{
			Key:      key,
			Kind:     quickopen.Scratchpad,
			Title:    tab.Title,
			Subtitle: sub,
			TabID:    tab.ID,
			Open:     true,
			Active:   key == activeKey,
		})
	}
	return items
}

func (a *App) hasOpenModal() bool {
	return a.QuickOpen.State.Open ||
		a.SavedQueries.Dialog.Open ||
		a.Attach.Dialog.Open ||
		a.Extensions.Dialog.Open ||
		a.Query.ClosingTabID != "" ||
		a.Query.SaveAsDialog.Open ||
		a.Query.RenameDialog.Open ||
		a.QueryLogs.State.Open
}

func (a *App) handleGlobalShortcuts(c *ui.Context) {
	a.HandleZoomShortcuts(c)
	c.OnShortcut(ui.Cmd, ui.KeyComma, a.Settings.Open)
	c.OnShortcut(ui.Cmd, ui.KeyP, func() { a.QuickOpen.Open(true) })
	c.OnShortcut(ui.Cmd, ui.KeyK, func() { a.QuickOpen.Open(true) })
	c.OnShortcut(ui.Cmd, ui.KeyR, func() {
		if !a.hasOpenModal() {
			if tab := a.Query.ActiveTab(); tab != nil {
				a.Query.RunQuery(tab, false)
			}
		}
	})
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyR, func() {
		if !a.hasOpenModal() {
			if tab := a.Query.ActiveTab(); tab != nil {
				a.Query.RunQuery(tab, true)
			}
		}
	})
	c.OnShortcut(ui.Cmd, ui.KeyS, func() {
		if tab := a.Query.ActiveTab(); tab != nil {
			a.Query.SaveTab(tab.ID, false)
		}
	})
	c.OnShortcut(ui.Cmd, ui.KeyW, func() {
		if tab := a.Query.ActiveTab(); tab != nil {
			a.Query.RequestCloseTab(tab.ID)
		}
	})
	c.OnShortcut(ui.Cmd, ui.KeyN, func() {
		a.Query.NewScratchpadTab("", "", "", false)
	})
	c.OnShortcut(ui.Cmd, ui.KeyB, func() {
		a.SidebarHidden = !a.SidebarHidden
	})
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyBracketLeft, func() {
		a.Query.StepActiveTab(-1)
	})
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyBracketRight, func() {
		a.Query.StepActiveTab(1)
	})
}
