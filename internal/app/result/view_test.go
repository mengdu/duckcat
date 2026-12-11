package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestResultHeaderSummary(t *testing.T) {
	for _, tc := range []struct {
		name   string
		rows   int
		cols   int
		usedMs int
		want   string
	}{
		{
			name:   "ten thousand rows",
			rows:   10000,
			cols:   17,
			usedMs: 41,
			want:   "10,000 rows, 17 columns returned in 0.041s",
		},
		{
			name:   "multi thousand rows and cols",
			rows:   1234567,
			cols:   1234,
			usedMs: 1250,
			want:   "1,234,567 rows, 1,234 columns returned in 1.250s",
		},
		{
			name:   "zero counts",
			rows:   0,
			cols:   0,
			usedMs: 0,
			want:   "0 rows, 0 columns returned in 0.000s",
		},
		{
			name:   "boundary below and at thousand",
			rows:   999,
			cols:   1000,
			usedMs: 5,
			want:   "999 rows, 1,000 columns returned in 0.005s",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &Document{State: &State{}, ID: "header-summary"}
			doc.SetResult(&db.QueryResult{
				Fields: make([]db.Field, tc.cols),
				Data:   make([][]any, tc.rows),
				Used:   tc.usedMs,
			})
			module := &Module{Host: &host.Host{}}
			tt := ui.NewTester(func(c *ui.Context) { module.resultHeaderView(c, doc) }, 900, 80)
			tt.Frame()
			if !tt.HasText(tc.want) {
				t.Fatalf("expected summary text %q", tc.want)
			}
		})
	}
}

func TestStatusBarZoomIndicator(t *testing.T) {
	doc := &Document{State: &State{}, ID: "status-zoom"}
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Box(c).Grow(1).MinHeight(0)
			module.StatusBarView(c, doc, nil)
		})
	}, 900, 500)
	tt.Frame()

	if _, ok := tt.Find("Zoom level"); ok {
		t.Fatal("expected Zoom level button hidden at default 100% zoom")
	}

	module.SetZoom(1.25)
	tt.Frame()
	if _, ok := tt.Find("Zoom level"); !ok {
		t.Fatal("expected Zoom level button visible at 125% zoom")
	}
	if !tt.HasText("125%") {
		t.Fatal("expected 125% text in status bar")
	}

	if err := tt.Click("Zoom level"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	checked125, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "125%")
	if !ok || !checked125.Checked {
		t.Fatalf("expected 125%% menu item checked, ok=%v item=%+v", ok, checked125)
	}
	item100, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "100%")
	if !ok || item100.Checked {
		t.Fatalf("expected 100%% menu item unchecked, ok=%v item=%+v", ok, item100)
	}

	if err := tt.Click("75%"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := module.CurrentZoom(); got != 0.75 {
		t.Fatalf("CurrentZoom() = %v, want 0.75", got)
	}
	if !tt.HasText("75%") {
		t.Fatal("expected 75% text in status bar")
	}

	if err := tt.Click("Zoom level"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("100%"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()

	if got := module.CurrentZoom(); got != 1 {
		t.Fatalf("CurrentZoom() after reset = %v, want 1", got)
	}
	if _, ok := tt.Find("Zoom level"); ok {
		t.Fatal("expected Zoom level button hidden after resetting to 100%")
	}

	module.SetZoom(0.9)
	tt.Frame()
	if _, ok := tt.Find("Zoom level"); !ok {
		t.Fatal("expected Zoom level button to reappear at 90% zoom")
	}
	if !tt.HasText("90%") {
		t.Fatal("expected 90% text in status bar")
	}
}

func TestStatusBarSQLCopyOnHover(t *testing.T) {
	for _, tc := range []struct {
		name  string
		sql   string
		short bool
	}{
		{
			name:  "short multiline sql",
			sql:   "SELECT\n  1;",
			short: true,
		},
		{
			name: "long truncated sql",
			sql:  strings.Repeat("SELECT 'value' || ", 20) + "'end'",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &Document{State: &State{}, ID: "status-sql-copy"}
			doc.SetResult(&db.QueryResult{SQL: tc.sql})
			module := &Module{Host: &host.Host{}}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Children(func() {
					ui.Box(c).Grow(1).MinHeight(0)
					module.StatusBarView(c, doc, func() {
						ui.Text(c, "Trailing").FontSize(11).Label("Trailing marker")
					})
				})
			}, 900, 120)
			tt.Frame()

			if _, ok := tt.Find("Copy SQL"); ok {
				t.Fatal("expected Copy SQL button hidden before hover")
			}

			sqlRect, ok := tt.Find("Executed SQL")
			if !ok {
				t.Fatal("Executed SQL element not found")
			}
			trailingRect, ok := tt.Find("Trailing marker")
			if !ok {
				t.Fatal("Trailing marker element not found")
			}

			// Clicking the SQL text itself should not copy.
			tt.ClickAt(sqlRect.X+10, sqlRect.Y+sqlRect.H/2)
			tt.Frame()
			if got := tt.Clipboard(); got != "" {
				t.Fatalf("expected clicking SQL text not to copy, got %q", got)
			}

			// Hovering the SQL row reveals Copy SQL at the trailing edge.
			tt.Move(sqlRect.X+10, sqlRect.Y+sqlRect.H/2)
			tt.Frame()
			copyRect, ok := tt.Find("Copy SQL")
			if !ok {
				t.Fatal("expected Copy SQL button visible on hover")
			}
			if copyRect.X <= sqlRect.X {
				t.Fatalf("expected Copy SQL (%+v) to sit right of SQL start (%+v)", copyRect, sqlRect)
			}
			if copyRect.X+copyRect.W > trailingRect.X {
				t.Fatalf("Copy SQL (%+v) overlaps trailing marker (%+v)", copyRect, trailingRect)
			}
			if tc.short && copyRect.X >= 200 {
				t.Fatalf("expected Copy SQL close to short SQL text, got x=%.1f", copyRect.X)
			}

			// Moving pointer onto Copy SQL keeps it visible.
			tt.Move(copyRect.X+copyRect.W/2, copyRect.Y+copyRect.H/2)
			tt.Frame()
			if _, ok := tt.Find("Copy SQL"); !ok {
				t.Fatal("expected Copy SQL button to remain visible while hovered")
			}

			if err := tt.Click("Copy SQL"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if got := tt.Clipboard(); got != tc.sql {
				t.Fatalf("copied SQL = %q, want %q", got, tc.sql)
			}

			// Moving pointer away hides Copy SQL again.
			tt.Move(0, 0)
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("Copy SQL"); ok {
				t.Fatal("expected Copy SQL button hidden after pointer leaves")
			}
		})
	}
}

