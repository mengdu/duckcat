package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func newTestResultDoc() *Document {
	doc := &Document{State: &State{}, ID: "tab-cols"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{
			{Name: "id", Type: "INTEGER"},
			{Name: "name", Type: "VARCHAR"},
			{Name: "score", Type: "DOUBLE"},
		},
		Data: [][]any{
			{1, "alpha", 10.5},
			{2, "beta", 20.5},
		},
		Used: 12,
	})
	return doc
}

func TestColumnsButtonPlacementAndEmptyStates(t *testing.T) {
	t.Run("placed left of find in 26px header", func(t *testing.T) {
		doc := newTestResultDoc()
		module := &Module{Host: &host.Host{}}
		tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 320)
		tt.Frame()

		hdrRect, ok := tt.Find("Results header")
		if !ok || hdrRect.H != 26 {
			t.Fatalf("expected Results header height 26, ok=%v rect=%+v", ok, hdrRect)
		}
		colRect, ok := tt.Find("Columns")
		if !ok {
			t.Fatal("expected Columns button in Results header")
		}
		findRect, ok := tt.Find("Find in Results")
		if !ok {
			t.Fatal("expected Find in Results button in Results header")
		}
		if colRect.X+colRect.W > findRect.X {
			t.Fatalf("expected Columns (%+v) left of Find in Results (%+v)", colRect, findRect)
		}
		if !tt.HasText("Columns") {
			t.Fatal("expected default button text Columns")
		}
	})

	t.Run("hidden when zero fields or query error", func(t *testing.T) {
		doc := &Document{State: &State{}, ID: "tab-empty"}
		doc.SetResult(&db.QueryResult{Used: 5})
		module := &Module{Host: &host.Host{}}
		tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 320)
		tt.Frame()
		if _, ok := tt.Find("Columns"); ok {
			t.Fatal("expected Columns button hidden when result has 0 fields")
		}

		doc.SetResult(&db.QueryResult{Fields: []db.Field{{Name: "a", Type: "INTEGER"}}, Data: [][]any{{1}}})
		doc.QueryError = "boom"
		tt.Frame()
		if _, ok := tt.Find("Columns"); ok {
			t.Fatal("expected Columns button hidden on query error")
		}
	})
}

func TestColumnsDropdownToggleKeepOpenAndHide(t *testing.T) {
	doc := newTestResultDoc()
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 360)
	tt.Frame()

	if err := tt.Click("Columns"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	for _, name := range []string{"id", "name", "score"} {
		item, ok := tt.AccessByRole(ui.RoleCheckBox, name)
		if !ok || !item.Checked {
			t.Fatalf("expected %q checkbox checked initially, ok=%v item=%+v", name, ok, item)
		}
	}

	// Click "name" in dropdown: should uncheck and keep dropdown open.
	nameItem, ok := tt.AccessByRole(ui.RoleCheckBox, "name")
	if !ok {
		t.Fatal("missing name checkbox item")
	}
	tt.ClickAt(nameItem.Bounds.X+nameItem.Bounds.W/2, nameItem.Bounds.Y+nameItem.Bounds.H/2)
	tt.Frame()

	if !doc.colPickerOpen {
		t.Fatal("expected dropdown to stay open after toggling a column")
	}
	nameItem, ok = tt.AccessByRole(ui.RoleCheckBox, "name")
	if !ok || nameItem.Checked {
		t.Fatalf("expected name checkbox unchecked after click, ok=%v item=%+v", ok, nameItem)
	}
	if !tt.HasText("Columns (2/3)") {
		t.Fatalf("expected button label 'Columns (2/3)', texts=%v", tt.Texts())
	}

	// Close dropdown with Escape, then verify hidden column is omitted from grid.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if doc.colPickerOpen {
		t.Fatal("expected Escape to close column dropdown")
	}
	if tt.HasText("alpha") || tt.HasText("beta") {
		t.Fatalf("expected hidden column values absent from grid, texts=%v", tt.Texts())
	}
	if !tt.HasText("10.5") || !tt.HasText("20.5") {
		t.Fatalf("expected visible score values in grid, texts=%v", tt.Texts())
	}
}

func TestColumnsDropdownRenderedNamesDuplicatesAndEmptyName(t *testing.T) {
	doc := &Document{State: &State{}, ID: "tab-names"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{
			{Name: "Name:font(monospace)", Type: "VARCHAR"},
			{Name: "dup", Type: "INTEGER"},
			{Name: "dup", Type: "INTEGER"},
			{Name: "", Type: "VARCHAR"},
		},
		Data: [][]any{{"alice", 101, 202, "fallback-val"}},
	})
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 380)
	tt.Frame()

	if err := tt.Click("Columns"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Name"); !ok {
		t.Fatal("expected stripped column name 'Name' in dropdown")
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Name:font(monospace)"); ok {
		t.Fatal("did not expect raw suffix in dropdown label")
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Column 4"); !ok {
		t.Fatal("expected empty field name to fall back to 'Column 4'")
	}

	var dupItems []ui.AccessInfo
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleCheckBox && info.Name == "dup" {
			dupItems = append(dupItems, info)
		}
	}
	if len(dupItems) != 2 {
		t.Fatalf("expected 2 duplicate 'dup' checkbox items, got %d", len(dupItems))
	}

	// Click only the second duplicate item.
	second := dupItems[1]
	tt.ClickAt(second.Bounds.X+second.Bounds.W/2, second.Bounds.Y+second.Bounds.H/2)
	tt.Frame()

	if !doc.IsColumnVisible(1) || doc.IsColumnVisible(2) {
		t.Fatalf("expected only second duplicate hidden: col1=%v col2=%v", doc.IsColumnVisible(1), doc.IsColumnVisible(2))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !tt.HasText("101") || tt.HasText("202") {
		t.Fatalf("expected first dup (101) visible and second dup (202) hidden, texts=%v", tt.Texts())
	}
}

