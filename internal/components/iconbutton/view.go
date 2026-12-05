package iconbutton

import (
	"github.com/egoist/mygo/ui"
)

func View(c *ui.Context, label string, icon *ui.SVG) ui.Element {
	t := c.Theme()
	btn := ui.ButtonBase(c).Size(22, 22).Radius(t.Radius).Center().Tooltip(label).Label(label)
	if btn.Pressed() {
		btn.Background(t.SurfacePressed)
	} else if btn.Hovered() {
		btn.Background(t.SurfaceHover)
	}
	btn.Children(func() {
		ui.Icon(c, icon).FontSize(13)
	})
	return btn
}

func Small(c *ui.Context, label string, icon *ui.SVG) ui.Element {
	t := c.Theme()
	btn := ui.ButtonBase(c).Size(20, 20).Radius(t.Radius).Tooltip(label).Label(label).
		Children(func() {
			ui.Icon(c, icon).FontSize(13)
		})

	if btn.Hovered() {
		btn.Background(t.SurfaceHover)
	}
	return btn
}
