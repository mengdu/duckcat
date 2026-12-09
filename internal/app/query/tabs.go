package query

import (
	"duckcat/internal/app/savedquery"
	"duckcat/internal/db"
	"fmt"
	"slices"
	"strings"
	"time"
)

func (a *Module) nextTabID() string {
	a.nextTabSeq++
	return fmt.Sprintf("tab-%d", a.nextTabSeq)
}

func (a *Module) ActiveTab() *Tab {
	return a.FindTab(a.ActiveTabID)
}

func (a *Module) FindTab(id string) *Tab {
	for _, tab := range a.Tabs {
		if tab.ID == id {
			return tab
		}
	}
	return nil
}

func (a *Module) SetActiveTab(id string) {
	previousDatabase := ""
	if tab := a.ActiveTab(); tab != nil {
		previousDatabase = tab.Database
	}
	a.ActiveTabID = id
	if tab := a.FindTab(id); tab != nil {
		a.activePanelID = tab.SavedName
		if !strings.EqualFold(previousDatabase, tab.Database) {
			a.Catalog.RefreshCompletions()
		}
		if tab.SavedName != "" {
			a.OnActivated("saved:" + tab.SavedName)
		} else {
			a.OnActivated("tab:" + tab.ID)
		}
	} else {
		a.activePanelID = ""
	}
}

func (a *Module) IsPanelActive(title string) bool {
	if title == "" {
		return false
	}
	if tab := a.ActiveTab(); tab != nil {
		return tab.SavedName == title
	}
	return a.activePanelID == title
}

func (a *Module) StepActiveTab(delta int) {
	if len(a.Tabs) < 2 {
		return
	}
	idx := slices.IndexFunc(a.Tabs, func(tab *Tab) bool { return tab.ID == a.ActiveTabID })
	if idx < 0 {
		idx = 0
	}
	next := (idx + delta + len(a.Tabs)) % len(a.Tabs)
	a.SetActiveTab(a.Tabs[next].ID)
}

func (a *Module) OpenPanelTab(panel savedquery.Panel, preview bool) {
	for _, tab := range a.Tabs {
		if tab.SavedName == panel.Title {
			if !preview {
				tab.Temporarily = false
			}
			a.SetActiveTab(tab.ID)
			return
		}
	}

	newTab := a.newQueryTabFromPanel(panel, preview)
	if preview {
		for i, tab := range a.Tabs {
			if tab.Temporarily && !tab.Dirty() && !tab.Querying {
				a.releaseTabConnection(tab.ID)
				a.Tabs[i] = newTab
				a.SetActiveTab(newTab.ID)
				return
			}
		}
	}

	a.Tabs = append(a.Tabs, newTab)
	a.SetActiveTab(newTab.ID)
}

func (a *Module) CloseTabForPanel(title string) {
	for i := len(a.Tabs) - 1; i >= 0; i-- {
		if a.Tabs[i].SavedName == title {
			a.RemoveTab(a.Tabs[i].ID)
		}
	}
	if a.activePanelID == title {
		a.activePanelID = ""
		if tab := a.ActiveTab(); tab != nil {
			a.activePanelID = tab.SavedName
		}
	}
}

func (a *Module) NewScratchpadTab(database, schema, initialSQL string, autoRun bool) *Tab {
	a.untitledSeq++
	title := fmt.Sprintf("Untitled %d", a.untitledSeq)
	if database == "" && len(a.Catalog.Databases) > 0 {
		database = a.Catalog.Databases[0].Label
	}
	if schema == "" && database != "" {
		schema = "main"
	}

	tab := &Tab{
		ID:             a.nextTabID(),
		Title:          title,
		Database:       database,
		Schema:         schema,
		Content:        initialSQL,
		SplitPercent:   50,
		SoftWrap:       false,
		MaxRows:        db.MAX_ROWS_QUERY,
		lastCursorLine: -1,
	}
	a.Tabs = append(a.Tabs, tab)
	a.SetActiveTab(tab.ID)

	if autoRun && strings.TrimSpace(initialSQL) != "" {
		tab.syncEditor(a, nil)
		a.RunQuery(tab, true)
	}
	return tab
}

