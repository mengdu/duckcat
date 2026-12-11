package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/badge"
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/lucide"
	"duckcat/internal/db"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func (a *Module) View(c *ui.Context, tab *Document) {
	tab.ensureResultRows()
	tab.ensureVisibleColumns()
	hasTable := tab.QueryResult != nil && len(tab.QueryResult.Fields) > 0 && tab.QueryError == ""
	if hasTable && tab.Find.Open {
		a.syncResultFind(tab)
	}
	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Children(func() {
		if hasTable {
			c.OnShortcut(ui.Cmd, ui.KeyF, func() { a.OpenFind(tab, "") })
			c.OnShortcut(ui.Cmd, ui.KeyG, func() {
				if tab.Find.Open {
					a.stepResultFind(tab, 1)
				}
			})
			c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyG, func() {
				if tab.Find.Open {
					a.stepResultFind(tab, -1)
				}
			})
		}
		a.resultHeaderView(c, tab)
		ui.Box(c).Bind(&tab.bodyHandle).Grow(1).Basis(0).MinHeight(0).FillWidth().Clip().Children(func() {
			switch {
			case tab.QueryError != "":
				a.resultErrorView(c, tab)
			case tab.QueryResult == nil:
				a.resultEmptyView(c)
			case len(tab.QueryResult.Fields) == 0:
				a.resultStatementOKView(c, tab)
			case tab.ViewMode == 0:
				ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
					ui.Box(c.Key("result-grid-pane")).Grow(1).Basis(0).MinWidth(0).FillHeight().Clip().Children(func() {
						a.resultGridView(c, tab)
						a.resultFindBarView(c, tab)
					})
					a.syncCellInspectorWithSelection(tab)
					a.cellInspectorPanelView(c, tab)
				})
			default:
				ui.Box(c.Key("result-json-pane")).Fill().Clip().Children(func() {
					a.resultJSONView(c, tab)
					a.resultFindBarView(c, tab)
				})
			}
			if tab.Querying {
				// Overlay the body so progress never shifts or resizes the results.
				ui.Progress(c.Key("query-progress"), -1).Absolute().Top(0).Left(0).Right(0).Height(2).Label("Query running")
			}
		})
	})
}

func (a *Module) resultHeaderView(c *ui.Context, tab *Document) {
	t := c.Theme()
	p := a.CurrentPalette()
	ui.Row(c).Height(26).FillWidth().Shrink(0).Padding(0, 10).Gap(8).AlignItems(ui.Center).
		BorderWidth(0, 0, a.BorderWidth(), 0).BorderColor(t.Border).
		Label("Results header").Children(func() {
		ui.Text(c, "Results").FontSize(12).FontWeight(600).SingleLine()

		if tab.QueryResult != nil && tab.QueryError == "" {
			res := tab.QueryResult
			sec := float64(res.Used) / 1000.0
			summary := fmt.Sprintf("%s rows, %s columns returned in %.3fs",
				formatGroupedNumber(strconv.Itoa(len(res.Data))),
				formatGroupedNumber(strconv.Itoa(len(res.Fields))),
				sec)
			ui.Text(c, summary).FontSize(11.5).TextColor(t.TextMuted).SingleLine().Shrink(1)
			if res.HasMore {
				badge.View(c, fmt.Sprintf("Limit %d", res.MaxRowsQuery), t.Warning, t.Warning.Alpha(0.15)).
					Tooltip(fmt.Sprintf("Result capped at %d rows. Increase Max Rows in toolbar menu.", res.MaxRowsQuery))
			}
		} else if tab.Querying {
			ui.Text(c, "Executing query…").FontSize(11.5).TextColor(t.TextMuted).SingleLine()
		}

		ui.Box(c).Grow(1).MinWidth(0)

		if tab.QueryResult != nil && len(tab.QueryResult.Fields) > 0 && tab.QueryError == "" {
			a.columnsMenuButton(c, tab)

			findBtn := ui.ButtonBase(c).Size(22, 20).Radius(t.Radius).Center().
				Tooltip("Find in Results (⌘F)").Label("Find in Results").
				OnClick(func() { a.OpenFind(tab, "") })
			findCol := p.Muted
			if tab.Find.Open {
				findBtn.Background(p.Active)
				findCol = p.Text
			} else if findBtn.Pressed() {
				findBtn.Background(t.SurfacePressed)
			} else if findBtn.Hovered() {
				findBtn.Background(t.SurfaceHover)
			}
			findBtn.Children(func() {
				ui.Icon(c, lucide.IconSearch).FontSize(12.5).TextColor(findCol)
			})

			a.exportMenuButton(c, tab)

			seg := ui.SegmentedBase(c, &tab.ViewMode, 2)
			seg.Track.Height(20).Padding(1).Gap(1).Radius(4).
				Background(p.Surface).Border(a.BorderWidth(), t.Border).
				Label("Result view mode").Children(func() {
				for i, label := range []string{"GRID", "JSON"} {
					s := seg.Segment(i)
					active := tab.ViewMode == i
					s.FillHeight().Padding(0, 7).Radius(3).Label(label)
					if active {
						s.Background(p.Active)
					} else if s.Hovered() {
						s.Background(p.Hover)
					}
					s.Children(func() {
						col := p.Muted
						if active || s.Hovered() {
							col = p.Text
						}
						ui.Text(c, label).FontSize(10.5).FontWeight(500).TextColor(col).SingleLine()
					})
				}
			})
		}
	})
}