func TestColumnsHideAllAndShowAllGridAndJSON(t *testing.T) {
	doc := newTestResultDoc()
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 380)
	tt.Frame()

	if err := tt.Click("Columns"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	showAll, ok := tt.AccessByRole(ui.RoleButton, "Show All")
	if !ok || !showAll.Disabled {
		t.Fatalf("expected Show All disabled when all columns visible, ok=%v item=%+v", ok, showAll)
	}

	if err := tt.Click("Hide All"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !doc.colPickerOpen {
		t.Fatal("expected Hide All to keep dropdown open")
	}
	if !tt.HasText("Columns (0/3)") {
		t.Fatalf("expected Columns (0/3), texts=%v", tt.Texts())
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !tt.HasText("No columns visible") {
		t.Fatal("expected 'No columns visible' message in GRID view")
	}

	// Switch to JSON view with 0 visible columns.
	if err := tt.Click("JSON"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("No columns visible") {
		t.Fatal("expected 'No columns visible' message in JSON view")
	}

	// Click Show All Columns recovery button.
	if err := tt.Click("Show All Columns"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if doc.VisibleColumnCount() != 3 || !tt.HasText("Columns") {
		t.Fatalf("expected all 3 columns restored, visible=%d", doc.VisibleColumnCount())
	}

	// Verify Show All inside dropdown restores columns while keeping dropdown open.
	doc.SetColumnVisible(0, false)
	tt.Frame()
	if err := tt.Click("Columns"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Show All"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !doc.colPickerOpen || doc.VisibleColumnCount() != 3 {
		t.Fatalf("expected Show All to restore all columns and stay open, open=%v visible=%d", doc.colPickerOpen, doc.VisibleColumnCount())
	}
}

func TestColumnsResetOnSetResultAndClear(t *testing.T) {
	doc := newTestResultDoc()
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 320)
	tt.Frame()

	doc.SetColumnVisible(0, false)
	doc.colPickerOpen = true
	tt.Frame()

	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{{Name: "x", Type: "INTEGER"}, {Name: "y", Type: "VARCHAR"}},
		Data:   [][]any{{7, "seven"}},
	})
	tt.Frame()
	if doc.colPickerOpen || doc.VisibleColumnCount() != 2 || len(doc.hiddenCols) != 0 {
		t.Fatalf("expected SetResult to reset visibility and close picker, open=%v vis=%d hidden=%v", doc.colPickerOpen, doc.VisibleColumnCount(), doc.hiddenCols)
	}

	doc.SetColumnVisible(1, false)
	doc.colPickerOpen = true
	doc.ResetColumnVisibility()
	if doc.colPickerOpen || doc.VisibleColumnCount() != 2 || len(doc.hiddenCols) != 0 {
		t.Fatalf("expected ResetColumnVisibility to restore all columns, open=%v vis=%d", doc.colPickerOpen, doc.VisibleColumnCount())
	}

	doc.SetColumnVisible(0, false)
	doc.colPickerOpen = true
	doc.Clear()
	if doc.colPickerOpen || len(doc.hiddenCols) != 0 || len(doc.visibleCols) != 0 || len(doc.visibleGridCols) != 0 {
		t.Fatal("expected Clear to reset all column visibility state")
	}
}

func TestColumnsCoordinateMappingWithHiddenPrefix(t *testing.T) {
	doc := &Document{State: &State{}, ID: "tab-mapping"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{
			{Name: "hidden_id", Type: "INTEGER"},
			{Name: "label", Type: "VARCHAR"},
			{Name: "amount", Type: "DOUBLE"},
			{Name: "thumb:image", Type: "VARCHAR"},
		},
		Data: [][]any{
			{1, "first", 10.0, "https://example.com/1.png"},
			{2, "second", 30.0, "https://example.com/2.png"},
		},
	})
	if h := doc.renderedRowHeight(); h <= 24 {
		t.Fatalf("expected image column to raise renderedRowHeight above 24, got %v", h)
	}

	// Hide column 0 (hidden_id) and column 3 (thumb:image).
	doc.SetColumnVisible(0, false)
	doc.SetColumnVisible(3, false)
	if h := doc.renderedRowHeight(); h != 24 {
		t.Fatalf("expected renderedRowHeight to shrink to 24 when image column hidden, got %v", h)
	}

	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			module.View(c, doc)
			module.StatusBarView(c, doc, nil)
		})
	}, 900, 420)
	tt.Frame()

	// 1. Sorting visible column "amount" (display col 1 -> original col 2).
	if err := tt.Click("Sort amount"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if doc.Sort != (datagrid.SortState{Col: 2, Dir: datagrid.SortDesc}) {
		t.Fatalf("expected Sort on origCol 2 desc, got %+v", doc.Sort)
	}
	if len(doc.Rows) != 2 || doc.Rows[0] != 1 {
		t.Fatalf("expected descending sort by amount to put row 1 first, got %v", doc.Rows)
	}

	// Hiding sorted column hides grid sort indicator; re-showing restores it.
	doc.SetColumnVisible(2, false)
	tt.Frame()
	if doc.displayColOf(2) != -1 {
		t.Fatal("expected displayColOf hidden sorted column to be -1")
	}
	doc.SetColumnVisible(2, true)
	tt.Frame()
	if doc.displayColOf(2) != 1 {
		t.Fatalf("expected displayColOf restored sorted column to be 1, got %d", doc.displayColOf(2))
	}

	// 2. Single-cell selection summary and cell inspector sync.
	doc.Grid.SelectCell(0, 1, false) // row 0 (origRow 1), dispCol 1 -> origCol 2 (amount = 30)
	tt.Frame()
	if !tt.HasText("Row 2 · amount (DOUBLE)") {
		t.Fatalf("expected selection summary for origCol 2, texts=%v", tt.Texts())
	}

	// Open inspector by pressing Enter on focused cell (or double click).
	r30 := mustFindRect(t, tt, "30")
	tt.ClickAt(r30.X+r30.W/2, r30.Y+r30.H/2)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !module.Inspector.Open || module.Inspector.ColName != "amount" || module.Inspector.DisplayText != "30" {
		t.Fatalf("expected inspector for amount=30, got %+v", module.Inspector)
	}
	// Move selection left to dispCol 0 -> origCol 1 (label = "second") and verify sync.
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if module.Inspector.ColName != "label" || module.Inspector.DisplayText != "second" {
		t.Fatalf("expected inspector synced to label=second, got %+v", module.Inspector)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// 3. Multi-cell selection summary and TSV/CSV copies.
	doc.Grid.SelectCell(0, 0, false)
	doc.Grid.SelectCell(1, 1, true)
	tt.Frame()
	if !tt.HasText("2×2 cells · Sum 40 · Avg 20") {
		t.Fatalf("expected multi-cell numeric summary for visible cols, texts=%v", tt.Texts())
	}

	if err := tt.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Copy Selection with Headers (TSV)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	reader := csv.NewReader(strings.NewReader(tt.Clipboard()))
	reader.Comma = '\t'
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("parse copied TSV: %v", err)
	}
	wantTSV := [][]string{{"label", "amount"}, {"second", "30"}, {"first", "10"}}
	if !reflect.DeepEqual(records, wantTSV) {
		t.Fatalf("copied TSV = %v, want %v", records, wantTSV)
	}

	// 4. OpenFind seeds from visible selected cell, and Find ignores hidden columns.
	doc.Grid.SelectCell(1, 0, false) // "first"
	module.OpenFind(doc, "")
	tt.Frame()
	if doc.Find.Query != "first" {
		t.Fatalf("expected OpenFind to seed 'first', got %q", doc.Find.Query)
	}
	module.OpenFind(doc, "hidden_id")
	tt.Frame()
	if len(doc.Find.Matches) != 0 {
		t.Fatalf("expected Find to ignore hidden header 'hidden_id', got %+v", doc.Find.Matches)
	}
	// Toggling hidden_id back on automatically refreshes Find matches.
	doc.SetColumnVisible(0, true)
	tt.Frame()
	if len(doc.Find.Matches) != 1 || doc.Find.Matches[0] != (datagrid.MatchTarget{Kind: datagrid.MatchHeader, Row: -1, Col: 0}) {
		t.Fatalf("expected Find to match restored header at dispCol 0, got %+v", doc.Find.Matches)
	}
	module.CloseFind(nil, doc)
	doc.SetColumnVisible(0, false)
	tt.Frame()

	// 5. JSON view omits hidden fields.
	if err := tt.Click("JSON"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Expand 1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("hidden_id") || tt.HasText("thumb:image") {
		t.Fatalf("expected hidden fields omitted in JSON view, texts=%v", tt.Texts())
	}
	if !tt.HasText(`label: "second"`) || !tt.HasText(`amount: 30`) {
		t.Fatalf("expected visible fields in JSON view, texts=%v", tt.Texts())
	}
}

func TestColumnsWidthPreservationAcrossHideShow(t *testing.T) {
	doc := newTestResultDoc()
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 320)
	tt.Frame()

	// Resize col 0 ("id") to 140 and col 2 ("score") to 190.
	doc.Grid.ResizeColumn(0, 140)
	doc.Grid.ResizeColumn(2, 190)

	// Hide col 0 -> col 2 moves to display col 1 and keeps width 190.
	doc.SetColumnVisible(0, false)
	tt.Frame()
	wScore, ok := doc.Grid.ColumnWidth(1)
	if !ok || wScore != 190 {
		t.Fatalf("expected score width 190 at dispCol 1, got %v (ok=%v)", wScore, ok)
	}

	// Hide col 2 itself, then re-show col 0 and col 2 -> both restore custom widths.
	doc.SetColumnVisible(2, false)
	tt.Frame()
	doc.SetColumnVisible(0, true)
	doc.SetColumnVisible(2, true)
	tt.Frame()

	wID, _ := doc.Grid.ColumnWidth(0)
	wScore, _ = doc.Grid.ColumnWidth(2)
	if wID != 140 || wScore != 190 {
		t.Fatalf("expected widths (140, 190) preserved across hide/show, got (%v, %v)", wID, wScore)
	}

	// Same-length swap: hide col 0 (cols [1,2]) -> show col 0 & hide col 1 (cols [0,2]).
	doc.SetColumnVisible(0, false)
	tt.Frame()
	doc.SetColumnVisible(0, true)
	doc.SetColumnVisible(1, false)
	tt.Frame()
	w0, _ := doc.Grid.ColumnWidth(0)
	w1, _ := doc.Grid.ColumnWidth(1)
	if w0 != 140 || w1 != 190 {
		t.Fatalf("expected same-length swap widths (140, 190), got (%v, %v)", w0, w1)
	}

	// Reset Column Widths via header context menu restores defaults.
	if err := tt.RightClick("score"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Reset Column Widths"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	wAfterReset, _ := doc.Grid.ColumnWidth(1)
	if wAfterReset != doc.Columns[2].DefaultWidth {
		t.Fatalf("expected score width reset to %v, got %v", doc.Columns[2].DefaultWidth, wAfterReset)
	}
}

func TestColumnsHeaderMenuHideColumn(t *testing.T) {
	doc := newTestResultDoc()
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 320)
	tt.Frame()

	// Right-click first column header ("id") and hide it.
	if err := tt.RightClick("id"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Hide Column"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if doc.IsColumnVisible(0) || doc.VisibleColumnCount() != 2 {
		t.Fatalf("expected col 0 hidden, vis0=%v count=%d", doc.IsColumnVisible(0), doc.VisibleColumnCount())
	}
	if !tt.HasText("Columns (2/3)") {
		t.Fatalf("expected button label 'Columns (2/3)', texts=%v", tt.Texts())
	}

	// With col 0 hidden, right-click "score" (display col 1 -> origCol 2) and hide it too.
	if err := tt.RightClick("score"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Hide Column"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if doc.IsColumnVisible(2) || !doc.IsColumnVisible(1) || doc.VisibleColumnCount() != 1 {
		t.Fatalf("expected only col 1 visible, vis1=%v vis2=%v count=%d", doc.IsColumnVisible(1), doc.IsColumnVisible(2), doc.VisibleColumnCount())
	}
	if !tt.HasText("Columns (1/3)") || tt.HasText("10.5") || !tt.HasText("alpha") {
		t.Fatalf("expected score hidden and name visible, texts=%v", tt.Texts())
	}
}

