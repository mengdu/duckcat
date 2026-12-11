package result

import (
	"duckcat/internal/components/datagrid"
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/lucide"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

type columnPickerKey string
type columnPickerItemKey int

func (s *State) orderedCol(pos int) int {
	if s.QueryResult == nil || pos < 0 || pos >= len(s.QueryResult.Fields) {
		return -1
	}
	if len(s.colOrder) == len(s.QueryResult.Fields) {
		return s.colOrder[pos]
	}
	return pos
}

func (s *State) ensureVisibleColumns() {
	if s.QueryResult == nil || len(s.QueryResult.Fields) == 0 {
		s.visibleCols = nil
		s.visibleGridCols = nil
		s.dispColByOrig = nil
		return
	}
	n := len(s.QueryResult.Fields)
	if len(s.hiddenCols) > 0 && len(s.hiddenCols) != n {
		s.hiddenCols = nil
	}
	if len(s.colOrder) > 0 && len(s.colOrder) != n {
		s.colOrder = nil
	}
	if len(s.hiddenCols) == 0 && len(s.colOrder) == 0 {
		if len(s.visibleCols) == n && len(s.visibleGridCols) == len(s.Columns) && s.dispColByOrig == nil {
			return
		}
		s.rebuildVisibleSlices()
		return
	}
	if s.visibleCols != nil && len(s.dispColByOrig) == n {
		return
	}
	s.rebuildVisibleSlices()
}

func (s *State) rebuildVisibleSlices() {
	if s.QueryResult == nil || len(s.QueryResult.Fields) == 0 {
		s.visibleCols = nil
		s.visibleGridCols = nil
		s.dispColByOrig = nil
		return
	}
	n := len(s.QueryResult.Fields)
	if len(s.hiddenCols) == 0 && len(s.colOrder) == 0 {
		cols := make([]int, n)
		for i := range cols {
			cols[i] = i
		}
		s.visibleCols = cols
		s.visibleGridCols = s.Columns
		s.dispColByOrig = nil
		return
	}

	// Keep slices non-nil even when 0 columns are visible so ensureVisibleColumns
	// hits its fast path on subsequent frames.
	visible := make([]int, 0, n)
	gridCols := make([]datagrid.ColumnDef, 0, len(s.Columns))
	dispByOrig := make([]int, n)
	for i := range dispByOrig {
		dispByOrig[i] = -1
	}
	for pos := range n {
		origCol := s.orderedCol(pos)
		if origCol < 0 || origCol >= n {
			continue
		}
		if len(s.hiddenCols) == n && s.hiddenCols[origCol] {
			continue
		}
		dispByOrig[origCol] = len(visible)
		visible = append(visible, origCol)
		if origCol < len(s.Columns) {
			gridCols = append(gridCols, s.Columns[origCol])
		}
	}
	s.visibleCols = visible
	s.visibleGridCols = gridCols
	s.dispColByOrig = dispByOrig
}

// IsColumnVisible reports whether original result field index origCol is shown.
func (s *State) IsColumnVisible(origCol int) bool {
	if s.QueryResult == nil || origCol < 0 || origCol >= len(s.QueryResult.Fields) {
		return false
	}
	if len(s.hiddenCols) == 0 {
		return true
	}
	if origCol >= len(s.hiddenCols) {
		return true
	}
	return !s.hiddenCols[origCol]
}

// VisibleColumnCount returns the number of currently visible columns.
func (s *State) VisibleColumnCount() int {
	s.ensureVisibleColumns()
	return len(s.visibleCols)
}

// HasCustomColumnOrder reports whether columns have been reordered from the query order.
func (s *State) HasCustomColumnOrder() bool {
	return len(s.colOrder) > 0
}

func (s *State) columnDisplayName(origCol int) string {
	if origCol >= 0 && origCol < len(s.Columns) && s.Columns[origCol].Name != "" {
		return s.Columns[origCol].Name
	}
	if s.QueryResult != nil && origCol >= 0 && origCol < len(s.QueryResult.Fields) && s.QueryResult.Fields[origCol].Name != "" {
		return s.QueryResult.Fields[origCol].Name
	}
	return fmt.Sprintf("Column %d", origCol+1)
}

func (s *State) sourceCol(dispCol int) int {
	s.ensureVisibleColumns()
	if dispCol < 0 || dispCol >= len(s.visibleCols) {
		return -1
	}
	return s.visibleCols[dispCol]
}

func (s *State) displayColOf(origCol int) int {
	if s.QueryResult == nil || origCol < 0 || origCol >= len(s.QueryResult.Fields) {
		return -1
	}
	s.ensureVisibleColumns()
	if len(s.dispColByOrig) == 0 {
		return origCol
	}
	if origCol >= len(s.dispColByOrig) {
		return -1
	}
	return s.dispColByOrig[origCol]
}

func (s *State) snapshotVisibleColumnWidths() {
	if s.QueryResult == nil || len(s.Columns) == 0 {
		return
	}
	s.ensureVisibleColumns()
	if len(s.savedColWidths) != len(s.Columns) {
		s.savedColWidths = make([]float32, len(s.Columns))
		for i, col := range s.Columns {
			s.savedColWidths[i] = col.DefaultWidth
		}
	}
	for dispCol, origCol := range s.visibleCols {
		if origCol >= 0 && origCol < len(s.savedColWidths) {
			if w, ok := s.Grid.ColumnWidth(dispCol); ok {
				s.savedColWidths[origCol] = w
			}
		}
	}
}

func (s *State) commitColumnVisibility() {
	s.colVisSeq++
	s.rebuildVisibleSlices()
	widths := make([]float32, len(s.visibleCols))
	for dispCol, origCol := range s.visibleCols {
		var w float32
		if origCol >= 0 && origCol < len(s.savedColWidths) {
			w = s.savedColWidths[origCol]
		} else if origCol >= 0 && origCol < len(s.Columns) {
			w = s.Columns[origCol].DefaultWidth
		}
		widths[dispCol] = w
	}
	s.Grid.ClearSelection()
	s.Grid.SetColumnWidths(widths)
	s.Find.inSelection = false
	s.Find.hasScope = false
}

// ToggleColumn toggles visibility of original result field index origCol.
func (s *State) ToggleColumn(origCol int) {
	s.SetColumnVisible(origCol, !s.IsColumnVisible(origCol))
}

// SetColumnVisible sets whether original result field index origCol is displayed.
func (s *State) SetColumnVisible(origCol int, visible bool) {
	if s.QueryResult == nil || origCol < 0 || origCol >= len(s.QueryResult.Fields) {
		return
	}
	if s.IsColumnVisible(origCol) == visible {
		return
	}
	s.snapshotVisibleColumnWidths()
	n := len(s.QueryResult.Fields)
	if len(s.hiddenCols) != n {
		s.hiddenCols = make([]bool, n)
	}
	s.hiddenCols[origCol] = !visible
	if visible && !slices.Contains(s.hiddenCols, true) {
		s.hiddenCols = nil
	}
	s.commitColumnVisibility()
}

// ShowAllColumns makes every result column visible.
func (s *State) ShowAllColumns() {
	if s.QueryResult == nil || len(s.hiddenCols) == 0 {
		return
	}
	s.snapshotVisibleColumnWidths()
	s.hiddenCols = nil
	s.commitColumnVisibility()
}

// HideAllColumns hides every result column.
func (s *State) HideAllColumns() {
	if s.QueryResult == nil || len(s.QueryResult.Fields) == 0 {
		return
	}
	s.ensureVisibleColumns()
	if len(s.visibleCols) == 0 {
		return
	}
	s.snapshotVisibleColumnWidths()
	n := len(s.QueryResult.Fields)
	if len(s.hiddenCols) != n {
		s.hiddenCols = make([]bool, n)
	}
	for i := range s.hiddenCols {
		s.hiddenCols[i] = true
	}
	s.commitColumnVisibility()
}

// MoveColumn moves the column at picker position fromPos before toPos.
func (s *State) MoveColumn(fromPos, toPos int) {
	if s.QueryResult == nil {
		return
	}
	n := len(s.QueryResult.Fields)
	if fromPos < 0 || fromPos >= n || toPos < 0 || toPos > n {
		return
	}
	if toPos == fromPos || toPos == fromPos+1 {
		return
	}
	s.snapshotVisibleColumnWidths()
	if len(s.colOrder) != n {
		s.colOrder = make([]int, n)
		for i := range s.colOrder {
			s.colOrder[i] = i
		}
	}
	moved := s.colOrder[fromPos]
	target := toPos
	if fromPos < toPos {
		target--
	}
	s.colOrder = append(s.colOrder[:fromPos], s.colOrder[fromPos+1:]...)
	s.colOrder = slices.Insert(s.colOrder, target, moved)

	identity := true
	for i, orig := range s.colOrder {
		if orig != i {
			identity = false
			break
		}
	}
	if identity {
		s.colOrder = nil
	}
	s.commitColumnVisibility()
}

// ResetColumnOrder restores the original query column order while preserving visibility.
func (s *State) ResetColumnOrder() {
	if len(s.colOrder) == 0 {
		return
	}
	s.snapshotVisibleColumnWidths()
	s.colOrder = nil
	s.commitColumnVisibility()
}

// CloseColumnPicker closes the column visibility dropdown without resetting state.
func (s *State) CloseColumnPicker() {
	s.colPickerOpen = false
	s.colPickerFocusReq = false
}

// ResetColumnVisibility restores default visibility and order for all columns and closes the picker.
func (s *State) ResetColumnVisibility() {
	s.colPickerOpen = false
	s.colPickerQuery = ""
	s.colPickerFocusReq = false
	s.colPickerList = ui.ListState{}
	hadChange := len(s.hiddenCols) > 0 || len(s.colOrder) > 0
	s.hiddenCols = nil
	s.colOrder = nil
	s.dispColByOrig = nil
	s.savedColWidths = nil
	if !hadChange {
		return
	}
	s.colVisSeq++
	s.rebuildVisibleSlices()
	widths := make([]float32, len(s.visibleGridCols))
	for i, col := range s.visibleGridCols {
		widths[i] = col.DefaultWidth
	}
	s.Grid.ClearSelection()
	s.Grid.SetColumnWidths(widths)
	s.Find.inSelection = false
	s.Find.hasScope = false
}

type filteredColumn struct {
	origCol   int
	positions []int
}

func isColumnFuzzyBoundary(s string, i int) bool {
	prev, _ := utf8.DecodeLastRuneInString(s[:i])
	cur, _ := utf8.DecodeRuneInString(s[i:])
	switch prev {
	case '/', '_', '-', '.', ' ':
		return true
	}
	return unicode.IsLower(prev) && unicode.IsUpper(cur)
}

func scoreColumnFuzzyPositions(s string, pos []int) int {
	total := 0
	for n, p := range pos {
		total += 10
		if p == 0 || isColumnFuzzyBoundary(s, p) {
			total += 12
		}
		if n > 0 {
			_, prevSize := utf8.DecodeRuneInString(s[pos[n-1]:])
			if pos[n-1]+prevSize == p {
				total += 15
			}
		}
		if n == 0 && p == 0 {
			total += 10
		}
	}
	return total
}

func fuzzyMatchColumnPositions(text, query string) ([]int, bool) {
	var qRunes []rune
	for _, r := range query {
		if !unicode.IsSpace(r) {
			qRunes = append(qRunes, unicode.ToLower(r))
		}
	}
	if len(qRunes) == 0 {
		return nil, true
	}

	qi := 0
	for i := 0; i < len(text) && qi < len(qRunes); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if size <= 0 {
			break
		}
		if unicode.ToLower(r) == qRunes[qi] {
			qi++
		}
		i += size
	}
	if qi < len(qRunes) {
		return nil, false
	}

	pos := make([]int, len(qRunes))
	k := len(qRunes) - 1
	for i := len(text); i > 0 && k >= 0; {
		r, size := utf8.DecodeLastRuneInString(text[:i])
		if size <= 0 {
			break
		}
		i -= size
		if unicode.ToLower(r) == qRunes[k] {
			pos[k] = i
			k--
		}
	}
	if k >= 0 {
		return nil, false
	}

	total := scoreColumnFuzzyPositions(text, pos)
	pulled := slices.Clone(pos)
	moved := false
	for n := 1; n < len(qRunes); n++ {
		_, prevSize := utf8.DecodeRuneInString(text[pulled[n-1]:])
		next := pulled[n-1] + prevSize
		if next >= pulled[n] {
			continue
		}
		if r, size := utf8.DecodeRuneInString(text[next:]); size > 0 && unicode.ToLower(r) == qRunes[n] {
			pulled[n] = next
			moved = true
		}
	}
	if moved {
		if scoreColumnFuzzyPositions(text, pulled) > total {
			pos = pulled
		}
	}
	return pos, true
}