func (a *Module) resultErrorView(c *ui.Context, tab *Document) {
	t := c.Theme()
	ui.Scroll(c.Key("result-error")).Fill().Padding(10, 12).Selectable().Children(func() {
		ui.Text(c, tab.QueryError).
			Font("monospace").
			FontSize(host.EditorFontSize).
			TextColor(t.Danger).
			FillWidth().
			Shrink(0).
			Role(ui.RoleAlert)
	})
}

func (a *Module) resultEmptyView(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Center().Gap(6).Children(func() {
		ui.Text(c, "No results yet").FontSize(13).TextColor(t.TextMuted)
		ui.Text(c, "Press ⌘R or click Run to execute the SQL statement at the cursor.").
			FontSize(12).TextColor(t.TextMuted.Alpha(0.8))
	})
}

func (a *Module) resultStatementOKView(c *ui.Context, tab *Document) {
	t := c.Theme()
	sec := float64(tab.QueryResult.Used) / 1000.0
	ui.Column(c).Fill().Center().Gap(8).Children(func() {
		ui.Icon(c, lucide.IconCircleCheck).FontSize(22).TextColor(t.Success)
		ui.Text(c, fmt.Sprintf("Statement executed successfully in %.3fs", sec)).
			FontSize(13).TextColor(t.Text)
	})
}

// StatusBarView renders the workspace footer with optional trailing actions.
func (a *Module) StatusBarView(c *ui.Context, tab *Document, actions func()) {
	t := c.Theme()
	p := a.CurrentPalette()
	services := c.Services()

	executedSQL := ""
	if tab.QueryErrorSQL != "" {
		executedSQL = tab.QueryErrorSQL
	} else if tab.QueryResult != nil {
		executedSQL = tab.QueryResult.SQL
	}
	compactSQL := strings.Join(strings.Fields(executedSQL), " ")

	ui.Row(c).Height(host.BottomBarHeight).FillWidth().Shrink(0).Padding(0, 10).Gap(12).AlignItems(ui.Center).
		Background(p.Status).
		BorderWidth(a.BorderWidth(), 0, 0, 0).BorderColor(t.Border).
		Label("Results status bar").Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).FillHeight().Gap(8).AlignItems(ui.Center).Children(func() {
			if a.FooterStatus != nil {
				a.FooterStatus(c)
			}
			if compactSQL != "" {
				ui.Row(c).Grow(1).MinWidth(0).FillHeight().AlignItems(ui.Center).Children(func() {
					sqlRow := ui.Row(c.Key("status-sql")).MaxWidthPercent(100).MinWidth(0).FillHeight().
						Gap(4).AlignItems(ui.Center).Label("Executed SQL")
					hovered := sqlRow.Hovered()
					sqlRow.Children(func() {
						ui.Text(c, compactSQL).FontSize(11).TextColor(p.StatusFg).
							SingleLine().Shrink(1).MinWidth(0).Tooltip(executedSQL)
						if hovered {
							copyBtn := ui.ButtonBase(c.Key("status-sql-copy")).Size(20, 20).Radius(t.Radius).
								Center().Shrink(0).Label("Copy SQL").Tooltip("Copy SQL").
								OnClick(func() {
									services.WriteClipboard(executedSQL)
									c.Toast("Executed SQL copied")
								})
							col := p.StatusFg
							if copyBtn.Pressed() {
								copyBtn.Background(t.SurfacePressed)
								col = t.Text
							} else if copyBtn.Hovered() {
								copyBtn.Background(t.SurfaceHover)
								col = t.Text
							}
							copyBtn.Children(func() {
								ui.Icon(c, lucide.IconCopy).FontSize(12).TextColor(col)
							})
						}
					})
				})
			} else {
				ui.Box(c).Grow(1).MinWidth(0)
			}
		})

		if stats, tip := tab.gridSelectionSummary(); stats != "" {
			el := ui.Text(c, stats).FontSize(11).TextColor(p.StatusFg).
				SingleLine().MaxWidth(300).Shrink(1).MinWidth(0)
			if tip != "" {
				el.Tooltip(tip)
			}
		}

		if tab.Editor != nil {
			pos := tab.Editor.CursorPos()
			ui.Text(c, fmt.Sprintf("Ln %d, Col %d", pos.Line+1, pos.Col+1)).
				FontSize(11).TextColor(p.StatusFg).SingleLine().Shrink(0)
		}
		if zoom := a.CurrentZoom(); math.Abs(float64(zoom-1)) >= 0.001 {
			a.zoomStatusButton(c, zoom, p.StatusFg)
		}
		ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
			a.exportHistoryStatusButton(c, p.StatusFg)
			if actions != nil {
				actions()
			}
		})
	})
}

