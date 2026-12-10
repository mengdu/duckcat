package datagrid

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestStateVirtualizationAndSelection(t *testing.T) {
	cols := make([]ColumnDef, 50)
	for i := range cols {
		cols[i] = ColumnDef{Name: fmt.Sprintf("c%d", i), DefaultWidth: 100}
	}

	var s State
	s.Reset(50000, cols)
	s.viewW = 600
	s.viewH = 300
	s.SyncGeometry(Config{RowCount: 50000, Columns: cols})

	// Prefix-sum virtualization should bound visible range strictly to viewport + overscan.
	fr, lr := s.VisibleRows(2)
	if fr != 0 || lr > 20 {
		t.Fatalf("unexpected visible rows: [%d, %d]", fr, lr)
	}
	fc, lc := s.VisibleCols(1)
	if fc != 0 || lc > 10 {
		t.Fatalf("unexpected visible cols: [%d, %d]", fc, lc)
	}

	// Single cell select & shift-extend.
	s.SelectCell(3, 2, false)
	if !s.HasSelection || s.Selection != (SelectionRange{TX: 2, TY: 3, BX: 2, BY: 3}) {
		t.Fatalf("unexpected single cell selection: %+v", s.Selection)
	}
	s.SelectCell(7, 5, true)
	if s.Selection != (SelectionRange{TX: 2, TY: 3, BX: 5, BY: 7}) {
		t.Fatalf("unexpected extended selection: %+v", s.Selection)
	}

	// Arrow movement + EnsureVisible.
	s.MoveSelection(1, 0, false)
	if s.Anchor != (CellCoord{Col: 3, Row: 3}) || s.Selection != (SelectionRange{TX: 3, TY: 3, BX: 3, BY: 3}) {
		t.Fatalf("unexpected MoveSelection result: anchor=%+v sel=%+v", s.Anchor, s.Selection)
	}

	// Column & Row full selection helpers.
	s.SelectColumn(4, 2)
	if !s.IsColFullSelected(3) || s.IsColFullSelected(1) {
		t.Fatalf("unexpected IsColFullSelected state: %+v", s.Selection)
	}
	s.SelectRow(5, 3)
	if !s.IsRowFullSelected(4) || s.IsRowFullSelected(2) {
		t.Fatalf("unexpected IsRowFullSelected state: %+v", s.Selection)
	}

	// Resize column & row.
	s.ResizeColumn(1, 180)
	if s.colWidths[1] != 180 {
		t.Fatalf("expected resized col 1 width 180, got %v", s.colWidths[1])
	}
	s.ResizeRow(2, 42)
	if s.rowSize(2) < 42 {
		t.Fatalf("expected resized row 2 height >= 42, got %v", s.rowSize(2))
	}

	// SelectAll.
	s.SelectAll()
	if s.Selection != (SelectionRange{TX: 0, TY: 0, BX: 49, BY: 49999}) {
		t.Fatalf("unexpected SelectAll: %+v", s.Selection)
	}
}

