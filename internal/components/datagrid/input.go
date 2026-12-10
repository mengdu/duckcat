package datagrid

import (
	"math"

	"github.com/egoist/mygo/ui"
)

func (s *State) handleInput(c *ui.Context, ev ui.InputEvent, cfg Config) bool {
	switch ev.Kind {
	case ui.InputScroll:
		return s.handleScroll(ev)
	case ui.InputCommand:
		return s.handleCommand(ev.Text, cfg)
	case ui.InputKeyDown:
		return s.handleKeyDown(ev, cfg)
	case ui.InputPointerDown:
		return s.handlePointerDown(c, ev, cfg)
	case ui.InputPointerMove:
		return s.handlePointerMove(c, ev, cfg)
	case ui.InputPointerUp:
		return s.handlePointerUp(ev, cfg)
	}
	return false
}

func (s *State) handleScroll(ev ui.InputEvent) bool {
	dx, dy := ev.DX, ev.DY
	if !ev.Precise {
		dx *= 32
		dy *= 32
	}
	if ev.Mods&ui.Shift != 0 && dx == 0 && dy != 0 {
		dx, dy = dy, 0
	}
	oldX, oldY := s.ScrollX, s.ScrollY
	s.ScrollX += dx
	s.ScrollY += dy
	s.syncViewport()
	return s.ScrollX != oldX || s.ScrollY != oldY
}

func (s *State) handleCommand(cmd string, cfg Config) bool {
	switch cmd {
	case "copy":
		if cfg.OnCopy != nil {
			cfg.OnCopy()
			return true
		}
	case "selectAll":
		s.SelectAll()
		s.notifySelection(cfg)
		return true
	}
	return false
}

func (s *State) handleKeyDown(ev ui.InputEvent, cfg Config) bool {
	extend := ev.Mods&ui.Shift != 0
	jump := ev.Mods&ui.Cmd != 0

	switch {
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyC:
		if cfg.OnCopy != nil {
			cfg.OnCopy()
			return true
		}
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyA:
		s.SelectAll()
		s.notifySelection(cfg)
		return true
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyF:
		if cfg.OnFind != nil {
			cfg.OnFind()
			return true
		}
	case ev.Key == ui.KeyLeft:
		step := -1
		if jump {
			step = -s.colCount
		}
		s.MoveSelection(step, 0, extend)
		s.notifySelection(cfg)
		return true
	case ev.Key == ui.KeyRight:
		step := 1
		if jump {
			step = s.colCount
		}
		s.MoveSelection(step, 0, extend)
		s.notifySelection(cfg)
		return true
	case ev.Key == ui.KeyUp:
		step := -1
		if jump {
			step = -s.rowCount
		}
		s.MoveSelection(0, step, extend)
		s.notifySelection(cfg)
		return true
	case ev.Key == ui.KeyDown:
		step := 1
		if jump {
			step = s.rowCount
		}
		s.MoveSelection(0, step, extend)
		s.notifySelection(cfg)
		return true
	case ev.Key == ui.KeyHome:
		s.SelectCell(0, 0, extend)
		s.EnsureVisible(0, 0)
		s.notifySelection(cfg)
		return true
	case ev.Key == ui.KeyEnd:
		if s.rowCount > 0 && s.colCount > 0 {
			s.SelectCell(s.rowCount-1, s.colCount-1, extend)
			s.EnsureVisible(s.rowCount-1, s.colCount-1)
			s.notifySelection(cfg)
		}
		return true
	case ev.Key == ui.KeyPageUp:
		page := max(1, int(s.bodyHeight()/max(1, s.defaultRowH))-1)
		s.MoveSelection(0, -page, extend)
		s.notifySelection(cfg)
		return true
	case ev.Key == ui.KeyPageDown:
		page := max(1, int(s.bodyHeight()/max(1, s.defaultRowH))-1)
		s.MoveSelection(0, page, extend)
		s.notifySelection(cfg)
		return true
	case ev.Key == ui.KeyEnter:
		if s.HasAnchor && cfg.OnCellDoubleClick != nil {
			cfg.OnCellDoubleClick(s.Anchor.Row, s.Anchor.Col)
			return true
		}
	case ev.Key == ui.KeyEscape:
		if cfg.OnEscape != nil && cfg.OnEscape() {
			return true
		}
		if s.HasSelection {
			s.ClearSelection()
			s.notifySelection(cfg)
			return true
		}
	}
	return false
}