func (a *Module) duplicateTab(tab *Tab) {
	if tab == nil {
		return
	}
	tab.syncEditor(a, nil)
	duplicate := a.NewScratchpadTab(tab.Database, tab.Schema, tab.Content, false)
	duplicate.UseTabs = tab.UseTabs
	duplicate.UppercaseKeywords = tab.UppercaseKeywords
	duplicate.SideBySide = tab.SideBySide
	duplicate.SplitPercent = tab.SplitPercent
}

func (a *Module) InsertIntoActiveEditor(text string) {
	tab := a.ActiveTab()
	if tab == nil {
		tab = a.NewScratchpadTab("", "", "", false)
	}
	tab.syncEditor(a, nil)
	if tab.Editor != nil {
		tab.Editor.Insert(text)
	}
}

// moveQueryTab inserts the tab at a boundary in the original list.
func (a *Module) moveQueryTab(id string, at int) {
	from := slices.IndexFunc(a.Tabs, func(tab *Tab) bool { return tab.ID == id })
	if from < 0 {
		return
	}
	at = max(0, min(at, len(a.Tabs)))
	if from < at {
		at--
	}
	if from == at {
		return
	}
	tab := a.Tabs[from]
	a.Tabs = slices.Delete(a.Tabs, from, from+1)
	a.Tabs = slices.Insert(a.Tabs, at, tab)
	tab.Temporarily = false
}

func (a *Module) RequestCloseTab(id string) {
	tab := a.FindTab(id)
	if tab == nil || tab.saving {
		return
	}
	tab.syncEditor(a, nil)
	if tab.Dirty() {
		a.ClosingTabID = id
		return
	}
	a.RemoveTab(id)
	a.continuePendingCloses()
}

func (a *Module) CloseTabsMatching(pred func(*Tab, int) bool) {
	var targets []string
	for i, tab := range a.Tabs {
		if pred(tab, i) {
			targets = append(targets, tab.ID)
		}
	}
	if len(targets) == 0 {
		return
	}
	a.pendingCloseIDs = targets
	a.continuePendingCloses()
}

func (a *Module) continuePendingCloses() {
	if a.ClosingTabID != "" || a.SaveAsDialog.Open {
		return
	}
	for len(a.pendingCloseIDs) > 0 {
		id := a.pendingCloseIDs[0]
		a.pendingCloseIDs = a.pendingCloseIDs[1:]
		tab := a.FindTab(id)
		if tab == nil || tab.saving {
			continue
		}
		tab.syncEditor(a, nil)
		if tab.Dirty() {
			a.ClosingTabID = id
			return
		}
		a.RemoveTab(id)
	}
}

func (a *Module) releaseTabConnection(tabID string) {
	if a.DB == nil || tabID == "" {
		return
	}
	database := a.DB
	go func() {
		_ = database.ReleaseQuery(tabID)
	}()
}

func (a *Module) RemoveTab(id string) {
	index := slices.IndexFunc(a.Tabs, func(tab *Tab) bool { return tab.ID == id })
	if index < 0 {
		return
	}
	a.releaseTabConnection(id)
	a.Tabs = slices.Delete(a.Tabs, index, index+1)
	if a.ActiveTabID == id {
		nextID := ""
		if len(a.Tabs) > 0 {
			nextID = a.Tabs[min(index, len(a.Tabs)-1)].ID
		}
		a.SetActiveTab(nextID)
	}
}

func (a *Module) SaveTab(id string, closeAfter bool) {
	tab := a.FindTab(id)
	if tab == nil || tab.saving || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	tab.syncEditor(a, nil)
	if tab.SavedName == "" {
		a.SaveAsDialog = SaveAsDialogState{
			Open:       true,
			TabID:      tab.ID,
			Name:       tab.Title,
			closeAfter: closeAfter,
		}
		return
	}

	panel := tab.savedPanel
	if panel.CreatedAt == "" {
		for _, item := range a.SavedQueries.Items {
			if item.Panel.Title == tab.SavedName {
				panel = item.Panel
				break
			}
		}
	}
	panel.Title = tab.SavedName
	panel.Database = tab.Database
	panel.Schema = tab.Schema
	panel.Content = tab.Content
	panel.UppercaseKeywords = tab.UppercaseKeywords

	tab.saving, tab.saveError = true, nil
	window, state := a.MainWindow, tab.Editor
	store := a.SavedQueries.Store
	go func() {
		err := store.Save(panel)
		a.DispatchFor(window, func() {
			a.completeTabSave(id, state, panel, err, closeAfter)
		})
	}()
}