func TestDataGridTesterInteractions(t *testing.T) {
	cols := []ColumnDef{
		{Name: "id", Type: "INTEGER", DefaultWidth: 100, Align: ui.End},
		{Name: "name", Type: "VARCHAR", DefaultWidth: 140},
	}
	rows := [][]string{
		{"1", "alpha"},
		{"2", "beta"},
		{"3", "gamma"},
	}

	var s State
	s.Reset(len(rows), cols)

	sortCalls := 0
	copyCalls := 0
	dblRow, dblCol := -1, -1
	sortState := SortState{}

	view := func(c *ui.Context) {
		View(c, &s, Config{
			RowCount:     len(rows),
			Columns:      cols,
			BorderWidth:  0.5,
			ColumnResize: true,
			RowResize:    true,
			Sort:         sortState,
			RenderCell: func(c *ui.Context, row, col int) {
				ui.Text(c, rows[row][col]).FontSize(12).SingleLine()
			},
			OnSort: func(col int) {
				sortCalls++
				if sortState.Col != col || sortState.Dir == SortNone {
					sortState = SortState{Col: col, Dir: SortDesc}
				} else if sortState.Dir == SortDesc {
					sortState = SortState{Col: col, Dir: SortAsc}
				} else {
					sortState = SortState{}
				}
			},
			OnCopy: func() {
				copyCalls++
			},
			OnCellDoubleClick: func(row, col int) {
				dblRow, dblCol = row, col
			},
		})
	}

	tester := ui.NewTester(view, 500, 300)
	tester.Frame()

	// Click cell "beta" -> selects (row 1, col 1).
	if err := tester.Click("beta"); err != nil {
		t.Fatalf("Click beta: %v", err)
	}
	tester.Frame()
	if !s.HasSelection || s.Selection != (SelectionRange{TX: 1, TY: 1, BX: 1, BY: 1}) {
		t.Fatalf("expected (1,1) selected, got %+v", s.Selection)
	}

	// Cmd+C triggers OnCopy.
	tester.Key(ui.Cmd, ui.KeyC)
	tester.Frame()
	if copyCalls != 1 {
		t.Fatalf("expected 1 copy call, got %d", copyCalls)
	}

	// Cmd+A selects all cells.
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Frame()
	if s.Selection != (SelectionRange{TX: 0, TY: 0, BX: 1, BY: 2}) {
		t.Fatalf("expected SelectAll range, got %+v", s.Selection)
	}

	// Enter opens cell double-click callback on anchor cell.
	s.SelectCell(2, 0, false)
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if dblRow != 2 || dblCol != 0 {
		t.Fatalf("expected OnCellDoubleClick(2, 0), got (%d, %d)", dblRow, dblCol)
	}

	// Click Sort button on "id" column without selecting the column.
	if err := tester.Click("Sort id"); err != nil {
		t.Fatalf("Click Sort id: %v", err)
	}
	tester.Frame()
	if sortCalls != 1 || sortState != (SortState{Col: 0, Dir: SortDesc}) {
		t.Fatalf("expected SortDesc on col 0, got calls=%d state=%+v", sortCalls, sortState)
	}

	// Click corner "Select all".
	if err := tester.Click("Select all"); err != nil {
		t.Fatalf("Click Select all: %v", err)
	}
	tester.Frame()
	if s.Selection != (SelectionRange{TX: 0, TY: 0, BX: 1, BY: 2}) {
		t.Fatalf("expected corner SelectAll, got %+v", s.Selection)
	}

	// Render in Light and Dark modes cleanly.
	tester.SetDark(true)
	tester.Frame()
	tester.SetDark(false)
	tester.Frame()
}

func TestScrollPreservesHeaderDimensionsAndCastsBodyShadow(t *testing.T) {
	cols := make([]ColumnDef, 10)
	for i := range cols {
		cols[i] = ColumnDef{Name: fmt.Sprintf("c%d", i), DefaultWidth: 120}
	}

	assertRGBEqual := func(t *testing.T, label string, got, want color.RGBA) {
		t.Helper()
		if got != want {
			t.Fatalf("%s: got RGBA %+v, want %+v", label, got, want)
		}
	}

	for _, dark := range []bool{true, false} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		t.Run(mode, func(t *testing.T) {
			var s State
			s.Reset(30, cols)

			view := func(c *ui.Context) {
				View(c, &s, Config{
					RowCount:         30,
					Columns:          cols,
					BorderWidth:      0.5,
					HeaderHeight:     25,
					DefaultRowHeight: 24,
					RenderCell:       func(c *ui.Context, row, col int) {},
				})
			}

			tester := ui.NewTesterWith(view, 500, 300, ui.TesterOptions{Dark: dark})
			tester.Frame()

			img0 := tester.Image()
			const rhw = 40
			const hh = 25

			// Unscrolled: no double border right inside colHead or rowHead.
			cornerBg := img0.RGBAAt(10, 10)
			assertRGBEqual(t, "unscrolled colHead x=rhw background", img0.RGBAAt(rhw, 10), cornerBg)
			row0Bg := img0.RGBAAt(10, 35)
			assertRGBEqual(t, "unscrolled rowHead y=hh background", img0.RGBAAt(10, hh), row0Bg)

			// Scroll both axes partway through cells so partial headers/rows sit at top and left.
			s.ScrollX = 95
			s.ScrollY = 50
			tester.Frame()
			img1 := tester.Image()

			// 1. Top sticky column header keeps full height (25 DIP) and crisp bottom border.
			assertRGBEqual(t, "scrolled colHead bottom-3 background matches corner", img1.RGBAAt(120, hh-3), img1.RGBAAt(10, hh-3))
			assertRGBEqual(t, "scrolled colHead bottom border matches corner", img1.RGBAAt(120, hh-1), img1.RGBAAt(10, hh-1))

			// 2. Left sticky row header keeps full width (40 DIP) and crisp right border.
			assertRGBEqual(t, "scrolled rowHead right-3 background matches left side", img1.RGBAAt(rhw-3, 60), img1.RGBAAt(4, 60))
			assertRGBEqual(t, "scrolled rowHead right border matches corner", img1.RGBAAt(rhw-1, 60), img1.RGBAAt(rhw-1, 10))

			// 3. Scroll shadows cast onto body cells (slightly darker at top/left edges than deeper in same cell).
			bodyTopShadow := img1.RGBAAt(120, hh+1)
			bodyTopInterior := img1.RGBAAt(120, hh+13)
			if bodyTopShadow.R >= bodyTopInterior.R {
				t.Fatalf("expected horizontal scroll shadow below colHead (edge=%+v interior=%+v)", bodyTopShadow, bodyTopInterior)
			}

			bodyLeftShadow := img1.RGBAAt(rhw+1, 60)
			bodyLeftInterior := img1.RGBAAt(rhw+15, 60)
			if bodyLeftShadow.R >= bodyLeftInterior.R {
				t.Fatalf("expected vertical scroll shadow right of rowHead (edge=%+v interior=%+v)", bodyLeftShadow, bodyLeftInterior)
			}
		})
	}
}

