package catalog

import (
	"time"

	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/ui"
)

const completionStatusDelay = 150 * time.Millisecond

// CompletionStatusView keeps fast metadata loads quiet and schedules the frame
// that reveals a slower request, even when the user stops interacting.
func (a *Module) CompletionStatusView(c *ui.Context) {
	if !a.CompletionLoading {
		return
	}
	elapsed := max(time.Duration(0), c.Now().Sub(a.completionStartedAt))
	if elapsed < completionStatusDelay {
		c.After(completionStatusDelay - elapsed)
		return
	}
	ui.Row(c.Key("completion-loading-status")).Gap(5).AlignItems(ui.Center).MinWidth(0).Shrink(1).
		Role(ui.RoleStatus).Label("Loading completions").Children(func() {
		loading.Ring(c, loading.Options{Size: 11, Color: a.CurrentPalette().Accent}).Shrink(0)
		ui.Text(c, "Loading completions…").FontSize(11).TextColor(a.CurrentPalette().StatusFg).
			SingleLine().MinWidth(0).Shrink(1)
	})
}
