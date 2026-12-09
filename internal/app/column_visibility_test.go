package app

import (
	"duckcat/internal/app/savedquery"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRequeryResetsColumnVisibility(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{
		Title:    "ColVis",
		Database: "duckcat",
		Schema:   "main",
		Content:  "SELECT 1 AS a, 'secret_' || 'col_val' AS b, 3 AS c",
	})
	h.pump()

	tab := h.app.Query.ActiveTab()
	if tab == nil {
		t.Fatal("expected active query tab")
	}

	// Run initial 3-column query.
	h.app.Query.RunQuery(tab, false)
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil
	})
	h.pump()

	// Hide column "b" through the Columns dropdown.
	if err := h.tester.Click("Columns"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	bItem, ok := h.tester.AccessByRole(ui.RoleCheckBox, "b")
	if !ok {
		t.Fatal("missing column checkbox 'b'")
	}
	h.tester.ClickAt(bItem.Bounds.X+bItem.Bounds.W/2, bItem.Bounds.Y+bItem.Bounds.H/2)
	h.pump()
	if tab.VisibleColumnCount() != 2 || tab.IsColumnVisible(1) {
		t.Fatalf("expected column b hidden, visible=%d", tab.VisibleColumnCount())
	}
	h.tester.Key(0, ui.KeyEscape)
	h.pump()
	if h.tester.HasText("secret_col_val") {
		t.Fatal("expected hidden column b value absent before re-query")
	}

	// Re-run a valid query: visibility resets so all columns show again.
	tab.Editor.Buffer.Set("SELECT 10 AS a, 'visible_' || 'again' AS b, 30 AS c")
	h.app.Query.RunQuery(tab, false)
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil && len(tab.QueryResult.Data) == 1 && tab.QueryResult.Data[0][0] == int32(10)
	})
	h.pump()
	if tab.VisibleColumnCount() != 3 || !tab.IsColumnVisible(1) {
		t.Fatalf("expected re-query to reset column visibility, visible=%d", tab.VisibleColumnCount())
	}
	if !h.tester.HasText("visible_again") {
		t.Fatalf("expected re-queried column b value visible, texts=%v", h.tester.Texts())
	}

	// Reorder and hide a column again, then run a failing query: both visibility and order reset.
	tab.MoveColumn(2, 0)
	if !tab.HasCustomColumnOrder() {
		t.Fatal("expected custom column order before failing re-query")
	}
	tab.SetColumnVisible(0, false)
	h.pump()
	tab.Editor.Buffer.Set("SELECT * FROM definitely_missing_table_xyz")
	h.app.Query.RunQuery(tab, false)
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryError != ""
	})
	h.pump()
	if !tab.IsColumnVisible(0) || tab.VisibleColumnCount() != 3 || tab.HasCustomColumnOrder() {
		t.Fatalf("expected failed re-query to reset column visibility and order, visible=%d customOrder=%v", tab.VisibleColumnCount(), tab.HasCustomColumnOrder())
	}
}