func TestResultErrorViewPlainSelectableRedText(t *testing.T) {
	const errText = "Binder Error: Referenced column \"sleep\" was not found because the FROM clause is missing\n\nLINE 1: select sleep\n               ^^^^^"

	for _, dark := range []bool{true, false} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			doc := &Document{State: &State{}, ID: "error-view-" + name}
			doc.QueryError = errText
			module := &Module{Host: &host.Host{}}

			var bgColor ui.Color
			tt := ui.NewTester(func(c *ui.Context) {
				module.Palette = module.ResolvePalette(c.Theme().Dark)
				t := module.Palette.ApplyUI(c)
				bgColor = t.Background
				ui.Box(c).Fill().Background(bgColor).Children(func() {
					module.View(c, doc)
				})
			}, 700, 220)
			tt.SetDark(dark)
			tt.Frame()

			if !tt.HasText(errText) {
				t.Fatalf("expected error text %q, texts=%v", errText, tt.Texts())
			}
			if tt.HasText("Query Error") || tt.HasText("Copy Error") {
				t.Fatalf("expected no Query Error banner chrome, texts=%v", tt.Texts())
			}
			if _, ok := tt.AccessByRole(ui.RoleAlert, errText); !ok {
				t.Fatalf("expected RoleAlert accessibility node for error text")
			}

			rect, ok := tt.Find(errText)
			if !ok {
				t.Fatalf("error text element not found")
			}

			// Inspect rendered pixels before selecting text so selection highlight doesn't overlap.
			img := tt.Image()
			marginLeft := img.RGBAAt(4, int(rect.Y+4))
			marginBelow := img.RGBAAt(int(rect.X+10), int(rect.Y+rect.H+16))
			for label, px := range map[string]struct{ r, g, b uint8 }{
				"left padding": {marginLeft.R, marginLeft.G, marginLeft.B},
				"below text":   {marginBelow.R, marginBelow.G, marginBelow.B},
			} {
				if px.r != bgColor.R || px.g != bgColor.G || px.b != bgColor.B {
					t.Fatalf("expected %s pixel (%d,%d,%d) to match background (%d,%d,%d) with no red fill/border",
						label, px.r, px.g, px.b, bgColor.R, bgColor.G, bgColor.B)
				}
			}

			hasRedGlyph := false
			x0, y0 := max(0, int(rect.X)), max(0, int(rect.Y))
			x1, y1 := min(img.Bounds().Max.X, int(rect.X+rect.W)), min(img.Bounds().Max.Y, int(rect.Y+rect.H))
			for y := y0; y < y1 && !hasRedGlyph; y++ {
				for x := x0; x < x1; x++ {
					px := img.RGBAAt(x, y)
					if int(px.R) > int(px.G)+15 && int(px.R) > int(px.B)+15 {
						hasRedGlyph = true
						break
					}
				}
			}
			if !hasRedGlyph {
				t.Fatal("expected red-colored text pixels inside error text bounds")
			}

			// Cmd+A / Cmd+C copies the full error text.
			tt.ClickAt(rect.X+10, rect.Y+8)
			tt.Frame()
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got != errText {
				t.Fatalf("Cmd+A/Cmd+C copied %q, want %q", got, errText)
			}

			// Drag-selecting across part of the first line copies a non-empty strict substring.
			tt.SetClipboard("")
			tt.Press(rect.X+2, rect.Y+8)
			tt.Move(rect.X+90, rect.Y+8)
			tt.Release(rect.X+90, rect.Y+8)
			tt.Key(ui.Cmd, ui.KeyC)
			dragged := tt.Clipboard()
			if dragged == "" || dragged == errText || !strings.Contains(errText, dragged) {
				t.Fatalf("expected non-empty strict substring from drag selection, got %q", dragged)
			}

			// Clearing and replacing QueryError across frames keeps selection working cleanly.
			doc.QueryError = ""
			tt.Frame()
			if tt.HasText(errText) {
				t.Fatal("expected error text hidden after clearing QueryError")
			}

			const nextErr = "Parser Error: syntax error"
			doc.QueryError = nextErr
			tt.Frame()
			nextRect, ok := tt.Find(nextErr)
			if !ok {
				t.Fatalf("next error text %q not found", nextErr)
			}
			tt.ClickAt(nextRect.X+10, nextRect.Y+8)
			tt.Frame()
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got != nextErr {
				t.Fatalf("copied next error = %q, want %q", got, nextErr)
			}
		})
	}
}

