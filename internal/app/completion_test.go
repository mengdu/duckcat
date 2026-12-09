package app

import (
	"duckcat/internal/app/savedquery"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSQLEditorGlobalMetadataCompletions(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{Title: "Global Completions", Database: "duckcat", Schema: "main"})
	for _, sql := range []string{
		`ATTACH ':memory:' AS archive`,
		`CREATE SCHEMA archive.reporting`,
		`CREATE TABLE archive.reporting.sales_orders (customer_code VARCHAR)`,
	} {
		if _, err := h.app.DB.DB.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	h.app.Catalog.Refresh()
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Loading && !h.app.Catalog.CompletionLoading })
	if h.app.Catalog.CompletionErr != nil {
		t.Fatal(h.app.Catalog.CompletionErr)
	}
	for _, node := range h.app.Catalog.Databases {
		if node.Open || node.Loaded || len(node.Children) != 0 {
			t.Fatal("loading editor metadata expanded or loaded a sidebar branch")
		}
	}
	if !slices.Contains(h.app.Catalog.SchemasByDB["archive"], "reporting") {
		t.Fatal("startup catalog refresh did not load every database's schemas")
	}
	if err := h.tester.Click("SQL editor Global Completions"); err != nil {
		t.Fatal(err)
	}
	clear := func() {
		h.tester.Key(0, ui.KeyEscape)
		h.tester.Key(ui.Cmd, ui.KeyA)
		h.tester.Key(0, ui.KeyBackspace)
		h.pump()
	}
	for _, tc := range []struct{ prefix, label, detail string }{
		{"arch", "archive", "database"},
		{"repor", "reporting", "schema · archive"},
		{"sales_o", "sales_orders", "table · archive.reporting"},
		{"customer_c", "customer_code", "column · archive.reporting.sales_orders · VARCHAR"},
	} {
		clear()
		h.tester.Type(tc.prefix)
		h.pump()
		if !h.tester.HasText(tc.label) || !h.tester.HasText(tc.detail) {
			t.Fatalf("unqualified %q did not offer %q with %q: %v", tc.prefix, tc.label, tc.detail, h.tester.Texts())
		}
		for _, text := range h.tester.Texts() {
			if text == "{}" || text == "ƒ" {
				t.Fatalf("completion icon still uses a textual placeholder: %q", text)
			}
		}
	}
	h.tester.Key(0, ui.KeyTab)
	h.pump()
	if got := h.app.Query.ActiveTab().Editor.Buffer.String(); got != "customer_code" {
		t.Fatalf("accepting the column completion inserted %q", got)
	}
	clear()
	// A database switch refreshes metadata for all databases, including changes
	// made to a different database while the tree remains collapsed.
	if _, err := h.app.DB.DB.Exec(`CREATE TABLE duckcat.main.new_inventory (fresh_sku INTEGER)`); err != nil {
		t.Fatal(err)
	}
	if err := h.tester.Click("Database"); err != nil {
		t.Fatal(err)
	}
	choice, ok := h.tester.AccessByRole(ui.RoleMenuItemCheckBox, "archive")
	if !ok {
		t.Fatal("missing archive database menu item")
	}
	h.tester.ClickAt(choice.Bounds.X+choice.Bounds.W/2, choice.Bounds.Y+choice.Bounds.H/2)
	h.pump()
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.CompletionLoading })
	if h.app.Query.ActiveTab().Database != "archive" {
		t.Fatal("database selection did not change")
	}
	if err := h.tester.Click("SQL editor Global Completions"); err != nil {
		t.Fatal(err)
	}
	h.tester.Type("fresh_s")
	h.pump()
	if !h.tester.HasText("fresh_sku") || !h.tester.HasText("column · duckcat.main.new_inventory") {
		t.Fatalf("database switch did not reload metadata globally: %v", h.tester.Texts())
	}
	if err := h.tester.Click("fresh_sku"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if got := h.app.Query.ActiveTab().Editor.Buffer.String(); got != "fresh_sku" {
		t.Fatalf("clicking the column completion inserted %q", got)
	}
	// Successful DDL also reloads the snapshot without opening the tree.
	tab := h.app.Query.ActiveTab()
	tab.Editor.Buffer.Set(`CREATE TABLE archive.main.created_in_editor (ddl_column INTEGER)`)
	h.app.Query.RunQuery(tab, false)
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && !h.app.Catalog.Loading && !h.app.Catalog.CompletionLoading
	})
	if tab.QueryError != "" {
		t.Fatal(tab.QueryError)
	}
	foundDDLColumn := false
	for _, entry := range h.app.Catalog.CompletionEntries {
		foundDDLColumn = foundDDLColumn || entry.Table == "created_in_editor" && entry.Column == "ddl_column"
	}
	if !foundDDLColumn {
		t.Fatal("DDL did not refresh completion metadata")
	}
	// Activating a tab using another database refreshes every database too.
	if _, err := h.app.DB.DB.Exec(`ALTER TABLE archive.main.created_in_editor ADD COLUMN after_tab_switch VARCHAR`); err != nil {
		t.Fatal(err)
	}
	h.app.Query.NewScratchpadTab("duckcat", "main", "", false)
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.CompletionLoading })
	foundNewColumn := false
	for _, entry := range h.app.Catalog.CompletionEntries {
		foundNewColumn = foundNewColumn || entry.Column == "after_tab_switch"
	}
	if !foundNewColumn {
		t.Fatal("switching to a tab in another database did not refresh all metadata")
	}
}

func TestCompletionRefreshRejectsSupersededResults(t *testing.T) {
	h := newTestHarness(t)
	if _, err := h.app.DB.DB.Exec(`CREATE TABLE stale_orders (old_code INTEGER)`); err != nil {
		t.Fatal(err)
	}
	h.app.Catalog.RefreshCompletions()
	deadline := time.Now().Add(3 * time.Second)
	for {
		h.mu.Lock()
		queued := len(h.queue) > 0
		h.mu.Unlock()
		if queued {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("metadata result was not queued")
		}
		time.Sleep(time.Millisecond)
	}
	h.mu.Lock()
	superseded := h.queue
	h.queue = nil
	h.mu.Unlock()
	if _, err := h.app.DB.DB.Exec(`DROP TABLE stale_orders; CREATE TABLE fresh_orders (new_code INTEGER)`); err != nil {
		t.Fatal(err)
	}
	h.app.Catalog.RefreshCompletions()
	for _, publish := range superseded {
		publish()
	}
	if !h.app.Catalog.CompletionLoading {
		t.Fatal("superseded response cleared the latest request's loading state")
	}
	for _, entry := range h.app.Catalog.CompletionEntries {
		if entry.Table == "stale_orders" {
			t.Fatal("superseded response published stale metadata")
		}
	}
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.CompletionLoading })
	if h.app.Catalog.CompletionErr != nil {
		t.Fatal(h.app.Catalog.CompletionErr)
	}
	found := false
	for _, entry := range h.app.Catalog.CompletionEntries {
		if entry.Table == "stale_orders" || entry.Column == "old_code" {
			t.Fatal("superseded response restored stale metadata")
		}
		found = found || entry.Column == "new_code"
	}
	if !found {
		t.Fatal("latest metadata response was not published")
	}
}
