package querylogs

import (
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"
	modalsize "duckcat/internal/components/modal"
	"duckcat/internal/components/objectviewer"
	"duckcat/internal/components/selectmenu"
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/ui"
)

func (a *Module) View(c *ui.Context) {
	t := c.Theme()
	services := c.Services()
	windowWidth, windowHeight := c.Size()
	d := &a.State

	levelDisplay := "All levels"
	switch strings.ToLower(d.Level) {
	case "info":
		levelDisplay = "Info"
	case "error":
		levelDisplay = "Error"
	case "warn":
		levelDisplay = "Warn"
	case "debug":
		levelDisplay = "Debug"
	}

	modalW := modalsize.Width(windowWidth, modalsize.Wide)
	levelSelect := func() {
		selectmenu.View(c, "Log Level", levelDisplay, "All levels",
			[]string{"All levels", "Info", "Error", "Warn", "Debug"},
			func(choice string) {
				next := ""
				switch choice {
				case "Info":
					next = "info"
				case "Error":
					next = "error"
				case "Warn":
					next = "warn"
				case "Debug":
					next = "debug"
				}
				if d.Level != next {
					d.Level = next
					a.Refresh()
				}
			},
		)
	}

	c.Key("query-logs-dialog")
	modal := ui.Modal(c, &d.Open, func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "Query Logs").FontSize(17).Bold().Grow(1)
				iconbutton.View(c, "Close Query Logs", lucide.IconX).OnClick(func() {
					d.Open = false
				})
			})

			if modalW >= 460 {
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					levelSelect()
					ui.Themed(c, a.PlaceholderTheme(c)).Background(ui.Transparent).Grow(1).MinWidth(0).Children(func() {
						ui.SearchField(c, &d.Keyword).FillWidth().MinWidth(0).Height(24).
							Placeholder("Filter SQL, error, database…").
							OnSubmit(a.Refresh)
					})
					ui.PrimaryButton(c, "Search").Height(24).Padding(0, 12).
						Disabled(d.Loading).OnClick(a.Refresh)
				})
			} else {
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					levelSelect()
					ui.Themed(c, a.PlaceholderTheme(c)).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
						ui.SearchField(c, &d.Keyword).FillWidth().MinWidth(0).Height(24).
							Placeholder("Filter SQL, error, database…").
							OnSubmit(a.Refresh)
					})
					ui.PrimaryButton(c, "Search").FillWidth().Height(28).Padding(0, 12).
						Disabled(d.Loading).OnClick(a.Refresh)
				})
			}

			ovPal := a.CurrentPalette().ObjectViewerPalette()
			bodyH := min(460, max(220, windowHeight*0.56))
			ui.Box(c).FillWidth().Height(bodyH).
				Border(a.BorderWidth(), t.Border).Radius(t.Radius).
				Background(ovPal.Background).Clip().Children(func() {
				switch {
				case d.err != "":
					ui.Column(c).Fill().Padding(14).Children(func() {
						ui.Text(c, d.err).FontSize(12.5).TextColor(t.Danger).Selectable().FillWidth()
					})
				case d.Loading && len(d.Logs) == 0:
					ui.Column(c).Fill().Center().Gap(8).Children(func() {
						loading.Ring(c, loading.Options{Size: 18, Color: t.Accent}).Label("Loading query logs")
						ui.Text(c, "Loading query logs…").FontSize(12.5).TextColor(t.TextMuted)
					})
				case len(d.Logs) == 0:
					ui.Column(c).Fill().Center().Children(func() {
						ui.Text(c, "No matching query logs").FontSize(13).TextColor(t.TextMuted)
					})
				default:
					objectviewer.View(c, &d.viewer, objectviewer.Config{
						Count:               len(d.Logs),
						ExpandLevel:         0,
						ShowInlineMax:       10,
						DefaultShowItems:    50,
						ShowIcon:            true,
						ShowRootIcon:        false,
						ShowIndentLine:      true,
						CanClickLabelExpand: true,
						ShowCopy:            true,
						RowHeight:           24,
						FontSize:            12.5,
						Palette:             &ovPal,
						Label:               "Query logs list",
						Root: func(i int) (string, any) {
							return "", queryLogToObject(d.Logs[i])
						},
						RenderRoot: func(c *ui.Context, row objectviewer.FlatRow, hovered bool, toggle func()) {
							entry := d.Logs[row.RootIndex]
							compactSQL := strings.Join(strings.Fields(entry.SQL), " ")
							rowBtn := ui.ButtonBase(c.Key("log-row")).
								Grow(1).Shrink(1).MinWidth(0).FillHeight().Gap(8).
								Justify(ui.Start).AlignItems(ui.Center).FocusRing(false).
								Label(fmt.Sprintf("Log %d %s", row.RootIndex+1, compactSQL)).
								OnClick(toggle)
							rowBtn.Children(func() {
								ui.Text(c, formatLogTimestamp(entry.Ts)).
									Font("SF Mono, Menlo, Consolas, monospace").
									FontSize(11.5).TextColor(t.TextMuted).SingleLine().Shrink(0)

								lvlCol := t.TextMuted
								switch strings.ToLower(entry.Level) {
								case "error":
									lvlCol = t.Danger
								case "warn":
									lvlCol = t.Warning
								}
								ui.Text(c, entry.Level).
									Font("SF Mono, Menlo, Consolas, monospace").
									FontSize(11.5).Width(42).TextColor(lvlCol).SingleLine().Shrink(0)

								ui.Text(c, compactSQL).
									Font("SF Mono, Menlo, Consolas, monospace").
									FontSize(12).TextColor(t.Text).SingleLine().Grow(1).MinWidth(0)
							})

							copyBtn := ui.ButtonBase(c.Key("copy-sql")).
								Size(20, 20).Radius(3).Center().Shrink(0).FocusRing(false).
								Label("Copy SQL").Tooltip("Copy SQL").
								OnClick(func() {
									services.WriteClipboard(entry.SQL)
									c.Toast("SQL copied")
								})
							if !hovered {
								copyBtn.Invisible()
							}
							copyBtn.Children(func() {
								ui.Icon(c, lucide.IconCopy).FontSize(12).TextColor(t.TextMuted)
							})
						},
						OnCopy: func(_ *objectviewer.Node, _ string) {
							c.Toast("Copied to clipboard")
						},
						OnRowMenu: func(m *ui.Menu, row objectviewer.FlatRow) {
							if row.RootIndex < 0 || row.RootIndex >= len(d.Logs) {
								return
							}
							entry := d.Logs[row.RootIndex]
							if m.Item("Copy SQL").Chosen() {
								services.WriteClipboard(entry.SQL)
								c.Toast("SQL copied")
							}
							if m.Item("Insert into Editor").Chosen() {
								a.InsertSQL(entry.SQL)
								d.Open = false
							}
							if m.Item("Run in New Tab").Chosen() {
								d.Open = false
								a.OpenQuery(entry.Database, entry.Schema, entry.SQL, true)
							}
							m.Separator()
							if m.Item("Copy Log as JSON").Chosen() {
								if raw, err := objectviewer.MarshalValueJSON(queryLogToObject(entry)); err == nil {
									services.WriteClipboard(string(raw))
									c.Toast("Log copied as JSON")
								}
							}
						},
					}).Fill()
				}
			})

			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, fmt.Sprintf("%d logs, newest first", len(d.Logs))).
						FontSize(11.5).TextColor(t.TextMuted).SingleLine()
					if d.Loading && len(d.Logs) > 0 {
						loading.Ring(c, loading.Options{Size: 12, Color: t.Accent}).Label("Refreshing")
					}
				})
				ui.Button(c, "Close").Padding(0, 14).OnClick(func() { d.Open = false })
			})
		})
	})
	modal.Width(modalW).Label("Query Logs dialog")
}