func TestColumnsDropdownHeaderPinnedOnScroll(t *testing.T) {
	for _, tc := range []struct {
		name string
		winH int
	}{
		{name: "standard height", winH: 480},
		{name: "short height clamps panel", winH: 240},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := make([]db.Field, 25)
			row := make([]any, 25)
			for i := range fields {
				name := fmt.Sprintf("col_%02d", i)
				if i == 1 {
					name = "minimum_deposit_amount"
				}
				fields[i] = db.Field{Name: name, Type: "INTEGER"}
				row[i] = i
			}
			doc := &Document{State: &State{}, ID: "tab-scroll"}
			doc.SetResult(&db.QueryResult{Fields: fields, Data: [][]any{row}})
			module := &Module{Host: &host.Host{}}
			tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, tc.winH)
			tt.Frame()

			if err := tt.Click("Columns"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()

			showBefore := mustFindRect(t, tt, "Show All")
			hideBefore := mustFindRect(t, tt, "Hide All")
			searchBefore := mustFindRect(t, tt, "Search columns")
			countBefore := mustFindRect(t, tt, "25/25")
			firstItem, ok := tt.AccessByRole(ui.RoleCheckBox, "col_00")
			if !ok {
				t.Fatal("missing col_00 checkbox item")
			}
			firstYBefore := firstItem.Bounds.Y
			col03Before, ok := tt.AccessByRole(ui.RoleCheckBox, "col_03")
			if !ok {
				t.Fatal("missing col_03 checkbox item")
			}

			// Verify wider column name stretches cleanly without collapsing.
			wideItem, ok := tt.AccessByRole(ui.RoleCheckBox, "minimum_deposit_amount")
			if !ok || wideItem.Bounds.W < 180 {
				t.Fatalf("expected minimum_deposit_amount row width >= 180, ok=%v item=%+v", ok, wideItem)
			}

			// Scroll down over the column list via wheel.
			cx := firstItem.Bounds.X + firstItem.Bounds.W/2
			cy := firstItem.Bounds.Y + firstItem.Bounds.H/2
			tt.Move(cx, cy)
			tt.Wheel(cx, cy, 0, 120)
			tt.Advance(200 * time.Millisecond)
			tt.Frame()

			showAfterWheel := mustFindRect(t, tt, "Show All")
			hideAfterWheel := mustFindRect(t, tt, "Hide All")
			searchAfterWheel := mustFindRect(t, tt, "Search columns")
			countAfterWheel := mustFindRect(t, tt, "25/25")
			if showAfterWheel.Y != showBefore.Y || hideAfterWheel.Y != hideBefore.Y ||
				searchAfterWheel.Y != searchBefore.Y || countAfterWheel.Y != countBefore.Y {
				t.Fatalf("pinned header moved on wheel scroll: Show All %v->%v, Hide All %v->%v, Search %v->%v, Count %v->%v",
					showBefore.Y, showAfterWheel.Y, hideBefore.Y, hideAfterWheel.Y,
					searchBefore.Y, searchAfterWheel.Y, countBefore.Y, countAfterWheel.Y)
			}
			if firstAfterWheel, ok := tt.AccessByRole(ui.RoleCheckBox, "col_00"); ok && firstAfterWheel.Bounds.Y >= firstYBefore {
				t.Fatalf("expected col_00 to scroll up, before=%v after=%v", firstYBefore, firstAfterWheel.Bounds.Y)
			}
			col03After, ok := tt.AccessByRole(ui.RoleCheckBox, "col_03")
			if !ok || col03After.Bounds.Y >= col03Before.Bounds.Y {
				t.Fatalf("expected col_03 to scroll upward, ok=%v before=%v after=%+v", ok, col03Before.Bounds.Y, col03After)
			}

			// Header remains clickable after scrolling.
			if err := tt.Click("Hide All"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if doc.VisibleColumnCount() != 0 || !tt.HasText("0/25") {
				t.Fatalf("expected Hide All to work after scroll, visible=%d", doc.VisibleColumnCount())
			}
			if err := tt.Click("Show All"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if doc.VisibleColumnCount() != 25 || !tt.HasText("25/25") {
				t.Fatalf("expected Show All to restore 25 columns, visible=%d", doc.VisibleColumnCount())
			}
		})
	}
}

