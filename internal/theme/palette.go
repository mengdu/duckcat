package theme

import (
	"duckcat/internal/components/datagrid"
	"duckcat/internal/components/objectviewer"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// SyntaxKind identifies a token role styled by a theme palette.
type SyntaxKind uint8

const (
	SyntaxPlain SyntaxKind = iota
	SyntaxKeyword
	SyntaxType
	SyntaxFunction
	SyntaxString
	SyntaxNumber
	SyntaxComment
	SyntaxOperator
	SyntaxPunctuation
	SyntaxConstant
	SyntaxBuiltin
	SyntaxTag
	SyntaxAttribute
	SyntaxVariable
	SyntaxHeading
	SyntaxDeleted
	SyntaxInserted
	SyntaxKinds
)

const (
	fadeDuration = 180 * time.Millisecond
)

var (
	colorBlack = ui.Hex("#000000")
	colorWhite = ui.Hex("#ffffff")
)

// Palette defines the full color system of a Duckcat theme for UI chrome,
// SQL/JSON editors, and the DataGrid result view.
type Palette struct {
	Dark bool
	Mono bool

	Editor         ui.Color
	Chrome         ui.Color
	Panel          ui.Color
	Strip          ui.Color
	Border         ui.Color
	Hover          ui.Color
	Active         ui.Color
	Text           ui.Color
	Muted          ui.Color
	Faint          ui.Color
	Placeholder    ui.Color
	Accent         ui.Color
	AccentDim      ui.Color
	Fill           ui.Color
	FillHover      ui.Color
	FillPressed    ui.Color
	FillText       ui.Color
	DangerFill     ui.Color
	DangerHover    ui.Color
	DangerPressed  ui.Color
	DangerText     ui.Color
	Surface        ui.Color
	SurfaceHover   ui.Color
	SurfacePressed ui.Color
	Scrollbar      ui.Color
	Inverse        ui.Color
	InverseText    ui.Color
	Status         ui.Color
	StatusFg       ui.Color
	Shadow         ui.Color

	Line        ui.Color
	Selection   ui.Color
	Selected    ui.Color
	SelectedDim ui.Color
	Gutter      ui.Color
	GutterNow   ui.Color
	Modified    ui.Color
	Danger      ui.Color
	Match       ui.Color
	MatchNow    ui.Color
	MatchRing   ui.Color
	Guide       ui.Color
	GuideNow    ui.Color
	Bracket     ui.Color
	Word        ui.Color
	Cursor      ui.Color
	Added       ui.Color
	Changed     ui.Color
	Removed     ui.Color

	ModifiedFg ui.Color
	AddedFg    ui.Color
	RemovedFg  ui.Color
	DangerFg   ui.Color

	Syntax [SyntaxKinds]ui.Color
	Ansi   [16]ui.Color

	edTheme *editor.Theme
}

func (p *Palette) derive() *Palette {
	if p.Strip.A == 0 {
		p.Strip = p.Chrome
	}
	if p.Panel.A == 0 {
		p.Panel = p.Chrome
	}
	if p.Status.A == 0 {
		p.Status = p.Chrome
	}
	if p.StatusFg.A == 0 {
		p.StatusFg = p.Muted
	}
	if p.AccentDim.A == 0 {
		p.AccentDim = p.Accent.Alpha(0.55)
	}
	if p.Dark {
		if p.FillHover == (ui.Color{}) {
			p.FillHover = p.Fill.Mix(colorWhite, 0.1)
		}
		if p.FillPressed == (ui.Color{}) {
			p.FillPressed = p.Fill.Mix(colorBlack, 0.15)
		}
		if p.DangerHover == (ui.Color{}) {
			p.DangerHover = p.DangerFill.Mix(colorWhite, 0.1)
		}
		if p.DangerPressed == (ui.Color{}) {
			p.DangerPressed = p.DangerFill.Mix(colorBlack, 0.15)
		}
	} else {
		if p.FillHover == (ui.Color{}) {
			p.FillHover = p.Fill.Mix(colorBlack, 0.1)
		}
		if p.FillPressed == (ui.Color{}) {
			p.FillPressed = p.Fill.Mix(colorBlack, 0.22)
		}
		if p.DangerHover == (ui.Color{}) {
			p.DangerHover = p.DangerFill.Mix(colorBlack, 0.1)
		}
		if p.DangerPressed == (ui.Color{}) {
			p.DangerPressed = p.DangerFill.Mix(colorBlack, 0.22)
		}
	}
	if p.SurfaceHover == (ui.Color{}) {
		p.SurfaceHover = p.Surface.Mix(p.Text, 0.06)
	}
	if p.SurfacePressed == (ui.Color{}) {
		p.SurfacePressed = p.Surface.Mix(p.Text, 0.12)
	}
	p.ModifiedFg = legible(p.Modified, p.Dark, p.Chrome, p.Editor, p.Panel)
	p.AddedFg = legible(p.Added, p.Dark, p.Chrome, p.Editor, p.Panel)
	p.RemovedFg = legible(p.Removed, p.Dark, p.Chrome, p.Editor, p.Panel)
	p.DangerFg = legible(p.Danger, p.Dark, p.Chrome, p.Editor, p.Panel)
	p.Selected = p.Selection.Over(p.Editor)
	p.SelectedDim = p.Selection.Alpha(0.5).Over(p.Editor)
	p.Cursor = p.Accent.Alpha(0.5)
	if p.Placeholder.A == 0 {
		bg := p.Surface
		if bg.A == 0 {
			bg = p.Editor
		}
		cand := p.Faint
		if cand.A == 0 {
			cand = p.Muted
		}
		p.Placeholder = derivePlaceholder(cand, p.Text, bg)
	}
	p.edTheme = p.buildEditorTheme()
	return p
}

// ApplyUI derives a ui.Theme from p and applies it to the active ui.Context.
func (p *Palette) ApplyUI(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	t.Dark = p.Dark
	t.Background = p.Editor
	t.Accent, t.AccentText = p.Fill, p.FillText
	t.AccentHover, t.AccentPressed = p.FillHover, p.FillPressed
	t.Danger, t.Warning, t.Success = p.DangerFg, p.ModifiedFg, p.AddedFg
	t.Selection = p.Selection
	t.Border = p.Border
	t.Text, t.TextMuted = p.Text, p.Muted
	t.Focus = p.AccentDim
	t.Surface, t.SurfaceHover, t.SurfacePressed = p.Surface, p.SurfaceHover, p.SurfacePressed
	t.Scrollbar = p.Scrollbar
	t.Inverse, t.InverseText = p.Inverse, p.InverseText
	c.SetTheme(&t)
	return &t
}

// EditorTheme returns the editor.Theme derived from p.
func (p *Palette) EditorTheme() *editor.Theme {
	if p.edTheme == nil {
		p.edTheme = p.buildEditorTheme()
	}
	return p.edTheme
}

func (p *Palette) buildEditorTheme() *editor.Theme {
	plain := p.Syntax[SyntaxPlain]
	if plain.A == 0 {
		plain = p.Text
	}
	inactiveSel := p.Selection.Alpha(0.55)
	if p.SelectedDim.A > 0 {
		inactiveSel = p.SelectedDim
	}
	ws := p.Faint.Alpha(0.6)
	if ws.A == 0 {
		ws = p.Muted.Alpha(0.45)
	}
	ct := &editor.Theme{
		Background:        p.Editor,
		Text:              plain,
		LineNumber:        p.Gutter,
		ActiveLineNumber:  p.GutterNow,
		ActiveLine:        p.Line,
		Selection:         p.Selection,
		InactiveSelection: inactiveSel,
		Cursor:            p.Accent,
		MatchingBracket:   p.Bracket,
		Match:             p.Match,
		CurrentMatch:      p.MatchNow,
		Occurrence:        p.Word,
		IndentGuide:       p.Guide,
		ActiveIndentGuide: p.GuideNow,
		WrapGuide:         p.Guide,
		Whitespace:        ws,
		Error:             p.DangerFg,
		Warning:           p.ModifiedFg,
		Info:              p.Accent,
		Hint:              p.Muted,
		Added:             p.Added,
		Deleted:           p.Removed,
		Modified:          p.Changed,
	}

	setTok := func(k editor.TokenKind, col ui.Color) {
		if col.A > 0 {
			ct.Tokens[k].Color = col
		}
	}
	setTok(editor.TokenText, plain)
	setTok(editor.TokenKeyword, p.Syntax[SyntaxKeyword])
	setTok(editor.TokenType, p.Syntax[SyntaxType])
	setTok(editor.TokenFunction, p.Syntax[SyntaxFunction])
	setTok(editor.TokenVariable, p.Syntax[SyntaxVariable])
	setTok(editor.TokenProperty, p.Syntax[SyntaxAttribute])
	setTok(editor.TokenConstant, p.Syntax[SyntaxConstant])
	setTok(editor.TokenNumber, p.Syntax[SyntaxNumber])
	setTok(editor.TokenString, p.Syntax[SyntaxString])
	setTok(editor.TokenEscape, p.Syntax[SyntaxConstant])
	setTok(editor.TokenRegexp, p.Syntax[SyntaxBuiltin])
	setTok(editor.TokenComment, p.Syntax[SyntaxComment])
	setTok(editor.TokenOperator, p.Syntax[SyntaxOperator])
	setTok(editor.TokenPunctuation, p.Syntax[SyntaxPunctuation])
	setTok(editor.TokenTag, p.Syntax[SyntaxTag])
	setTok(editor.TokenAttribute, p.Syntax[SyntaxAttribute])
	setTok(editor.TokenMeta, p.Syntax[SyntaxBuiltin])
	setTok(editor.TokenHeading, p.Syntax[SyntaxHeading])
	setTok(editor.TokenEmphasis, p.Syntax[SyntaxKeyword])
	setTok(editor.TokenStrong, p.Syntax[SyntaxKeyword])
	setTok(editor.TokenLink, p.Accent)
	setTok(editor.TokenCode, p.Syntax[SyntaxString])
	setTok(editor.TokenInserted, p.Syntax[SyntaxInserted])
	setTok(editor.TokenDeleted, p.Syntax[SyntaxDeleted])
	setTok(editor.TokenInvalid, p.DangerFg)

	ct.Tokens[editor.TokenHeading].Bold = true
	ct.Tokens[editor.TokenStrong].Bold = true
	ct.Tokens[editor.TokenEmphasis].Italic = true
	return ct
}

func (p *Palette) gridMatchColors() (matchBg, curBg, curBorder ui.Color) {
	base := p.Modified
	if base.A == 0 {
		base = p.Accent
	}

	matchBg = p.Match
	if matchBg.A < 52 {
		if p.Dark {
			matchBg = base.Alpha(0.22)
		} else {
			matchBg = base.Alpha(0.24)
		}
	}

	curBg = p.MatchNow
	if curBg.A == 0 {
		curBg = base
	}
	minCurAlpha := float32(0.48)
	if p.Dark {
		minCurAlpha = 0.52
	}
	if float32(curBg.A)/255 < minCurAlpha {
		curBg = ui.RGB(curBg.R, curBg.G, curBg.B).Alpha(minCurAlpha)
	}
	if curBg.A <= matchBg.A {
		curBg = ui.RGB(curBg.R, curBg.G, curBg.B).Alpha(min(0.85, float32(matchBg.A)/255+0.25))
	}

	curBorder = p.MatchRing
	if curBorder.A < 200 {
		if p.Dark {
			curBorder = base.Mix(colorWhite, 0.2).Alpha(0.95)
		} else {
			curBorder = base.Alpha(0.95)
		}
	}
	return matchBg, curBg, curBorder
}

// GridPalette returns a DataGrid color palette aligned with p.
func (p *Palette) GridPalette() datagrid.Palette {
	headerBg := p.Chrome
	if headerBg == p.Editor || headerBg.A == 0 {
		headerBg = p.Editor.Mix(p.Text, 0.04)
	}
	matchBg, curBg, curBorder := p.gridMatchColors()
	if p.Dark {
		return datagrid.Palette{
			Border:             p.Border,
			CellBg:             p.Editor,
			HeaderBg:           headerBg,
			Nth6n3Bg:           p.Editor.Mix(colorWhite, 0.028),
			Nth6n6Bg:           p.Editor.Mix(colorWhite, 0.015),
			SelectionBg:        p.Accent.Alpha(0.16),
			HeaderSelectionBg:  p.Accent.Alpha(0.22),
			SelectionBorder:    p.Accent,
			AnchorBorder:       p.Accent,
			FullSelectedBg:     p.Fill,
			FullSelectedText:   p.FillText,
			ResizeIndicator:    p.Muted.Alpha(0.45),
			Shadow:             ui.RGBA(0, 0, 0, 0.24),
			MatchBg:            matchBg,
			CurrentMatchBg:     curBg,
			CurrentMatchBorder: curBorder,
		}
	}
	return datagrid.Palette{
		Border:             p.Border,
		CellBg:             p.Editor,
		HeaderBg:           headerBg,
		Nth6n3Bg:           p.Editor.Mix(p.Accent, 0.04),
		Nth6n6Bg:           p.Editor.Mix(p.Text, 0.022),
		SelectionBg:        p.Accent.Alpha(0.13),
		HeaderSelectionBg:  p.Accent.Alpha(0.22),
		SelectionBorder:    p.Accent,
		AnchorBorder:       p.Accent,
		FullSelectedBg:     p.Fill,
		FullSelectedText:   p.FillText,
		ResizeIndicator:    p.Muted.Alpha(0.45),
		Shadow:             ui.RGBA(0, 0, 0, 0.08),
		MatchBg:            matchBg,
		CurrentMatchBg:     curBg,
		CurrentMatchBorder: curBorder,
	}
}

// ObjectViewerPalette returns an objectviewer.Palette aligned with p.
func (p *Palette) ObjectViewerPalette() objectviewer.Palette {
	indentLine := p.GuideNow
	if indentLine.A == 0 {
		indentLine = p.Guide
	}
	if indentLine.A == 0 {
		indentLine = p.Border.Alpha(0.7)
	}
	if indentLine.A > 62 {
		indentLine.A = 62
	}
	prop := p.Syntax[SyntaxVariable]
	if prop.A == 0 {
		prop = p.Text
	}
	punct := p.Syntax[SyntaxPunctuation]
	if punct.A == 0 {
		punct = p.Muted
	}
	str := p.Syntax[SyntaxString]
	if str.A == 0 {
		str = p.AddedFg
	}
	num := p.Syntax[SyntaxNumber]
	if num.A == 0 {
		num = p.Accent
	}
	boolCol := p.Syntax[SyntaxKeyword]
	if boolCol.A == 0 {
		boolCol = p.ModifiedFg
	}
	objCol := p.Syntax[SyntaxFunction]
	if objCol.A == 0 {
		objCol = p.Accent
	}
	arrCol := p.Syntax[SyntaxType]
	if arrCol.A == 0 {
		arrCol = p.ModifiedFg
	}
	matchBg, curBg, curBorder := p.gridMatchColors()
	return objectviewer.Palette{
		Background:         p.Editor,
		RowHover:           p.Hover,
		IndentLine:         indentLine,
		Arrow:              p.Muted,
		Name:               p.Muted,
		Property:           prop,
		Punctuation:        punct,
		String:             str,
		Number:             num,
		Bool:               boolCol,
		Null:               p.Muted,
		Object:             objCol,
		Array:              arrCol,
		MoreText:           p.Muted,
		MatchBg:            matchBg,
		CurrentMatchBg:     curBg,
		CurrentMatchBorder: curBorder,
	}
}

// legible returns col adjusted toward black (light theme) or white (dark theme)
// until it meets WCAG AA (4.5:1) contrast against each background color.
func legible(col ui.Color, dark bool, backs ...ui.Color) ui.Color {
	to := colorBlack
	if dark {
		to = colorWhite
	}
	reads := func(c ui.Color) bool {
		for _, b := range backs {
			if b.A > 0 && contrast(c, b) < 4.5 {
				return false
			}
		}
		return true
	}
	for i := 0; i <= 40; i++ {
		if c := col.Mix(to, float32(i)/40); reads(c) || i == 40 {
			return c
		}
	}
	return col
}

// derivePlaceholder returns a legible placeholder color that stays visually distinct
// from entered text while keeping enough contrast against the input surface background.
func derivePlaceholder(cand, text, bg ui.Color) ui.Color {
	if bg.A == 0 {
		return cand
	}
	if cand.A == 0 {
		cand = text.Mix(bg, 0.5)
	}
	resolved := cand.Over(bg)
	const (
		minSepFromText  = 1.8
		minContrastOnBg = 2.5
	)
	if contrast(resolved, text) < minSepFromText {
		fallback := text.Mix(bg, 0.5)
		for i := 1; i <= 40; i++ {
			c := text.Mix(bg, float32(i)/40)
			if contrast(c, text) >= minSepFromText {
				fallback = c
				break
			}
		}
		resolved = fallback
	}
	if contrast(resolved, bg) < minContrastOnBg {
		for i := 1; i <= 40; i++ {
			c := resolved.Mix(text, float32(i)/40)
			if contrast(c, bg) >= minContrastOnBg || i == 40 {
				if contrast(c, text) >= 1.4 {
					resolved = c
				}
				break
			}
		}
	}
	return resolved
}

func contrast(x, y ui.Color) float64 {
	lum := func(c ui.Color) float64 {
		ch := func(v uint8) float64 {
			f := float64(v) / 255
			if f <= 0.03928 {
				return f / 12.92
			}
			return math.Pow((f+0.055)/1.055, 2.4)
		}
		return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
	}
	a, b := lum(x)+0.05, lum(y)+0.05
	return max(a, b) / min(a, b)
}

// Fade smoothly interpolates between palettes across theme switches.
type Fade struct {
	from *Palette
	to   *Palette
	at   time.Time
	Snap bool
}

// Step advances the transition toward target and returns the palette for this frame.
func (f *Fade) Step(c *ui.Context, to *Palette) *Palette {
	now := c.Now()
	if to != f.to {
		if f.to != nil && !f.Snap && !c.Preferences().ReduceMotion {
			f.from, f.at = f.paletteAt(now), now
		} else {
			f.from = nil
		}
		f.to, f.Snap = to, false
	}
	p := f.paletteAt(now)
	if p == to {
		f.from = nil
	} else {
		c.AnimationFrame()
	}
	return p
}

func (f *Fade) paletteAt(now time.Time) *Palette {
	if f.from == nil {
		return f.to
	}
	k := float32(now.Sub(f.at)) / float32(fadeDuration)
	if k >= 1 || k < 0 {
		return f.to
	}
	return mixPalettes(f.from, f.to, ui.EaseInOut(k))
}

func mixPalettes(x, y *Palette, k float32) *Palette {
	p := *y
	mix := func(dst *ui.Color, xc, yc ui.Color) {
		if xc != (ui.Color{}) && yc != (ui.Color{}) {
			*dst = xc.Mix(yc, k)
		}
	}

	mix(&p.Editor, x.Editor, y.Editor)
	mix(&p.Chrome, x.Chrome, y.Chrome)
	mix(&p.Panel, x.Panel, y.Panel)
	mix(&p.Strip, x.Strip, y.Strip)
	mix(&p.Border, x.Border, y.Border)
	mix(&p.Hover, x.Hover, y.Hover)
	mix(&p.Active, x.Active, y.Active)
	mix(&p.Text, x.Text, y.Text)
	mix(&p.Muted, x.Muted, y.Muted)
	mix(&p.Faint, x.Faint, y.Faint)
	mix(&p.Placeholder, x.Placeholder, y.Placeholder)
	mix(&p.Accent, x.Accent, y.Accent)
	mix(&p.AccentDim, x.AccentDim, y.AccentDim)
	mix(&p.Fill, x.Fill, y.Fill)
	mix(&p.FillHover, x.FillHover, y.FillHover)
	mix(&p.FillPressed, x.FillPressed, y.FillPressed)
	mix(&p.FillText, x.FillText, y.FillText)
	mix(&p.DangerFill, x.DangerFill, y.DangerFill)
	mix(&p.DangerHover, x.DangerHover, y.DangerHover)
	mix(&p.DangerPressed, x.DangerPressed, y.DangerPressed)
	mix(&p.DangerText, x.DangerText, y.DangerText)
	mix(&p.Surface, x.Surface, y.Surface)
	mix(&p.SurfaceHover, x.SurfaceHover, y.SurfaceHover)
	mix(&p.SurfacePressed, x.SurfacePressed, y.SurfacePressed)
	mix(&p.Scrollbar, x.Scrollbar, y.Scrollbar)
	mix(&p.Inverse, x.Inverse, y.Inverse)
	mix(&p.InverseText, x.InverseText, y.InverseText)
	mix(&p.Status, x.Status, y.Status)
	mix(&p.StatusFg, x.StatusFg, y.StatusFg)
	mix(&p.Shadow, x.Shadow, y.Shadow)
	mix(&p.Line, x.Line, y.Line)
	mix(&p.Selection, x.Selection, y.Selection)
	mix(&p.Selected, x.Selected, y.Selected)
	mix(&p.SelectedDim, x.SelectedDim, y.SelectedDim)
	mix(&p.Gutter, x.Gutter, y.Gutter)
	mix(&p.GutterNow, x.GutterNow, y.GutterNow)
	mix(&p.Modified, x.Modified, y.Modified)
	mix(&p.Danger, x.Danger, y.Danger)
	mix(&p.Match, x.Match, y.Match)
	mix(&p.MatchNow, x.MatchNow, y.MatchNow)
	mix(&p.MatchRing, x.MatchRing, y.MatchRing)
	mix(&p.Guide, x.Guide, y.Guide)
	mix(&p.GuideNow, x.GuideNow, y.GuideNow)
	mix(&p.Bracket, x.Bracket, y.Bracket)
	mix(&p.Word, x.Word, y.Word)
	mix(&p.Cursor, x.Cursor, y.Cursor)
	mix(&p.Added, x.Added, y.Added)
	mix(&p.Changed, x.Changed, y.Changed)
	mix(&p.Removed, x.Removed, y.Removed)
	mix(&p.ModifiedFg, x.ModifiedFg, y.ModifiedFg)
	mix(&p.AddedFg, x.AddedFg, y.AddedFg)
	mix(&p.RemovedFg, x.RemovedFg, y.RemovedFg)
	mix(&p.DangerFg, x.DangerFg, y.DangerFg)

	for i := range p.Syntax {
		mix(&p.Syntax[i], x.Syntax[i], y.Syntax[i])
	}
	for i := range p.Ansi {
		mix(&p.Ansi[i], x.Ansi[i], y.Ansi[i])
	}

	p.edTheme = p.buildEditorTheme()
	return &p
}
