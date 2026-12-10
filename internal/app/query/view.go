package query

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"
	"duckcat/internal/components/selectmenu"
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// queryProgressVisible schedules a redraw when a query outlasts the quiet period.
func (tab *Tab) queryProgressVisible(c *ui.Context) bool {
	if !tab.Querying {
		return false
	}
	elapsed := time.Since(tab.queryStartedAt)
	if elapsed < queryProgressDelay {
		c.After(queryProgressDelay - elapsed)
		return false
	}
	return true
}

func (a *Module) queryTabView(c *ui.Context, tab *Tab) {
	t := c.Theme()
	ui.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		c.OnShortcut(ui.Cmd, ui.KeyR, func() { a.RunQuery(tab, false) })
		c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyR, func() { a.RunQuery(tab, true) })
		c.OnShortcut(ui.Cmd, ui.KeyPeriod, func() {
			if tab.Querying {
				a.StopQuery(tab)
			}
		})
		a.queryToolbarView(c, tab)
		if tab.saveError != nil {
			ui.Text(c, "Save failed: "+tab.saveError.Error()).FontSize(12).TextColor(t.Danger).
				FillWidth().Padding(6, 12).Role(ui.RoleAlert)
		}
		a.querySplitView(c, tab)
		a.Results.StatusBarView(c, tab.ResultDocument(), func() {
			if a.QueryLogsButton != nil {
				a.QueryLogsButton(c)
			}
			label, icon := "Switch to side-by-side layout", lucide.IconColumns
			if tab.SideBySide {
				label, icon = "Switch to stacked layout", lucide.IconRows
			}
			iconbutton.Small(c.Key("toggle-query-layout"), label, icon).Shrink(0).OnClick(func() {
				tab.SideBySide = !tab.SideBySide
			})
		})
	})
}

func (a *Module) querySplitView(c *ui.Context, tab *Tab) {
	t := c.Theme()
	bw := a.BorderWidth()
	share := min(max(tab.SplitPercent, 10), 90) / 100

	split := ui.Column(c.Key("query-split")).Bind(&tab.splitHandle).
		Grow(1).Basis(0).MinWidth(0).MinHeight(0).FillWidth()
	if tab.SideBySide {
		split.Row()
	}
	split.Children(func() {
		bounds := tab.splitHandle.Bounds(c)
		total := bounds.H
		if tab.SideBySide {
			total = bounds.W
		}

		pane := ui.Box(c.Key("editor-pane")).Grow(share).Basis(0).Clip().Label("Query editor pane")
		if tab.SideBySide {
			pane.FillHeight().MinWidth(60)
		} else {
			pane.FillWidth().MinHeight(60)
		}
		pane.Children(func() { editor.View(c, tab.Editor).Fill() })

		results := ui.Column(c.Key("result-pane")).Grow(1 - share).Basis(0).
			MinWidth(0).MinHeight(0).BorderColor(t.Border).Label("Query results pane")
		if tab.SideBySide {
			results.FillHeight().MinWidth(60).BorderWidth(0, 0, 0, bw)
		} else {
			results.FillWidth().MinHeight(60).BorderWidth(bw, 0, 0, 0)
		}
		results.Children(func() {
			a.Results.View(c, tab.ResultDocument())

			grip := ui.Box(c.Key("result-resize-grip")).Absolute().
				Role(ui.RoleSplitter).Label("Resize results pane")
			if tab.SideBySide {
				grip.Left(-3).Top(0).Bottom(0).Width(6).Cursor(ui.CursorResizeEW)
			} else {
				grip.Top(-3).Left(0).Right(0).Height(6).Cursor(ui.CursorResizeNS)
			}
			overshoot := ui.Local(grip, "overshoot", func() float32 { return 0 })
			reset := grip.DoubleClicked()
			if reset {
				tab.SplitPercent = 50
				*overshoot = 0
			}
			dx, dy, held := grip.Dragged()
			delta := dy
			if tab.SideBySide {
				delta = dx
			}
			if !reset && held && total > 120 {
				want := share*total + delta + *overshoot
				clamped := min(max(want, 60), total-60)
				*overshoot = want - clamped
				tab.SplitPercent = clamped * 100 / total
			} else {
				*overshoot = 0
			}
			if held || grip.Hovered() {
				grip.Children(func() {
					line := ui.Box(c).Absolute().Background(t.Accent)
					if tab.SideBySide {
						line.Left(3).Top(0).Bottom(0).Width(1)
					} else {
						line.Top(3).Left(0).Right(0).Height(1)
					}
				})
			}
		})
	})
}

