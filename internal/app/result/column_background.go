package result

import (
	"duckcat/internal/db"
	"math"

	"github.com/egoist/mygo/ui"
)

func (s *State) columnBackground(row, col int, dark bool) (ui.Color, bool) {
	if s.QueryResult == nil || row < 0 || row >= len(s.Rows) || col < 0 || col >= len(s.renderers) {
		return ui.Color{}, false
	}
	rule := s.renderers[col]
	if rule.Kind != renderBG {
		return ui.Color{}, false
	}
	if rule.HasColor {
		return rule.Color, true
	}
	original := s.Rows[row]
	if original < 0 || original >= len(s.QueryResult.Data) || col >= len(s.QueryResult.Data[original]) {
		return ui.Color{}, false
	}
	value := s.QueryResult.Data[original][col]
	if value == nil {
		return ui.Color{}, false
	}
	text := db.FormatDisplayCell(value, s.QueryResult.Fields[col].Type)
	return s.badgeColor(col, text, dark).Alpha(0.14), true
}

func backgroundTextColor(background ui.Color) ui.Color {
	linear := func(channel uint8) float64 {
		value := float64(channel) / 255
		if value <= 0.04045 {
			return value / 12.92
		}
		return math.Pow((value+0.055)/1.055, 2.4)
	}
	luminance := 0.2126*linear(background.R) + 0.7152*linear(background.G) + 0.0722*linear(background.B)
	if (luminance+0.05)/0.05 >= 1.05/(luminance+0.05) {
		return ui.Hex("#000000")
	}
	return ui.Hex("#ffffff")
}