func columnMatchSpans(text string, positions []int, normal, accent ui.Color) []ui.Span {
	if len(positions) == 0 {
		return []ui.Span{{Text: text, Color: normal}}
	}
	out := make([]ui.Span, 0, 4)
	k := 0
	for i, r := range text {
		for k < len(positions) && positions[k] < i {
			k++
		}
		on := k < len(positions) && positions[k] == i
		if n := len(out); n > 0 && (out[n-1].Weight == 650) == on {
			out[n-1].Text += string(r)
			continue
		}
		sp := ui.Span{Text: string(r), Color: normal}
		if on {
			sp.Color, sp.Weight = accent, 650
		}
		out = append(out, sp)
	}
	return out
}

func (a *Module) columnsMenuButton(c *ui.Context, tab *Document) {
	res := tab.QueryResult
	if res == nil || len(res.Fields) == 0 {
		return
	}
	tab.ensureVisibleColumns()
	totalCount := len(res.Fields)
	visibleCount := len(tab.visibleCols)
	hasHidden := visibleCount < totalCount

	t := c.Theme()
	p := a.CurrentPalette()

	tip := "Show, hide, or reorder columns"
	btnLabel := "Columns"
	if hasHidden {
		tip = fmt.Sprintf("Columns (%d of %d visible)", visibleCount, totalCount)
		btnLabel = fmt.Sprintf("Columns (%d/%d)", visibleCount, totalCount)
	}

	btn := ui.ButtonBase(c.Key(columnPickerKey(tab.ID))).Bind(&tab.colPickerHandle).
		Height(20).Padding(0, 6).Gap(4).Radius(t.Radius).
		AlignItems(ui.Center).Shrink(0).
		Label("Columns").Tooltip(tip).
		OnClick(func() {
			tab.colPickerOpen = !tab.colPickerOpen
			if tab.colPickerOpen {
				tab.colPickerQuery = ""
				tab.colPickerFocusReq = true
				tab.colPickerList.ScrollTo(0, ui.Start)
			}
		})

	col := p.Muted
	switch {
	case hasHidden:
		col = p.Accent
		if tab.colPickerOpen || btn.Pressed() || btn.Hovered() {
			btn.Background(p.Accent.Alpha(0.24))
		} else {
			btn.Background(p.Accent.Alpha(0.16))
		}
	case tab.colPickerOpen:
		btn.Background(p.Active)
		col = p.Text
	case btn.Pressed():
		btn.Background(t.SurfacePressed)
		col = p.Text
	case btn.Hovered():
		btn.Background(t.SurfaceHover)
		col = p.Text
	}

	btn.Children(func() {
		ui.Icon(c, lucide.IconListChecks).FontSize(12).TextColor(col).Shrink(0)
		txt := ui.Text(c, btnLabel).FontSize(11).FontWeight(500).TextColor(col).SingleLine()
		if hasHidden {
			txt.FontFeatures("tnum")
		}
		ui.Icon(c, lucide.IconChevronDown).FontSize(10).TextColor(col).Shrink(0)
	})

	ui.PopoverBase(c, btn, &tab.colPickerOpen, func(panel ui.Element) {
		const (
			maxPanelH float32 = 380
			headerH   float32 = 30
			searchH   float32 = 32
			rowH      float32 = 28
			listPadY  float32 = 4
			edgePad   float32 = 12
		)
		pad := t.Space(1)
		panelCap := maxPanelH
		_, winH := c.Size()
		tb := tab.colPickerHandle.Bounds(c)
		if winH > 0 && tb.H > 0 {
			below := winH - (tb.Y + tb.H) - pad - edgePad
			above := tb.Y - pad - edgePad
			if avail := max(below, above); avail > 0 {
				panelCap = min(panelCap, avail)
			}
		}

		frosted.StylePanel(panel)
		panel.AttachTo(btn, ui.AnchorBottomEnd, ui.AnchorTopEnd).
			Margin(pad, 0, 0, 0).
			Width(280).MaxHeight(maxPanelH).Clip().
			Radius(t.Radius+4).Background(t.Background).Border(1, t.Border).
			Shadow(0, 6, 20, 0, ui.RGBA(0, 0, 0, 0.18))

		ui.Column(c).FillWidth().Children(func() {
			// Pinned header: Columns title on left; Reset Order, Show All, Hide All icons, and count on right.
			ui.Row(c).Height(headerH).FillWidth().Padding(0, 10).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, "Columns").FontSize(12).FontWeight(600).TextColor(t.Text).SingleLine()
				ui.Box(c).Grow(1).MinWidth(0)

				headerIconAction := func(icon *ui.SVG, label, tip string, disabled bool, onClick func()) {
					b := ui.ButtonBase(c).Size(20, 20).Radius(4).Center().
						Disabled(disabled).Label(label).Tooltip(tip).OnClick(onClick)
					fg := p.Muted
					if disabled {
						fg = t.TextMuted.Alpha(0.35)
					} else if b.Pressed() {
						b.Background(t.SurfacePressed)
						fg = t.Text
					} else if b.Hovered() {
						b.Background(t.SurfaceHover)
						fg = t.Text
					}
					b.Children(func() {
						ui.Icon(c, icon).FontSize(12.5).TextColor(fg)
					})
				}
				if tab.HasCustomColumnOrder() {
					headerIconAction(lucide.IconRotateCcw, "Reset Order", "Reset Column Order", false, tab.ResetColumnOrder)
				}
				headerIconAction(lucide.IconEye, "Show All", "Show All Columns", visibleCount == totalCount, tab.ShowAllColumns)
				headerIconAction(lucide.IconEyeOff, "Hide All", "Hide All Columns", visibleCount == 0, tab.HideAllColumns)

				ui.Text(c, fmt.Sprintf("%d/%d", visibleCount, totalCount)).
					FontSize(11).TextColor(t.TextMuted).FontFeatures("tnum").
					Margin(0, 0, 0, 2).SingleLine().Shrink(0)
			})

			ui.Box(c).FillWidth().Height(1).Background(t.Border).Shrink(0)

			// Pinned search row for fuzzy column filtering.
			ui.Row(c).Height(searchH).FillWidth().Padding(0, 10).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Icon(c, lucide.IconSearch).FontSize(12.5).TextColor(p.Muted).Shrink(0)
				in := ui.TextInputBase(c.Key("columns-search-input"), &tab.colPickerQuery).
					Grow(1).MinWidth(0).FontSize(12).
					Placeholder("Search columns...").PlaceholderColor(p.Placeholder).
					FocusRing(false).Label("Search columns")
				if tab.colPickerFocusReq {
					tab.colPickerFocusReq = false
					in.Focus()
				}
				in.OnTextKey(func(k ui.TextKey) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						tab.colPickerOpen = false
						tab.colPickerHandle.Focus(c)
						return true
					}
					return false
				})
				if tab.colPickerQuery != "" {
					clr := ui.ButtonBase(c).Size(18, 18).Radius(3).Center().Shrink(0).
						Label("Clear column search").Tooltip("Clear search").
						OnClick(func() {
							tab.colPickerQuery = ""
							tab.colPickerFocusReq = true
						})
					if clr.Pressed() {
						clr.Background(t.SurfacePressed)
					} else if clr.Hovered() {
						clr.Background(t.SurfaceHover)
					}
					clr.Children(func() {
						ui.Icon(c, lucide.IconX).FontSize(11).TextColor(p.Muted)
					})
				}
			})

			ui.Box(c).FillWidth().Height(1).Background(t.Border).Shrink(0)

			// Filter columns while preserving current display order.
			query := strings.TrimSpace(tab.colPickerQuery)
			filtered := make([]filteredColumn, 0, totalCount)
			for pos := range totalCount {
				origCol := tab.orderedCol(pos)
				if origCol < 0 || origCol >= totalCount {
					continue
				}
				if query == "" {
					filtered = append(filtered, filteredColumn{origCol: origCol})
					continue
				}
				displayName := tab.columnDisplayName(origCol)
				if positions, ok := fuzzyMatchColumnPositions(displayName, query); ok {
					filtered = append(filtered, filteredColumn{origCol: origCol, positions: positions})
				}
			}

			if len(filtered) == 0 {
				ui.Box(c).FillWidth().Height(64).Center().Children(func() {
					ui.Text(c, "No matching columns").FontSize(12).TextColor(t.TextMuted)
				})
				return
			}

			canReorder := query == "" && totalCount > 1
			chromeH := 2 + headerH + 1 + searchH + 1
			maxListH := max(rowH+2*listPadY, panelCap-chromeH)
			listH := min(maxListH, float32(len(filtered))*rowH+2*listPadY)

			tab.colPickerList.RowHeight = rowH
			tab.colPickerList.Key = func(i int) any {
				if i >= 0 && i < len(filtered) {
					return columnPickerItemKey(filtered[i].origCol)
				}
				return i
			}
			tab.colPickerList.Label = func(i int) string {
				if i >= 0 && i < len(filtered) {
					return tab.columnDisplayName(filtered[i].origCol)
				}
				return ""
			}
			if canReorder {
				tab.colPickerList.Reorder = func(rows []int, to int) {
					if len(rows) > 0 {
						tab.MoveColumn(rows[0], to)
					}
				}
			} else {
				tab.colPickerList.Reorder = nil
			}

			ui.List(c.Key("columns-picker-list"), &tab.colPickerList, len(filtered)).
				FillWidth().Height(listH).Padding(listPadY, 4).
				Rows(func(r ui.ListRow) {
					item := filtered[r.Index]
					origCol := item.origCol
					field := res.Fields[origCol]
					visible := tab.IsColumnVisible(origCol)
					displayName := tab.columnDisplayName(origCol)

					rowEl := ui.Row(c).FillWidth().Height(rowH).Padding(0, 6).Gap(6).Radius(4).AlignItems(ui.Center)
					if r.Hovered() {
						rowEl.Background(t.SurfaceHover)
					}
					rowEl.Children(func() {
						grip := ui.Box(c).Size(14, 18).Center().Shrink(0)
						gripColor := p.Muted.Alpha(0.25)
						if canReorder {
							grip.Cursor(ui.CursorGrab)
							gripColor = p.Muted.Alpha(0.75)
						}
						grip.Children(func() {
							ui.Icon(c, lucide.IconGripVertical).FontSize(12).TextColor(gripColor)
						})

						toggle := ui.ButtonBase(c).Grow(1).FillHeight().MinWidth(0).Gap(6).
							AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).
							Role(ui.RoleCheckBox).Checked(visible).Label(displayName).
							OnClick(func() { tab.ToggleColumn(origCol) })
						toggle.Children(func() {
							box := ui.Box(c).Size(14, 14).Radius(3).Center().Shrink(0)
							if visible {
								box.Background(t.Accent).Children(func() {
									ui.Icon(c, lucide.IconCheck).FontSize(10).TextColor(t.AccentText)
								})
							} else {
								box.Background(t.Surface).Border(1, t.Border.Mix(t.Text, 0.25))
							}

							textCol := t.Text
							if !visible {
								textCol = t.TextMuted
							}
							if len(item.positions) > 0 {
								ui.RichText(c, columnMatchSpans(displayName, item.positions, textCol, p.Accent)...).
									FontSize(12).SingleLine().Shrink(1).MinWidth(0)
							} else {
								ui.Text(c, displayName).FontSize(12).TextColor(textCol).
									SingleLine().Shrink(1).MinWidth(0)
							}

							if field.Type != "" {
								typeCol := p.Faint
								if typeCol.A == 0 {
									typeCol = t.TextMuted.Alpha(0.65)
								}
								shortType, _ := formatCompactColumnType(field.Type, 40)
								ui.Text(c, shortType).FontSize(10.5).TextColor(typeCol).
									SingleLine().Shrink(3).MinWidth(0)
							}
							ui.Box(c).Grow(1).MinWidth(0)
						})
					})
				})
		})
	})
}

func (a *Module) resultNoVisibleColumnsView(c *ui.Context, tab *Document) {
	t := c.Theme()
	ui.Column(c).Fill().Center().Gap(8).Children(func() {
		ui.Text(c, "No columns visible").FontSize(13).TextColor(t.TextMuted)
		ui.Button(c, "Show All Columns").Height(26).Padding(0, 10).OnClick(func() {
			tab.ShowAllColumns()
		})
	})
}