func TestScrollToMatchHeaderRowCell(t *testing.T) {
	cols := make([]ColumnDef, 30)
	for i := range cols {
		cols[i] = ColumnDef{Name: fmt.Sprintf("col_%d", i), DefaultWidth: 100}
	}

	var s State
	s.Reset(2000, cols)
	s.viewW = 600
	s.viewH = 300
	s.SyncGeometry(Config{RowCount: 2000, Columns: cols})

	// 1. MatchCell scrolls both axes to center (row 1500, col 22).
	s.ScrollToMatch(MatchTarget{Kind: MatchCell, Row: 1500, Col: 22})
	fr, lr := s.VisibleRows(0)
	fc, lc := s.VisibleCols(0)
	if 1500 < fr || 1500 > lr {
		t.Fatalf("row 1500 not visible after ScrollToMatch: [%d, %d]", fr, lr)
	}
	if 22 < fc || 22 > lc {
		t.Fatalf("col 22 not visible after ScrollToMatch: [%d, %d]", fc, lc)
	}

	// 2. MatchHeader scrolls ScrollX only, preserving ScrollY.
	savedY := s.ScrollY
	s.ScrollToMatch(MatchTarget{Kind: MatchHeader, Row: -1, Col: 2})
	fc, lc = s.VisibleCols(0)
	if 2 < fc || 2 > lc {
		t.Fatalf("col 2 not visible after header ScrollToMatch: [%d, %d]", fc, lc)
	}
	if s.ScrollY != savedY {
		t.Fatalf("header ScrollToMatch changed ScrollY from %.1f to %.1f", savedY, s.ScrollY)
	}

	// 3. MatchRowNumber scrolls ScrollY only, preserving ScrollX.
	savedX := s.ScrollX
	s.ScrollToMatch(MatchTarget{Kind: MatchRowNumber, Row: 100, Col: -1})
	fr, lr = s.VisibleRows(0)
	if 100 < fr || 100 > lr {
		t.Fatalf("row 100 not visible after row-number ScrollToMatch: [%d, %d]", fr, lr)
	}
	if s.ScrollX != savedX {
		t.Fatalf("row-number ScrollToMatch changed ScrollX from %.1f to %.1f", savedX, s.ScrollX)
	}
}