func (a *Module) queryToolbarView(c *ui.Context, tab *Tab) {
	t := c.Theme()

	dbOptions := make([]string, 0, len(a.Catalog.Databases))
	for _, d := range a.Catalog.Databases {
		dbOptions = append(dbOptions, d.Label)
	}
	if tab.Database != "" && !slices.Contains(dbOptions, tab.Database) {
		dbOptions = append(dbOptions, tab.Database)
	}

	schemaOptions := slices.Clone(a.Catalog.SchemasByDB[tab.Database])
	if tab.Schema != "" && !slices.Contains(schemaOptions, tab.Schema) {
		schemaOptions = append(schemaOptions, tab.Schema)
	}

	ui.Row(c).Height(36).FillWidth().Shrink(0).Padding(0, 10).Gap(8).AlignItems(ui.Center).
		BorderWidth(0, 0, a.BorderWidth(), 0).BorderColor(t.Border).Children(func() {

		selectmenu.View(c, "Database", tab.Database, "database", dbOptions, func(choice string) {
			if tab.Database != choice {
				tab.Database = choice
				tab.Schema = "main"
				a.Catalog.RefreshCompletions()
			}
		})

		selectmenu.View(c, "Schema", tab.Schema, "schema", schemaOptions, func(choice string) {
			tab.Schema = choice
		})

		hasSelection := tab.Editor != nil && !tab.Editor.Selection().Empty()
		runIcon := lucide.IconPlay
		runTooltip := "Run Selection or All (⌘R)"
		if hasSelection {
			runIcon = lucide.IconPlaySelection
			runTooltip = "Run Selection (⌘R)"
		}
		runBtn := ui.PrimaryButton(c, "").Height(24).Padding(0, 10).Gap(5).
			Disabled(tab.Querying).
			Tooltip(runTooltip).
			Label("Run").
			OnClick(func() { a.RunQuery(tab, false) })
		runBtn.Children(func() {
			ui.Icon(c, runIcon).FontSize(12)
			ui.Text(c, "Run").FontSize(12).FontWeight(600).SingleLine()
		})

		stopBtn := ui.Button(c, "").Height(24).Padding(0, 7).
			Disabled(!tab.Querying).
			Tooltip("Stop Query (⌘.)").
			Label("Stop").
			OnClick(func() { a.StopQuery(tab) })
		stopBtn.Children(func() {
			iconColor := t.TextMuted
			if tab.Querying {
				iconColor = t.Danger
			}
			ui.Icon(c, lucide.IconStopSquare).FontSize(12).TextColor(iconColor)
		})

		caseLabel, nextCase, caseIcon := "lowercase", "UPPERCASE", lucide.IconCaseLower
		if tab.UppercaseKeywords {
			caseLabel, nextCase, caseIcon = "UPPERCASE", "lowercase", lucide.IconCaseUpper
		}
		caseBtn := ui.ButtonBase(c.Key("keyword-case")).Size(24, 24).Radius(t.Radius).Center().Shrink(0).
			Label("Toggle SQL keyword case").Checked(tab.UppercaseKeywords).
			Tooltip(fmt.Sprintf("SQL keywords: %s (click to use %s)", caseLabel, nextCase)).
			OnClick(func() {
				tab.UppercaseKeywords = !tab.UppercaseKeywords
				if tab.Editor != nil {
					tab.Editor.ShowCompletions(-1, nil)
				}
			})
		caseColor := t.TextMuted
		if tab.UppercaseKeywords {
			caseBtn.Background(a.CurrentPalette().Active)
			caseColor = a.CurrentPalette().Accent
		} else if caseBtn.Pressed() {
			caseBtn.Background(t.SurfacePressed)
		} else if caseBtn.Hovered() {
			caseBtn.Background(t.SurfaceHover)
		}
		caseBtn.Children(func() { ui.Icon(c, caseIcon).FontSize(15).TextColor(caseColor) })

		if tab.queryProgressVisible(c) {
			c.AnimationFrame()
			elapsed := time.Since(tab.queryStartedAt).Seconds()
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				loading.Ring(c, loading.Options{Size: 12, Color: t.Accent}).Label("Running")
				ui.Text(c, fmt.Sprintf("Running %.1fs", elapsed)).FontSize(12).TextColor(t.TextMuted).SingleLine()
			})
		}

		ui.Box(c).Grow(1).MinWidth(0)

		if tab.saving {
			ui.Text(c, "Saving…").FontSize(12).TextColor(t.TextMuted).SingleLine()
		}

		more := iconbutton.View(c, "Query Actions", lucide.IconMore)
		more.PopoverMenuButton(func(m *ui.Menu) {
			if m.Item("Run Selection or All").Shortcut(ui.Cmd, ui.KeyR).Disabled(tab.Querying).Chosen() {
				a.RunQuery(tab, false)
			}
			if m.Item("Run All Statements").Shortcut(ui.Cmd|ui.Shift, ui.KeyR).Disabled(tab.Querying).Chosen() {
				a.RunQuery(tab, true)
			}
			m.Separator()
			if m.Item("Soft Wrap").Shortcut(ui.Alt, ui.KeyZ).Checked(tab.SoftWrap).Chosen() {
				tab.SoftWrap = !tab.SoftWrap
			}
			m.Submenu("Indentation", func(sub *ui.Menu) {
				if sub.Item("Spaces").Checked(!tab.UseTabs).Chosen() {
					tab.UseTabs = false
				}
				if sub.Item("Tabs").Checked(tab.UseTabs).Chosen() {
					tab.UseTabs = true
				}
			})
			m.Submenu("Max Rows", func(sub *ui.Menu) {
				for _, option := range []struct {
					limit    int
					label    string
					trailing string
				}{
					{1000, "1K", "1,000"},
					{10000, "10K", "10,000"},
					{50000, "50K", "50,000"},
					{100000, "100K", "100,000"},
					{200000, "200K", "200,000"},
					{500000, "500K", "500,000"},
					{1000000, "1M", "1,000,000"},
					{2000000, "2M", "2,000,000"},
					{5000000, "5M", "5,000,000"},
					{10000000, "10M", "10,000,000"},
				} {
					if sub.Item(option.label).Trailing(option.trailing).Checked(tab.MaxRows == option.limit).Chosen() {
						tab.MaxRows = option.limit
					}
				}
			})
			m.Separator()
			if m.Item("Clear Results").Disabled(tab.QueryResult == nil && tab.QueryError == "").Chosen() {
				tab.Clear()
			}
		}, frosted.MenuButtonOptions(ui.AnchorBottomEnd, ui.AnchorTopEnd))
	})
}