func TestColumnsFuzzyMatchPositionsAndHighlightSpans(t *testing.T) {
	pos, ok := fuzzyMatchColumnPositions("open_time", "opt")
	if !ok || !reflect.DeepEqual(pos, []int{0, 1, 5}) {
		t.Fatalf("fuzzyMatchColumnPositions(open_time, opt) = (%v, %v), want ([0 1 5], true)", pos, ok)
	}

	pos, ok = fuzzyMatchColumnPositions("minimum_deposit_amount", "dep")
	if !ok || !reflect.DeepEqual(pos, []int{8, 9, 10}) {
		t.Fatalf("fuzzyMatchColumnPositions(minimum_deposit_amount, dep) = (%v, %v), want ([8 9 10], true)", pos, ok)
	}

	// Verify Unicode byte offset correctness and consecutive tightening.
	pos, ok = fuzzyMatchColumnPositions("价格_total", "价tot")
	if !ok || !reflect.DeepEqual(pos, []int{0, 7, 8, 9}) {
		t.Fatalf("fuzzyMatchColumnPositions(价格_total, 价tot) = (%v, %v), want ([0 7 8 9], true)", pos, ok)
	}

	normal := ui.Hex("#cdd6f4")
	accent := ui.Hex("#89b4fa")
	spans := columnMatchSpans("open_time", []int{0, 1, 5}, normal, accent)
	want := []ui.Span{
		{Text: "op", Color: accent, Weight: 650},
		{Text: "en_", Color: normal},
		{Text: "t", Color: accent, Weight: 650},
		{Text: "ime", Color: normal},
	}
	if !reflect.DeepEqual(spans, want) {
		t.Fatalf("columnMatchSpans = %+v, want %+v", spans, want)
	}
}

