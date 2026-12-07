package settings

import (
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"
	"duckcat/internal/theme"
	"fmt"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *Module) View(c *ui.Context) {
	p := a.ApplyTheme(c, &a.fade)
	a.HandleZoomShortcuts(c)
	c.OnShortcut(ui.Cmd, ui.KeyW, func() {
		if a.window != nil {
			a.window.Close()
		}
	})

	ui.Row(c).Fill().Background(p.Editor).AlignItems(ui.Stretch).Children(func() {
		if showSidebar {
			a.settingsSidebarView(c, p)
		}
		ui.Column(c.Key("settings-main")).Grow(1).MinWidth(0).FillHeight().Children(func() {
			a.settingsAppearanceView(c, p)
		})
	})
}

func (a *Module) borderWidth() float32 {
	scale := a.displayScale
	if scale <= 0 {
		scale = a.DisplayScale
	}
	return a.BorderWidthForScale(scale)
}

func (a *Module) settingsSidebarView(c *ui.Context, p *theme.Palette) {
	ui.Column(c.Key("settings-sidebar")).Width(190).Shrink(0).Padding(14, 10, 10, 10).Gap(10).
		Background(p.Chrome).BorderWidth(0, a.borderWidth(), 0, 0).BorderColor(p.Border).Children(func() {
		ui.Column(c.Key("settings-sections")).Gap(2).Grow(1).Children(func() {
			item := ui.ButtonBase(c.Key("settings-sec-appearance")).FillWidth().Height(30).
				Padding(0, 10).Gap(8).Radius(6).Justify(ui.Start).AlignItems(ui.Center).
				Background(p.Active).Label("Appearance")
			item.Children(func() {
				ui.Icon(c, lucide.IconPalette).FontSize(14).TextColor(p.Accent).Shrink(0)
				ui.Text(c, "Appearance").FontSize(13).FontWeight(500).TextColor(p.Text).SingleLine().Grow(1)
			})
		})

		ui.Column(c.Key("settings-links")).Gap(2).Padding(8, 0, 0, 0).
			BorderWidth(a.borderWidth(), 0, 0, 0).BorderColor(p.Border).Children(func() {
			a.settingsSidebarLink(c, p, "themes-dir", lucide.IconFolderOpen, "themes/", "Open Themes Folder", a.openThemesDir)
			a.settingsSidebarLink(c, p, "config-yaml", lucide.IconFileText, "config.yaml", "Reveal config.yaml", a.revealConfigFile)
		})
	})
}

func (a *Module) settingsSidebarLink(c *ui.Context, p *theme.Palette, key string, icon *ui.SVG, title, tooltip string, onClick func()) {
	btn := ui.ButtonBase(c.Key("settings-link-"+key)).FillWidth().Height(28).
		Padding(0, 8).Gap(8).Radius(6).Justify(ui.Start).AlignItems(ui.Center).
		Label(tooltip).Tooltip(tooltip).OnClick(onClick)
	col := p.Muted
	if btn.Hovered() {
		btn.Background(p.Hover)
		col = p.Text
	}
	btn.Children(func() {
		ui.Icon(c, icon).FontSize(13).TextColor(col).Shrink(0)
		ui.Text(c, title).FontSize(12).TextColor(col).SingleLine().Grow(1).MinWidth(0)
		ui.Icon(c, lucide.IconExternal).FontSize(11).TextColor(p.Faint).Shrink(0)
	})
}

