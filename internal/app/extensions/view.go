package extensions

import (
	"duckcat/internal/components/badge"
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/liststatus"
	"duckcat/internal/components/lucide"
	modalsize "duckcat/internal/components/modal"
	"duckcat/internal/db"
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/ui"
)

func (a *Module) View(c *ui.Context) {
	t := c.Theme()
	p := a.CurrentPalette()
	var startupList []string
	if a.Config != nil {
		startupList = a.Config.Extensions
	}
	filtered := a.sortedFilteredExtensions()

	ui.Box(c).Fill().Clip().Label("Extensions list").Children(func() {
		ui.Scroll(c).Fill().Gap(4).Padding(6, 8).Children(func() {
			ui.Row(c).FillWidth().Padding(2, 4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "STARTUP").FontSize(10.5).FontWeight(600).LetterSpacing(0.5).TextColor(p.Muted).Grow(1)
				ui.Text(c, fmt.Sprintf("%d", len(startupList))).FontSize(10.5).TextColor(p.Faint)
			})

			if len(startupList) == 0 {
				ui.Text(c, "No startup extensions").FontSize(12).TextColor(p.Faint).Padding(4, 6)
			} else {
				for _, rawName := range startupList {
					name := strings.TrimSpace(rawName)
					if name == "" {
						continue
					}
					c.Key("startup-ext-" + name)
					ext, known := a.lookupExtension(name)
					busy := strings.EqualFold(a.busyName, name)

					dotCol := p.Faint
					statusLabel := "pending"
					switch {
					case known && ext.Loaded:
						dotCol = t.Success
						statusLabel = "loaded"
					case known && ext.Installed:
						dotCol = p.Accent
						statusLabel = "installed"
					case known:
						statusLabel = "not installed"
					}

					row := ui.Row(c).FillWidth().Padding(5, 6).Gap(6).Radius(6).AlignItems(ui.Center)
					if row.Hovered() {
						row.Background(p.Hover)
					}
					if known && ext.Description != "" {
						row.Tooltip(ext.Description)
					}
					row.Children(func() {
						ui.Box(c).Size(6, 6).Radius(3).Background(dotCol).Shrink(0)
						ui.Text(c, name).FontSize(13).TextColor(p.Text).SingleLine().Grow(1).MinWidth(0)
						ui.Text(c, statusLabel).FontSize(10.5).TextColor(p.Faint).SingleLine().Shrink(0)
						if busy {
							loading.Ring(c, loading.Options{Size: 13, Color: t.Accent}).Label("Loading")
						} else {
							if !known || !ext.Loaded {
								installFirst := known && !ext.Installed
								iconbutton.Small(c, "Load "+name, lucide.IconPlay).
									Disabled(a.busyName != "").
									OnClick(func() { a.loadExtension(name, installFirst) })
							}
							iconbutton.Small(c, "Remove startup "+name, lucide.IconTrash).TextColor(t.Danger).
								OnClick(func() { a.removeStartupExtension(name) })
						}
					})
				}
			}

			ui.Box(c).Height(a.BorderWidth()).FillWidth().Background(t.Border).Margin(4, 0)

			ui.Row(c).FillWidth().Padding(2, 4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "AVAILABLE").FontSize(10.5).FontWeight(600).LetterSpacing(0.5).TextColor(p.Muted).Grow(1)
				ui.Text(c, fmt.Sprintf("%d", len(filtered))).FontSize(10.5).TextColor(p.Faint)
			})

			ui.Box(c).FillWidth().Padding(2, 0).Children(func() {
				ui.TextInput(c.Key("ext-filter"), &a.Filter).Height(26).FontSize(12).
					Placeholder("Filter extensions…").PlaceholderColor(p.Placeholder).
					Label("Filter extensions").FillWidth()
			})

			if a.Err != nil || len(filtered) == 0 {
				emptyMsg := "No extensions"
				if strings.TrimSpace(a.Filter) != "" && len(a.Items) > 0 {
					emptyMsg = "No matching extensions"
				}
				liststatus.View(c, 0, a.Loading, a.Err, !a.Loading, emptyMsg, a.Refresh)
			}

			for _, ext := range filtered {
				c.Key("avail-ext-" + ext.Name)
				pinned := a.isStartupExtension(ext.Name)
				busy := strings.EqualFold(a.busyName, ext.Name)

				dotCol := p.Faint
				if ext.Loaded {
					dotCol = t.Success
				} else if ext.Installed {
					dotCol = p.Accent
				}

				row := ui.Row(c).FillWidth().Padding(5, 6).Gap(6).Radius(6).AlignItems(ui.Center)
				if row.Hovered() {
					row.Background(p.Hover)
				}
				if ext.Description != "" {
					row.Tooltip(ext.Description)
				}

				row.Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(dotCol).Shrink(0)
					ui.Text(c, ext.Name).FontSize(13).TextColor(p.Text).SingleLine().Grow(1).MinWidth(0)
					if ext.Loaded {
						badge.View(c, "loaded", t.Success, t.Success.Alpha(0.14))
					} else if ext.Installed {
						badge.View(c, "installed", p.Accent, p.Accent.Alpha(0.14))
					}

					pinBtn := iconbutton.Small(c, "Toggle startup "+ext.Name, lucide.IconPin).
						OnClick(func() {
							if pinned {
								a.removeStartupExtension(ext.Name)
							} else if err := a.addStartupExtension(ext.Name, false); err != nil {
								a.ToastPending = err.Error()
							}
						})
					if pinned {
						pinBtn.TextColor(p.Accent)
					} else {
						pinBtn.TextColor(p.Faint)
					}

					if busy {
						loading.Ring(c, loading.Options{Size: 13, Color: t.Accent}).Label("Loading")
					} else if !ext.Loaded {
						if ext.Installed {
							iconbutton.Small(c, "Load extension "+ext.Name, lucide.IconPlay).
								Disabled(a.busyName != "").
								OnClick(func() { a.loadExtension(ext.Name, false) })
						} else {
							iconbutton.Small(c, "Install extension "+ext.Name, lucide.IconDownload).
								Disabled(a.busyName != "").
								OnClick(func() { a.loadExtension(ext.Name, true) })
						}
					}
				})
			}
		})
		if a.Loading {
			ui.Progress(c.Key("extensions-refresh-progress"), -1).Absolute().Top(0).Left(0).Right(0).Height(2).Label("Refreshing extensions")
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

	c.Key("extension-dialog")
	modal := ui.Modal(c, &d.Open, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Text(c, "Add Startup Extension").FontSize(17).Bold()
			ui.TextInput(c, &d.Name).Label("Extension name").
				Placeholder("e.g. spatial, json, httpfs").PlaceholderColor(p.Placeholder).FillWidth().
				AutoFocus().OnSubmit(a.submitExtensionDialog)

			q := strings.ToLower(strings.TrimSpace(d.Name))
			var suggestions []db.Extension
			for _, ext := range a.Items {
				if a.isStartupExtension(ext.Name) {
					continue
				}
				if q == "" || strings.Contains(strings.ToLower(ext.Name), q) {
					suggestions = append(suggestions, ext)
					if len(suggestions) >= 6 {
						break
					}
				}
			}
			if len(suggestions) > 0 {
				ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
					for _, sug := range suggestions {
						chip := ui.ButtonBase(c.Key("sug-"+sug.Name)).Height(22).Padding(0, 8).
							Radius(4).Background(p.Surface).Border(a.BorderWidth(), t.Border).
							Label("Select " + sug.Name).
							OnClick(func() {
								d.Name = sug.Name
								d.Err = nil
							})
						if chip.Hovered() {
							chip.Background(p.Hover)
						}
						chip.Children(func() {
							ui.Text(c, sug.Name).FontSize(11.5).TextColor(p.Text).SingleLine()
						})
					}
				})
			}

			ui.Checkbox(c, &d.LoadNow, "Load immediately")

			if d.Err != nil {
				ui.Text(c, d.Err.Error()).FillWidth().TextColor(t.Danger).Role(ui.RoleAlert)
			}
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				ui.PrimaryButton(c, "Add").FillWidth().OnClick(a.submitExtensionDialog)
				ui.Button(c, "Cancel").FillWidth().OnClick(func() { d.Open = false })
			})
		})
	})
	modal.Width(modalsize.Width(windowWidth, modalsize.Compact)).Label("Extension dialog")
}