func (s *State) hitColResizer(x, y float32) int {
	if y < 0 || y >= s.headerH || x < s.rowHeaderW {
		return -1
	}
	first, last := s.VisibleCols(1)
	for col := first; col <= last; col++ {
		edgeX := s.rowHeaderW + s.colOffset(col) + s.colSize(col) - s.borderW/2 - s.ScrollX
		if float32(math.Abs(float64(x-edgeX))) <= 4 {
			return col
		}
	}
	return -1
}

func (s *State) hitRowResizer(x, y float32) int {
	if x < 0 || x >= s.rowHeaderW || y < s.headerH {
		return -1
	}
	first, last := s.VisibleRows(1)
	for row := first; row <= last; row++ {
		edgeY := s.headerH + s.rowOffset(row) + s.rowSize(row) - s.borderW/2 - s.ScrollY
		if float32(math.Abs(float64(y-edgeY))) <= 3 {
			return row
		}
	}
	return -1
}

func (s *State) inSortButtonZone(x, y float32, col int) bool {
	if y < 0 || y >= s.headerH || col < 0 || col >= s.colCount {
		return false
	}
	colStart := s.rowHeaderW + s.colOffset(col) - s.ScrollX
	colEnd := colStart + s.colSize(col)
	// Sort button sits on the right side of the header cell (18px wide + 6px right padding),
	// leaving the 4px resize edge separate.
	return x >= max(colStart, colEnd-26) && x < colEnd-4
}

func (s *State) handlePointerDown(c *ui.Context, ev ui.InputEvent, cfg Config) bool {
	x, y := ev.X, ev.Y

	// Right-click records hit target for PopoverMenu and selects cell if outside current block.
	if ev.Button == 1 {
		s.recordContextTarget(x, y, cfg)
		return false
	}
	if ev.Button != 0 {
		return false
	}

	// Scrollbar hit testing first.
	vBar, hBar := s.scrollbars(c.Theme())
	if vBar.Scrolls() && x >= s.viewW-scrollbarHitWidth && y >= s.headerH && y < vBar.Box.Y+vBar.Box.H {
		start, length := vBar.Thumb()
		if y >= start && y <= start+length {
			s.drag = dragState{kind: dragScrollV, scrollGrab: y - start}
		} else {
			s.ScrollY = vBar.OffsetAt(y - length/2)
			s.syncViewport()
			s.drag = dragState{kind: dragScrollV, scrollGrab: length / 2}
		}
		return true
	}
	if hBar.Scrolls() && y >= s.viewH-scrollbarHitWidth && x >= s.rowHeaderW && x < hBar.Box.X+hBar.Box.W {
		start, length := hBar.Thumb()
		if x >= start && x <= start+length {
			s.drag = dragState{kind: dragScrollH, scrollGrab: x - start}
		} else {
			s.ScrollX = hBar.OffsetAt(x - length/2)
			s.syncViewport()
			s.drag = dragState{kind: dragScrollH, scrollGrab: length / 2}
		}
		return true
	}

	// Corner select-all.
	if x < s.rowHeaderW && y < s.headerH {
		s.SelectAll()
		s.notifySelection(cfg)
		return true
	}

	// Column header region.
	if x >= s.rowHeaderW && y < s.headerH {
		if cfg.ColumnResize {
			if col := s.hitColResizer(x, y); col >= 0 {
				if ev.Clicks == 2 && col < len(cfg.Columns) {
					s.ResizeColumn(col, cfg.Columns[col].DefaultWidth)
					return true
				}
				s.drag = dragState{
					kind:      dragResizeCol,
					startX:    x,
					origSize:  s.colWidths[col],
					resizeIdx: col,
				}
				return true
			}
		}
		col := s.HitCol(x - s.rowHeaderW + s.ScrollX)
		if col < 0 {
			return false
		}
		if s.inSortButtonZone(x, y, col) {
			// Let the Sort button receive the pointer press and click.
			return false
		}
		anchor := col
		if ev.Mods&ui.Shift != 0 && s.HasSelection {
			anchor = s.Selection.TX
		}
		s.SelectColumn(col, anchor)
		s.drag = dragState{kind: dragSelectCols, anchorCol: anchor}
		return true
	}

	// Row header region.
	if x < s.rowHeaderW && y >= s.headerH {
		if cfg.RowResize {
			if row := s.hitRowResizer(x, y); row >= 0 {
				if ev.Clicks == 2 {
					s.ResizeRow(row, s.defaultRowH)
					return true
				}
				origH := s.defaultRowH
				if s.rowHeights != nil && row < len(s.rowHeights) {
					origH = s.rowHeights[row]
				}
				s.drag = dragState{
					kind:      dragResizeRow,
					startY:    y,
					origSize:  origH,
					resizeIdx: row,
				}
				return true
			}
		}
		row := s.HitRow(y - s.headerH + s.ScrollY)
		if row < 0 {
			return false
		}
		anchor := row
		if ev.Mods&ui.Shift != 0 && s.HasSelection {
			anchor = s.Selection.TY
		}
		s.SelectRow(row, anchor)
		s.drag = dragState{kind: dragSelectRows, anchorRow: anchor}
		return true
	}

	// Body cells region.
	col := s.HitCol(x - s.rowHeaderW + s.ScrollX)
	row := s.HitRow(y - s.headerH + s.ScrollY)
	if col < 0 || row < 0 {
		return false
	}
	s.SelectCell(row, col, ev.Mods&ui.Shift != 0)
	if ev.Clicks == 2 && cfg.OnCellDoubleClick != nil {
		s.notifySelection(cfg)
		cfg.OnCellDoubleClick(row, col)
		return true
	}
	s.drag = dragState{kind: dragSelectCells, anchorCol: s.Anchor.Col, anchorRow: s.Anchor.Row, startX: x, startY: y, moved: ev.Mods != 0}
	return true
}

