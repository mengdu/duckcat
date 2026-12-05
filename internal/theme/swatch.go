package theme

import "github.com/egoist/mygo/ui"

// Swatch tile dimensions in DIPs.
const (
	SwatchW float32 = 116
	SwatchH float32 = 70
)

const baseSwatchH float32 = 56

// PaintSwatch renders a miniature editor window preview in r using palette q.
func PaintSwatch(pt *ui.Painter, r ui.Rect, q *Palette) {
	if q == nil {
		return
	}
	k := r.H / baseSwatchH
	at := func(x, y, w, h float32) ui.Rect {
		return ui.Rect{X: r.X + x*k, Y: r.Y + y*k, W: w * k, H: h * k}
	}

	// Floating mini sidebar and nav indicators on the left.
	pt.Fill(ui.Rect{X: r.X + 3*k, Y: r.Y + 3*k, W: 16 * k, H: r.H - 6*k}, q.Chrome, 4*k)
	pt.Fill(at(6, 7, 10, 2.5), q.Muted.Alpha(0.6), 1.25*k)
	pt.Fill(at(6, 12, 8, 2.5), q.Accent, 1.25*k)
	pt.Fill(at(6, 17, 9, 2.5), q.Muted.Alpha(0.6), 1.25*k)

	// Mini SQL / code lines in syntax colors.
	s := q.Syntax
	lines := [][]struct {
		w   float32
		col ui.Color
	}{
		{{9, s[SyntaxKeyword]}, {14, s[SyntaxFunction]}},
		{{6, s[SyntaxKeyword]}, {15, s[SyntaxString]}},
		{{8, s[SyntaxVariable]}, {10, s[SyntaxType]}, {6, s[SyntaxNumber]}},
		{{18, s[SyntaxComment]}},
	}
	for li, words := range lines {
		x, y := float32(24), 10+float32(li)*9.5
		if li == 1 || li == 2 {
			x += 4
		}
		for _, wd := range words {
			pt.Fill(at(x, y, wd.w, 3), wd.col, 1.5*k)
			x += wd.w + 2.5
		}
		if li == 2 {
			// Caret after the last token on line 3.
			pt.Fill(at(x, y-1.5, 1.2, 6), q.Accent, 0)
		}
	}
}