func TestFullRowColumnAndAllSelectionPreservesScroll(t *testing.T) {
	const rowCount = 200
	const colCount = 20

	cols := make([]ColumnDef, colCount)
	for i := range cols {
		cols[i] = ColumnDef{Name: fmt.Sprintf("c%d", i), DefaultWidth: 100}
	}

	var s State
	s.Reset(rowCount, cols)

	tester := ui.NewTester(func(c *ui.Context) {
		View(c, &s, Config{
			RowCount:         rowCount,
			Columns:          cols,
			BorderWidth:      0.5,
			HeaderHeight:     25,
			DefaultRowHeight: 24,
			RenderCell:       func(c *ui.Context, row, col int) {},
		})
	}, 500, 300)
	tester.Frame()

	// 1. Full-column selection (click + micro-jitter and drag within viewport).
	s.ScrollX = 240
	s.ScrollY = 600
	tester.Frame()

	startCol := s.HitCol(20 + s.ScrollX)
	endCol := s.HitCol(200 + s.ScrollX)
	tester.Press(s.rowHeaderW+20, 12)
	tester.Move(s.rowHeaderW+22, 12)
	tester.Move(s.rowHeaderW+200, 12)
	tester.Release(s.rowHeaderW+200, 12)
	tester.Frame()

	wantColSel := SelectionRange{TX: startCol, TY: 0, BX: endCol, BY: rowCount - 1}
	if !s.HasSelection || s.Selection != wantColSel {
		t.Fatalf("full-column drag selection = %+v (has=%v), want %+v", s.Selection, s.HasSelection, wantColSel)
	}
	if s.ScrollX != 240 || s.ScrollY != 600 {
		t.Fatalf("full-column drag inside viewport moved scroll to (%.1f, %.1f), want (240.0, 600.0)", s.ScrollX, s.ScrollY)
	}

	// 2. Full-column drag past viewport edges scrolls horizontally only, preserving ScrollY.
	tester.Press(s.rowHeaderW+100, 12)
	tester.Move(s.viewW+10, 12)
	if s.ScrollX <= 240 {
		t.Fatalf("expected dragging past right edge to increase ScrollX from 240, got %.1f", s.ScrollX)
	}
	if s.ScrollY != 600 {
		t.Fatalf("dragging column header past right edge changed ScrollY to %.1f, want 600.0", s.ScrollY)
	}
	afterRight := s.ScrollX
	tester.Move(s.rowHeaderW-10, 12)
	if s.ScrollX >= afterRight {
		t.Fatalf("expected dragging past left edge to decrease ScrollX from %.1f, got %.1f", afterRight, s.ScrollX)
	}
	if s.ScrollY != 600 {
		t.Fatalf("dragging column header past left edge changed ScrollY to %.1f, want 600.0", s.ScrollY)
	}
	tester.Release(s.rowHeaderW-10, 12)
	tester.Frame()

	// 3. Full-row selection (click + micro-jitter and drag within viewport).
	s.ScrollX = 350
	s.ScrollY = 500
	tester.Frame()

	startRow := s.HitRow(10 + s.ScrollY)
	endRow := s.HitRow(70 + s.ScrollY)
	tester.Press(20, s.headerH+10)
	tester.Move(20, s.headerH+12)
	tester.Move(20, s.headerH+70)
	tester.Release(20, s.headerH+70)
	tester.Frame()

	wantRowSel := SelectionRange{TX: 0, TY: startRow, BX: colCount - 1, BY: endRow}
	if !s.HasSelection || s.Selection != wantRowSel {
		t.Fatalf("full-row drag selection = %+v (has=%v), want %+v", s.Selection, s.HasSelection, wantRowSel)
	}
	if s.ScrollX != 350 || s.ScrollY != 500 {
		t.Fatalf("full-row drag inside viewport moved scroll to (%.1f, %.1f), want (350.0, 500.0)", s.ScrollX, s.ScrollY)
	}

	// 4. Full-row drag past viewport edges scrolls vertically only, preserving ScrollX.
	tester.Press(20, s.headerH+50)
	tester.Move(20, s.viewH+10)
	if s.ScrollY <= 500 {
		t.Fatalf("expected dragging past bottom edge to increase ScrollY from 500, got %.1f", s.ScrollY)
	}
	if s.ScrollX != 350 {
		t.Fatalf("dragging row header past bottom edge changed ScrollX to %.1f, want 350.0", s.ScrollX)
	}
	afterBottom := s.ScrollY
	tester.Move(20, s.headerH-10)
	if s.ScrollY >= afterBottom {
		t.Fatalf("expected dragging past top edge to decrease ScrollY from %.1f, got %.1f", afterBottom, s.ScrollY)
	}
	if s.ScrollX != 350 {
		t.Fatalf("dragging row header past top edge changed ScrollX to %.1f, want 350.0", s.ScrollX)
	}
	tester.Release(20, s.headerH-10)
	tester.Frame()

	// 5. Select all (corner click with micro-move, Cmd+A, and "selectAll" command) preserves scroll.
	wantAll := SelectionRange{TX: 0, TY: 0, BX: colCount - 1, BY: rowCount - 1}

	s.ScrollX = 350
	s.ScrollY = 500
	s.ClearSelection()
	tester.Frame()

	tester.Press(10, 10)
	tester.Move(12, 12)
	tester.Release(12, 12)
	tester.Frame()
	if !s.HasSelection || s.Selection != wantAll {
		t.Fatalf("corner SelectAll selection = %+v (has=%v), want %+v", s.Selection, s.HasSelection, wantAll)
	}
	if s.ScrollX != 350 || s.ScrollY != 500 {
		t.Fatalf("corner SelectAll moved scroll to (%.1f, %.1f), want (350.0, 500.0)", s.ScrollX, s.ScrollY)
	}

	s.ClearSelection()
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Frame()
	if !s.HasSelection || s.Selection != wantAll {
		t.Fatalf("Cmd+A selection = %+v (has=%v), want %+v", s.Selection, s.HasSelection, wantAll)
	}
	if s.ScrollX != 350 || s.ScrollY != 500 {
		t.Fatalf("Cmd+A SelectAll moved scroll to (%.1f, %.1f), want (350.0, 500.0)", s.ScrollX, s.ScrollY)
	}

	s.ClearSelection()
	tester.Frame()
	tester.Command("selectAll")
	tester.Frame()
	if !s.HasSelection || s.Selection != wantAll {
		t.Fatalf("selectAll command selection = %+v (has=%v), want %+v", s.Selection, s.HasSelection, wantAll)
	}
	if s.ScrollX != 350 || s.ScrollY != 500 {
		t.Fatalf("selectAll command moved scroll to (%.1f, %.1f), want (350.0, 500.0)", s.ScrollX, s.ScrollY)
	}
}
