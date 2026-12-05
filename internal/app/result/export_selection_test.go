package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"encoding/csv"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCopySelectedDelimitedFromMenu(t *testing.T) {
	for _, tc := range []struct {
		name, label     string
		delimiter       rune
		single, toolbar bool
	}{
		{"TSV with headers", "Copy Selection with Headers (TSV)", '\t', false, false},
		{"CSV", "Copy Selection (CSV)", ',', false, false},
		{"single cell", "Copy Selection with Headers (TSV)", '\t', true, false},
		{"toolbar CSV", "Copy Selection (CSV)", ',', true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &Document{State: &State{}, ID: "selection-copy"}
			note := "a,b\t\"quote\"\nnext"
			doc.SetResult(&db.QueryResult{
				Fields: []db.Field{{Name: "ID", Type: "INTEGER"}, {Name: "Name:font(monospace)", Type: "VARCHAR"}, {Name: "Note", Type: "VARCHAR"}},
				Data:   [][]any{{10, "alpha", "plain"}, {30, "gamma", note}, {20, nil, "last"}},
			})
			doc.Sort = datagrid.SortState{Col: 0, Dir: datagrid.SortDesc}
			module := &Module{Host: &host.Host{}}
			tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 350)
			doc.Grid.SelectCell(0, 1, false)
			if !tc.single {
				doc.Grid.SelectCell(1, 2, true)
			}
			tt.Frame()
			selection := doc.Grid.Selection
			if tc.toolbar {
				if err := tt.Click("Export & Copy"); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := tt.RightClick("gamma"); err != nil {
					t.Fatal(err)
				}
			}
			if doc.Grid.Selection != selection {
				t.Fatal("opening menu changed selected area")
			}
			if err := tt.Click(tc.label); err != nil {
				t.Fatal(err)
			}
			reader := csv.NewReader(strings.NewReader(tt.Clipboard()))
			reader.Comma = tc.delimiter
			actual, err := reader.ReadAll()
			if err != nil {
				t.Fatalf("invalid delimited data: %v; %q", err, tt.Clipboard())
			}
			want := [][]string{{"Name:font(monospace)", "Note"}, {"gamma", note}, {"", "last"}}
			if tc.single {
				want = [][]string{{"Name:font(monospace)"}, {"gamma"}}
			}
			if !reflect.DeepEqual(actual, want) {
				t.Fatalf("copied %v, want %v", actual, want)
			}
		})
	}
}
