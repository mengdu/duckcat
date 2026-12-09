package datagrid

import (
	"sort"

	"github.com/egoist/mygo/ui"
)

const (
	minColWidth       float32 = 40
	minRowHeight      float32 = 20
	scrollbarHitWidth float32 = 12
	rowOverscan               = 4
)

type dragKind uint8

const (
	dragNone dragKind = iota
	dragSelectCells
	dragSelectCols
	dragSelectRows
	dragResizeCol
	dragResizeRow
	dragScrollV
	dragScrollH
)

type dragState struct {
	kind       dragKind
	startX     float32
	startY     float32
	origSize   float32
	resizeIdx  int
	anchorCol  int
	anchorRow  int
	moved      bool
	scrollGrab float32
}

type hoverState struct {
	colResizer int // -1 if none
	rowResizer int // -1 if none
	scrollV    bool
	scrollH    bool
}

type ctxTargetKind uint8

const (
	ctxNone ctxTargetKind = iota
	ctxCell
	ctxColHeader
	ctxRowHeader
)

type ctxTarget struct {
	kind ctxTargetKind
	row  int
	col  int
}

// State holds persistent scroll, size, and selection state for a DataGrid across frames.
type State struct {
	Handle ui.Handle

	ScrollX float32
	ScrollY float32

	viewW       float32
	viewH       float32
	rowHeaderW  float32
	borderW     float32
	headerH     float32
	defaultRowH float32

	rowCount   int
	colCount   int
	colWidths  []float32
	rowHeights []float32 // lazily allocated only when rows are resized
	colOffsets []float32
	rowOffsets []float32 // populated when rowHeights != nil
	totalW     float32
	totalH     float32

	HasSelection bool
	Selection    SelectionRange
	HasAnchor    bool
	Anchor       CellCoord

	drag  dragState
	hover hoverState
	ctx   ctxTarget
}

// Reset clears selection, scroll, and custom sizes for a new result set.
func (s *State) Reset(rowCount int, cols []ColumnDef) {
	s.ScrollX = 0
	s.ScrollY = 0
	s.HasSelection = false
	s.Selection = SelectionRange{}
	s.HasAnchor = false
	s.Anchor = CellCoord{}
	s.drag = dragState{}
	s.hover = hoverState{colResizer: -1, rowResizer: -1}
	s.ctx = ctxTarget{}
	s.rowHeights = nil
	s.rowOffsets = nil
	s.colWidths = make([]float32, len(cols))
	for i, c := range cols {
		w := c.DefaultWidth
		if w < minColWidth {
			w = 80
		}
		s.colWidths[i] = w
	}
	s.rowCount = rowCount
	s.colCount = len(cols)
	s.recomputeOffsets()
}

// ResetWidths restores all column and row sizes to their defaults.
func (s *State) ResetWidths(cols []ColumnDef) {
	s.rowHeights = nil
	s.rowOffsets = nil
	s.colWidths = make([]float32, len(cols))
	for i, c := range cols {
		w := c.DefaultWidth
		if w < minColWidth {
			w = 80
		}
		s.colWidths[i] = w
	}
	s.recomputeOffsets()
	s.syncViewport()
}

// ColumnWidth returns the current content width of display column col.
func (s *State) ColumnWidth(col int) (float32, bool) {
	if col < 0 || col >= len(s.colWidths) {
		return 0, false
	}
	return s.colWidths[col], true
}

// SetColumnWidths replaces the display column widths and updates grid geometry.
func (s *State) SetColumnWidths(widths []float32) {
	s.colWidths = make([]float32, len(widths))
	for i, w := range widths {
		if w < minColWidth {
			w = 80
		}
		s.colWidths[i] = w
	}
	s.colCount = len(widths)
	s.hover.colResizer = -1
	if s.ctx.col >= s.colCount {
		s.ctx = ctxTarget{}
	}
	if s.HasSelection {
		if s.rowCount == 0 || s.colCount == 0 {
			s.ClearSelection()
		} else {
			s.Selection.TX = clampInt(s.Selection.TX, 0, s.colCount-1)
			s.Selection.BX = clampInt(s.Selection.BX, s.Selection.TX, s.colCount-1)
			s.Selection.TY = clampInt(s.Selection.TY, 0, s.rowCount-1)
			s.Selection.BY = clampInt(s.Selection.BY, s.Selection.TY, s.rowCount-1)
			s.Anchor.Col = clampInt(s.Anchor.Col, 0, s.colCount-1)
			s.Anchor.Row = clampInt(s.Anchor.Row, 0, s.rowCount-1)
		}
	}
	s.recomputeOffsets()
	s.syncViewport()
}

