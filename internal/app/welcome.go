package app

import (
	"duckcat/internal/app/host"
	"duckcat/internal/app/savedquery"
	"duckcat/internal/components/lucide"
	"duckcat/internal/theme"
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed welcome_icon.png
var welcomeIconPNG []byte

var (
	welcomeIconOnce sync.Once
	welcomeIconBmp  *ui.Bitmap
)

func appIconBitmap() *ui.Bitmap {
	welcomeIconOnce.Do(func() {
		if bmp, err := ui.DecodeBitmap(welcomeIconPNG); err == nil {
			welcomeIconBmp = bmp
		}
	})
	return welcomeIconBmp
}

type welcomeAction struct {
	key     string
	label   string
	icon    *ui.SVG
	keys    []string
	onClick func()
}

func welcomeKeycaps(c *ui.Context, p *theme.Palette, active bool, keys ...string) {
	keyCol := p.Muted
	if active {
		keyCol = p.Text
	}
	ui.Row(c).Gap(4).Shrink(0).AlignItems(ui.Center).Children(func() {
		for _, k := range keys {
			ui.Box(c).MinWidth(20).Height(20).Padding(0, 5).Radius(5).Center().
				Background(p.Surface).Border(1, p.Border).Children(func() {
				ui.Text(c, k).FontSize(10.5).TextColor(keyCol).SingleLine()
			})
		}
	})
}

func (a *App) emptyWorkspaceView(c *ui.Context) {
	p := a.CurrentPalette()

	actions := []welcomeAction{
		{
			key:     "search",
			label:   "Search Queries…",
			icon:    lucide.IconFileSearch,
			keys:    []string{"⌘", "P"},
			onClick: func() { a.QuickOpen.Open(false) },
		},
		{
			key:     "new-query",
			label:   "New Query",
			icon:    lucide.IconFilePlus,
			keys:    []string{"⌘", "N"},
			onClick: func() { a.Query.NewScratchpadTab("", "", "", false) },
		},
		{
			key:     "add-query",
			label:   "Add Saved Query…",
			icon:    lucide.IconFileCode,
			onClick: func() { a.SavedQueries.Dialog = savedquery.DialogState{Open: true} },
		},
		{
			key:     "attach",
			label:   "Attach Database…",
			icon:    lucide.IconPlug,
			onClick: a.Attach.OpenAdd,
		},
		{
			key:     "query-logs",
			label:   "Query Logs",
			icon:    lucide.IconScrollText,
			onClick: a.QueryLogs.Toggle,
		},
		{
			key:     "toggle-sidebar",
			label:   "Toggle Sidebar",
			icon:    lucide.IconSidebar,
			keys:    []string{"⌘", "B"},
			onClick: func() { a.SidebarHidden = !a.SidebarHidden },
		},
		{
			key:     "theme",
			label:   "Color Theme…",
			icon:    lucide.IconSparkles,
			keys:    []string{"⌘", ","},
			onClick: a.Settings.Open,
		},
	}

	_, winH := c.Size()
	titleH := max(c.TitleBar().Height, host.TitleBarHeight)
	availH := max(winH-titleH-host.TopStripHeight, 0)

	ui.Scroll(c.Key("welcome-scroll")).Grow(1).FillWidth().MinHeight(0).Label("Welcome scroll").Children(func() {
		inner := ui.Column(c).FillWidth().Center().Padding(24)
		if availH > 0 {
			inner.MinHeight(availH)
		}
		inner.Children(func() {
			ui.Column(c.Key("welcome-content")).WidthPercent(100).MaxWidth(440).Gap(24).Label("Welcome").Children(func() {
				ui.Row(c).FillWidth().Padding(0, 10).Gap(14).AlignItems(ui.Center).Children(func() {
					if bmp := appIconBitmap(); bmp != nil {
						ui.Image(c, bmp).Size(44, 44).Fit(ui.Contain).Shrink(0)
					} else {
						ui.Box(c).Size(44, 44).Radius(10).Center().Background(p.Surface).Border(1, p.Border).Shrink(0).Children(func() {
							ui.Icon(c, lucide.IconDatabase).FontSize(22).TextColor(p.Accent)
						})
					}
					ui.Column(c).Gap(3).MinWidth(0).Grow(1).Children(func() {
						ui.Text(c, "Duckcat").FontSize(22).FontWeight(700).TextColor(p.Text).SingleLine()
						ui.Text(c, "A fast, local DuckDB SQL client").FontSize(12).TextColor(p.Muted).SingleLine()
					})
				})

				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, "START").FontSize(10.5).FontWeight(600).LetterSpacing(0.6).
						TextColor(p.Muted).Padding(0, 10, 4, 10).SingleLine()

					ui.Column(c).FillWidth().Gap(2).Children(func() {
						for _, item := range actions {
							row := ui.ButtonBase(c.Key("welcome:"+item.key)).
								FillWidth().Height(32).Padding(0, 10).Gap(12).Radius(7).
								Justify(ui.Start).AlignItems(ui.Center).
								Label(item.label).OnClick(item.onClick)

							hovered := row.Hovered()
							pressed := row.Pressed()
							active := hovered || pressed
							switch {
							case pressed:
								row.Background(p.SurfacePressed)
							case hovered:
								row.Background(p.Hover)
							}
							row.Transition(hoverFade)

							iconCol := p.Muted
							if active {
								iconCol = p.Text
							}
							row.Children(func() {
								ui.Icon(c, item.icon).FontSize(14).TextColor(iconCol).Shrink(0)
								ui.Text(c, item.label).FontSize(12.5).FontWeight(450).TextColor(p.Text).
									SingleLine().Grow(1).MinWidth(0)
								if len(item.keys) > 0 {
									welcomeKeycaps(c, p, active, item.keys...)
								}
							})
							if item.key == "query-logs" {
								a.QueryLogs.View(c, row)
							}
						}
					})
				})

				ui.Row(c).FillWidth().Padding(0, 10).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, lucide.IconGitHub).FontSize(13).TextColor(p.Muted).Shrink(0)
					ui.Link(c.Key("welcome-github"), "Star on GitHub", "https://github.com/mengdu/duckcat").
						FontSize(12).TextColor(p.Muted).Padding(4, 0).SingleLine()
				})
			})
		})
	})
}
