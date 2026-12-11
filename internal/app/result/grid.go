package result

import (
	"duckcat/internal/components/datagrid"
	"duckcat/internal/components/duckdbtypesicon"
	"duckcat/internal/db"
	"slices"

	"github.com/egoist/mygo/ui"
)

const (
	gridCellPreviewMaxRunes    = 256
	gridSamplePreviewMaxRunes  = 64
	gridTooltipPreviewMaxRunes = 500
	gridCellCacheMaxEntries    = 4096
)

func (s *State) displayCellPreview(origRow, origCol int, val any, dbType string) string {
	if val == nil {
		return "(NULL)"
	}
	key := resultCellKey(origRow, origCol)
	if s.cellPreviewCache != nil {
		if cached, ok := s.cellPreviewCache[key]; ok {
			return cached
		}
	}
	text := db.FormatDisplayCellPreview(val, dbType, gridCellPreviewMaxRunes)
	if s.cellPreviewCache == nil {
		s.cellPreviewCache = make(map[uint64]string)
	} else if len(s.cellPreviewCache) >= gridCellCacheMaxEntries {
		clear(s.cellPreviewCache)
	}
	s.cellPreviewCache[key] = text
	return text
}

func buildGridColumns(res *db.QueryResult) []datagrid.ColumnDef {
	if res == nil || len(res.Fields) == 0 {
		return nil
	}

	cols := make([]datagrid.ColumnDef, len(res.Fields))
	sampleN := min(40, len(res.Data))

	for i, field := range res.Fields {
		rule := parseColumnRender(field.Name)
		// Match QueryResultDataGridView.tsx column width calculation:
		// max(nameWidth + 13 + 15 + 25, 80) plus light sampling of row values.
		maxChars := len(rule.Name)
		headerW := float32(maxChars)*7.2 + 53
		sampleChars := 0
		samplePixels := float32(0)
		for r := range sampleN {
			if i < len(res.Data[r]) {
				text := db.FormatDisplayCellPreview(res.Data[r][i], field.Type, gridSamplePreviewMaxRunes)
				n := len(text)
				if rule.Kind == renderFont {
					width, _ := ui.ShapeText(text, ui.Font{Family: rule.Font, Size: 12}, 0).Size()
					samplePixels = max(samplePixels, width)
				}
				if n > sampleChars {
					sampleChars = n
				}
			}
		}
		sampleW := max(float32(sampleChars)*6.8, samplePixels) + 20
		w := min(max(max(headerW, sampleW), 80), 260)
		if rule.Kind == renderImage {
			w = max(min(headerW, 260), rule.Width+16)
		}
		if rule.Kind == renderProgress || rule.Kind == renderBGProgress {
			w = max(w, 140)
		}
		if rule.Kind == renderNumeric {
			w = max(w, 140)
		}
		if rule.Kind == renderRelativeTime {
			w = max(w, 150)
		}
		if rule.Kind == renderColor {
			w = max(w, 100)
		}

		align := ui.Start
		if (db.IsNumericType(field.Type) && (rule.Kind == "" || rule.Kind == renderFont || rule.Kind == renderBG)) || rule.Kind == renderNumeric || rule.Kind == renderBGProgress {
			align = ui.End
		}
		cols[i] = datagrid.ColumnDef{
			Name:         rule.Name,
			Type:         db.FormatDisplayCellPreview(field.Type, "", gridTooltipPreviewMaxRunes),
			DefaultWidth: w,
			Icon:         duckdbtypesicon.ForType(field.Type),
			Align:        align,
		}
	}
	return cols
}

func toggleGridSort(tab *State, col int) {
	if tab.Sort.Col != col || tab.Sort.Dir == datagrid.SortNone {
		tab.Sort = datagrid.SortState{Col: col, Dir: datagrid.SortDesc}
		return
	}
	if tab.Sort.Dir == datagrid.SortDesc {
		tab.Sort = datagrid.SortState{Col: col, Dir: datagrid.SortAsc}
		return
	}
	tab.Sort = datagrid.SortState{}
}