func TestSetErrorResetsResultState(t *testing.T) {
	doc := &Document{State: &State{}, ID: "set-error-reset"}
	module := &Module{Host: &host.Host{}}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{
			{Name: "id", Type: "INTEGER"},
			{Name: "name", Type: "VARCHAR"},
		},
		Data: [][]any{
			{1, "alpha"},
			{2, "beta"},
		},
	})
	doc.ViewMode = 1
	doc.Sort = datagrid.SortState{Col: 0, Dir: datagrid.SortDesc}
	doc.MoveColumn(1, 0)
	doc.SetColumnVisible(0, false)
	doc.jsonCacheKey = "stale-json"
	module.OpenFind(doc, "alpha")
	seqBefore := doc.Sequence

	doc.SetError("boom", "SELECT bad")

	if doc.QueryError != "boom" || doc.QueryErrorSQL != "SELECT bad" {
		t.Fatalf("unexpected error fields: err=%q sql=%q", doc.QueryError, doc.QueryErrorSQL)
	}
	if doc.QueryResult != nil || doc.Rows != nil || doc.Columns != nil {
		t.Fatalf("expected cleared result/rows/columns, got result=%v rows=%v cols=%v",
			doc.QueryResult != nil, doc.Rows, doc.Columns)
	}
	if doc.VisibleColumnCount() != 0 || doc.HasCustomColumnOrder() {
		t.Fatalf("expected 0 visible columns and default order, vis=%d customOrder=%v",
			doc.VisibleColumnCount(), doc.HasCustomColumnOrder())
	}
	if doc.Sort != (datagrid.SortState{}) {
		t.Fatalf("expected reset Sort, got %+v", doc.Sort)
	}
	if doc.Find.Open || doc.Find.Query != "" || len(doc.Find.Matches) != 0 {
		t.Fatalf("expected cleared Find state, got %+v", doc.Find)
	}
	if doc.Sequence <= seqBefore {
		t.Fatalf("expected Sequence increment: before=%d after=%d", seqBefore, doc.Sequence)
	}
	if doc.jsonCacheKey != "" || doc.renderers != nil {
		t.Fatalf("expected cleared jsonCacheKey and renderers, key=%q renderers=%v", doc.jsonCacheKey, doc.renderers)
	}
	if doc.ViewMode != 1 {
		t.Fatalf("expected ViewMode preserved across SetError, got %d", doc.ViewMode)
	}
}