func (a *Module) settingsAppearanceView(c *ui.Context, p *theme.Palette) {
	services := c.Services()
	reg := a.EnsureThemes()
	currentTheme := a.CurrentThemeID()
	currentAp := a.CurrentAppearance()
	fixedAp := reg.FixedAppearance(currentTheme)

	// Header
	ui.Row(c.Key("settings-head")).Height(52).Padding(0, 22).Gap(10).AlignItems(ui.Center).Shrink(0).
		BorderWidth(0, 0, a.borderWidth(), 0).BorderColor(p.Border).Children(func() {
		ui.Box(c.Key("settings-head-icon")).Size(26, 26).Radius(7).Shrink(0).Center().
			Background(p.Accent.Alpha(0.14)).Children(func() {
			ui.Icon(c, lucide.IconPalette).FontSize(14).TextColor(p.Accent)
		})
		ui.Text(c.Key("settings-head-title"), "Appearance").FontSize(16).FontWeight(600).TextColor(p.Text).SingleLine().Grow(1)
	})

	// Scrollable body
	ui.Scroll(c.Key("settings-scroll")).Grow(1).MinHeight(0).Children(func() {
		ui.Column(c.Key("settings-page")).Padding(20, 26, 28, 26).Gap(14).AlignSelf(ui.Center).
			WidthPercent(100).MaxWidth(740).Children(func() {

			// Main Appearance Card
			ui.Column(c.Key("settings-card")).Radius(10).Clip().
				Background(p.Text.Alpha(0.025)).Border(1, p.Border).Children(func() {

				// Section 1: Theme swatches
				ui.Column(c.Key("settings-theme-section")).Padding(16, 18).Gap(14).Children(func() {
					ui.Row(c.Key("settings-theme-header")).Gap(12).AlignItems(ui.Start).Children(func() {
						ui.Column(c.Key("settings-theme-meta")).Grow(1).MinWidth(0).Gap(3).Children(func() {
							ui.Row(c.Key("settings-theme-title-row")).Gap(6).AlignItems(ui.Center).Children(func() {
								ui.Text(c, "Theme").FontSize(14).FontWeight(600).TextColor(p.Text).SingleLine()
								if currentTheme != "" {
									ui.Box(c.Key("theme-modified-dot")).Size(6, 6).Radius(3).Background(p.Accent).Label("Modified")
								}
							})
							ui.Text(c, "Color palette across the workspace, SQL editor, and data grid. Custom themes load from <homeDir>/themes/<name>/info.json (optional theme-dark.json and theme-light.json).").
								FontSize(12).TextColor(p.Muted)
						})

						ui.Row(c.Key("settings-theme-actions")).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
							if currentTheme != "" {
								iconbutton.View(c, "Reset Theme", lucide.IconUndo).OnClick(func() {
									a.SetTheme("")
								})
							}
							reloadBtn := ui.Button(c.Key("settings-reload-themes"), "").Height(24).Padding(0, 8).Gap(5).
								Label("Reload Themes").Tooltip("Reload themes from disk").OnClick(func() {
								customN, errN := a.ReloadThemes()
								if errN > 0 {
									c.Toast(fmt.Sprintf("Loaded %d custom themes (%d errors)", customN, errN))
								} else {
									c.Toast(fmt.Sprintf("Reloaded themes (%d custom)", customN))
								}
							})
							reloadBtn.Children(func() {
								ui.Icon(c, lucide.IconRefresh).FontSize(12)
								ui.Text(c, "Reload").FontSize(12).SingleLine()
							})
							openBtn := ui.Button(c.Key("settings-open-themes"), "").Height(24).Padding(0, 8).Gap(5).
								Label("Open Themes Folder").Tooltip("Open themes folder").OnClick(a.openThemesDir)
							openBtn.Children(func() {
								ui.Icon(c, lucide.IconFolderOpen).FontSize(12)
								ui.Text(c, "Folder").FontSize(12).SingleLine()
							})
						})
					})

					a.settingsThemeTilesView(c, p, currentTheme)

					if loadErrs := reg.LoadErrors(); len(loadErrs) > 0 {
						ui.Column(c.Key("settings-theme-errors")).Padding(10, 12).Gap(4).Radius(6).
							Background(p.DangerFg.Alpha(0.08)).Border(1, p.DangerFg.Alpha(0.3)).Children(func() {
							ui.Text(c, "Some custom themes failed to load:").FontSize(12).FontWeight(600).TextColor(p.DangerFg)
							for i, le := range loadErrs {
								c.Key(fmt.Sprintf("theme-err-%d-%s", i, le.Folder))
								ui.Text(c, fmt.Sprintf("%s/%s: %s", le.Folder, filepath.Base(le.Path), le.Err)).
									FontSize(11).TextColor(p.Muted)
							}
						})
					}
				})

				ui.Row(c.Key("settings-card-rule")).Height(1).Margin(0, 16).Background(p.Border).Shrink(0)

				// Section 2: Appearance (System | Light | Dark)
				ui.Row(c.Key("settings-appearance-row")).Padding(14, 18).Gap(16).AlignItems(ui.Center).Children(func() {
					ui.Column(c.Key("settings-appearance-meta")).Grow(1).MinWidth(0).Gap(3).Children(func() {
						ui.Row(c.Key("settings-appearance-title-row")).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Text(c, "Appearance").FontSize(14).FontWeight(600).TextColor(p.Text).SingleLine()
							if currentAp != "" {
								ui.Box(c.Key("ap-modified-dot")).Size(6, 6).Radius(3).Background(p.Accent).Label("Modified")
							}
						})
						desc := "Follow the system appearance, or force Light or Dark mode."
						if fixedAp != "" {
							desc = fmt.Sprintf("Locked to %s by the selected theme.", fixedAp)
						}
						ui.Text(c, desc).FontSize(12).TextColor(p.Muted)
					})

					ui.Row(c.Key("settings-appearance-controls")).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
						if currentAp != "" {
							iconbutton.View(c, "Reset Appearance", lucide.IconUndo).OnClick(func() {
								a.SetAppearance("")
							})
						}
						apSel := 0
						switch currentAp {
						case "light":
							apSel = 1
						case "dark":
							apSel = 2
						}
						was := apSel
						seg := ui.Segmented(c.Key("settings-appearance"), &apSel, "System", "Light", "Dark").
							Label("Appearance")
						if fixedAp != "" {
							seg.Disabled(true).Tooltip("Locked by the selected theme")
						}
						if apSel != was && fixedAp == "" {
							switch apSel {
							case 0:
								a.SetAppearance("")
							case 1:
								a.SetAppearance("light")
							case 2:
								a.SetAppearance("dark")
							}
						}
					})
				})
			})

			// Custom Themes Folder Reference Card
			ui.Row(c.Key("settings-themes-path-card")).Padding(12, 16).Gap(12).AlignItems(ui.Center).
				Radius(10).Background(p.Text.Alpha(0.02)).Border(1, p.Border).Children(func() {
				ui.Column(c.Key("settings-themes-path-info")).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, "External Themes Directory").FontSize(12).FontWeight(600).TextColor(p.Text).SingleLine()
					ui.Text(c, filepath.Join(reg.Dir(), "<theme-name>", "info.json")+"  (optional: theme-dark.json, theme-light.json)").
						FontSize(11).TextColor(p.Muted).SingleLine()
				})
				ui.Button(c.Key("settings-copy-themes-path"), "Copy Path").Height(26).Padding(0, 10).OnClick(func() {
					services.WriteClipboard(reg.Dir())
					c.Toast("Themes path copied")
				})
			})
		})
	})
}

