package app

import (
	"duckcat/internal/app/catalog"
	"duckcat/internal/db"
	"github.com/egoist/mygo/ui"
	"path/filepath"
	"testing"
	"time"
)

func TestCatalogContextMenuDropAndDetach(t *testing.T) {
	h := newTestHarness(t)
	alias, schema, table := `test "db`, `s "chema`, `t "able`
	if err := h.app.DB.Attach(db.Attach{Path: filepath.Join(t.TempDir(), "catalog.duckdb"), Alias: alias}); err != nil {
		t.Fatal(err)
	}
	qualifiedSchema := db.QuoteIdentifier(alias) + "." + db.QuoteIdentifier(schema)
	qualifiedTable := qualifiedSchema + "." + db.QuoteIdentifier(table)
	for _, sql := range []string{"CREATE SCHEMA " + qualifiedSchema, "CREATE TABLE " + qualifiedTable + " (id INTEGER)"} {
		if _, err := h.app.DB.DB.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	h.app.Catalog.Refresh()
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Loading })
	openBranch := func(label string) {
		t.Helper()
		h.tester.Advance(time.Second)
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		h.pump()
	}
	openDatabase := func() {
		t.Helper()
		for _, node := range h.app.Catalog.Databases {
			if node.Label == alias && !node.Open {
				openBranch(alias)
				break
			}
		}
		h.waitUntil(t, 3*time.Second, func() bool { _, ok := h.tester.Find(schema); return ok })
	}
	choose := func(label, action string) {
		t.Helper()
		if err := h.tester.RightClick(label); err != nil {
			t.Fatal(err)
		}
		if err := h.tester.Click(action); err != nil {
			t.Fatal(err)
		}
		h.pump()
	}
	openDatabase()
	choose(schema, "DROP Schema…")
	if !h.tester.HasText("DROP SCHEMA " + qualifiedSchema + ";") {
		t.Fatal("confirmation did not identify the fully qualified schema")
	}
	if err := h.tester.Click("Confirm Drop Schema"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Busy })
	if _, ok := h.tester.Find("Drop Schema dialog"); !ok {
		t.Fatal("dropping a nonempty schema should report an error and leave the dialog open")
	}
	if tables, err := h.app.DB.GetTables(alias, schema); err != nil || len(tables) != 1 {
		t.Fatalf("nonempty schema drop changed its tables: %v, %v", tables, err)
	}
	if err := h.tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	openBranch(schema)
	h.waitUntil(t, 3*time.Second, func() bool { _, ok := h.tester.Find(table); return ok })
	choose(table, "DROP Table…")
	if err := h.tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if tables, err := h.app.DB.GetTables(alias, schema); err != nil || len(tables) != 1 {
		t.Fatal("cancelling drop changed the table")
	}
	choose(table, "DROP Table…")
	if !h.tester.HasText("DROP TABLE " + qualifiedTable + ";") {
		t.Fatal("confirmation did not identify the fully qualified table")
	}
	if err := h.tester.Click("Confirm Drop Table"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Busy && !h.app.Catalog.Loading })
	if tables, err := h.app.DB.GetTables(alias, schema); err != nil || len(tables) != 0 {
		t.Fatalf("table was not dropped: %v, %v", tables, err)
	}
	openDatabase()
	choose(schema, "DROP Schema…")
	if err := h.tester.Click("Confirm Drop Schema"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Busy && !h.app.Catalog.Loading })
	for _, name := range h.app.Catalog.SchemasByDB[alias] {
		if name == schema {
			t.Fatal("dropped schema remained in completion cache")
		}
	}
	choose(alias, "DETACH")
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Busy && !h.app.Catalog.Loading })
	for _, node := range h.app.Catalog.Databases {
		if node.Label == alias {
			t.Fatal("detached database remained in catalog")
		}
	}
	// The application's own database cannot be detached from its tree menu.
	if err := h.tester.RightClick("duckcat"); err != nil {
		t.Fatal(err)
	}
	_ = h.tester.Click("DETACH")
	h.pump()
	if h.app.Catalog.Busy {
		t.Fatal("main database detach was enabled")
	}
}

func TestReadonlyCatalogDropDisabled(t *testing.T) {
	h := newTestHarness(t)
	h.app.Catalog.Databases = []catalog.Node{{
		Type: "database", Label: "readonly", Value: db.Database{Name: "readonly", Readonly: true}, HasChild: true, Open: true, Loaded: true,
		Children: []catalog.Node{{
			Type: "schema", Label: "schema", Value: db.Schema{Name: "schema"}, HasChild: true, Open: true, Loaded: true,
			Children: []catalog.Node{{Type: "table", Label: "table", Value: db.Table{Schema: "schema", Name: "table"}}},
		}},
	}}
	h.pump()
	for _, tc := range []struct{ label, menu, dialog string }{{"schema", "DROP Schema…", "Drop Schema dialog"}, {"table", "DROP Table…", "Drop Table dialog"}} {
		if err := h.tester.RightClick(tc.label); err != nil {
			t.Fatal(err)
		}
		_ = h.tester.Click(tc.menu)
		h.pump()
		if _, ok := h.tester.Find(tc.dialog); ok {
			t.Fatal("readonly object drop was enabled")
		}
		h.tester.Key(0, ui.KeyEscape)
		h.pump()
	}
}
