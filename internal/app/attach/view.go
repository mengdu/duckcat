package attach

import (
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"
	modalsize "duckcat/internal/components/modal"
	"duckcat/internal/config"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/ui"
)

func (a *Module) View(c *ui.Context) {
	t := c.Theme()
	p := a.CurrentPalette()
	var items []config.Attach
	if a.Config != nil {
		items = a.Config.Attachs
	}

	ui.Scroll(c).Fill().Gap(3).Padding(4, 8).Children(func() {
		if len(items) == 0 {
			ui.Column(c).FillWidth().Padding(20, 12).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "No attachs configured").FontSize(12.5).TextColor(p.Muted)
				ui.Button(c, "Add Attach").Height(24).Padding(0, 10).OnClick(a.OpenAdd)
			})
			return
		}

		for _, att := range items {
			c.Key(fmt.Sprintf("attach-%d", att.Id))
			name := attachDisplayName(att)
			alias, connected := a.isAttachConnected(att)
			busy := a.BusyID == att.Id

			row := ui.Row(c).FillWidth().Padding(6, 8).Gap(12).AlignItems(ui.Center).Radius(6)
			hovered := row.Hovered()
			if hovered {
				row.Background(p.Hover)
			}

			dbType := strings.ToLower(strings.TrimSpace(att.Type))
			if dbType == "" {
				dbType = "duckdb"
			}
			icon := lucide.IconDatabase
			switch {
			case strings.TrimSpace(att.Path) == ":memory:":
				icon = lucide.IconDatabaseMemory
			case dbType == "postgres" || dbType == "mysql":
				icon = lucide.IconServer
			}
			iconCol := p.Muted
			if connected {
				iconCol = t.Success
			}

			row.Children(func() {
				ui.Icon(c, icon).FontSize(13).TextColor(iconCol).Shrink(0)
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, name).FontSize(13).TextColor(p.Text).SingleLine().Grow(1).MinWidth(0)
						if att.Manual {
							ui.Text(c, "manual").FontSize(10.5).TextColor(p.Faint).SingleLine().Shrink(0)
						}
						if att.Readonly {
							ui.Icon(c, lucide.IconLock).FontSize(12).TextColor(p.Faint).Tooltip("Read-only").Shrink(0)
						}
						if busy {
							loading.Ring(c, loading.Options{Size: 13, Color: t.Accent}).Label("Working")
						} else {
							if connected {
								iconbutton.Small(c, "Detach "+name, lucide.IconUnplug).TextColor(t.Success).
									Disabled(a.BusyID != 0).
									OnClick(func() { a.detachEntry(att, alias) })
							} else {
								iconbutton.Small(c, "Attach "+name, lucide.IconPlug).
									Disabled(a.BusyID != 0).
									OnClick(func() { a.attachEntry(att) })
							}
							iconbutton.Small(c, "Edit "+name, lucide.IconPencil).
								Disabled(a.BusyID != 0).
								OnClick(func() { a.OpenEdit(att) })
							iconbutton.Small(c, "Delete "+name, lucide.IconTrash).TextColor(t.Danger).
								Disabled(a.BusyID != 0).
								OnClick(func() { a.OpenDelete(att) })
						}
					})

					meta := dbType
					if alias != "" {
						meta += " · " + alias
					}
					if pText := strings.TrimSpace(att.Path); pText != "" {
						meta += " · " + pText
					}
					ui.Text(c, meta).FontSize(11).TextColor(p.Faint).SingleLine().FillWidth()
				})
			})

			if row.DoubleClicked() {
				a.OpenEdit(att)
			}
			row.PopoverMenu(func(m *ui.Menu) {
				if connected {
					if m.Item("Detach").Disabled(a.BusyID != 0).Chosen() {
						a.detachEntry(att, alias)
					}
				} else {
					if m.Item("Attach Now").Disabled(a.BusyID != 0).Chosen() {
						a.attachEntry(att)
					}
				}
				if m.Item("Edit…").Chosen() {
					a.OpenEdit(att)
				}
				m.Separator()
				if m.Item("Delete…").Chosen() {
					a.OpenDelete(att)
				}
			}, frosted.MenuOptions())
		}
	})
}