func (a *Module) View(c *ui.Context) {
	t := c.Theme()
	for _, tab := range a.Tabs {
		tab.syncEditor(a, t)
	}

	ui.Column(c).Fill().MinWidth(0).Children(func() {
		a.tabBarView(c)
		if active := a.ActiveTab(); active != nil {
			active.syncEditor(a, t)
			c.Key(active.ID)
			a.queryTabView(c, active)
		} else {
			a.EmptyView(c)
		}
	})
}

func (a *Module) tabBarView(c *ui.Context) {
	// Menu choices and drops arrive during construction; mutate tabs after the bar is built.
	var action func()
	t := c.Theme()
	p := a.CurrentPalette()
	tabH := host.TopStripHeight - a.BorderWidth()
	ui.Row(c).Height(host.TopStripHeight).FillWidth().Shrink(0).AlignItems(ui.Center).
		Background(p.Strip).
		BorderWidth(0, 0, a.BorderWidth(), 0).
		BorderColor(t.Border).
		Label("Tab bar").
		Children(func() {
			strip := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).FillHeight().Scrollbars(false)
			if strip.DoubleClicked() {
				action = func() { a.NewScratchpadTab("", "", "", false) }
			}
			if dragged, ok := ui.Drop[queryTabDrag](strip); ok {
				action = func() { a.moveQueryTab(dragged.ID, len(a.Tabs)) }
			}
			_, overEnd := ui.DragOver[queryTabDrag](strip)
			strip.Children(func() {
				selected := slices.IndexFunc(a.Tabs, func(tab *Tab) bool { return tab.ID == a.ActiveTabID })
				tabs := ui.TabsBase(c, &selected, len(a.Tabs))
				tabs.List.Height(tabH).OnChange(func() {
					if selected >= 0 && selected < len(a.Tabs) {
						a.SetActiveTab(a.Tabs[selected].ID)
					}
				}).Children(func() {
					for i, tab := range a.Tabs {
						c.Key(tab.ID)
						active := tab.ID == a.ActiveTabID
						el := tabs.Tab(i).Height(tabH).MinWidth(110).MaxWidth(210).
							Padding(0, 10).Gap(7).AlignItems(ui.Center).
							BorderWidth(0, a.BorderWidth(), 0, 0).
							BorderColor(t.Border).
							Label("Query tab " + tab.Title).Tooltip(tab.Title).TextColor(t.TextMuted).Drag(queryTabDrag{ID: tab.ID})
						pointerX, _, _ := el.PointerPosition()
						after := pointerX >= el.LayoutBounds().W/2
						insertAt := i
						if after {
							insertAt++
						}
						if dragged, ok := ui.Drop[queryTabDrag](el); ok {
							action = func() { a.moveQueryTab(dragged.ID, insertAt) }
						}
						dragged, over := ui.DragOver[queryTabDrag](el)
						over = over && dragged.ID != tab.ID
						if el.Dragging() {
							el.Opacity(0.6)
						}
						hovered := el.Hovered()
						wasActive := ui.Local(el, "active", func() bool { return false })
						if active && !*wasActive {
							el.ScrollIntoView()
						}
						*wasActive = active

						if active {
							el.Background(p.Editor).TextColor(p.Text)
						} else if hovered {
							el.Background(p.Hover)
						}

						if el.DoubleClicked() {
							tab.Temporarily = false
						}

						el.Children(func() {
							if over || (overEnd && i == len(a.Tabs)-1) {
								marker := ui.Box(c).Absolute().Top(0).Bottom(0).Width(2).Background(p.Accent)
								if after || overEnd {
									marker.Right(0)
								} else {
									marker.Left(0)
								}
							}
							if active {
								ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(2).Background(p.Accent)
							}
							if tab.queryProgressVisible(c) {
								loading.Ring(c, loading.Options{Size: 13, Color: t.Accent}).Label("Running")
							} else {
								ui.Icon(c, lucide.IconFileCode).FontSize(14).TextColor(t.TextMuted).Shrink(0)
							}
							title := ui.Text(c, tab.Title).FontSize(13).SingleLine().Grow(1).MinWidth(0)
							if tab.Temporarily {
								title.Italic()
							}
							closeBtn := ui.ButtonBase(c).Size(18, 18).Shrink(0).Radius(t.Radius).Center().
								Label("Close " + tab.Title).Tooltip("Close (⌘W)").Disabled(tab.saving).
								OnClick(func() { a.RequestCloseTab(tab.ID) })
							closeHovered := closeBtn.Hovered()
							if closeHovered {
								closeBtn.Background(t.SurfaceHover)
							}
							closeBtn.Children(func() {
								if tab.Dirty() && !closeHovered {
									ui.Box(c).Size(6, 6).Radius(3).Background(t.Text).Label("Unsaved changes")
								} else {
									ui.Icon(c, lucide.IconX).FontSize(12).TextColor(t.TextMuted)
								}
							})
							if !active && !hovered && !tab.Dirty() {
								closeBtn.Invisible()
							}
						})

						a.attachTabContextMenu(el, tab, i, &action)
					}
				})
			})

			ui.Box(c).Padding(0, 8).Shrink(0).Children(func() {
				iconbutton.View(c, "New Query (⌘N)", lucide.IconPlus).OnClick(func() {
					a.NewScratchpadTab("", "", "", false)
				})
			})
		})
	if action != nil {
		action()
	}
}