func (a *Module) zoomStatusButton(c *ui.Context, zoom float32, fg ui.Color) {
	t := c.Theme()
	label := fmt.Sprintf("%d%%", int(math.Round(float64(zoom)*100)))
	btn := ui.ButtonBase(c.Key("status-zoom")).Height(20).Padding(0, 5).Gap(2).
		Radius(t.Radius).AlignItems(ui.Center).Shrink(0).
		Label("Zoom level").Tooltip(fmt.Sprintf("Zoom %s (click to change)", label))
	col := fg
	if btn.Pressed() {
		btn.Background(t.SurfacePressed)
		col = t.Text
	} else if btn.Hovered() {
		btn.Background(t.SurfaceHover)
		col = t.Text
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(col).SingleLine()
		ui.Icon(c, lucide.IconChevronDown).FontSize(10).TextColor(col).Shrink(0)
	})
	btn.PopoverMenuButton(func(m *ui.Menu) {
		for _, step := range host.ZoomSteps() {
			pct := fmt.Sprintf("%d%%", int(math.Round(float64(step)*100)))
			item := m.Item(pct).Checked(math.Abs(float64(zoom-step)) < 0.001)
			if step == 1 {
				item.Shortcut(ui.Cmd, ui.Key0)
			}
			if item.Chosen() {
				a.SetZoom(step)
			}
		}
	}, frosted.MenuButtonOptions(ui.AnchorTopEnd, ui.AnchorBottomEnd))
}

func formatCompactColumnType(colType string, maxRunes int) (string, bool) {
	colType = strings.TrimSpace(colType)
	if maxRunes <= 0 || utf8.RuneCountInString(colType) <= maxRunes {
		return colType, false
	}
	core := colType
	for strings.HasSuffix(core, "[]") {
		core = core[:len(core)-2]
	}
	arraySuffix := colType[len(core):]
	if strings.ContainsRune(core, '(') && strings.HasSuffix(core, ")") {
		budget := maxRunes - utf8.RuneCountInString(arraySuffix) - 2
		if budget >= 4 {
			prefix, _ := db.FormatDisplayCellPrefix(core, "", budget)
			return prefix + "…)" + arraySuffix, true
		}
	}
	prefix, _ := db.FormatDisplayCellPrefix(colType, "", max(1, maxRunes-1))
	return prefix + "…", true
}

func (tab *State) gridSelectionSummary() (display, tooltip string) {
	res := tab.QueryResult
	if res == nil || len(res.Fields) == 0 || tab.ViewMode != 0 || !tab.Grid.HasSelection {
		return "", ""
	}
	tab.ensureVisibleColumns()
	sel := tab.Grid.Selection
	if sel.TY < 0 || sel.BY >= len(tab.Rows) || sel.TX < 0 || sel.BX >= len(tab.visibleCols) {
		return "", ""
	}
	numRows := sel.BY - sel.TY + 1
	numCols := sel.BX - sel.TX + 1
	if numRows == 1 && numCols == 1 {
		origRow := tab.Rows[sel.TY]
		colIdx := tab.visibleCols[sel.TX]
		colName := res.Fields[colIdx].Name
		colType := res.Fields[colIdx].Type
		shortName, nameTruncated := db.FormatDisplayCellPrefix(colName, "", 40)
		if nameTruncated {
			shortName += "…"
		}
		shortType, typeTruncated := formatCompactColumnType(colType, 36)
		display = fmt.Sprintf("Row %d · %s (%s)", origRow+1, shortName, shortType)
		if nameTruncated || typeTruncated {
			full := fmt.Sprintf("Row %d · %s (%s)", origRow+1, colName, colType)
			tooltip = db.FormatDisplayCellPreview(full, "", gridTooltipPreviewMaxRunes)
		}
		return display, tooltip
	}

	var count int
	var sum float64
	for r := sel.TY; r <= sel.BY; r++ {
		origRow := tab.Rows[r]
		for dispCol := sel.TX; dispCol <= sel.BX; dispCol++ {
			colIdx := tab.visibleCols[dispCol]
			if origRow < len(res.Data) && colIdx < len(res.Data[origRow]) {
				if v, ok := db.NumericValue(res.Data[origRow][colIdx]); ok {
					sum += v
					count++
				}
			}
		}
	}
	base := fmt.Sprintf("%d×%d cells", numRows, numCols)
	if count > 0 {
		return fmt.Sprintf("%s · Sum %.4g · Avg %.4g", base, sum, sum/float64(count)), ""
	}
	return base, ""
}