func (a *Module) settingsThemeTilesView(c *ui.Context, p *theme.Palette, chosen string) {
	reg := a.EnsureThemes()
	all := reg.All()
	if len(all) == 0 {
		return
	}

	windowDark := c.Theme().Dark
	switch a.CurrentAppearance() {
	case "light":
		windowDark = false
	case "dark":
		windowDark = true
	}

	sel := 0
	for i, info := range all {
		if info.ID == chosen {
			sel = i
			break
		}
	}
	was := sel

	tiles := ui.SegmentedBase(c.Key("settings-themes"), &sel, len(all))
	tiles.Track.Wrap().Gap(12).Label("Theme").Children(func() {
		for i, info := range all {
			on := i == sel
			c.Key("theme-tile-" + info.ID)
			tile := tiles.Segment(i).Column().Width(theme.SwatchW).Gap(7).
				AlignItems(ui.Center).Label(info.Name).Tooltip(info.Description).FocusRing(false)

			hovered := tile.Hovered()
			pose := ui.Pose{}
			switch {
			case tile.Pressed():
				pose.Scale = 0.97
			case hovered:
				pose.Y = -2
			}

			q := reg.Palette(info.ID, windowDark)
			tile.Children(func() {
				frame := ui.Box(c.Key("frame")).Size(theme.SwatchW, theme.SwatchH).Shrink(0)
				frame.AnimatePose(pose, ui.Snappy)
				frame.Children(func() {
					edge := q.Border
					if hovered && !on {
						edge = p.Muted.Alpha(0.6)
					}
					ui.Box(c.Key("swatch")).Size(theme.SwatchW, theme.SwatchH).
						Radius(8).Background(q.Editor).Border(1, edge).Clip().
						Draw(func(pt *ui.Painter, r ui.Rect) {
							theme.PaintSwatch(pt, r, q)
						})
					if on {
						ring := ui.Box(c.Key("ring")).Absolute().Left(-4).Top(-4).Right(-4).Bottom(-4).
							Radius(11).Border(2, p.Accent)
						if tile.FocusVisible() {
							ring.Shadow(0, 0, 0, 3, p.Accent.Alpha(0.25))
						}
						ring.Transition(ui.ElementTransition{
							Duration: 180 * time.Millisecond,
							Ease:     ui.EaseInOut,
							Match:    settingsThemeRing{},
						})
						ui.Box(c.Key("check")).Absolute().Top(-7).Right(-7).Size(18, 18).
							Radius(9).Background(p.Fill).Border(2, p.Editor).Center().Children(func() {
							ui.Icon(c, lucide.IconCheck).FontSize(10).TextColor(p.FillText)
						})
					}
				})

				col, weight := p.Muted, 400
				if on {
					col, weight = p.Text, 600
				}
				ui.Text(c.Key("name"), info.Name).FontSize(12).FontWeight(weight).
					TextColor(col).SingleLine().MaxWidth(theme.SwatchW)
			})
		}
	})

	if sel != was && sel >= 0 && sel < len(all) {
		a.SetTheme(all[sel].ID)
	}
}
