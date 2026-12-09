package querylogs

import (
	"duckcat/internal/components/objectviewer"
	"duckcat/internal/db"
	"time"
)

func queryLogToObject(entry db.QueryLog) objectviewer.OrderedObject {
	entries := []objectviewer.Entry{
		{Key: "ts", Value: entry.Ts},
		{Key: "level", Value: entry.Level},
		{Key: "msg", Value: entry.Msg},
		{Key: "database", Value: entry.Database},
		{Key: "schema", Value: entry.Schema},
	}
	if entry.Panel != "" {
		entries = append(entries, objectviewer.Entry{Key: "panel", Value: entry.Panel})
	}
	entries = append(entries, objectviewer.Entry{Key: "sql", Value: entry.SQL})
	if entry.Used >= 0 {
		entries = append(entries, objectviewer.Entry{Key: "used", Value: entry.Used})
	}
	if entry.Rows >= 0 {
		entries = append(entries, objectviewer.Entry{Key: "rows", Value: entry.Rows})
	}
	if entry.Fields >= 0 {
		entries = append(entries, objectviewer.Entry{Key: "fields", Value: entry.Fields})
	}
	if entry.Err != "" {
		entries = append(entries, objectviewer.Entry{Key: "err", Value: entry.Err})
	}
	return objectviewer.OrderedObject{Entries: entries}
}

func (a *Module) Open() {
	a.State.Open = true
	a.Refresh()
}

func (a *Module) Toggle() {
	if a.State.Open {
		a.State.Open = false
		return
	}
	a.Open()
}

func (a *Module) Refresh() {
	if a.DB == nil {
		a.State.err = "database is not initialized"
		return
	}
	if a.MainWindow == nil && a.DispatchOverride == nil {
		return
	}

	a.State.seq++
	seq := a.State.seq
	a.State.Loading = true
	a.State.err = ""
	level, keyword := a.State.Level, a.State.Keyword
	window, database := a.MainWindow, a.DB
	a.Invalidate()

	go func() {
		logs, err := database.GetQueryLogs(db.QueryLogParams{
			Level:   level,
			Keyword: keyword,
			Limit:   2000,
		})
		a.DispatchFor(window, func() {
			if a.State.seq != seq {
				return
			}
			a.State.Loading = false
			if err != nil {
				a.State.err = err.Error()
				return
			}
			a.State.Logs = logs
			a.State.viewer.Reset(len(logs), 0, 50)
		})
	}()
}

func formatLogTimestamp(ts string) string {
	if parsed, err := time.Parse(time.RFC3339Nano, ts); err == nil {
		return parsed.Local().Format("2006-01-02 15:04:05")
	}
	return ts
}
