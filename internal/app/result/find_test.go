package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/db"
	"testing"
	"time"
)

func TestAsyncFindRejectsObsoleteResults(t *testing.T) {
	for _, change := range []string{"close tab", "replace result", "set error", "change search"} {
		t.Run(change, func(t *testing.T) {
			data := make([][]any, resultFindAsyncThreshold+1)
			for i := range data {
				data[i] = []any{"needle"}
			}
			value := &db.QueryResult{Fields: []db.Field{{Name: "value", Type: "VARCHAR"}}, Data: data}
			document := &Document{State: &State{}, ID: "tab-1"}
			document.SetResult(value)
			current := document
			updates := make(chan func(), 2)
			module := &Module{
				Host:         &host.Host{DispatchOverride: func(fn func()) { updates <- fn }},
				FindDocument: func(string) *Document { return current },
			}

			module.OpenFind(document, "needle")
			if !document.Find.searching {
				t.Fatal("expected a background search for the large result")
			}
			var publish func()
			select {
			case publish = <-updates:
			case <-time.After(3 * time.Second):
				t.Fatal("background search did not finish")
			}

			// Change the workspace before publishing the worker's result. This
			// exercises the boundary between result and the tab-owning module.
			switch change {
			case "close tab":
				current = nil
			case "replace result":
				document.SetResult(&db.QueryResult{Fields: value.Fields, Data: [][]any{{"replacement"}}})
			case "set error":
				document.SetError("boom", "SELECT bad")
			case "change search":
				module.OpenFind(document, "missing")
			}

			publish()
			if len(document.Find.Matches) != 0 {
				t.Fatal("obsolete search results were published to the workspace")
			}
		})
	}
}
