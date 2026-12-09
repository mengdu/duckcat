package catalog

import (
	"context"
	"time"
)

// CancelCompletionLoad rejects pending results before the database list changes
// or its window closes. The last successful snapshot stays available meanwhile.
func (a *Module) CancelCompletionLoad() {
	a.completionSeq++
	if a.completionCancel != nil {
		a.completionCancel()
		a.completionCancel = nil
	}
	a.CompletionLoading = false
	a.completionStartedAt = time.Time{}
}

// RefreshCompletions takes one snapshot across every database in the sidebar.
// It never expands or populates the sidebar's lazily loaded tree branches.
func (a *Module) RefreshCompletions() {
	if a.DB == nil || a.Loading || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	a.CancelCompletionLoad()
	a.CompletionErr = nil
	names := make([]string, len(a.Databases))
	for i, node := range a.Databases {
		names[i] = node.Label
	}
	if len(names) == 0 {
		a.CompletionEntries = nil
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.completionCancel = cancel
	a.CompletionLoading = true
	a.completionStartedAt = time.Now()
	a.Invalidate()
	seq, epoch := a.completionSeq, a.schemaEpoch
	window, database := a.MainWindow, a.DB
	go func() {
		defer cancel()
		entries, err := database.GetCompletionEntries(ctx, names)
		a.DispatchFor(window, func() {
			if seq != a.completionSeq || epoch != a.schemaEpoch {
				return
			}
			a.completionCancel = nil
			a.CompletionLoading = false
			a.completionStartedAt = time.Time{}
			a.CompletionErr = err
			if err != nil {
				return
			}
			a.CompletionEntries = entries
			schemas := make(map[string][]string, len(names))
			for _, name := range names {
				schemas[name] = nil
			}
			// Entries are sorted by database and schema, with one row per column.
			for i, entry := range entries {
				if i == 0 || entry.Database != entries[i-1].Database || entry.Schema != entries[i-1].Schema {
					schemas[entry.Database] = append(schemas[entry.Database], entry.Schema)
				}
			}
			a.SchemasByDB = schemas
		})
	}()
}
