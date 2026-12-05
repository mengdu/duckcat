package app

import (
	"duckcat/internal/app/host"
	"duckcat/internal/app/savedquery"
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"

	"github.com/egoist/mygo/ui"
)

type sidebarSection int

const (
	sidebarDatabases sidebarSection = iota
	sidebarQueries
	sidebarAttachs
	sidebarExtensions
)

func (a *App) sidebarSwitchButton(c *ui.Context, icon *ui.SVG, label string, active bool, onClick func()) {
	p := a.CurrentPalette()
	b := ui.ButtonBase(c.Key("sb-switch:"+label)).Size(26, 24).Radius(5).
		Justify(ui.Center).AlignItems(ui.Center).
		Label(label)

	col := p.Muted
	if active {
		b.Background(p.Active)
		col = p.Text
	} else if b.Hovered() {
		b.Background(p.Hover)
		col = p.Text
	}
	b.Transition(hoverFade)
	pressPose(b)
	b.Children(func() {
		ui.Icon(c, icon).FontSize(14).TextColor(col)
	})
	if b.Clicked() {
		onClick()
	}
}

func (a *App) sidebar(c *ui.Context) {
	t := c.Theme()
	p := a.CurrentPalette()

	sectionKey := "databases"
	title := "DATABASES"
	switch a.sidebarTab {
	case sidebarQueries:
		sectionKey = "query"
		title = "QUERY"
	case sidebarAttachs:
		sectionKey = "attachs"
		title = "ATTACHS"
	case sidebarExtensions:
		sectionKey = "extensions"
		title = "EXTENSIONS"
	}

	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Height(host.TopStripHeight).FillWidth().Shrink(0).
			Padding(0, 6, 0, 8).Gap(2).AlignItems(ui.Center).
			BorderWidth(0, 0, a.BorderWidth(), 0).
			BorderColor(t.Border).
			Label("Sidebar header").
			Children(func() {
				a.sidebarSwitchButton(c, lucide.IconDatabase, "Databases", a.sidebarTab == sidebarDatabases, func() {
					a.sidebarTab = sidebarDatabases
				})
				a.sidebarSwitchButton(c, lucide.IconFileCode, "Query", a.sidebarTab == sidebarQueries, func() {
					a.sidebarTab = sidebarQueries
				})
				a.sidebarSwitchButton(c, lucide.IconPlug, "Attachs", a.sidebarTab == sidebarAttachs, func() {
					a.sidebarTab = sidebarAttachs
				})
				a.sidebarSwitchButton(c, lucide.IconBox, "Extensions", a.sidebarTab == sidebarExtensions, func() {
					a.sidebarTab = sidebarExtensions
					if len(a.Extensions.Items) == 0 && !a.Extensions.Loading && a.Extensions.Err == nil {
						a.Extensions.Refresh()
					}
				})

				ui.Text(c, title).FontSize(11).FontWeight(600).LetterSpacing(0.6).
					TextColor(p.Muted).Padding(0, 0, 0, 6).SingleLine().Grow(1).Shrink(1).MinWidth(0)

				ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
					switch a.sidebarTab {
					case sidebarQueries:
						iconbutton.Small(c, "Refresh Queries", lucide.IconRefresh).
							Disabled(a.SavedQueries.Loading).OnClick(a.SavedQueries.Refresh)
						iconbutton.Small(c, "Add Query", lucide.IconPlus).
							Disabled(a.SavedQueries.Loading).OnClick(func() {
							a.SavedQueries.Dialog = savedquery.DialogState{Open: true}
						})
					case sidebarAttachs:
						iconbutton.Small(c, "Add Attach", lucide.IconPlus).OnClick(a.Attach.OpenAdd)
					case sidebarExtensions:
						iconbutton.Small(c, "Refresh Extensions", lucide.IconRefresh).
							Disabled(a.Extensions.Loading).OnClick(a.Extensions.Refresh)
						iconbutton.Small(c, "Add Startup Extension", lucide.IconPlus).OnClick(a.Extensions.OpenAdd)
					default:
						iconbutton.Small(c, "Refresh Databases", lucide.IconRefresh).
							Disabled(a.Catalog.Loading).OnClick(a.Catalog.Refresh)
						iconbutton.Small(c, "Add Attach", lucide.IconPlus).OnClick(a.Attach.OpenAdd)
					}
				})
			})

		ui.Column(c.Key("sidebar-body:" + sectionKey)).FillWidth().Grow(1).Basis(0).MinHeight(0).Clip().Children(func() {
			switch a.sidebarTab {
			case sidebarQueries:
				a.SavedQueries.View(c)
			case sidebarAttachs:
				a.Attach.View(c)
			case sidebarExtensions:
				a.Extensions.View(c)
			default:
				a.Catalog.View(c)
			}
		})

		settings := ui.Row(c).Label("settings").Height(host.BottomBarHeight).Shrink(0).Gap(10).
			Padding(0, 15).AlignItems(ui.Center).
			Cursor(ui.CursorPointer).
			BorderWidth(a.BorderWidth(), 0, 0, 0).
			BorderColor(t.Border).
			OnClick(a.Settings.Open).
			Children(func() {
				ui.Icon(c, lucide.IconSettings).FontSize(13).TextColor(t.TextMuted)
				ui.Text(c, "Settings").FontSize(12)
			})
		if settings.Hovered() {
			settings.Background(t.SurfaceHover)
		}
		a.sidebarResizeControl(c)
	})
}

func (a *App) sidebarResizeControl(c *ui.Context) {
	t := c.Theme()
	windowWidth, _ := c.Size()
	grip := ui.Box(c).Absolute().Top(0).Bottom(0).Right(0).Width(6).
		Cursor(ui.CursorResizeEW).Role(ui.RoleSplitter).Label("sidebar-resize-control")
	overshoot := ui.Local(grip, "overshoot", func() float32 { return 0 })
	dx, _, held := grip.Dragged()
	if held && !a.SidebarHidden {
		want := a.SidebarWidth + dx + *overshoot
		a.SidebarWidth = min(max(want, 160), windowWidth*3/4)
		*overshoot = want - a.SidebarWidth
	} else {
		*overshoot = 0
	}
	if held || grip.Hovered() {
		grip.Children(func() {
			ui.Box(c).Absolute().Top(0).Bottom(0).Right(0).Width(1).Background(t.Accent)
		})
	}
}