func (a *Module) SubmitSaveAs() {
	d := &a.SaveAsDialog
	if d.busy || !d.Open || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	d.Name = strings.TrimSpace(d.Name)
	if err := savedquery.ValidateName(d.Name); err != nil {
		d.err = err
		return
	}
	tab := a.FindTab(d.TabID)
	if tab == nil {
		d.Open = false
		return
	}
	tab.syncEditor(a, nil)
	panel := savedquery.Panel{
		Title:             d.Name,
		Database:          tab.Database,
		Schema:            tab.Schema,
		Content:           tab.Content,
		UppercaseKeywords: tab.UppercaseKeywords,
	}
	d.busy, d.err = true, nil
	window, tabID, state, closeAfter := a.MainWindow, tab.ID, tab.Editor, d.closeAfter
	store := a.SavedQueries.Store
	go func() {
		err := store.Save(panel)
		a.DispatchFor(window, func() {
			a.SaveAsDialog.busy, a.SaveAsDialog.err = false, err
			if err != nil {
				return
			}
			a.SaveAsDialog.Open = false
			if panel.CreatedAt == "" {
				panel.CreatedAt = time.Now().Format(time.RFC3339)
			}
			panel.UpdatedAt = time.Now().Format(time.RFC3339)
			t := a.FindTab(tabID)
			if t != nil && t.Editor == state {
				t.Title = panel.Title
				t.SavedName = panel.Title
				t.Temporarily = false
				if a.ActiveTabID == t.ID {
					a.activePanelID = panel.Title
				}
			}
			a.SavedQueries.RecordSaved(panel)
			a.completeTabSave(tabID, state, panel, nil, closeAfter)
		})
	}()
}

func (a *Module) completeTabSave(id string, state any, panel savedquery.Panel, err error, closeAfter bool) {
	tab := a.FindTab(id)
	if tab == nil || tab.Editor != state {
		return
	}
	tab.syncEditor(a, nil)
	tab.saving, tab.saveError = false, err
	if err != nil {
		return
	}
	if panel.CreatedAt == "" {
		panel.CreatedAt = time.Now().Format(time.RFC3339)
	}
	panel.UpdatedAt = time.Now().Format(time.RFC3339)
	tab.savedPanel = panel
	tab.savedContent = panel.Content
	tab.savedDatabase = panel.Database
	tab.savedSchema = panel.Schema
	tab.savedUppercaseKeywords = panel.UppercaseKeywords
	if tab.Content == tab.savedContent && tab.Editor != nil {
		tab.Editor.Buffer.MarkSaved()
	}
	a.SavedQueries.RecordSaved(panel)
	if closeAfter && !tab.Dirty() {
		a.ClosingTabID = ""
		a.RemoveTab(id)
		a.continuePendingCloses()
	}
}

func (a *Module) SubmitRename() {
	d := &a.RenameDialog
	if d.Busy || !d.Open || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	d.Name = strings.TrimSpace(d.Name)
	if err := savedquery.ValidateName(d.Name); err != nil {
		d.Err = err
		return
	}
	d.Busy, d.Err = true, nil
	window, tabID, oldTitle, newTitle := a.MainWindow, d.TabID, d.OldTitle, d.Name
	store := a.SavedQueries.Store
	go func() {
		renamed, err := store.Rename(oldTitle, newTitle)
		a.DispatchFor(window, func() {
			a.RenameDialog.Busy, a.RenameDialog.Err = false, err
			if err != nil {
				return
			}
			a.RenameDialog.Open = false
			a.SavedQueries.RecordRenamed(oldTitle, renamed)
			for _, tab := range a.Tabs {
				if tab.ID == tabID || tab.SavedName == oldTitle {
					tab.Title = renamed.Title
					tab.SavedName = renamed.Title
					tab.savedPanel = renamed
					if a.ActiveTabID == tab.ID {
						a.activePanelID = renamed.Title
					}
				}
			}
		})
	}()
}