func TestColumnsPopoverFuzzyFilter(t *testing.T) {
	doc := &Document{State: &State{}, ID: "tab-fuzzy"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{
			{Name: "open_time", Type: "BIGINT"},
			{Name: "close_time", Type: "BIGINT"},
			{Name: "created_at", Type: "BIGINT"},
			{Name: "_peerdb_synced_at", Type: "BIGINT"},
		},
		Data: [][]any{{1, 2, 3, 4}},
	})
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 420)
	tt.Frame()

	if err := tt.Click("Columns"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if !tt.Focused("Search columns") {
		t.Fatal("expected Search columns input auto-focused on open")
	}

	// Fuzzy match "opt" -> open_time only.
	tt.Type("opt")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "open_time"); !ok {
		t.Fatal("expected open_time to match 'opt'")
	}
	for _, hidden := range []string{"close_time", "created_at", "_peerdb_synced_at"} {
		if _, ok := tt.AccessByRole(ui.RoleCheckBox, hidden); ok {
			t.Fatalf("did not expect %q to match 'opt'", hidden)
		}
	}

	// Toggle filtered column and check visible/total count updates.
	otItem, _ := tt.AccessByRole(ui.RoleCheckBox, "open_time")
	tt.ClickAt(otItem.Bounds.X+otItem.Bounds.W/2, otItem.Bounds.Y+otItem.Bounds.H/2)
	tt.Frame()
	if !tt.HasText("3/4") || doc.IsColumnVisible(0) {
		t.Fatalf("expected count 3/4 and open_time hidden, vis0=%v texts=%v", doc.IsColumnVisible(0), tt.Texts())
	}

	// Clear search and test "psa" -> _peerdb_synced_at.
	if err := tt.Click("Clear column search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "created_at"); !ok {
		t.Fatal("expected all columns restored after clearing search")
	}
	tt.Type("psa")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "_peerdb_synced_at"); !ok {
		t.Fatal("expected _peerdb_synced_at to match 'psa'")
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "created_at"); ok {
		t.Fatal("did not expect created_at to match 'psa'")
	}

	// Non-matching query shows empty state.
	if err := tt.Click("Clear column search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("zzz")
	tt.Frame()
	if !tt.HasText("No matching columns") {
		t.Fatalf("expected 'No matching columns' state, texts=%v", tt.Texts())
	}

	t.Run("matches display name only without hidden render suffix", func(t *testing.T) {
		suffixDoc := &Document{State: &State{}, ID: "tab-suffix-filter"}
		suffixDoc.SetResult(&db.QueryResult{
			Fields: []db.Field{
				{Name: "Color:color", Type: "VARCHAR"},
				{Name: "Red:color(red)", Type: "VARCHAR"},
				{Name: "Green:color(green)", Type: "VARCHAR"},
				{Name: "Blue:color(blue)", Type: "VARCHAR"},
			},
			Data: [][]any{{"#fff", "1", "2", "3"}},
		})
		mod := &Module{Host: &host.Host{}}
		st := ui.NewTester(func(c *ui.Context) { mod.View(c, suffixDoc) }, 900, 420)
		st.Frame()

		if err := st.Click("Columns"); err != nil {
			t.Fatal(err)
		}
		st.Frame()
		if !st.HasText("VARCHAR") {
			t.Fatalf("expected inline column type VARCHAR displayed, texts=%v", st.Texts())
		}

		st.Type("co")
		st.Frame()
		if _, ok := st.AccessByRole(ui.RoleCheckBox, "Color"); !ok {
			t.Fatal("expected Color to match 'co'")
		}
		for _, excluded := range []string{"Red", "Green", "Blue"} {
			if _, ok := st.AccessByRole(ui.RoleCheckBox, excluded); ok {
				t.Fatalf("did not expect %q to match 'co' via hidden :color suffix", excluded)
			}
		}
	})
}