func (tab *State) ensureResultRows() {
	res := tab.QueryResult
	if res == nil {
		tab.Rows = nil
		return
	}
	if tab.appliedResultSeq == tab.Sequence &&
		tab.appliedSort == tab.Sort {
		return
	}

	tab.appliedResultSeq = tab.Sequence
	tab.appliedSort = tab.Sort

	rows := make([]int, len(res.Data))
	for i := range rows {
		rows[i] = i
	}

	if tab.Sort.Dir != datagrid.SortNone && tab.Sort.Col >= 0 && tab.Sort.Col < len(res.Fields) {
		colIdx := tab.Sort.Col
		fieldType := res.Fields[colIdx].Type
		desc := tab.Sort.Dir == datagrid.SortDesc
		slices.SortStableFunc(rows, func(aIdx, bIdx int) int {
			var va, vb any
			if colIdx < len(res.Data[aIdx]) {
				va = res.Data[aIdx][colIdx]
			}
			if colIdx < len(res.Data[bIdx]) {
				vb = res.Data[bIdx][colIdx]
			}
			return db.CompareValues(va, vb, fieldType, desc)
		})
	}

	tab.Rows = rows
}

const GridHeaderHeight float32 = 25

func (a *Module) resultGridView(c *ui.Context, tab *Document) {
	tab.ensureResultRows()
	tab.ensureVisibleColumns()
	a.syncProgressMax(tab)
	res := tab.QueryResult
	if res == nil || len(tab.Columns) == 0 {
		return
	}
	if len(tab.visibleGridCols) == 0 {
		a.resultNoVisibleColumnsView(c, tab)
		return
	}

	t := c.Theme()
	services := c.Services()
	gridPal := a.CurrentPalette().GridPalette()

	gridSort := datagrid.SortState{}
	if tab.Sort.Dir != datagrid.SortNone {
		if dispCol := tab.displayColOf(tab.Sort.Col); dispCol >= 0 {
			gridSort = datagrid.SortState{Col: dispCol, Dir: tab.Sort.Dir}
		}
	}

	datagrid.View(c, &tab.Grid, datagrid.Config{
		RowCount:         len(tab.Rows),
		Columns:          tab.visibleGridCols,
		BorderWidth:      a.BorderWidth(),
		HeaderHeight:     GridHeaderHeight,
		DefaultRowHeight: tab.renderedRowHeight(),
		ColumnResize:     true,
		RowResize:        true,
		Sort:             gridSort,
		Palette:          &gridPal,
		MatchAt:          tab.resultMatchAt,
		CellBackground: func(row, col int) (ui.Color, bool) {
			origCol := tab.sourceCol(col)
			if origCol < 0 {
				return ui.Color{}, false
			}
			return tab.columnBackground(row, origCol, t.Dark)
		},
		RenderCell: func(c *ui.Context, row, col int) {
			origCol := tab.sourceCol(col)
			if origCol < 0 || origCol >= len(res.Fields) {
				return
			}
			origRow := tab.Rows[row]
			field := res.Fields[origCol]
			var val any
			if origRow < len(res.Data) && origCol < len(res.Data[origRow]) {
				val = res.Data[origRow][origCol]
			}
			if a.renderTypedCell(c, tab, origRow, origCol, val) {
				return
			}
			text := tab.displayCellPreview(origRow, origCol, val, field.Type)
			txt := ui.Text(c, text).FontSize(12).SingleLine()
			if origCol < len(tab.renderers) && tab.renderers[origCol].Kind == renderFont {
				txt.Font(tab.renderers[origCol].Font)
			}

			base := db.BaseType(field.Type)
			switch v := val.(type) {
			case nil:
				txt.TextColor(t.TextMuted)
			case bool:
				if v {
					txt.FontWeight(500).TextColor(t.Text)
				} else {
					txt.TextColor(t.Text.Alpha(0.7))
				}
			case []byte:
				if base != "UUID" && base != "GUID" {
					txt.TextColor(t.TextMuted)
				}
			}
			if origCol < len(tab.renderers) {
				rule := tab.renderers[origCol]
				if rule.Kind == renderBG && rule.HasColor && rule.Color.A > 0 {
					txt.TextColor(backgroundTextColor(rule.Color.Over(gridPal.CellBg)))
				}
			}
		},
		OnSort: func(col int) {
			if origCol := tab.sourceCol(col); origCol >= 0 {
				toggleGridSort(tab.State, origCol)
			}
		},
		OnCellClick: func(row, col int) {
			if origCol := tab.sourceCol(col); origCol >= 0 {
				a.activateTypedCell(c, tab, row, origCol)
			}
		},
		OnCellDoubleClick: func(row, col int) {
			origCol := tab.sourceCol(col)
			if row < 0 || row >= len(tab.Rows) || origCol < 0 || origCol >= len(res.Fields) {
				return
			}
			origRow := tab.Rows[row]
			var val any
			if origRow < len(res.Data) && origCol < len(res.Data[origRow]) {
				val = res.Data[origRow][origCol]
			}
			a.OpenInspector(tab.ID, row, origCol, origRow, res.Fields[origCol], val)
		},
		OnCopy: func() {
			a.copyGridSelectionTSV(c, tab)
		},
		OnFind: func() {
			a.OpenFind(tab, "")
		},
		OnEscape: func() bool {
			if tab.Find.Open {
				a.CloseFind(c, tab)
				return true
			}
			if a.Inspector.Open && a.Inspector.tabID == tab.ID {
				a.Inspector.Open = false
				return true
			}
			return false
		},
		OnHeaderMenu: func(m *ui.Menu, col int) {
			origCol := tab.sourceCol(col)
			if origCol < 0 || origCol >= len(res.Fields) {
				return
			}
			field := res.Fields[origCol]
			if m.Item("Sort Descending").Chosen() {
				tab.Sort = datagrid.SortState{Col: origCol, Dir: datagrid.SortDesc}
			}
			if m.Item("Sort Ascending").Chosen() {
				tab.Sort = datagrid.SortState{Col: origCol, Dir: datagrid.SortAsc}
			}
			if m.Item("Clear Sort").Disabled(tab.Sort.Dir == datagrid.SortNone).Chosen() {
				tab.Sort = datagrid.SortState{}
			}
			m.Separator()
			if m.Item("Copy Column Name").Chosen() {
				services.WriteClipboard(field.Name)
				c.Toast("Column name copied")
			}
			if m.Item("Hide Column").Chosen() {
				tab.SetColumnVisible(origCol, false)
			}
			if m.Item("Reset Column Widths").Chosen() {
				tab.savedColWidths = nil
				tab.Grid.ResetWidths(tab.visibleGridCols)
			}
			if m.Item("Reset Column Order").Disabled(!tab.HasCustomColumnOrder()).Chosen() {
				tab.ResetColumnOrder()
			}
		},
		OnCellMenu: func(m *ui.Menu, row, col int) {
			origCol := tab.sourceCol(col)
			if row < 0 || row >= len(tab.Rows) || origCol < 0 || origCol >= len(res.Fields) {
				return
			}
			origRow := tab.Rows[row]
			field := res.Fields[origCol]
			var val any
			if origRow < len(res.Data) && origCol < len(res.Data[origRow]) {
				val = res.Data[origRow][origCol]
			}
			if m.Item("Copy Value").Shortcut(ui.Cmd, ui.KeyC).Chosen() {
				services.WriteClipboard(db.FormatExportValue(val, field.Type))
				c.Toast("Value copied")
			}
			if m.Item("Copy Selection (TSV)").Chosen() {
				a.copyGridSelectionTSV(c, tab)
			}
			if m.Item("Copy Selection with Headers (TSV)").Chosen() {
				a.copyGridSelectionDelimited(c, tab, '\t')
			}
			if m.Item("Copy Selection (CSV)").Chosen() {
				a.copyGridSelectionDelimited(c, tab, ',')
			}
			m.Separator()
			if m.Item("Copy Row as JSON").Chosen() {
				a.copyRowJSON(c, tab, origRow)
			}
			if m.Item("Copy Row as CSV").Chosen() {
				a.copyRowsCSV(c, tab, []int{origRow})
			}
			if m.Item("Copy Row as SQL INSERT").Chosen() {
				a.copyRowsSQL(c, tab, []int{origRow})
			}
			m.Separator()
			if m.Item("Inspect Value…").Chosen() {
				a.OpenInspector(tab.ID, row, origCol, origRow, field, val)
			}
			if m.Item("Find Value…").Chosen() {
				prefix, _ := db.FormatDisplayCellPrefix(val, field.Type, findPrefillMaxRunes)
				a.OpenFind(tab, prefix)
			}
		},
	})
}