func TestStatusBarLongColumnTypeTruncatedAndKeepsButtonsVisible(t *testing.T) {
	// Unit checks for formatCompactColumnType.
	for _, tc := range []struct {
		raw       string
		maxRunes  int
		wantTrunc bool
		wantEnd   string
	}{
		{"JSON", 36, false, "JSON"},
		{"DECIMAL(10,2)", 36, false, "DECIMAL(10,2)"},
		{"STRUCT(a BIGINT, b VARCHAR, c VARCHAR, d VARCHAR, e VARCHAR)[]", 36, true, "…)[]"},
		{"STRUCT(a BIGINT, b VARCHAR, c VARCHAR, d VARCHAR, e VARCHAR)", 36, true, "…)"},
		{strings.Repeat("LONG_TYPE_", 10), 24, true, "…"},
	} {
		got, trunc := formatCompactColumnType(tc.raw, tc.maxRunes)
		if trunc != tc.wantTrunc || !strings.HasSuffix(got, tc.wantEnd) {
			t.Fatalf("formatCompactColumnType(%q, %d) = (%q, %v), want trunc=%v suffix=%q",
				tc.raw, tc.maxRunes, got, trunc, tc.wantTrunc, tc.wantEnd)
		}
	}

	longStructType := "STRUCT(" + strings.Repeat("field_name_x VARCHAR, ", 25) + "tail BIGINT)[][]"
	for _, tc := range []struct {
		name string
		winW int
	}{
		{"900px", 900},
		{"520px", 520},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &Document{
				State:  &State{},
				ID:     "long-type-status",
				Editor: &editor.State{Buffer: editor.NewBuffer("SELECT * FROM read_json('ssq.json')")},
			}
			doc.SetResult(&db.QueryResult{
				SQL:    "SELECT * FROM read_json('~/work/crm-api/tmp/双色球.json')",
				Fields: []db.Field{{Name: "items", Type: longStructType}},
				Data:   [][]any{{"x"}},
			})
			doc.Grid.SelectCell(0, 0, false)
			module := &Module{Host: &host.Host{}}

			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Children(func() {
					ui.Box(c).Grow(1).MinHeight(0)
					module.StatusBarView(c, doc, func() {
						ui.Button(c, "Split").Label("Trailing action").Height(20)
					})
				})
			}, tc.winW, 120)
			tt.Frame()

			display, tip := doc.gridSelectionSummary()
			if !strings.HasSuffix(display, "…)[][])") || tip == "" {
				t.Fatalf("expected truncated summary with tooltip, got display=%q tip=%q", display, tip)
			}

			statsRect, ok := tt.Find(display)
			if !ok {
				t.Fatalf("selection summary %q not found in texts=%v", display, tt.Texts())
			}
			if statsRect.W > 300.5 {
				t.Fatalf("expected selection summary width <= 300, got %.1f", statsRect.W)
			}

			maxW := float32(tc.winW)
			lnRect, ok := tt.Find("Ln 1, Col 1")
			if !ok {
				t.Fatalf("cursor position Ln 1, Col 1 not found in texts=%v", tt.Texts())
			}
			if lnRect.X < 0 || lnRect.X+lnRect.W > maxW {
				t.Fatalf("Ln 1, Col 1 pushed out of bounds [0, %d]: %+v", tc.winW, lnRect)
			}

			btnRect, ok := tt.Find("Trailing action")
			if !ok {
				t.Fatalf("trailing action button not found")
			}
			if btnRect.X < 0 || btnRect.X+btnRect.W > maxW {
				t.Fatalf("trailing button pushed out of bounds [0, %d]: %+v", tc.winW, btnRect)
			}

			if tc.winW >= 900 {
				sqlRect, ok := tt.Find("Executed SQL")
				if !ok || sqlRect.W <= 0 {
					t.Fatalf("expected Executed SQL visible at %dpx, ok=%v rect=%+v", tc.winW, ok, sqlRect)
				}
			}
		})
	}
}
