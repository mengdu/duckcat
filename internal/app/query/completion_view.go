package query

import (
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/lucide"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Match the editor's case-insensitive, left-to-right subsequence filtering so
// fuzzy matches highlight the same characters that made the candidate appear.
func completionMatchSpans(label, prefix string, normal, highlight ui.Color) []ui.Span {
	plain := []ui.Span{{Text: label, Color: normal}}
	if prefix == "" {
		return plain
	}
	query := []rune(prefix)
	var spans []ui.Span
	matched := 0
	previousMatch := false
	for _, r := range label {
		on := matched < len(query) && unicode.ToLower(r) == unicode.ToLower(query[matched])
		if on {
			matched++
		}
		if len(spans) > 0 && on == previousMatch {
			spans[len(spans)-1].Text += string(r)
		} else {
			span := ui.Span{Text: string(r), Color: normal}
			if on {
				span.Color, span.Weight = highlight, 650
			}
			spans = append(spans, span)
		}
		previousMatch = on
	}
	if matched != len(query) {
		return plain
	}
	return spans
}

func completionIcon(item editor.Completion) *ui.SVG {
	kind, _, _ := strings.Cut(item.Detail, " · ")
	switch kind {
	case "database":
		return lucide.IconDatabase
	case "schema":
		return lucide.IconFolder
	case "table":
		return lucide.IconTable
	case "view":
		return lucide.IconEye
	case "column":
		return lucide.IconColumns
	}
	switch item.Kind {
	case editor.CompletionKeyword:
		return lucide.IconCase
	case editor.CompletionFunction, editor.CompletionMethod:
		return lucide.IconFunction
	case editor.CompletionType:
		return lucide.IconType
	default:
		return lucide.IconBox
	}
}

// renderSQLCompletions uses SVGs in a fixed, non-shrinking icon slot. The
// editor's default textual module icon ("{}") wraps in its narrow icon column.
func renderSQLCompletions(c *ui.Context, panel ui.Element, menu *editor.CompletionMenu) {
	t, ct := c.Theme(), menu.Theme()
	font, lineH := menu.Font(), menu.LineHeight()
	rowH := max(float32(22), lineH+4)
	windowW, _ := c.Size()
	panelW := min(float32(600), max(float32(0), windowW-24))
	frosted.StylePanel(panel)
	panel.Border(1, t.Border).Radius(t.Radius+2).Padding(4).
		Width(panelW).MaxHeight(rowH*9+8).
		Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.2))
	items, prefix := menu.Items(), menu.Prefix()
	panel.Children(func() {
		ui.Scroll(c.Key("completion-rows")).FillWidth().MaxHeight(rowH * 9).Children(func() {
			for i, item := range items {
				if i >= 200 {
					break
				}
				row := menu.Item(i).Row().FillWidth().Justify(ui.Start).Gap(8).
					AlignItems(ui.Center).Padding(0, 6).Radius(t.Radius).Height(rowH).Shrink(0)
				if i == menu.Selected() {
					row.Background(t.Accent.Alpha(0.18))
				} else if row.Hovered() {
					row.Background(t.SurfaceHover)
				}
				row.Children(func() {
					ui.Box(c).Size(18, 18).Shrink(0).Center().Children(func() {
						ui.Icon(c, completionIcon(item)).FontSize(14).TextColor(ct.TokenColor(item.Kind.Token()))
					})
					ui.RichText(c, completionMatchSpans(item.Label, prefix, ct.Text, ct.Cursor)...).
						Font(font.Family).FontSize(font.Size).TextColor(ct.Text).
						SingleLine().MinWidth(0).Shrink(1).MaxWidthPercent(60)
					if item.Detail != "" {
						ui.Text(c, item.Detail).FontSize(font.Size - 1).TextColor(t.TextMuted).
							SingleLine().MinWidth(0).Grow(1).Shrink(1).TextAlign(ui.End).Tooltip(item.Detail)
					}
				})
			}
		})
	})
}