func (s *State) recordContextTarget(x, y float32, cfg Config) {
	switch {
	case x >= s.rowHeaderW && y < s.headerH:
		col := s.HitCol(x - s.rowHeaderW + s.ScrollX)
		s.ctx = ctxTarget{kind: ctxColHeader, col: col}
	case x < s.rowHeaderW && y >= s.headerH:
		row := s.HitRow(y - s.headerH + s.ScrollY)
		s.ctx = ctxTarget{kind: ctxRowHeader, row: row}
		if row >= 0 && !s.IsRowFullSelected(row) {
			s.SelectRow(row, row)
			s.notifySelection(cfg)
		}
	case x >= s.rowHeaderW && y >= s.headerH:
		col := s.HitCol(x - s.rowHeaderW + s.ScrollX)
		row := s.HitRow(y - s.headerH + s.ScrollY)
		if col >= 0 && row >= 0 {
			s.ctx = ctxTarget{kind: ctxCell, row: row, col: col}
			if !s.ContainsCell(row, col) {
				s.SelectCell(row, col, false)
				s.notifySelection(cfg)
			}
		}
	default:
		s.ctx = ctxTarget{}
	}
}

func (s *State) handlePointerMove(c *ui.Context, ev ui.InputEvent, cfg Config) bool {
	x, y := ev.X, ev.Y

	if s.drag.kind == dragNone {
		colRes := -1
		if cfg.ColumnResize {
			colRes = s.hitColResizer(x, y)
		}
		rowRes := -1
		if cfg.RowResize {
			rowRes = s.hitRowResizer(x, y)
		}
		vBar, hBar := s.scrollbars(c.Theme())
		hoverV := vBar.Scrolls() && x >= s.viewW-scrollbarHitWidth && y >= s.headerH && y < vBar.Box.Y+vBar.Box.H
		hoverH := hBar.Scrolls() && y >= s.viewH-scrollbarHitWidth && x >= s.rowHeaderW && x < hBar.Box.X+hBar.Box.W
		changed := colRes != s.hover.colResizer || rowRes != s.hover.rowResizer ||
			hoverV != s.hover.scrollV || hoverH != s.hover.scrollH
		s.hover = hoverState{
			colResizer: colRes,
			rowResizer: rowRes,
			scrollV:    hoverV,
			scrollH:    hoverH,
		}
		return changed
	}

	switch s.drag.kind {
	case dragResizeCol:
		s.ResizeColumn(s.drag.resizeIdx, s.drag.origSize+(x-s.drag.startX))
		return true
	case dragResizeRow:
		s.ResizeRow(s.drag.resizeIdx, s.drag.origSize+(y-s.drag.startY))
		return true
	case dragScrollV:
		vBar, _ := s.scrollbars(c.Theme())
		s.ScrollY = vBar.OffsetAt(y - s.drag.scrollGrab)
		s.syncViewport()
		return true
	case dragScrollH:
		_, hBar := s.scrollbars(c.Theme())
		s.ScrollX = hBar.OffsetAt(x - s.drag.scrollGrab)
		s.syncViewport()
		return true
	case dragSelectCols:
		// Edge auto-scroll horizontally without disturbing vertical scroll.
		if x < s.rowHeaderW {
			s.ScrollX -= 16
		} else if x > s.viewW {
			s.ScrollX += 16
		}
		s.syncViewport()
		col := s.HitCol(x - s.rowHeaderW + s.ScrollX)
		if col >= 0 {
			s.SelectColumn(col, s.drag.anchorCol)
		}
		return true
	case dragSelectRows:
		// Edge auto-scroll vertically without disturbing horizontal scroll.
		if y < s.headerH {
			s.ScrollY -= 16
		} else if y > s.viewH {
			s.ScrollY += 16
		}
		s.syncViewport()
		row := s.HitRow(y - s.headerH + s.ScrollY)
		if row >= 0 {
			s.SelectRow(row, s.drag.anchorRow)
		}
		return true
	case dragSelectCells:
		if math.Abs(float64(x-s.drag.startX)) > 4 || math.Abs(float64(y-s.drag.startY)) > 4 {
			s.drag.moved = true
		}
		// Edge auto-scroll during pointer drag selection.
		if x < s.rowHeaderW {
			s.ScrollX -= 16
		} else if x > s.viewW {
			s.ScrollX += 16
		}
		if y < s.headerH {
			s.ScrollY -= 16
		} else if y > s.viewH {
			s.ScrollY += 16
		}
		s.syncViewport()
		col := s.HitCol(x - s.rowHeaderW + s.ScrollX)
		row := s.HitRow(y - s.headerH + s.ScrollY)
		if col >= 0 && row >= 0 {
			s.SelectCell(row, col, true)
		}
		return true
	}
	return false
}

func (s *State) handlePointerUp(ev ui.InputEvent, cfg Config) bool {
	if s.drag.kind == dragNone {
		return false
	}
	wasSelect := s.drag.kind == dragSelectCells || s.drag.kind == dragSelectCols || s.drag.kind == dragSelectRows
	clicked := s.drag.kind == dragSelectCells && !s.drag.moved && !ev.Canceled &&
		math.Abs(float64(ev.X-s.drag.startX)) <= 4 && math.Abs(float64(ev.Y-s.drag.startY)) <= 4
	row, col := s.drag.anchorRow, s.drag.anchorCol
	s.drag = dragState{}
	if wasSelect && !ev.Canceled {
		s.notifySelection(cfg)
	}
	if clicked && cfg.OnCellClick != nil {
		cfg.OnCellClick(row, col)
	}
	return true
}

func (s *State) notifySelection(cfg Config) {
	if cfg.OnSelectionChange == nil {
		return
	}
	if !s.HasSelection {
		cfg.OnSelectionChange(nil)
		return
	}
	sel := s.Selection
	cfg.OnSelectionChange(&sel)
}