func (a *Module) attachTabContextMenu(el ui.Element, tab *Tab, idx int, action *func()) {
	el.PopoverMenu(func(m *ui.Menu) {
		if m.Item("Save").Shortcut(ui.Cmd, ui.KeyS).Chosen() {
			*action = func() { a.SaveTab(tab.ID, false) }
		}
		if tab.Temporarily {
			if m.Item("Keep Open").Chosen() {
				tab.Temporarily = false
			}
		}
		if tab.SavedName != "" {
			if m.Item("Rename…").Chosen() {
				a.RenameDialog = RenameDialogState{
					Open:     true,
					TabID:    tab.ID,
					OldTitle: tab.SavedName,
					Name:     tab.SavedName,
				}
			}
		}
		if m.Item("Duplicate").Chosen() {
			*action = func() { a.duplicateTab(tab) }
		}
		m.Separator()
		if m.Item("Close").Shortcut(ui.Cmd, ui.KeyW).Chosen() {
			*action = func() { a.RequestCloseTab(tab.ID) }
		}
		if m.Item("Close Others").Disabled(len(a.Tabs) <= 1).Chosen() {
			*action = func() { a.CloseTabsMatching(func(t *Tab, _ int) bool { return t.ID != tab.ID }) }
		}
		if m.Item("Close to the Right").Disabled(idx >= len(a.Tabs)-1).Chosen() {
			*action = func() { a.CloseTabsMatching(func(_ *Tab, i int) bool { return i > idx }) }
		}
		if m.Item("Close Saved").Chosen() {
			*action = func() { a.CloseTabsMatching(func(t *Tab, _ int) bool { return !t.Dirty() }) }
		}
		if m.Item("Close All").Chosen() {
			*action = func() { a.CloseTabsMatching(func(_ *Tab, _ int) bool { return true }) }
		}
	}, frosted.MenuOptions())
}
