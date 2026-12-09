package query

import (
	"duckcat/internal/app/catalog"
	"duckcat/internal/db"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestCatalogCompletionsIncludeAllOrigins(t *testing.T) {
	a := &Module{Catalog: &catalog.Module{
		Databases: []catalog.Node{{Label: "primary"}, {Label: "archive"}},
		CompletionEntries: []db.CompletionEntry{
			{Database: "primary", Schema: "main", Table: "orders", Kind: "table", Column: "id", DataType: "INTEGER"},
			{Database: "archive", Schema: "main", Table: "orders", Kind: "table", Column: "id", DataType: "BIGINT"},
			{Database: "archive", Schema: "main", Table: "orders", Kind: "table", Column: "customer code", DataType: "VARCHAR"},
			{Database: "detached", Schema: "main", Table: "removed_table", Kind: "table", Column: "removed_column", DataType: "INTEGER"},
		},
	}}
	tab := &Tab{Database: "primary", Schema: "main"}
	items := a.buildSQLCompletions(tab, editor.CompletionRequest{Prefix: "o", Offset: 1})
	var orders, ids, schemas int
	for _, item := range items {
		if item.Label == "removed_table" || item.Label == "removed_column" {
			t.Fatal("completion included a database no longer present in the sidebar")
		}
		switch item.Label {
		case "orders":
			orders++
			if strings.Contains(item.Detail, "archive") && item.Insert != `"archive"."main"."orders"` {
				t.Fatalf("cross-database table lost its origin when inserted: %+v", item)
			}
		case "id":
			ids++
		case "main":
			schemas++
		case "customer code":
			if item.Insert != `"customer code"` || item.Kind != editor.CompletionField {
				t.Fatalf("column identifier was not quoted: %+v", item)
			}
		}
	}
	if orders != 2 || ids != 2 || schemas != 2 {
		t.Fatalf("same-named objects from different origins were lost: orders=%d ids=%d schemas=%d", orders, ids, schemas)
	}
	for _, tc := range []struct {
		qualifiers []string
		label      string
		count      int
	}{
		{[]string{"archive"}, "main", 1},
		{[]string{"main"}, "orders", 2},
		{[]string{"archive", "main"}, "orders", 1},
		{[]string{"orders"}, "id", 2},
		{[]string{"main", "orders"}, "id", 2},
		{[]string{"archive", "main", "orders"}, "id", 1},
	} {
		count := 0
		for _, item := range a.catalogCompletions(tab, tc.qualifiers) {
			if item.Label == tc.label {
				count++
			}
		}
		if count != tc.count {
			t.Fatalf("%v offers %d instances of %s, want %d", tc.qualifiers, count, tc.label, tc.count)
		}
	}
}
