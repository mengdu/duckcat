package badge

import (
	"github.com/egoist/mygo/ui"
)

func View(c *ui.Context, text string, fg, bg ui.Color) ui.Element {
	return ui.Box(c).Padding(1, 5).Radius(4).Background(bg).Shrink(0).Children(func() {
		ui.Text(c, text).FontSize(10).FontWeight(500).TextColor(fg).SingleLine()
	})
}