// SyncGeometry synchronizes State dimensions with the current Config.
func (s *State) SyncGeometry(cfg Config) {
	bw := cfg.BorderWidth
	if bw <= 0 {
		bw = 0.5
	}
	hh := cfg.HeaderHeight
	if hh <= 0 {
		hh = 25
	}
	rh := cfg.DefaultRowHeight
	if rh <= 0 {
		rh = 24
	}

	needRecompute := false
	if s.borderW != bw || s.headerH != hh || s.defaultRowH != rh {
		s.borderW = bw
		s.headerH = hh
		s.defaultRowH = rh
		needRecompute = true
	}

	if len(cfg.Columns) != len(s.colWidths) {
		old := s.colWidths
		s.colWidths = make([]float32, len(cfg.Columns))
		for i, c := range cfg.Columns {
			if i < len(old) && old[i] >= minColWidth {
				s.colWidths[i] = old[i]
			} else if c.DefaultWidth >= minColWidth {
				s.colWidths[i] = c.DefaultWidth
			} else {
				s.colWidths[i] = 80
			}
		}
		s.colCount = len(cfg.Columns)
		needRecompute = true
	}

	if s.rowCount != cfg.RowCount {
		s.rowCount = cfg.RowCount
		if s.rowHeights != nil && len(s.rowHeights) != cfg.RowCount {
			s.rowHeights = nil
			s.rowOffsets = nil
		}
		needRecompute = true
	}

	if needRecompute || len(s.colOffsets) != s.colCount+1 {
		s.recomputeOffsets()
	}

	// Clamp selection if rowCount shrank (e.g., live filter).
	if s.HasSelection {
		if s.rowCount == 0 || s.colCount == 0 {
			s.ClearSelection()
		} else {
			s.Selection.TX = clampInt(s.Selection.TX, 0, s.colCount-1)
			s.Selection.BX = clampInt(s.Selection.BX, s.Selection.TX, s.colCount-1)
			s.Selection.TY = clampInt(s.Selection.TY, 0, s.rowCount-1)
			s.Selection.BY = clampInt(s.Selection.BY, s.Selection.TY, s.rowCount-1)
			s.Anchor.Col = clampInt(s.Anchor.Col, 0, s.colCount-1)
			s.Anchor.Row = clampInt(s.Anchor.Row, 0, s.rowCount-1)
		}
	}
	s.syncViewport()
}

func (s *State) recomputeOffsets() {
	bw := s.borderW
	if bw <= 0 {
		bw = 0.5
	}
	rh := s.defaultRowH
	if rh <= 0 {
		rh = 24
	}

	s.colOffsets = make([]float32, s.colCount+1)
	var x float32
	for i := range s.colCount {
		s.colOffsets[i] = x
		x += s.colWidths[i] + bw
	}
	s.colOffsets[s.colCount] = x
	if s.colCount > 0 {
		s.totalW = x
	} else {
		s.totalW = 0
	}

	if s.rowHeights == nil {
		s.rowOffsets = nil
		if s.rowCount > 0 {
			s.totalH = float32(s.rowCount) * (rh + bw)
		} else {
			s.totalH = 0
		}
		return
	}

	s.rowOffsets = make([]float32, s.rowCount+1)
	var y float32
	for i := range s.rowCount {
		s.rowOffsets[i] = y
		y += s.rowHeights[i] + bw
	}
	s.rowOffsets[s.rowCount] = y
	if s.rowCount > 0 {
		s.totalH = y
	} else {
		s.totalH = 0
	}
}

func (s *State) bodyWidth() float32  { return max(0, s.viewW-s.rowHeaderW) }
func (s *State) bodyHeight() float32 { return max(0, s.viewH-s.headerH) }

func (s *State) maxScrollX() float32 {
	return max(0, s.totalW-s.bodyWidth())
}

func (s *State) maxScrollY() float32 {
	return max(0, s.totalH-s.bodyHeight())
}

