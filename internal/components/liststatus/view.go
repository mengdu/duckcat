package liststatus

import (
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"

	"github.com/egoist/mygo/ui"
)

func View(c *ui.Context, depth int, loading bool, err error, empty bool, emptyLabel string, retry func()) {
	t := c.Theme()
	ui.Row(c).Padding(5, 10).PaddingStart(24 + 16*float32(depth)).Gap(5).Children(func() {
		switch {
		case loading:
			ui.Text(c, "Loading…").FontSize(13).TextColor(t.TextMuted)
		case err != nil:
			ui.Text(c, "Load failed").FontSize(13).TextColor(t.TextMuted).Tooltip(err.Error())
			iconbutton.Small(c, "Retry", lucide.IconRefresh).OnClick(retry)
		case empty:
			ui.Text(c, emptyLabel).FontSize(13).TextColor(t.TextMuted)
		}
	})
}
