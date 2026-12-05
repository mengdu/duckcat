package app

import (
	"duckcat/internal/app/savedquery"
	"testing"
	"time"
)

func TestSidebarListsKeepRowsWhileRefreshing(t *testing.T) {
	for _, section := range []sidebarSection{sidebarQueries, sidebarExtensions} {
		t.Run(map[sidebarSection]string{sidebarQueries: "queries", sidebarExtensions: "extensions"}[section], func(t *testing.T) {
			h := newTestHarness(t, savedquery.Panel{Title: "Keep Query", Content: "SELECT 1"})
			h.app.sidebarTab = section
			row, list, progress := "Saved query Keep Query", "Queries list", "Refreshing queries"
			refresh := h.app.SavedQueries.Refresh
			loading := func() bool { return h.app.SavedQueries.Loading }
			if section == sidebarExtensions {
				h.app.Extensions.Refresh()
				h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Extensions.Loading && len(h.app.Extensions.Items) > 0 })
				h.app.Extensions.Filter = h.app.Extensions.Items[0].Name
				row = "Toggle startup " + h.app.Extensions.Items[0].Name
				list, progress = "Extensions list", "Refreshing extensions"
				refresh = h.app.Extensions.Refresh
				loading = func() bool { return h.app.Extensions.Loading }
			}
			h.pump()
			before, ok := h.tester.Find(row)
			if !ok {
				t.Fatalf("missing row %q", row)
			}
			for range 2 {
				refresh()
				// Hold worker publications in the harness queue to inspect loading.
				for range 3 {
					h.tester.Frame()
					after, ok := h.tester.Find(row)
					if !ok || after != before {
						t.Fatalf("refresh hid or moved row: before=%+v after=%+v found=%v", before, after, ok)
					}
					bar, ok := h.tester.Find(progress)
					bounds, _ := h.tester.Find(list)
					if !ok || bar.Y != bounds.Y || bar.H != 2 || bar.W != bounds.W {
						t.Fatalf("expected floating progress at list top: list=%+v bar=%+v found=%v", bounds, bar, ok)
					}
					if h.tester.HasText("Loading…") {
						t.Fatal("refresh inserted a loading row")
					}
				}
				h.waitUntil(t, 3*time.Second, func() bool { return !loading() })
				if _, ok := h.tester.Find(progress); ok {
					t.Fatal("progress remained after refresh completed")
				}
				after, ok := h.tester.Find(row)
				if !ok || after != before {
					t.Fatal("refresh completion moved existing row")
				}
			}
		})
	}
}