// syncViewport sizes the row header from the rendered range, then clamps the
// horizontal offset against the resulting body width. It never rebuilds offsets.
func (s *State) syncViewport() (firstRow, lastRow int) {
	s.ScrollY = max(0, min(s.ScrollY, s.maxScrollY()))
	firstRow, lastRow = s.VisibleRows(rowOverscan)
	maxRow := max(1, lastRow+1)
	width := float32(40)
	for n := maxRow; n >= 1000; n /= 10 {
		width += 8
	}
	if width < s.rowHeaderW {
		// Expand before larger numbers enter view, but shrink a few rows later
		// so small back-and-forth scrolls at a digit boundary do not move cells.
		maxRow += min(rowOverscan*2, max(0, s.rowCount-maxRow))
		shrinkWidth := float32(40)
		for n := maxRow; n >= 1000; n /= 10 {
			shrinkWidth += 8
		}
		width = min(s.rowHeaderW, shrinkWidth)
	}
	s.rowHeaderW = width
	s.ScrollX = max(0, min(s.ScrollX, s.maxScrollX()))
	return firstRow, lastRow
}

func (s *State) colOffset(col int) float32 {
	if col < 0 || col >= len(s.colOffsets) {
		return 0
	}
	return s.colOffsets[col]
}

func (s *State) colSize(col int) float32 {
	if col < 0 || col >= s.colCount {
		return 0
	}
	return s.colWidths[col] + s.borderW
}

func (s *State) rowOffset(row int) float32 {
	if row < 0 || row >= s.rowCount {
		return 0
	}
	if s.rowOffsets != nil {
		return s.rowOffsets[row]
	}
	return float32(row) * (s.defaultRowH + s.borderW)
}

func (s *State) rowSize(row int) float32 {
	if row < 0 || row >= s.rowCount {
		return 0
	}
	if s.rowHeights != nil {
		return s.rowHeights[row] + s.borderW
	}
	return s.defaultRowH + s.borderW
}

// ResizeColumn sets column col's content width (clamped to >= minColWidth).
func (s *State) ResizeColumn(col int, width float32) {
	if col < 0 || col >= s.colCount {
		return
	}
	s.colWidths[col] = max(minColWidth, width)
	s.recomputeOffsets()
	s.syncViewport()
}

// ResizeRow sets row's content height (clamped to >= minRowHeight).
func (s *State) ResizeRow(row int, height float32) {
	if row < 0 || row >= s.rowCount {
		return
	}
	if s.rowHeights == nil {
		s.rowHeights = make([]float32, s.rowCount)
		for i := range s.rowHeights {
			s.rowHeights[i] = s.defaultRowH
		}
	}
	s.rowHeights[row] = max(minRowHeight, height)
	s.recomputeOffsets()
	s.syncViewport()
}

// HitCol returns the column index at body X coordinate (in content space), clamped to [0, colCount-1].
func (s *State) HitCol(contentX float32) int {
	if s.colCount == 0 {
		return -1
	}
	if contentX <= 0 {
		return 0
	}
	idx := sort.Search(s.colCount, func(i int) bool {
		return s.colOffsets[i+1] > contentX
	})
	return clampInt(idx, 0, s.colCount-1)
}

// HitRow returns the row index at body Y coordinate (in content space), clamped to [0, rowCount-1].
func (s *State) HitRow(contentY float32) int {
	if s.rowCount == 0 {
		return -1
	}
	if contentY <= 0 {
		return 0
	}
	if s.rowOffsets == nil {
		step := s.defaultRowH + s.borderW
		if step <= 0 {
			return 0
		}
		return clampInt(int(contentY/step), 0, s.rowCount-1)
	}
	idx := sort.Search(s.rowCount, func(i int) bool {
		return s.rowOffsets[i+1] > contentY
	})
	return clampInt(idx, 0, s.rowCount-1)
}

// VisibleCols returns the inclusive visible column range [first, last].
func (s *State) VisibleCols(overscan int) (first, last int) {
	if s.colCount == 0 || s.bodyWidth() <= 0 {
		return 0, -1
	}
	lo := s.HitCol(s.ScrollX)
	hi := s.HitCol(s.ScrollX + s.bodyWidth())
	return max(0, lo-overscan), min(s.colCount-1, hi+overscan)
}

