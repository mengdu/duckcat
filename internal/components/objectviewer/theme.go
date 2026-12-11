package objectviewer

import "github.com/egoist/mygo/ui"

// Palette defines colors used by the object viewer.
type Palette struct {
	Background         ui.Color
	RowHover           ui.Color
	IndentLine         ui.Color
	Arrow              ui.Color
	Name               ui.Color
	Property           ui.Color
	Punctuation        ui.Color
	String             ui.Color
	Number             ui.Color
	Bool               ui.Color
	Null               ui.Color
	Object             ui.Color
	Array              ui.Color
	MoreText           ui.Color
	MatchBg            ui.Color
	CurrentMatchBg     ui.Color
	CurrentMatchBorder ui.Color
}

// DefaultPalette builds a fallback Palette from the active MyGo ui.Theme.
func DefaultPalette(t *ui.Theme) Palette {
	if t != nil && t.Dark {
		return Palette{
			Background:         t.Background,
			RowHover:           ui.RGBA(255, 255, 255, 0.05),
			IndentLine:         ui.RGBA(255, 255, 255, 0.18),
			Arrow:              ui.Hex("#9a9aa6"),
			Name:               ui.Hex("#9a9aa6"),
			Property:           ui.Hex("#e06c75"),
			Punctuation:        ui.Hex("#8b949e"),
			String:             ui.Hex("#98c379"),
			Number:             ui.Hex("#61afef"),
			Bool:               ui.Hex("#d19a66"),
			Null:               ui.Hex("#8b949e"),
			Object:             ui.Hex("#7e91ff"),
			Array:              ui.Hex("#ff9800"),
			MoreText:           ui.Hex("#9a9aa6"),
			MatchBg:            ui.RGBA(232, 184, 109, 0.22),
			CurrentMatchBg:     ui.RGBA(232, 184, 109, 0.52),
			CurrentMatchBorder: ui.RGBA(245, 204, 122, 0.95),
		}
	}
	bg := ui.Hex("#ffffff")
	if t != nil && t.Background.A > 0 {
		bg = t.Background
	}
	return Palette{
		Background:         bg,
		RowHover:           ui.RGBA(0, 0, 0, 0.045),
		IndentLine:         ui.RGBA(0, 0, 0, 0.20),
		Arrow:              ui.Hex("#8b8b96"),
		Name:               ui.Hex("#6c6c79"),
		Property:           ui.Hex("#38313a"),
		Punctuation:        ui.Hex("#6c6f80"),
		String:             ui.Hex("#33b277"),
		Number:             ui.Hex("#2196f3"),
		Bool:               ui.Hex("#dd6547"),
		Null:               ui.Hex("#978998"),
		Object:             ui.Hex("#7e91ff"),
		Array:              ui.Hex("#ff9800"),
		MoreText:           ui.Hex("#6c6c79"),
		MatchBg:            ui.RGBA(230, 160, 40, 0.24),
		CurrentMatchBg:     ui.RGBA(240, 165, 24, 0.50),
		CurrentMatchBorder: ui.RGBA(196, 118, 12, 0.95),
	}
}