func TestColumnsPopoverDragReorderAndEffects(t *testing.T) {
	doc := &Document{State: &State{}, ID: "tab-reorder", Title: "orders"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{
			{Name: "open_time", Type: "INTEGER"},
			{Name: "close_time", Type: "INTEGER"},
			{Name: "created_at", Type: "INTEGER"},
			{Name: "_peerdb_synced_at", Type: "INTEGER"},
		},
		Data: [][]any{
			{10, 20, 300, 40},
			{11, 21, 100, 41},
		},
	})
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 460)
	tt.Frame()

	// Resize created_at (origCol 2) to 195 so we can verify width moves with the column.
	doc.Grid.ResizeColumn(2, 195)
	doc.Sort = datagrid.SortState{Col: 2, Dir: datagrid.SortDesc}
	tt.Frame()

	if err := tt.Click("Columns"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if doc.colPickerList.Reorder == nil {
		t.Fatal("expected Reorder enabled when unfiltered")
	}
	if _, ok := tt.Find("Reset Order"); ok {
		t.Fatal("did not expect Reset Order button before reordering")
	}

	// Drag created_at (row 2) above open_time (row 0).
	openItem, ok := tt.AccessByRole(ui.RoleCheckBox, "open_time")
	if !ok {
		t.Fatal("missing open_time")
	}
	createdItem, ok := tt.AccessByRole(ui.RoleCheckBox, "created_at")
	if !ok {
		t.Fatal("missing created_at")
	}
	dragX := createdItem.Bounds.X - 10
	dragY := createdItem.Bounds.Y + createdItem.Bounds.H/2
	tt.Press(dragX, dragY)
	tt.Move(dragX, dragY-8)
	tt.Move(dragX, openItem.Bounds.Y+2)
	tt.Release(dragX, openItem.Bounds.Y+2)
	tt.Frame()

	wantOrder := []int{2, 0, 1, 3}
	if !reflect.DeepEqual(doc.colOrder, wantOrder) {
		t.Fatalf("colOrder = %v, want %v", doc.colOrder, wantOrder)
	}
	if _, ok := tt.Find("Reset Order"); !ok {
		t.Fatal("expected Reset Order button in popover header after reordering")
	}
	if doc.displayColOf(2) != 0 || doc.sourceCol(0) != 2 {
		t.Fatalf("expected created_at mapped to dispCol 0, disp=%d src=%d", doc.displayColOf(2), doc.sourceCol(0))
	}
	if w, ok := doc.Grid.ColumnWidth(0); !ok || w != 195 {
		t.Fatalf("expected reordered dispCol 0 width 195, got %v (ok=%v)", w, ok)
	}

	// Clicking Reset Order in popover restores default order and hides the button, then drag again for export/JSON checks.
	if err := tt.Click("Reset Order"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if doc.HasCustomColumnOrder() {
		t.Fatalf("expected Reset Order button to clear custom order, got %v", doc.colOrder)
	}
	if _, ok := tt.Find("Reset Order"); ok {
		t.Fatal("expected Reset Order button hidden after resetting order")
	}
	doc.MoveColumn(2, 0)
	tt.Frame()

	// Filtering disables drag reorder.
	if err := tt.Click("Search columns"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("open")
	tt.Frame()
	if doc.colPickerList.Reorder != nil {
		t.Fatal("expected Reorder disabled while search filter active")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Copy All as CSV reflects new column order (and desc sort on created_at: row 300 first).
	if err := tt.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Copy All as CSV"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	wantCSV := "created_at,open_time,close_time,_peerdb_synced_at\n300,10,20,40\n100,11,21,41\n"
	if got := tt.Clipboard(); got != wantCSV {
		t.Fatalf("Copy All as CSV after reorder = %q, want %q", got, wantCSV)
	}

	// JSON view reflects new column order.
	if err := tt.Click("JSON"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Expand 1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	createdText, ok1 := tt.Find("created_at: 300")
	openText, ok2 := tt.Find("open_time: 10")
	if !ok1 || !ok2 || createdText.Y >= openText.Y {
		t.Fatalf("expected created_at above open_time in JSON view, created=%+v (%v) open=%+v (%v)", createdText, ok1, openText, ok2)
	}

	// Switch back to GRID and reset column order from header context menu.
	if err := tt.Click("GRID"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.RightClick("created_at"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Reset Column Order"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if doc.HasCustomColumnOrder() || doc.displayColOf(2) != 2 {
		t.Fatalf("expected Reset Column Order to restore default order, order=%v", doc.colOrder)
	}

	// SetResult resets custom column order.
	doc.MoveColumn(3, 0)
	if !doc.HasCustomColumnOrder() {
		t.Fatal("expected custom order before SetResult")
	}
	doc.SetResult(doc.QueryResult)
	if doc.HasCustomColumnOrder() {
		t.Fatal("expected SetResult to reset column order")
	}
}

func TestColumnsExportAndCopyRespectVisibility(t *testing.T) {
	doc := &Document{State: &State{}, ID: "tab-export-vis", Title: "results"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{
			{Name: "hidden_id", Type: "INTEGER"},
			{Name: "label", Type: "VARCHAR"},
			{Name: "amount", Type: "DOUBLE"},
		},
		Data: [][]any{
			{1, "first", 10.5},
			{2, "second", 20.5},
		},
	})
	doc.Sort = datagrid.SortState{Col: 2, Dir: datagrid.SortDesc}
	doc.SetColumnVisible(0, false)

	exportDir := t.TempDir()
	updates := make(chan func(), 8)
	module := &Module{
		Host: &host.Host{
			DispatchOverride: func(fn func()) { updates <- fn },
			SaveDialogOverride: func(opts mygo.SaveDialogOptions) (string, error) {
				return filepath.Join(exportDir, filepath.Base(opts.DefaultPath)), nil
			},
		},
	}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 360)
	tt.Frame()

	// 1. Copy All actions omit hidden_id and preserve sort order (row 20.5 first).
	for _, tc := range []struct {
		item  string
		check func(t *testing.T, clip string)
	}{
		{
			item: "Copy All as CSV",
			check: func(t *testing.T, clip string) {
				want := "label,amount\nsecond,20.5\nfirst,10.5\n"
				if clip != want {
					t.Fatalf("Copy All as CSV = %q, want %q", clip, want)
				}
			},
		},
		{
			item: "Copy All as JSON",
			check: func(t *testing.T, clip string) {
				var rows []map[string]any
				if err := json.Unmarshal([]byte(clip), &rows); err != nil {
					t.Fatalf("invalid JSON: %v; %q", err, clip)
				}
				if len(rows) != 2 || rows[0]["label"] != "second" || rows[1]["label"] != "first" {
					t.Fatalf("unexpected JSON rows: %+v", rows)
				}
				if _, ok := rows[0]["hidden_id"]; ok {
					t.Fatalf("expected hidden_id omitted from Copy All as JSON: %+v", rows[0])
				}
			},
		},
		{
			item: "Copy All as Markdown",
			check: func(t *testing.T, clip string) {
				want := "| label | amount |\n| --- | --- |\n| second | 20.5 |\n| first | 10.5 |\n"
				if clip != want {
					t.Fatalf("Copy All as Markdown = %q, want %q", clip, want)
				}
			},
		},
		{
			item: "Copy All as SQL INSERT",
			check: func(t *testing.T, clip string) {
				want := "INSERT INTO \"results\" (\"label\", \"amount\") VALUES ('second', 20.5);\nINSERT INTO \"results\" (\"label\", \"amount\") VALUES ('first', 10.5);\n"
				if clip != want {
					t.Fatalf("Copy All as SQL INSERT = %q, want %q", clip, want)
				}
			},
		},
	} {
		t.Run(tc.item, func(t *testing.T) {
			if err := tt.Click("Export & Copy"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if err := tt.Click(tc.item); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tc.check(t, tt.Clipboard())
		})
	}

	// 2. Cell context menu Copy Row actions omit hidden_id.
	for _, tc := range []struct {
		item  string
		check func(t *testing.T, clip string)
	}{
		{
			item: "Copy Row as JSON",
			check: func(t *testing.T, clip string) {
				var row map[string]any
				if err := json.Unmarshal([]byte(clip), &row); err != nil {
					t.Fatalf("invalid row JSON: %v; %q", err, clip)
				}
				if row["label"] != "second" || row["amount"] != 20.5 {
					t.Fatalf("unexpected row JSON: %+v", row)
				}
				if _, ok := row["hidden_id"]; ok {
					t.Fatalf("expected hidden_id omitted from Copy Row as JSON: %+v", row)
				}
			},
		},
		{
			item: "Copy Row as CSV",
			check: func(t *testing.T, clip string) {
				want := "label,amount\nsecond,20.5\n"
				if clip != want {
					t.Fatalf("Copy Row as CSV = %q, want %q", clip, want)
				}
			},
		},
		{
			item: "Copy Row as SQL INSERT",
			check: func(t *testing.T, clip string) {
				want := "INSERT INTO \"results\" (\"label\", \"amount\") VALUES ('second', 20.5);\n"
				if clip != want {
					t.Fatalf("Copy Row as SQL INSERT = %q, want %q", clip, want)
				}
			},
		},
	} {
		t.Run(tc.item, func(t *testing.T) {
			if err := tt.RightClick("second"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if err := tt.Click(tc.item); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tc.check(t, tt.Clipboard())
		})
	}

	// 3. File exports omit hidden_id and preserve sorted visible rows.
	for _, tc := range []struct {
		item     string
		filename string
		check    func(t *testing.T, content string)
	}{
		{
			item:     "Export CSV…",
			filename: "results.csv",
			check: func(t *testing.T, content string) {
				want := "label,amount\nsecond,20.5\nfirst,10.5\n"
				if content != want {
					t.Fatalf("Export CSV = %q, want %q", content, want)
				}
			},
		},
		{
			item:     "Export JSON…",
			filename: "results.json",
			check: func(t *testing.T, content string) {
				var rows []map[string]any
				if err := json.Unmarshal([]byte(content), &rows); err != nil {
					t.Fatalf("invalid exported JSON: %v; %q", err, content)
				}
				if len(rows) != 2 || rows[0]["label"] != "second" || rows[1]["label"] != "first" {
					t.Fatalf("unexpected exported JSON rows: %+v", rows)
				}
				if _, ok := rows[0]["hidden_id"]; ok {
					t.Fatalf("expected hidden_id omitted from Export JSON: %+v", rows[0])
				}
			},
		},
		{
			item:     "Export NDJSON…",
			filename: "results.jsonl",
			check: func(t *testing.T, content string) {
				lines := strings.Split(strings.TrimSpace(content), "\n")
				if len(lines) != 2 {
					t.Fatalf("expected 2 NDJSON lines, got %q", content)
				}
				for _, line := range lines {
					if strings.Contains(line, "hidden_id") {
						t.Fatalf("expected hidden_id omitted from Export NDJSON: %s", line)
					}
				}
				if !strings.Contains(lines[0], `"second"`) || !strings.Contains(lines[1], `"first"`) {
					t.Fatalf("unexpected NDJSON order: %v", lines)
				}
			},
		},
		{
			item:     "Export SQL INSERT…",
			filename: "results.sql",
			check: func(t *testing.T, content string) {
				want := "INSERT INTO \"results\" (\"label\", \"amount\") VALUES ('second', 20.5);\nINSERT INTO \"results\" (\"label\", \"amount\") VALUES ('first', 10.5);\n"
				if content != want {
					t.Fatalf("Export SQL INSERT = %q, want %q", content, want)
				}
			},
		},
	} {
		t.Run(tc.item, func(t *testing.T) {
			if err := tt.Click("Export & Copy"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if err := tt.Click(tc.item); err != nil {
				t.Fatal(err)
			}
			deadline := time.NewTimer(3 * time.Second)
			defer deadline.Stop()
			// Starting and progress also dispatch updates. Read the file only
			// after this export's completion callback has closed its writer.
			for {
				record := slices.IndexFunc(module.ExportHistory.Items, func(item ExportRecord) bool {
					return item.FileName == tc.filename && item.Status == ExportStatusDone
				})
				if record >= 0 {
					break
				}
				select {
				case update := <-updates:
					update()
				case <-deadline.C:
					t.Fatalf("timed out waiting for %s", tc.item)
				}
			}
			data, err := os.ReadFile(filepath.Join(exportDir, tc.filename))
			if err != nil {
				t.Fatal(err)
			}
			tc.check(t, string(data))
		})
	}

	// 4. All columns hidden disables Copy All / Export items.
	doc.HideAllColumns()
	tt.Frame()
	if err := tt.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, label := range []string{"Copy All as CSV", "Export CSV…"} {
		item, ok := tt.AccessByRole(ui.RoleMenuItem, label)
		if !ok || !item.Disabled {
			t.Fatalf("expected %q disabled when 0 columns visible, ok=%v item=%+v", label, ok, item)
		}
	}
}

func mustFindRect(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("element %q not found", label)
	}
	return r
}