// VisibleRows returns the inclusive visible row range [first, last].
func (s *State) VisibleRows(overscan int) (first, last int) {
	if s.rowCount == 0 || s.bodyHeight() <= 0 {
		return 0, -1
	}
	lo := s.HitRow(s.ScrollY)
	hi := s.HitRow(s.ScrollY + s.bodyHeight())
	return max(0, lo-overscan), min(s.rowCount-1, hi+overscan)
}

// SelectAll selects every cell in the grid.
func (s *State) SelectAll() {
	if s.rowCount == 0 || s.colCount == 0 {
		return
	}
	s.HasSelection = true
	s.Selection = SelectionRange{TX: 0, TY: 0, BX: s.colCount - 1, BY: s.rowCount - 1}
	if !s.HasAnchor {
		s.HasAnchor = true
		s.Anchor = CellCoord{Col: 0, Row: 0}
	}
}

// ClearSelection clears the active selection and anchor.
func (s *State) ClearSelection() {
	s.HasSelection = false
	s.Selection = SelectionRange{}
	s.HasAnchor = false
	s.Anchor = CellCoord{}
}

// SelectCell selects a single cell or extends the rectangular range from Anchor.
func (s *State) SelectCell(row, col int, extend bool) {
	if row < 0 || row >= s.rowCount || col < 0 || col >= s.colCount {
		return
	}
	if !extend || !s.HasAnchor {
		s.HasAnchor = true
		s.Anchor = CellCoord{Col: col, Row: row}
		s.HasSelection = true
		s.Selection = SelectionRange{TX: col, TY: row, BX: col, BY: row}
		return
	}
	s.HasSelection = true
	s.Selection = SelectionRange{
		TX: min(s.Anchor.Col, col),
		TY: min(s.Anchor.Row, row),
		BX: max(s.Anchor.Col, col),
		BY: max(s.Anchor.Row, row),
	}
}

// SelectColumn selects an entire column (or extends from anchorCol).
func (s *State) SelectColumn(col, anchorCol int) {
	if s.rowCount == 0 || col < 0 || col >= s.colCount {
		return
	}
	anchorCol = clampInt(anchorCol, 0, s.colCount-1)
	s.HasSelection = true
	s.Selection = SelectionRange{
		TX: min(col, anchorCol),
		TY: 0,
		BX: max(col, anchorCol),
		BY: s.rowCount - 1,
	}
	s.HasAnchor = false
}

// SelectRow selects an entire row (or extends from anchorRow).
func (s *State) SelectRow(row, anchorRow int) {
	if s.colCount == 0 || row < 0 || row >= s.rowCount {
		return
	}
	anchorRow = clampInt(anchorRow, 0, s.rowCount-1)
	s.HasSelection = true
	s.Selection = SelectionRange{
		TX: 0,
		TY: min(row, anchorRow),
		BX: s.colCount - 1,
		BY: max(row, anchorRow),
	}
	s.HasAnchor = false
}

// MoveSelection moves the active cell / selection by (dCol, dRow) and scrolls it into view.
func (s *State) MoveSelection(dCol, dRow int, extend bool) {
	if s.rowCount == 0 || s.colCount == 0 {
		return
	}
	if !s.HasAnchor {
		s.SelectCell(0, 0, false)
		s.EnsureVisible(0, 0)
		return
	}

	targetCol := s.Anchor.Col
	targetRow := s.Anchor.Row
	if extend && s.HasSelection {
		if s.Anchor.Col == s.Selection.TX {
			targetCol = s.Selection.BX
		} else {
			targetCol = s.Selection.TX
		}
		if s.Anchor.Row == s.Selection.TY {
			targetRow = s.Selection.BY
		} else {
			targetRow = s.Selection.TY
		}
	}

	targetCol = clampInt(targetCol+dCol, 0, s.colCount-1)
	targetRow = clampInt(targetRow+dRow, 0, s.rowCount-1)
	s.SelectCell(targetRow, targetCol, extend)
	s.EnsureVisible(targetRow, targetCol)
}

