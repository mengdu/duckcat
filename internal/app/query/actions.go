package query

import (
	"context"
	"duckcat/internal/app/savedquery"
	"duckcat/internal/db"
	"errors"
	"strings"
	"time"
)

func (a *Module) newQueryTabFromPanel(panel savedquery.Panel, preview bool) *Tab {
	return &Tab{
		ID:                     a.nextTabID(),
		Title:                  panel.Title,
		SavedName:              panel.Title,
		Database:               panel.Database,
		Schema:                 panel.Schema,
		Content:                panel.Content,
		UppercaseKeywords:      panel.UppercaseKeywords,
		Temporarily:            preview,
		savedPanel:             panel,
		savedContent:           panel.Content,
		savedDatabase:          panel.Database,
		savedSchema:            panel.Schema,
		savedUppercaseKeywords: panel.UppercaseKeywords,
		SplitPercent:           50,
		MaxRows:                db.MAX_ROWS_QUERY,
		lastCursorLine:         -1,
	}
}

func (a *Module) RunQuery(tab *Tab, runAll bool) {
	if tab == nil || tab.Querying || a.DB == nil {
		return
	}
	tab.syncEditor(a, nil)

	sql := ""
	if !runAll && !tab.Editor.Selection().Empty() {
		sql = strings.TrimSpace(tab.Editor.SelectedText())
	} else {
		sql = strings.TrimSpace(tab.Content)
	}
	if sql == "" {
		return
	}

	tab.QueryRunID++
	runID := tab.QueryRunID
	tab.Querying = true
	tab.queryStartedAt = time.Now()
	tab.QueryError = ""
	tab.QueryErrorSQL = ""
	tab.CloseColumnPicker()
	a.Invalidate()

	params := db.QueryParams{
		Id:           tab.ID,
		SQL:          sql,
		Database:     tab.Database,
		Schema:       tab.Schema,
		MaxRowsQuery: tab.MaxRows,
	}
	tabID, database, window := tab.ID, a.DB, a.MainWindow
	go func() {
		res, err := database.Query(params)
		a.DispatchFor(window, func() {
			// A tab can close or start a newer run before this worker finishes.
			t := a.FindTab(tabID)
			if t == nil || t.QueryRunID != runID {
				return
			}
			t.Querying = false
			errStr := ""
			if err != nil {
				if errors.Is(err, context.Canceled) || strings.Contains(strings.ToLower(err.Error()), "interrupt") || strings.Contains(strings.ToLower(err.Error()), "context canceled") {
					errStr = "Query canceled by user."
				} else {
					errStr = err.Error()
				}
				t.SetError(errStr, sql)
				a.Results.CloseInspectorFor(t.ID)
			} else {
				t.SetResult(res)
				a.Results.CloseInspectorFor(t.ID)
				if db.LooksLikeDDLOrCatalogChange(sql) {
					a.OnCatalogChanged(t.Database)
				}
			}
		})
	}()
}

func (a *Module) StopQuery(tab *Tab) {
	if tab == nil || !tab.Querying || a.DB == nil {
		return
	}
	tabID, database := tab.ID, a.DB
	go func() {
		database.InterruptQuery(tabID)
	}()
}
