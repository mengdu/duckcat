package selectmenu

import (
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/lucide"

	"github.com/egoist/mygo/ui"
)

func View(c *ui.Context, label, current, placeholder string, options []string, onSelect func(string)) ui.Element {
	t := c.Theme()
	display := current
	muted := false
	if display == "" {
		display = placeholder
		muted = true
	}

	btn := ui.ButtonBase(c).Height(24).Padding(0, 8).Gap(6).Radius(t.Radius).
		Background(t.Background).Border(1, t.Border).Label(label)
	if btn.Pressed() {
		btn.Background(t.SurfacePressed)
	} else if btn.Hovered() {
		btn.Background(t.SurfaceHover)
	}
	btn.Children(func() {
		txt := ui.Text(c, display).FontSize(12).SingleLine().MaxWidth(140)
		if muted {
			txt.TextColor(t.TextMuted)
		}
		ui.Icon(c, lucide.IconChevronDown).FontSize(12).TextColor(t.TextMuted).Shrink(0)
	})

	btn.PopoverMenuButton(func(m *ui.Menu) {
		if len(options) == 0 {
			m.Item("(None)").Disabled(true)
			return
		}
		for _, opt := range options {
			if m.Item(opt).Checked(opt == current).Chosen() {
				onSelect(opt)
			}
		}
	}, frosted.MenuButtonOptions(0, 0))
	return btn
}