// EnsureVisible scrolls just enough to reveal cell (row, col).
func (s *State) EnsureVisible(row, col int) {
	bh := s.bodyHeight()
	if s.bodyWidth() <= 0 || bh <= 0 {
		return
	}
	if row >= 0 && row < s.rowCount {
		y0 := s.rowOffset(row)
		y1 := y0 + s.rowSize(row)
		if y0 < s.ScrollY {
			s.ScrollY = y0
		} else if y1 > s.ScrollY+bh {
			s.ScrollY = y1 - bh
		}
	}
	// A vertical jump may widen the row header. Resolve that before deciding
	// how far to scroll horizontally, especially for a cell at the right edge.
	s.syncViewport()
	bw := s.bodyWidth()
	if col >= 0 && col < s.colCount {
		x0 := s.colOffset(col)
		x1 := x0 + s.colSize(col)
		if x0 < s.ScrollX {
			s.ScrollX = x0
		} else if x1 > s.ScrollX+bw {
			s.ScrollX = x1 - bw
		}
	}
	s.syncViewport()
}

// ScrollToMatch centers target in the visible viewport when it is outside view.
func (s *State) ScrollToMatch(target MatchTarget) {
	bw := s.bodyWidth()
	bh := s.bodyHeight()
	if bw <= 0 || bh <= 0 {
		return
	}
	scrollCol := func(col int) {
		if col < 0 || col >= s.colCount {
			return
		}
		x0 := s.colOffset(col)
		w := s.colSize(col)
		if x0 < s.ScrollX || x0+w > s.ScrollX+bw {
			s.ScrollX = x0 - max(0, (bw-w)/2)
		}
	}
	scrollRow := func(row int) {
		if row < 0 || row >= s.rowCount {
			return
		}
		y0 := s.rowOffset(row)
		h := s.rowSize(row)
		if y0 < s.ScrollY || y0+h > s.ScrollY+bh {
			s.ScrollY = y0 - max(0, (bh-h)/2)
		}
		s.syncViewport()
		bw = s.bodyWidth()
	}
	switch target.Kind {
	case MatchHeader:
		scrollCol(target.Col)
	case MatchRowNumber:
		scrollRow(target.Row)
	case MatchCell:
		scrollRow(target.Row)
		scrollCol(target.Col)
	}
	s.syncViewport()
}

// IsColInSelection reports whether column col overlaps the current selection.
func (s *State) IsColInSelection(col int) bool {
	return s.HasSelection && col >= s.Selection.TX && col <= s.Selection.BX
}

// IsRowInSelection reports whether row overlaps the current selection.
func (s *State) IsRowInSelection(row int) bool {
	return s.HasSelection && row >= s.Selection.TY && row <= s.Selection.BY
}

// IsColFullSelected reports whether every row of column col is selected.
func (s *State) IsColFullSelected(col int) bool {
	return s.IsColInSelection(col) && s.rowCount > 0 && s.Selection.TY == 0 && s.Selection.BY == s.rowCount-1
}

// IsRowFullSelected reports whether every column of row is selected.
func (s *State) IsRowFullSelected(row int) bool {
	return s.IsRowInSelection(row) && s.colCount > 0 && s.Selection.TX == 0 && s.Selection.BX == s.colCount-1
}

// ContainsCell reports whether (row, col) is inside the current selection.
func (s *State) ContainsCell(row, col int) bool {
	return s.HasSelection &&
		col >= s.Selection.TX && col <= s.Selection.BX &&
		row >= s.Selection.TY && row <= s.Selection.BY
}

func (s *State) scrollbars(theme *ui.Theme) (vBar, hBar ui.Scrollbar) {
	style := ui.ScrollbarStyle{}.Resolve(theme)
	bodyW := s.bodyWidth()
	bodyH := s.bodyHeight()

	hasV := s.totalH > bodyH+0.5
	hasH := s.totalW > bodyW+0.5

	vHeight := bodyH
	if hasH {
		vHeight = max(0, bodyH-style.TrackWidth)
	}
	hWidth := bodyW
	if hasV {
		hWidth = max(0, bodyW-style.TrackWidth)
	}

	vBar = ui.Scrollbar{
		Box:     ui.Rect{X: s.rowHeaderW, Y: s.headerH, W: bodyW, H: vHeight},
		View:    bodyH,
		Content: s.totalH,
		Offset:  s.ScrollY,
		Style:   style,
	}
	hBar = ui.Scrollbar{
		Box:        ui.Rect{X: s.rowHeaderW, Y: s.headerH, W: hWidth, H: bodyH},
		Horizontal: true,
		View:       bodyW,
		Content:    s.totalW,
		Offset:     s.ScrollX,
		Style:      style,
	}
	return vBar, hBar
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	return max(lo, min(v, hi))
}
