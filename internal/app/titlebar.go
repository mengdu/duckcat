package app

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/lucide"
	"runtime"
	"time"

	"github.com/egoist/mygo/ui"
)

var hoverFade = ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond}

func pressPose(b ui.Element) {
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = 0.96
	}
	b.AnimatePose(pose, ui.Snappy)
}

func (a *App) titleBarIconButton(c *ui.Context, icon *ui.SVG, label string) ui.Element {
	p := a.CurrentPalette()
	b := ui.ButtonBase(c).Size(26, 24).Radius(5).Justify(ui.Center).AlignItems(ui.Center).
		Label(label).Tooltip(label)
	col := p.Muted
	switch {
	case b.Pressed():
		b.Background(p.SurfacePressed)
		col = p.Text
	case b.Hovered():
		b.Background(p.Hover)
		col = p.Text
	}
	b.Transition(hoverFade)
	pressPose(b)
	b.Children(func() {
		ui.Icon(c, icon).FontSize(15).TextColor(col)
	})
	return b
}

func (a *App) titleBarView(c *ui.Context) {
	bar := c.TitleBar()
	p := a.CurrentPalette()
	t := c.Theme()

	rightPad := bar.Right + 8
	if runtime.GOOS == "linux" && bar.Right > 0 {
		rightPad = bar.Right - 2
	}
	leftPad := bar.Left + 10
	// Equal side lanes keep the search centered on the window even when native
	// window controls occupy only one side. Padding keeps the sidebar in place.
	sideWidth := max(leftPad+32, rightPad)

	ui.Row(c).Height(max(bar.Height, host.TitleBarHeight)).FillWidth().Shrink(0).
		AlignItems(ui.Center).
		Background(p.Chrome).
		BorderWidth(0, 0, a.BorderWidth(), 0).
		BorderColor(t.Border).
		DragWindow().
		Children(func() {
			ui.Row(c).Basis(sideWidth).Grow(1).MinWidth(sideWidth).
				Padding(0, 0, 0, leftPad).Gap(2).AlignItems(ui.Center).Children(func() {
				tip := "Hide Sidebar (⌘B)"
				icon := lucide.IconSidebarFilled
				if a.SidebarHidden {
					tip = "Show Sidebar (⌘B)"
					icon = lucide.IconSidebar
				}
				a.titleBarIconButton(c, icon, tip).OnClick(func() {
					a.SidebarHidden = !a.SidebarHidden
				})
			})

			ui.Row(c).Width(420).MaxWidthPercent(62).Shrink(1).MinWidth(0).
				Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				a.commandCenterView(c)
			})

			ui.Row(c).Basis(sideWidth).Grow(1).MinWidth(sideWidth).
				Padding(0, rightPad, 0, 0).Justify(ui.End).Gap(2).AlignItems(ui.Center)
		})
}

func (a *App) commandCenterView(c *ui.Context) {
	p := a.CurrentPalette()
	b := ui.ButtonBase(c.Key("command-center")).Bind(&a.commandCenterHandle).
		Height(24).FillWidth().Padding(0, 10).Gap(8).
		Radius(6).Clip().Justify(ui.Center).AlignItems(ui.Center).
		Border(1, p.Border).Background(p.Surface).
		Label("Search Queries").Tooltip("Search Queries (⌘P)")

	hovered := b.Hovered()
	switch {
	case b.Pressed():
		b.Background(p.SurfacePressed)
	case hovered:
		b.Background(p.SurfaceHover).Border(1, p.Border.Mix(p.Muted, 0.3))
	}
	b.Transition(hoverFade)

	bounds := a.commandCenterHandle.Bounds(c)
	room := bounds.W - 2*10 - 12 - 2*8
	b.Children(func() {
		col := p.Faint
		if hovered {
			col = p.Muted
		}
		ui.Icon(c, lucide.IconSearch).FontSize(12).TextColor(col)
		// The icon remains usable when a narrow window has no room for a title.
		if bounds.W > 0 && room < 32 {
			return
		}

		if tab := a.Query.ActiveTab(); tab != nil {
			name := tab.Title
			if tab.Dirty() {
				name = "● " + name
			}
			dbCtx := tab.Database
			if tab.Schema != "" && tab.Schema != "main" {
				if dbCtx != "" {
					dbCtx += "." + tab.Schema
				} else {
					dbCtx = tab.Schema
				}
			}
			nameW, _ := c.MeasureText(0, ui.Span{Text: name, Size: 12, Weight: 550})
			if dbCtx != "" && room > 0 {
				dbW, _ := c.MeasureText(0, ui.Span{Text: dbCtx, Size: 12})
				if nameW+8+dbW > room {
					dbCtx = ""
				}
			}
			ui.Text(c, name).FontSize(12).FontWeight(550).TextColor(p.Text).
				SingleLine().Shrink(1).MinWidth(min(32, nameW))
			if dbCtx != "" {
				ui.Text(c, dbCtx).FontSize(12).TextColor(p.Faint).
					SingleLine().Shrink(1).MinWidth(24)
			}
		} else {
			ui.Text(c, "Search queries").FontSize(12).FontWeight(500).TextColor(p.Muted).SingleLine()
		}
	})

	b.OnClick(func() {
		a.QuickOpen.Open(false)
	})
}