func (a *Module) DialogView(c *ui.Context) {
	d := &a.Dialog
	if !d.Open {
		return
	}
	t := c.Theme()
	p := a.CurrentPalette()
	windowWidth, _ := c.Size()

	c.Key("attach-dialog")
	modal := ui.Modal(c, &d.Open, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			if d.Removing {
				ui.Text(c, "Delete Attach").FontSize(17).Bold()
				ui.Text(c, fmt.Sprintf("Remove “%s” from configured attachs?", d.Title)).FillWidth()
				if d.Err != nil {
					ui.Text(c, d.Err.Error()).FillWidth().TextColor(t.Danger).Role(ui.RoleAlert)
				}
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					delBtn := ui.ButtonBase(c).FillWidth().Height(28).Padding(0, 14).Radius(t.Radius).Center().
						Background(p.DangerFill).TextColor(p.DangerText).Label("Delete").
						OnClick(a.submitAttachDialog)
					if delBtn.Pressed() {
						delBtn.Background(p.DangerPressed)
					} else if delBtn.Hovered() {
						delBtn.Background(p.DangerHover)
					}
					delBtn.Children(func() {
						ui.Text(c, "Delete").FontSize(13).FontWeight(500).TextColor(p.DangerText)
					})
					ui.Button(c, "Cancel").FillWidth().OnClick(func() { d.Open = false })
				})
				return
			}

			heading := "Add Attach"
			if d.Editing {
				heading = "Edit Attach"
			}
			ui.Text(c, heading).FontSize(17).Bold()

			ui.Column(c).FillWidth().Gap(4).Children(func() {
				ui.Text(c, "Title").FontSize(12).TextColor(p.Muted)
				ui.TextInput(c, &d.Title).Label("Attach title").Placeholder("e.g. Analytics DB").
					PlaceholderColor(p.Placeholder).FillWidth().AutoFocus().OnSubmit(a.submitAttachDialog)
			})

			ui.Column(c).FillWidth().Gap(4).Children(func() {
				ui.Text(c, "Type").FontSize(12).TextColor(p.Muted)
				selectedIdx := max(0, slices.Index(attachTypes, d.dbType))
				seg := ui.SegmentedBase(c, &selectedIdx, len(attachTypes))
				seg.Track.FillWidth().Height(26).Padding(2).Gap(2).Radius(6).
					Background(p.Surface).Border(a.BorderWidth(), t.Border).
					Label("Attach type").OnChange(func() {
					if selectedIdx >= 0 && selectedIdx < len(attachTypes) {
						d.dbType = attachTypes[selectedIdx]
						d.Err = nil
					}
				}).Children(func() {
					for i, typ := range attachTypes {
						s := seg.Segment(i)
						active := selectedIdx == i
						s.Grow(1).FillHeight().Radius(4).Label(typ)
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
							ui.Text(c, typ).FontSize(12).FontWeight(500).TextColor(col).SingleLine()
						})
					}
				})
			})

			pathPlaceholder := "/path/to/database.db or :memory:"
			if d.dbType == "postgres" {
				pathPlaceholder = "host=127.0.0.1 port=5432 dbname=db user=postgres password=..."
			} else if d.dbType == "mysql" {
				pathPlaceholder = "host=localhost port=3306 user=root password=... database=test"
			} else if d.dbType == "sqlite" {
				pathPlaceholder = "/path/to/sqlite.db"
			}

			ui.Column(c).FillWidth().Gap(4).Children(func() {
				ui.Text(c, "Path / Connection String").FontSize(12).TextColor(p.Muted)
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.TextInput(c, &d.Path).Label("Attach path").Placeholder(pathPlaceholder).
						PlaceholderColor(p.Placeholder).FillWidth().MinWidth(0).OnSubmit(a.submitAttachDialog)
					if d.dbType == "duckdb" || d.dbType == "sqlite" {
						ui.Button(c, "Browse…").FillWidth().Height(28).Padding(0, 10).OnClick(a.browseAttachPath)
					}
				})
			})

			ui.Column(c).FillWidth().Gap(4).Children(func() {
				ui.Text(c, "Alias").FontSize(12).TextColor(p.Muted)
				aliasPlaceholder := "Optional for DuckDB; required for other types"
				if d.dbType != "duckdb" {
					aliasPlaceholder = "Required database alias"
				}
				ui.TextInput(c, &d.Alias).Label("Attach alias").Placeholder(aliasPlaceholder).
					PlaceholderColor(p.Placeholder).FillWidth().OnSubmit(a.submitAttachDialog)
			})

			ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Children(func() {
				ui.Checkbox(c, &d.Manual, "Manual attach")
				ui.Checkbox(c, &d.readonly, "Read-only")
			})

			if d.Err != nil {
				ui.Text(c, d.Err.Error()).FillWidth().TextColor(t.Danger).Role(ui.RoleAlert)
			}

			ui.Column(c).FillWidth().Gap(8).Children(func() {
				ui.PrimaryButton(c, "Save").FillWidth().OnClick(a.submitAttachDialog)
				ui.Button(c, "Cancel").FillWidth().OnClick(func() { d.Open = false })
			})
		})
	})
	preferredW := modalsize.Form
	if d.Removing {
		preferredW = modalsize.Compact
	}
	modal.Width(modalsize.Width(windowWidth, preferredW)).Label("Attach dialog")
}
