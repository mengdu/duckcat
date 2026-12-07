package datagrid

import (
	"duckcat/internal/components/frosted"
	"strconv"

	"github.com/egoist/mygo/ui"
)

type cellKey struct {
	row int
	col int
}

type colHeaderKey int
type rowHeaderKey int

// View builds the virtualized 2D DataGrid widget.
func View(c *ui.Context, s *State, cfg Config) ui.Element {
	theme := c.Theme()
	pal := DefaultPalette(theme)
	if cfg.Palette != nil {
		pal = *cfg.Palette
	}

	s.SyncGeometry(cfg)
	bounds := s.Handle.Bounds(c)
	if bounds.W > 0 && bounds.H > 0 {
		s.viewW, s.viewH = bounds.W, bounds.H
	} else if s.viewW <= 0 || s.viewH <= 0 {
		s.viewW, s.viewH = 960, 360
	}
	firstRow, lastRow := s.syncViewport()

	bw := s.borderW
	hh := s.headerH
	rhw := s.rowHeaderW
	firstCol, lastCol := s.VisibleCols(3)

	root := ui.Box(c).Fill().Focusable().FocusRing(false).Clip().
		Background(pal.Border).Bind(&s.Handle).Label("Data grid")

	switch {
	case s.drag.kind == dragResizeCol || s.hover.colResizer >= 0:
		root.Cursor(ui.CursorResizeEW)
	case s.drag.kind == dragResizeRow || s.hover.rowResizer >= 0:
		root.Cursor(ui.CursorResizeNS)
	}

	root.HandleInput(func(ev ui.InputEvent) bool {
		return s.handleInput(c, ev, cfg)
	})

	if cfg.OnCellMenu != nil || cfg.OnHeaderMenu != nil {
		root.PopoverMenu(func(m *ui.Menu) {
			switch s.ctx.kind {
			case ctxColHeader:
				if cfg.OnHeaderMenu != nil && s.ctx.col >= 0 && s.ctx.col < s.colCount {
					cfg.OnHeaderMenu(m, s.ctx.col)
				}
			case ctxCell:
				if cfg.OnCellMenu != nil && s.ctx.row >= 0 && s.ctx.row < s.rowCount && s.ctx.col >= 0 && s.ctx.col < s.colCount {
					cfg.OnCellMenu(m, s.ctx.row, s.ctx.col)
				}
			}
		}, frosted.MenuOptions())
	}

	root.Children(func() {
		// 1. Body Cells Pane
		hasCurCell := false
		curCellRow, curCellCol := -1, -1
		body := ui.Box(c).Absolute().Left(rhw).Top(hh).Right(0).Bottom(0).Clip().Background(pal.Border)
		body.Children(func() {
			for r := firstRow; r <= lastRow; r++ {
				y := s.rowOffset(r) - s.ScrollY
				h := s.rowSize(r) - bw
				bg := cellRowBg(pal, r)
				for col := firstCol; col <= lastCol; col++ {
					x := s.colOffset(col) - s.ScrollX
					w := s.colSize(col) - bw
					cellBg := bg
					if cfg.CellBackground != nil {
						if color, ok := cfg.CellBackground(r, col); ok {
							cellBg = color.Over(cellBg)
						}
					}
					if cfg.MatchAt != nil {
						if matched, current := cfg.MatchAt(MatchCell, r, col); current {
							cellBg = pal.CurrentMatchBg.Over(cellBg)
							hasCurCell, curCellRow, curCellCol = true, r, col
						} else if matched {
							cellBg = pal.MatchBg.Over(cellBg)
						}
					}
					c.Key(cellKey{row: r, col: col})
					cell := ui.Row(c).Absolute().Left(x).Top(y).Width(w).Height(h).
						Padding(0, 6).AlignItems(ui.Center).Clip().Background(cellBg)
					if col < len(cfg.Columns) {
						switch cfg.Columns[col].Align {
						case ui.End:
							cell.Justify(ui.End)
						case ui.Center:
							cell.Justify(ui.Center)
						}
					}
					cell.Children(func() {
						if cfg.RenderCell != nil {
							cfg.RenderCell(c, r, col)
						}
					})
				}
			}
		})
		body.DrawOver(func(p *ui.Painter, rect ui.Rect) {
			p.Clip(rect, 0, func() {
				if s.HasSelection {
					sx := rect.X + s.colOffset(s.Selection.TX) - s.ScrollX
					sy := rect.Y + s.rowOffset(s.Selection.TY) - s.ScrollY
					sw := (s.colOffset(s.Selection.BX) + s.colSize(s.Selection.BX) - bw) - s.colOffset(s.Selection.TX)
					sh := (s.rowOffset(s.Selection.BY) + s.rowSize(s.Selection.BY) - bw) - s.rowOffset(s.Selection.TY)
					selRect := ui.Rect{X: sx, Y: sy, W: sw, H: sh}
					p.Fill(selRect, pal.SelectionBg, 0)
					p.Stroke(selRect, pal.SelectionBorder, 0, max(1, bw))
				}
				if s.HasAnchor {
					ax := rect.X + s.colOffset(s.Anchor.Col) - s.ScrollX
					ay := rect.Y + s.rowOffset(s.Anchor.Row) - s.ScrollY
					aw := s.colSize(s.Anchor.Col) - bw
					ah := s.rowSize(s.Anchor.Row) - bw
					p.Stroke(ui.Rect{X: ax, Y: ay, W: aw, H: ah}, pal.AnchorBorder, 0, max(2, bw))
				}
				if hasCurCell {
					mx := rect.X + s.colOffset(curCellCol) - s.ScrollX
					my := rect.Y + s.rowOffset(curCellRow) - s.ScrollY
					mw := s.colSize(curCellCol) - bw
					mh := s.rowSize(curCellRow) - bw
					p.Stroke(ui.Rect{X: mx, Y: my, W: mw, H: mh}, pal.CurrentMatchBorder, 0, max(2, bw))
				}
				const shadowSize float32 = 6
				if s.ScrollY > 0 {
					p.FillGradient(ui.Rect{X: rect.X, Y: rect.Y, W: rect.W, H: shadowSize}, ui.LinearGradient{
						From:  pal.Shadow,
						To:    pal.Shadow.Alpha(0),
						Angle: 180,
					}, 0)
				}
				if s.ScrollX > 0 {
					p.FillGradient(ui.Rect{X: rect.X, Y: rect.Y, W: shadowSize, H: rect.H}, ui.LinearGradient{
						From:  pal.Shadow,
						To:    pal.Shadow.Alpha(0),
						Angle: 90,
					}, 0)
				}
			})
		})

		// 2. Sticky Row Header Pane
		curRowNum := -1
		rowHead := ui.Box(c).Absolute().Left(0).Top(hh).Width(rhw).Bottom(0).Clip().
			Background(pal.Border).BorderWidth(0, bw, 0, 0).BorderColor(pal.Border)
		rowHead.Children(func() {
			for r := firstRow; r <= lastRow; r++ {
				y := s.rowOffset(r) - s.ScrollY
				h := s.rowSize(r) - bw
				c.Key(rowHeaderKey(r))
				full := s.IsRowFullSelected(r)
				bg := rowHeaderBg(pal, r)
				fg := theme.TextMuted
				if full {
					bg = pal.FullSelectedBg
					fg = pal.FullSelectedText
				}
				if cfg.MatchAt != nil {
					if matched, current := cfg.MatchAt(MatchRowNumber, r, -1); current {
						bg = pal.CurrentMatchBg.Over(bg)
						fg = theme.Text
						curRowNum = r
					} else if matched && !full {
						bg = pal.MatchBg.Over(bg)
						fg = theme.Text
					}
				}
				cell := ui.Row(c).Absolute().Left(0).Top(y).Width(rhw-bw).Height(h).
					Center().Padding(0, 4).Clip().Background(bg)
				cell.Children(func() {
					ui.Text(c, strconv.Itoa(r+1)).FontSize(12).TextColor(fg).SingleLine()
				})
			}
		})
		rowHead.DrawOver(func(p *ui.Painter, rect ui.Rect) {
			p.Clip(rect, 0, func() {
				if s.HasSelection {
					sy := rect.Y + s.rowOffset(s.Selection.TY) - s.ScrollY
					sh := (s.rowOffset(s.Selection.BY) + s.rowSize(s.Selection.BY) - bw) - s.rowOffset(s.Selection.TY)
					selRect := ui.Rect{X: rect.X, Y: sy, W: rect.W, H: sh}
					if !(s.Selection.TX == 0 && s.Selection.BX == s.colCount-1) {
						p.Fill(selRect, pal.HeaderSelectionBg, 0)
					}
					p.Stroke(selRect, pal.SelectionBorder, 0, max(1, bw))
				}
				if curRowNum >= 0 {
					my := rect.Y + s.rowOffset(curRowNum) - s.ScrollY
					mh := s.rowSize(curRowNum) - bw
					p.Stroke(ui.Rect{X: rect.X, Y: my, W: rect.W, H: mh}, pal.CurrentMatchBorder, 0, max(2, bw))
				}
				resRow := s.hover.rowResizer
				if s.drag.kind == dragResizeRow {
					resRow = s.drag.resizeIdx
				}
				if resRow >= 0 && resRow < s.rowCount {
					ey := rect.Y + s.rowOffset(resRow) + s.rowSize(resRow) - bw/2 - s.ScrollY
					barW := min(float32(16), rect.W*0.7)
					bx := rect.X + (rect.W-barW)/2
					p.Fill(ui.Rect{X: bx, Y: ey - 4, W: barW, H: 2}, pal.ResizeIndicator, 1)
					p.Fill(ui.Rect{X: bx, Y: ey + 2, W: barW, H: 2}, pal.ResizeIndicator, 1)
				}
			})
		})

		// 3. Sticky Column Header Pane
		curHeaderCol := -1
		colHead := ui.Box(c).Absolute().Left(rhw).Top(0).Right(0).Height(hh).Clip().
			Background(pal.Border).BorderWidth(0, 0, bw, 0).BorderColor(pal.Border)
		colHead.Children(func() {
			for col := firstCol; col <= lastCol; col++ {
				x := s.colOffset(col) - s.ScrollX
				w := s.colSize(col) - bw
				colDef := cfg.Columns[col]
				c.Key(colHeaderKey(col))

				full := s.IsColFullSelected(col)
				bg := pal.HeaderBg
				fg := theme.Text
				iconColor := theme.TextMuted
				sortColor := theme.TextMuted.Alpha(0.55)
				isSorted := cfg.Sort.Col == col && cfg.Sort.Dir != SortNone
				if isSorted {
					sortColor = theme.Text
				}
				if full {
					bg = pal.FullSelectedBg
					fg = pal.FullSelectedText
					iconColor = pal.FullSelectedText.Alpha(0.85)
					sortColor = pal.FullSelectedText
				}
				if cfg.MatchAt != nil {
					if matched, current := cfg.MatchAt(MatchHeader, -1, col); current {
						bg = pal.CurrentMatchBg.Over(bg)
						curHeaderCol = col
					} else if matched && !full {
						bg = pal.MatchBg.Over(bg)
					}
				}

				headCell := ui.Row(c).Absolute().Left(x).Top(0).Width(w).Height(hh-bw).
					Padding(0, 6).Gap(4).AlignItems(ui.Center).Clip().Background(bg)
				headCell.Children(func() {
					ui.Text(c, colDef.Name).FontSize(12).FontWeight(500).TextColor(fg).
						SingleLine().Grow(1).MinWidth(0)
					if colDef.Icon != nil {
						ui.Icon(c, colDef.Icon).FontSize(13).TextColor(iconColor).
							Shrink(0).Tooltip(colDef.Type)
					}
					sortIcon := iconCaretSort
					if cfg.Sort.Col == col {
						switch cfg.Sort.Dir {
						case SortAsc:
							sortIcon = iconTriangleUp
						case SortDesc:
							sortIcon = iconTriangleDown
						}
					}
					sortCol := col
					sortBtn := ui.ButtonBase(c).Size(18, 18).Radius(3).Center().Shrink(0).
						Label("Sort " + colDef.Name).Tooltip("Sort " + colDef.Name).
						OnClick(func() {
							if cfg.OnSort != nil {
								cfg.OnSort(sortCol)
							}
						})
					if sortBtn.Hovered() {
						sortBtn.Background(theme.SurfaceHover.Alpha(0.5))
					}
					sortBtn.Children(func() {
						ui.Icon(c, sortIcon).FontSize(13).TextColor(sortColor)
					})
				})
			}
		})
		colHead.DrawOver(func(p *ui.Painter, rect ui.Rect) {
			p.Clip(rect, 0, func() {
				if s.HasSelection {
					sx := rect.X + s.colOffset(s.Selection.TX) - s.ScrollX
					sw := (s.colOffset(s.Selection.BX) + s.colSize(s.Selection.BX) - bw) - s.colOffset(s.Selection.TX)
					selRect := ui.Rect{X: sx, Y: rect.Y, W: sw, H: rect.H}
					if !(s.Selection.TY == 0 && s.Selection.BY == s.rowCount-1) {
						p.Fill(selRect, pal.HeaderSelectionBg, 0)
					}
					p.Stroke(selRect, pal.SelectionBorder, 0, max(1, bw))
				}
				if curHeaderCol >= 0 {
					mx := rect.X + s.colOffset(curHeaderCol) - s.ScrollX
					mw := s.colSize(curHeaderCol) - bw
					p.Stroke(ui.Rect{X: mx, Y: rect.Y, W: mw, H: rect.H}, pal.CurrentMatchBorder, 0, max(2, bw))
				}
				resCol := s.hover.colResizer
				if s.drag.kind == dragResizeCol {
					resCol = s.drag.resizeIdx
				}
				if resCol >= 0 && resCol < s.colCount {
					ex := rect.X + s.colOffset(resCol) + s.colSize(resCol) - bw/2 - s.ScrollX
					barH := min(float32(16), rect.H*0.7)
					by := rect.Y + (rect.H-barH)/2
					p.Fill(ui.Rect{X: ex - 4, Y: by, W: 2, H: barH}, pal.ResizeIndicator, 1)
					p.Fill(ui.Rect{X: ex + 2, Y: by, W: 2, H: barH}, pal.ResizeIndicator, 1)
				}
			})
		})

		// 4. Corner Cell
		ui.Box(c).Absolute().Left(0).Top(0).Width(rhw).Height(hh).
			Background(pal.HeaderBg).
			BorderWidth(0, bw, bw, 0).BorderColor(pal.Border).
			Label("Select all")
	})

	root.DrawOver(func(p *ui.Painter, rect ui.Rect) {
		vBar, hBar := s.scrollbars(theme)
		if vBar.Scrolls() && (root.Hovered() || s.hover.scrollV || s.drag.kind == dragScrollV) {
			vBar.Box.X += rect.X
			vBar.Box.Y += rect.Y
			p.Scrollbar(vBar, ui.ScrollbarState{
				Hovered:  s.hover.scrollV,
				Dragging: s.drag.kind == dragScrollV,
			})
		}
		if hBar.Scrolls() && (root.Hovered() || s.hover.scrollH || s.drag.kind == dragScrollH) {
			hBar.Box.X += rect.X
			hBar.Box.Y += rect.Y
			p.Scrollbar(hBar, ui.ScrollbarState{
				Hovered:  s.hover.scrollH,
				Dragging: s.drag.kind == dragScrollH,
			})
		}
	})

	return root
}

func cellRowBg(pal Palette, row int) ui.Color {
	switch (row + 1) % 6 {
	case 3:
		return pal.Nth6n3Bg
	case 0:
		return pal.Nth6n6Bg
	default:
		return pal.CellBg
	}
}

func rowHeaderBg(pal Palette, row int) ui.Color {
	switch (row + 1) % 6 {
	case 3:
		return pal.Nth6n3Bg
	case 0:
		return pal.Nth6n6Bg
	default:
		return pal.HeaderBg
	}
}
