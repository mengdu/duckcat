package frosted

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

const (
	// DefaultRadius is the standard Gaussian blur sigma in DIPs for classic
	// frosted glass panels.
	DefaultRadius float32 = 14

	darkAlpha  float32 = 0.72
	lightAlpha float32 = 0.78
)

// Surface implements ui.Material by blurring the backdrop behind an element
// and tinting it with a translucent theme surface color. When ReduceTransparency
// is enabled, it falls back to an opaque surface fill.
type Surface struct {
	Radius float32
	Base   ui.Color
	Alpha  float32
}

// PaintMaterial paints the frosted glass backdrop over box rounded by radii.
func (s Surface) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	t := p.Theme()
	base := s.Base
	if base.A == 0 {
		base = t.Surface
	}
	if base.A == 0 {
		base = t.Background
	}
	if p.Preferences().ReduceTransparency {
		if base.A < 255 {
			base = base.Over(t.Background)
		}
		p.FillRadii(box, radii, base)
		return
	}
	radius := s.Radius
	if radius <= 0 {
		radius = DefaultRadius
	}
	alpha := s.Alpha
	if alpha <= 0 {
		if t.Dark {
			alpha = darkAlpha
		} else {
			alpha = lightAlpha
		}
	}
	glass.Blur{Radius: radius}.PaintMaterial(p, box, radii)
	p.FillRadii(box, radii, base.Alpha(alpha))
}

// StylePanel applies the default frosted glass material and compact width to a menu panel.
func StylePanel(panel ui.Element) {
	panel.MinWidth(140).Material(Surface{})
}

// StyleItem makes menu item rows compact while keeping panel-concentric corners.
func StyleItem(item ui.Element) {
	item.Padding(3, 7).Gap(4).Radius(4)
}

// MenuOptions returns PopoverMenuOptions styled with a frosted backdrop.
func MenuOptions() ui.PopoverMenuOptions {
	return ui.PopoverMenuOptions{Panel: StylePanel, Item: StyleItem}
}

// MenuButtonOptions returns PopoverMenuButtonOptions styled with a frosted backdrop.
func MenuButtonOptions(at, self ui.Anchor) ui.PopoverMenuButtonOptions {
	return ui.PopoverMenuButtonOptions{
		At:    at,
		Self:  self,
		Panel: StylePanel,
		Item:  StyleItem,
	}
}
