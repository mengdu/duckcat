package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"encoding/csv"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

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
		item, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, name)
		if !ok || !item.Checked {
			t.Fatalf("expected %q menu checkbox checked initially, ok=%v item=%+v", name, ok, item)
		}
	}

	// Click "name" in dropdown: should uncheck and keep dropdown open.
	nameItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "name")
	if !ok {
		t.Fatal("missing name checkbox item")
	}
	tt.ClickAt(nameItem.Bounds.X+nameItem.Bounds.W/2, nameItem.Bounds.Y+nameItem.Bounds.H/2)
	tt.Frame()

	if !doc.colPickerOpen {
		t.Fatal("expected dropdown to stay open after toggling a column")
	}
	nameItem, ok = tt.AccessByRole(ui.RoleMenuItemCheckBox, "name")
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

	if _, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Name"); !ok {
		t.Fatal("expected stripped column name 'Name' in dropdown")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Name:font(monospace)"); ok {
		t.Fatal("did not expect raw suffix in dropdown label")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Column 4"); !ok {
		t.Fatal("expected empty field name to fall back to 'Column 4'")
	}

	var dupItems []ui.AccessInfo
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleMenuItemCheckBox && info.Name == "dup" {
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

	showAll, ok := tt.AccessByRole(ui.RoleMenuItem, "Show All")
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
			firstItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "col_00")
			if !ok {
				t.Fatal("missing col_00 checkbox item")
			}
			firstYBefore := firstItem.Bounds.Y

			// Verify wider column name stretches cleanly without collapsing.
			wideItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "minimum_deposit_amount")
			if !ok || wideItem.Bounds.W < 180 {
				t.Fatalf("expected minimum_deposit_amount row width >= 180, ok=%v item=%+v", ok, wideItem)
			}

			// Scroll down over the column list via wheel.
			cx := firstItem.Bounds.X + firstItem.Bounds.W/2
			cy := firstItem.Bounds.Y + firstItem.Bounds.H/2
			tt.Move(cx, cy)
			tt.Wheel(cx, cy, 0, 260)
			tt.Advance(200 * time.Millisecond)
			tt.Frame()

			showAfterWheel := mustFindRect(t, tt, "Show All")
			hideAfterWheel := mustFindRect(t, tt, "Hide All")
			if showAfterWheel.Y != showBefore.Y || hideAfterWheel.Y != hideBefore.Y {
				t.Fatalf("header moved on wheel scroll: Show All %v->%v, Hide All %v->%v",
					showBefore.Y, showAfterWheel.Y, hideBefore.Y, hideAfterWheel.Y)
			}
			firstAfterWheel, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "col_00")
			if !ok {
				t.Fatal("missing col_00 after wheel")
			}
			if firstAfterWheel.Bounds.Y >= firstYBefore {
				t.Fatalf("expected col_00 to scroll up, before=%v after=%v", firstYBefore, firstAfterWheel.Bounds.Y)
			}

			// Header remains clickable after scrolling.
			if err := tt.Click("Hide All"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if doc.VisibleColumnCount() != 0 {
				t.Fatalf("expected Hide All to work after scroll, visible=%d", doc.VisibleColumnCount())
			}
			if err := tt.Click("Show All"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if doc.VisibleColumnCount() != 25 {
				t.Fatalf("expected Show All to restore 25 columns, visible=%d", doc.VisibleColumnCount())
			}

			// Keyboard End scrolls list to the bottom item without moving header.
			tt.Key(0, ui.KeyEnd)
			tt.Frame()
			showAfterEnd := mustFindRect(t, tt, "Show All")
			hideAfterEnd := mustFindRect(t, tt, "Hide All")
			if showAfterEnd.Y != showBefore.Y || hideAfterEnd.Y != hideBefore.Y {
				t.Fatalf("header moved on KeyEnd: Show All %v->%v, Hide All %v->%v",
					showBefore.Y, showAfterEnd.Y, hideBefore.Y, hideAfterEnd.Y)
			}
			lastItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "col_24")
			if !ok {
				t.Fatal("missing col_24 after KeyEnd")
			}
			if lastItem.Bounds.Y >= float32(tc.winH) {
				t.Fatalf("expected col_24 scrolled into window (%d), got bounds=%+v", tc.winH, lastItem.Bounds)
			}
		})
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
