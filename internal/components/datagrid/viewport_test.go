package datagrid

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRowHeaderWidthTracksViewport(t *testing.T) {
	cols := make([]ColumnDef, 50)
	for i := range cols {
		cols[i].DefaultWidth = 100
	}
	var s State
	s.Reset(20000, cols)
	s.viewW, s.viewH = 600, 270
	cfg := Config{RowCount: 20000, Columns: cols}
	s.SyncGeometry(cfg)
	offsets := &s.colOffsets[0]
	s.ScrollX = 123

	for _, tc := range []struct {
		firstRow int
		width    float32
	}{
		{0, 40},
		{984, 40},
		{985, 48}, // Overscan reaches row 1000 before it enters the viewport.
		{984, 48}, // A small reverse scroll must not immediately shrink the header.
		{976, 40},
		{9985, 56},
		{9984, 56},
		{9976, 48},
		{0, 40},
	} {
		s.ScrollY = s.rowOffset(tc.firstRow)
		s.SyncGeometry(cfg)
		if s.rowHeaderW != tc.width {
			t.Fatalf("first row %d: width %.0f, want %.0f", tc.firstRow, s.rowHeaderW, tc.width)
		}
		if s.ScrollX != 123 || &s.colOffsets[0] != offsets {
			t.Fatal("changing the row header moved horizontal scroll or rebuilt column offsets")
		}
	}
}

func TestRowHeaderHandlesViewportResizeAndCustomHeights(t *testing.T) {
	cols := []ColumnDef{{DefaultWidth: 100}}
	var s State
	s.Reset(2000, cols)
	s.viewW, s.viewH = 600, 270
	cfg := Config{RowCount: 2000, Columns: cols}
	s.SyncGeometry(cfg)
	s.ResizeRow(0, 75)
	s.ScrollY = s.rowOffset(980)

	for _, tc := range []struct {
		height float32
		width  float32
	}{{270, 40}, {466, 48}, {270, 48}, {74, 40}} {
		s.viewH = tc.height
		s.SyncGeometry(cfg)
		if s.rowHeaderW != tc.width {
			t.Fatalf("viewport height %.0f: header width %.0f, want %.0f", tc.height, s.rowHeaderW, tc.width)
		}
	}
	cfg.RowCount = 0
	s.SyncGeometry(cfg)
	if s.rowHeaderW != 40 || s.ScrollY != 0 {
		t.Fatal("empty grid retained an oversized header or scroll offset")
	}
}

func TestRowHeaderJumpKeepsRightmostCellVisible(t *testing.T) {
	for _, search := range []bool{false, true} {
		t.Run(fmt.Sprintf("search=%v", search), func(t *testing.T) {
			cols := make([]ColumnDef, 30)
			for i := range cols {
				cols[i].DefaultWidth = 100
			}
			var s State
			s.Reset(20000, cols)
			s.viewW, s.viewH = 600, 270
			s.SyncGeometry(Config{RowCount: 20000, Columns: cols})
			s.ScrollX = s.maxScrollX()
			if search {
				s.ScrollToMatch(MatchTarget{Kind: MatchCell, Row: 10050, Col: 29})
			} else {
				s.EnsureVisible(10050, 29)
			}
			if s.rowHeaderW != 56 {
				t.Fatalf("jump did not widen the header: %.0f", s.rowHeaderW)
			}
			left, right := s.colOffset(29), s.colOffset(29)+s.colSize(29)
			if left < s.ScrollX || right > s.ScrollX+s.bodyWidth()+0.01 {
				t.Fatal("target column is clipped after the row header widened")
			}
			first, last := s.VisibleRows(0)
			if 10050 < first || 10050 > last {
				t.Fatal("jump did not reveal the target row")
			}
		})
	}
}

func TestRowHeaderChangesKeepCellsVirtualAndClickable(t *testing.T) {
	cols := make([]ColumnDef, 10000)
	for i := range cols {
		cols[i].DefaultWidth = 100
	}
	var s State
	s.Reset(1000000, cols)
	rendered := make(map[cellKey]struct{})
	tester := ui.NewTester(func(c *ui.Context) {
		View(c, &s, Config{
			RowCount: 1000000,
			Columns:  cols,
			RenderCell: func(c *ui.Context, row, col int) {
				rendered[cellKey{row, col}] = struct{}{}
				ui.Text(c, fmt.Sprintf("%d/%d", row, col)).FontSize(12).SingleLine()
			},
		})
	}, 600, 270)
	tester.Frame()
	s.ScrollY, s.ScrollX = s.rowOffset(10020), s.colOffset(8000)
	clear(rendered)
	tester.Frame()
	if s.rowHeaderW != 56 || len(rendered) > 400 {
		t.Fatalf("unexpected header width %.0f or rendered cell count %d", s.rowHeaderW, len(rendered))
	}
	if err := tester.Click("10020/8000"); err != nil {
		t.Fatal(err)
	}
	if !s.HasSelection || s.Anchor != (CellCoord{Row: 10020, Col: 8000}) {
		t.Fatalf("click used stale header geometry: %+v", s.Anchor)
	}
	s.ScrollY = 0
	tester.Frame()
	if s.rowHeaderW != 40 {
		t.Fatal("header did not shrink when returning to the first rows")
	}
}

// BenchmarkViewportGeometry measures scroll/virtualization bookkeeping without
// rendering or allocating a data set proportional to the number of rows.
func BenchmarkViewportGeometry(b *testing.B) {
	for _, rows := range []int{1000, 1000000, 1000000000} {
		for _, columns := range []int{50, 50000} {
			b.Run(fmt.Sprintf("rows=%d/cols=%d", rows, columns), func(b *testing.B) {
				cols := make([]ColumnDef, columns)
				for i := range cols {
					cols[i].DefaultWidth = 100
				}
				var s State
				s.Reset(rows, cols)
				s.viewW, s.viewH = 600, 300
				cfg := Config{RowCount: rows, Columns: cols}
				s.SyncGeometry(cfg)
				b.ReportAllocs()
				for b.Loop() {
					s.ScrollY += 24.5
					if s.ScrollY >= s.maxScrollY() {
						s.ScrollY = 0
					}
					s.SyncGeometry(cfg)
					firstRow, lastRow := s.VisibleRows(4)
					firstCol, lastCol := s.VisibleCols(3)
					if lastRow-firstRow > 25 || lastCol-firstCol > 15 {
						b.Fatal("virtual range grew beyond the viewport")
					}
				}
			})
		}
	}
}
