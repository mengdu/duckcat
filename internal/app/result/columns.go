package result

import (
	"duckcat/internal/components/datagrid"
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/lucide"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
)

type columnPickerKey string
type columnPickerItemKey int

func (s *State) ensureVisibleColumns() {
	if s.QueryResult == nil || len(s.QueryResult.Fields) == 0 {
		s.visibleCols = nil
		s.visibleGridCols = nil
		return
	}
	n := len(s.QueryResult.Fields)
	if len(s.hiddenCols) > 0 && len(s.hiddenCols) != n {
		s.hiddenCols = nil
	}
	if len(s.hiddenCols) == 0 {
		if len(s.visibleCols) == n && len(s.visibleGridCols) == len(s.Columns) {
			return
		}
		s.rebuildVisibleSlices()
		return
	}
	if s.visibleCols != nil {
		return
	}
	s.rebuildVisibleSlices()
}

func (s *State) rebuildVisibleSlices() {
	if s.QueryResult == nil || len(s.QueryResult.Fields) == 0 {
		s.visibleCols = nil
		s.visibleGridCols = nil
		return
	}
	n := len(s.QueryResult.Fields)
	if len(s.hiddenCols) == 0 {
		cols := make([]int, n)
		for i := range cols {
			cols[i] = i
		}
		s.visibleCols = cols
		s.visibleGridCols = s.Columns
		return
	}

	// Keep slices non-nil even when 0 columns are visible so ensureVisibleColumns
	// hits its fast path on subsequent frames.
	visible := make([]int, 0, n)
	gridCols := make([]datagrid.ColumnDef, 0, len(s.Columns))
	for i := range n {
		if s.hiddenCols[i] {
			continue
		}
		visible = append(visible, i)
		if i < len(s.Columns) {
			gridCols = append(gridCols, s.Columns[i])
		}
	}
	s.visibleCols = visible
	s.visibleGridCols = gridCols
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
	if len(s.hiddenCols) == 0 {
		return origCol
	}
	idx, ok := slices.BinarySearch(s.visibleCols, origCol)
	if !ok {
		return -1
	}
	return idx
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

// CloseColumnPicker closes the column visibility dropdown without resetting state.
func (s *State) CloseColumnPicker() {
	s.colPickerOpen = false
}

// ResetColumnVisibility restores default visibility for all columns and closes the picker.
func (s *State) ResetColumnVisibility() {
	s.colPickerOpen = false
	hadHidden := len(s.hiddenCols) > 0
	s.hiddenCols = nil
	s.savedColWidths = nil
	if !hadHidden {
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

	tip := "Show or hide columns"
	btnLabel := "Columns"
	if hasHidden {
		tip = fmt.Sprintf("Columns (%d of %d visible)", visibleCount, totalCount)
		btnLabel = fmt.Sprintf("Columns (%d/%d)", visibleCount, totalCount)
	}

	m := ui.MenuBase(c.Key(columnPickerKey(tab.ID)), &tab.colPickerOpen)
	btn := m.Trigger.Bind(&tab.colPickerHandle).Height(20).Padding(0, 6).Gap(4).Radius(t.Radius).
		AlignItems(ui.Center).Shrink(0).
		Label("Columns").Tooltip(tip)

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
		ui.Icon(c, lucide.IconEye).FontSize(12).TextColor(col).Shrink(0)
		txt := ui.Text(c, btnLabel).FontSize(11).FontWeight(500).TextColor(col).SingleLine()
		if hasHidden {
			txt.FontFeatures("tnum")
		}
		ui.Icon(c, lucide.IconChevronDown).FontSize(10).TextColor(col).Shrink(0)
	})

	m.Popup(func(panel ui.Element) {
		const (
			maxPanelH float32 = 320
			headerH   float32 = 24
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
		chromeH := 2 + 2*pad + headerH + 1 + 2*pad
		maxListH := max(48, panelCap-chromeH)

		frosted.StylePanel(panel)
		panel.AttachTo(m.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd).
			Margin(pad, 0, 0, 0).
			MinWidth(180).MaxWidth(280).MaxHeight(maxPanelH).
			Padding(pad).Radius(t.Radius+2).
			Background(t.Background).Border(1, t.Border).
			Shadow(0, 6, 20, 0, ui.RGBA(0, 0, 0, 0.18))

		m.Group(func(row ui.Element) {
			row.Height(headerH).Gap(2).Padding(0, 2).AlignItems(ui.Center).Shrink(0).Label("Column visibility actions")
			actionBtn := func(label string, disabled bool, onClick func()) {
				it := m.Item().KeepOpen().Grow(1).Basis(0).FillHeight().Center().
					Padding(0, 6).Radius(4).Disabled(disabled).Label(label)
				fg := t.Text
				if disabled {
					fg = t.TextMuted
				} else if it.Highlighted() {
					it.Background(t.Accent)
					fg = t.AccentText
				}
				it.Children(func() {
					ui.Text(c, label).FontSize(11).FontWeight(500).TextColor(fg).SingleLine()
				})
				if it.Clicked() && !disabled {
					onClick()
				}
			}
			actionBtn("Show All", visibleCount == totalCount, tab.ShowAllColumns)
			actionBtn("Hide All", visibleCount == 0, tab.HideAllColumns)
		})

		ui.Box(c).FillWidth().Height(1).Margin(pad, pad).Background(t.Border).Shrink(0)

		ui.Scroll(c.Key("columns-list-scroll")).MaxHeight(maxListH).Children(func() {
			for i, field := range res.Fields {
				c.Key(columnPickerItemKey(i))
				visible := tab.IsColumnVisible(i)
				displayName := field.Name
				var colIcon *ui.SVG
				if i < len(tab.Columns) {
					if tab.Columns[i].Name != "" {
						displayName = tab.Columns[i].Name
					}
					colIcon = tab.Columns[i].Icon
				}
				if displayName == "" {
					displayName = fmt.Sprintf("Column %d", i+1)
				}
				tipText := field.Name
				if field.Type != "" {
					if tipText != "" {
						tipText += " (" + field.Type + ")"
					} else {
						tipText = field.Type
					}
				}

				row := m.CheckItem(visible).KeepOpen().
					AlignItems(ui.Center).Padding(3, 7).Gap(6).Radius(4).Shrink(0).
					Label(displayName)
				if tipText != "" {
					row.Tooltip(tipText)
				}

				hi := row.Highlighted()
				textCol := t.Text
				iconCol := t.TextMuted
				if hi {
					row.Background(t.Accent).TextColor(t.AccentText)
					textCol = t.AccentText
					iconCol = t.AccentText.Alpha(0.85)
				} else if !visible {
					textCol = t.TextMuted
				}

				row.Children(func() {
					box := ui.Box(c).Size(14, 14).Radius(3).Center().Shrink(0)
					switch {
					case visible && hi:
						box.Background(t.AccentText.Alpha(0.22)).Border(1, t.AccentText)
					case visible:
						box.Background(t.Accent)
					case hi:
						box.Border(1, t.AccentText.Alpha(0.7))
					default:
						box.Background(t.Surface).Border(1, t.Border.Mix(t.Text, 0.25))
					}
					if visible {
						box.Children(func() {
							ui.Icon(c, lucide.IconCheck).FontSize(10).TextColor(t.AccentText)
						})
					}

					ui.Text(c, displayName).FontSize(12).TextColor(textCol).
						SingleLine().Grow(1).Shrink(1).MinWidth(0)

					if colIcon != nil {
						ui.Icon(c, colIcon).FontSize(12).TextColor(iconCol).Shrink(0)
					}
				})

				if row.Clicked() {
					tab.ToggleColumn(i)
				}
			}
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
