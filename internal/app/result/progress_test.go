package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestProgressAutoMaximumUsesWholeResult(t *testing.T) {
	result := &db.QueryResult{Fields: []db.Field{{Name: "Auto:progress", Type: "DOUBLE"}, {Name: "Background:bgProgress()", Type: "VARCHAR"}, {Name: "Fixed:progress(100)", Type: "DOUBLE"}}}
	for i := 0; i < 100; i++ {
		result.Data = append(result.Data, []any{10.0, "20", 10.0})
	}
	result.Data[99] = []any{1000.0, "2000", 1000.0}
	doc := &Document{State: &State{}, ID: "progress"}
	doc.SetResult(result)
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 700, 300)
	if doc.renderers[0].Max != 1000 || doc.renderers[1].Max != 2000 || doc.renderers[2].Max != 100 {
		t.Fatalf("incorrect scales: %+v", doc.renderers)
	}
	if !tt.HasText("1%") || !tt.HasText("10%") {
		t.Fatalf("incorrect percentages: %v", tt.Texts())
	}
	doc.Sort = datagrid.SortState{Col: 0, Dir: datagrid.SortDesc}
	tt.Frame()
	if !tt.HasText("100%") || doc.renderers[0].Max != 1000 {
		t.Fatal("sorting changed the scale")
	}
	doc.Grid.EnsureVisible(99, 0)
	tt.Frame()
	module.OpenFind(doc, "20")
	tt.Frame()
	if doc.renderers[0].Max != 1000 || doc.renderers[1].Max != 2000 {
		t.Fatal("navigation changed the scale")
	}
	doc.SetResult(&db.QueryResult{Fields: result.Fields, Data: [][]any{{5.0, "10", 5.0}}})
	tt.Frame()
	if doc.renderers[0].Max != 5 || doc.renderers[1].Max != 10 {
		t.Fatal("replacement result retained old maximum")
	}
}

func TestProgressMaximumIgnoresInvalidValues(t *testing.T) {
	result := &db.QueryResult{Fields: []db.Field{{Name: "Value:progress", Type: "DOUBLE"}}, Data: [][]any{{nil}, {"bad"}, {math.NaN()}, {math.Inf(1)}, {-5.0}, {0.0}, {"40"}, {10.0}, {}}}
	rules := []columnRender{parseColumnRender("Value:progress")}
	if maximum := computeProgressMax(result, rules)[0]; maximum != 40 {
		t.Fatalf("maximum=%v, want 40", maximum)
	}
	result.Data = result.Data[:6]
	if maximum := computeProgressMax(result, rules)[0]; maximum != 0 || progressRatio(0, maximum) != 0 {
		t.Fatal("nonpositive scale did not produce empty bars")
	}
	if progressRatio(200, 100) != 1 || progressRatio(-10, 100) != 0 {
		t.Fatal("progress ratio is not clamped")
	}
}

func TestAsyncProgressMaximumRejectsObsoleteResult(t *testing.T) {
	for _, change := range []string{"unchanged", "replace", "close"} {
		t.Run(change, func(t *testing.T) {
			data := make([][]any, resultFindAsyncThreshold+1)
			for i := range data {
				data[i] = []any{99.0}
			}
			fields := []db.Field{{Name: "Value:bgProgress", Type: "DOUBLE"}}
			doc := &Document{State: &State{}, ID: "async"}
			doc.SetResult(&db.QueryResult{Fields: fields, Data: data})
			current := doc
			updates := make(chan func(), 1)
			module := &Module{Host: &host.Host{DispatchOverride: func(fn func()) { updates <- fn }}, FindDocument: func(string) *Document { return current }}
			module.syncProgressMax(doc)
			if !doc.progressMaxLoading || doc.progressMaxReady {
				t.Fatal("large maximum calculation did not run in background")
			}
			var publish func()
			select {
			case publish = <-updates:
			case <-time.After(3 * time.Second):
				t.Fatal("maximum calculation timed out")
			}
			if change == "replace" {
				doc.SetResult(&db.QueryResult{Fields: fields, Data: [][]any{{5.0}}})
			} else if change == "close" {
				current = nil
			}
			publish()
			if change == "unchanged" {
				if !doc.progressMaxReady || doc.progressMaxLoading || doc.renderers[0].Max != 99 {
					t.Fatal("background maximum was not applied")
				}
				return
			}
			if doc.progressMaxReady || doc.renderers[0].Max != 0 {
				t.Fatal("obsolete maximum was published")
			}
			if change == "replace" {
				module.syncProgressMax(doc)
				if doc.renderers[0].Max != 5 {
					t.Fatal("replacement result did not recalculate maximum")
				}
			}
		})
	}
}
