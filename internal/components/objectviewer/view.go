package objectviewer

import (
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/lucide"
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
)

const (
	monoFont         = "SF Mono, Menlo, Consolas, monospace"
	indentStep       = float32(17)
	indentDashLen    = float32(3)
	indentDashPeriod = float32(5)
	defaultRowH      = float32(22)
	defaultFontSize  = float32(12.5)
	defaultInline    = 5
)

// Config configures an ObjectViewer instance.
type Config struct {
	Count                       int
	Root                        func(index int) (name string, value any)
	ExpandLevel                 int
	ShowInlineMax               int
	DefaultShowItems            int
	ShowIcon                    bool
	ShowRootIcon                bool
	ShowIndentLine              bool
	CanClickLabelExpand         bool
	KeepRootPreviewWhenExpanded bool
	ShowCopy                    bool
	RowHeight                   float32
	FontSize                    float32
	Palette                     *Palette
	Label                       string
	RenderRoot                  func(c *ui.Context, row FlatRow, hovered bool, toggle func())
	HighlightRoot               func(rootIdx int) (matched, current bool)
	OnCopy                      func(node *Node, text string)
	OnRowMenu                   func(m *ui.Menu, row FlatRow)
}

// View renders a virtualized, collapsible JSON/object tree viewer.
func View(c *ui.Context, s *State, cfg Config) ui.Element {
	s.sync(cfg)

	t := c.Theme()
	pal := DefaultPalette(t)
	if cfg.Palette != nil {
		pal = *cfg.Palette
	}
	rowH := cfg.RowHeight
	if rowH <= 0 {
		rowH = defaultRowH
	}
	fontSize := cfg.FontSize
	if fontSize <= 0 {
		fontSize = defaultFontSize
	}
	label := cfg.Label
	if label == "" {
		label = "Object viewer"
	}

	services := c.Services()

	list := ui.List(c, &s.List, s.TotalRows()).
		Fill().
		Padding(4, 6).
		Background(pal.Background).
		Label(label).
		ItemKey(s.RowKeyAt)

	return list.Rows(func(r ui.ListRow) {
		row := s.RowAt(r.Index, cfg)
		hovered := r.Hovered()

		rowEl := ui.Row(c).
			FillWidth().
			Height(rowH).
			Padding(0, 4).
			Gap(0).
			AlignItems(ui.Center).
			Radius(3)
		matched, current := false, false
		if cfg.HighlightRoot != nil && row.Kind == RowNode && row.Depth == 0 {
			matched, current = cfg.HighlightRoot(row.RootIndex)
		}
		switch {
		case current:
			rowEl.Background(pal.CurrentMatchBg).Border(1.5, pal.CurrentMatchBorder)
		case matched:
			rowEl.Background(pal.MatchBg)
		case hovered:
			rowEl.Background(pal.RowHover)
		}
		if cfg.OnRowMenu != nil {
			menuRow := row
			rowEl.PopoverMenu(func(m *ui.Menu) {
				cfg.OnRowMenu(m, menuRow)
			}, frosted.MenuOptions())
		}

		rowEl.Children(func() {
			if row.Depth > 0 {
				indent := ui.Box(c).Width(float32(row.Depth) * indentStep).FillHeight().Shrink(0)
				if cfg.ShowIndentLine {
					lineColor := pal.IndentLine
					depth := row.Depth
					idx := r.Index
					indent.Draw(func(p *ui.Painter, rect ui.Rect) {
						drawIndentLines(p, rect, depth, idx, lineColor)
					})
				}
			}

			if row.Kind == RowLoadMore {
				parentNode := row.Node
				rootIdx := row.RootIndex
				moreBtn := ui.ButtonBase(c.Key("load-more")).
					Margin(0, 0, 0, 14).Height(16).Padding(0, 5).Radius(4).
					Center().Shrink(0).FocusRing(false).Cursor(ui.CursorPointer).
					Label(fmt.Sprintf("Show %d more", row.ShowNext)).
					Tooltip(fmt.Sprintf("Show %d more (%d remaining)", row.ShowNext, row.Remaining)).
					OnClick(func() {
						s.LoadMore(rootIdx, parentNode.Path, cfg)
					})
				if moreBtn.Hovered() {
					moreBtn.Background(t.SurfaceHover)
				}
				moreBtn.Children(func() {
					ui.Icon(c, IconEllipsis).FontSize(13).TextColor(pal.MoreText)
				})
				return
			}

			node := row.Node
			if node == nil {
				return
			}
			rootIdx := row.RootIndex
			nodePath := node.Path
			toggle := func() {
				s.Toggle(rootIdx, nodePath, cfg)
			}

			if node.Expandable() {
				arrow := IconArrowRight
				action := "Expand "
				if row.Expanded {
					arrow = IconArrowDown
					action = "Collapse "
				}
				foldBtn := ui.ButtonBase(c.Key("fold")).
					Size(15, 15).Radius(4).Center().Shrink(0).FocusRing(false).
					Cursor(ui.CursorPointer).
					Label(action + nodeLabel(node)).
					OnClick(toggle)
				if foldBtn.Hovered() {
					foldBtn.Background(t.SurfaceHover)
				}
				foldBtn.Children(func() {
					ui.Icon(c, arrow).FontSize(7).TextColor(pal.Arrow)
				})
			} else if row.Depth > 0 {
				leafSpacer := ui.Box(c).Size(15, 15).Shrink(0)
				if cfg.ShowIndentLine {
					lineColor := pal.IndentLine
					leafSpacer.Draw(func(p *ui.Painter, rect ui.Rect) {
						drawLeafBranch(p, rect, lineColor)
					})
				}
			}
			if node.Expandable() || row.Depth > 0 {
				ui.Box(c).Width(2).Shrink(0)
			}

			if row.Depth == 0 && cfg.RenderRoot != nil {
				cfg.RenderRoot(c, row, hovered, toggle)
				return
			}

			showIcon := cfg.ShowIcon && (row.Depth > 0 || cfg.ShowRootIcon)
			spans := buildNodeSpans(node, row.Expanded, pal, cfg)

			renderLabelContent := func() {
				if showIcon {
					ui.Image(c, KindIcon(node.Kind)).Size(13, 13).Shrink(0)
				}
				ui.RichText(c, spans...).
					Font(monoFont).FontSize(fontSize).SingleLine().Grow(1).MinWidth(0).Selectable()
			}

			tip := node.TooltipText()
			if cfg.CanClickLabelExpand && node.Expandable() {
				lbl := ui.ButtonBase(c.Key("label")).
					Grow(1).Shrink(1).MinWidth(0).FillHeight().Gap(5).
					Justify(ui.Start).AlignItems(ui.Center).FocusRing(false).
					Label(nodeLabel(node)).
					OnClick(toggle)
				if tip != "" {
					lbl.Tooltip(tip)
				}
				lbl.Children(renderLabelContent)
			} else {
				lbl := ui.Row(c.Key("label")).
					Grow(1).Shrink(1).MinWidth(0).FillHeight().Gap(5).
					AlignItems(ui.Center).
					Label(nodeLabel(node))
				if tip != "" {
					lbl.Tooltip(tip)
				}
				lbl.Children(renderLabelContent)
			}

			if cfg.ShowCopy {
				copyBtn := ui.ButtonBase(c.Key("copy")).
					Size(18, 18).Radius(3).Center().Shrink(0).FocusRing(false).
					Label("Copy " + nodeLabel(node)).Tooltip("Copy").
					OnClick(func() {
						text := node.CopyText()
						services.WriteClipboard(text)
						if cfg.OnCopy != nil {
							cfg.OnCopy(node, text)
						} else {
							c.Toast("Copied to clipboard")
						}
					})
				if !hovered {
					copyBtn.Invisible()
				}
				copyBtn.Children(func() {
					ui.Icon(c, lucide.IconCopy).FontSize(12).TextColor(pal.MoreText)
				})
			}
		})
	})
}

func drawIndentLines(p *ui.Painter, rect ui.Rect, depth, index int, color ui.Color) {
	// Use the row's content offset for the dash phase so adjacent virtualized
	// rows form one continuous branch, including after scrolling.
	phase := float32(math.Mod(float64(index)*float64(rect.H), float64(indentDashPeriod)))
	for d := 0; d < depth; d++ {
		x := rect.X + float32(d)*indentStep + 7.5
		for y := -phase; y < rect.H; y += indentDashPeriod {
			if end := min(y+indentDashLen, rect.H); end > max(y, 0) {
				p.Line(x, rect.Y+max(y, 0), x, rect.Y+end, 1, color)
			}
		}
	}
}

func drawLeafBranch(p *ui.Painter, rect ui.Rect, color ui.Color) {
	x0 := rect.X + 7.5
	midY := rect.Y + 7.5
	for y := float32(0); y < rect.H; y += indentDashPeriod {
		if end := min(y+indentDashLen, rect.H); end > y {
			p.Line(x0, rect.Y+y, x0, rect.Y+end, 1, color)
		}
	}
	xEnd := min(rect.X+14.5, rect.X+rect.W)
	for x := x0; x < xEnd; x += indentDashPeriod {
		p.Line(x, midY, min(x+indentDashLen, xEnd), midY, 1, color)
	}
}

func nodeLabel(n *Node) string {
	if n == nil {
		return "node"
	}
	if n.Key != "" {
		return n.Key
	}
	if n.Name != "" {
		return n.Name
	}
	return "root"
}

func buildNodeSpans(n *Node, expanded bool, pal Palette, cfg Config) []ui.Span {
	inlineMax := cfg.ShowInlineMax
	if inlineMax <= 0 {
		inlineMax = defaultInline
	}

	var spans []ui.Span
	if n.Name != "" {
		spans = append(spans,
			ui.Span{Text: n.Name, Color: pal.Name, Italic: n.Depth == 0},
			ui.Span{Text: ": ", Color: pal.Punctuation},
		)
	} else if n.Key != "" {
		spans = append(spans,
			ui.Span{Text: n.Key, Color: pal.Property},
			ui.Span{Text: ": ", Color: pal.Punctuation},
		)
	}

	switch n.Kind {
	case KindNull:
		spans = append(spans, ui.Span{Text: "null", Color: pal.Null})
	case KindBool:
		b, _ := n.Value.(bool)
		spans = append(spans, ui.Span{Text: strconv.FormatBool(b), Color: pal.Bool})
	case KindNumber:
		spans = append(spans, ui.Span{Text: formatNumberLiteral(n.Value), Color: pal.Number})
	case KindString:
		s, _ := n.Value.(string)
		spans = append(spans, ui.Span{Text: compactInlineString(s), Color: pal.String})
	case KindArray:
		if expanded {
			spans = append(spans, ui.Span{Text: fmt.Sprintf("Array(%d)", n.ChildLen), Color: pal.Punctuation})
			break
		}
		if n.ChildLen == 0 {
			spans = append(spans, ui.Span{Text: "[]", Color: pal.Punctuation})
			break
		}
		spans = append(spans,
			ui.Span{Text: fmt.Sprintf("(%d) ", n.ChildLen), Color: pal.Punctuation},
			ui.Span{Text: "[", Color: pal.Punctuation},
		)
		limit := min(n.ChildLen, inlineMax)
		for i := 0; i < limit; i++ {
			if i > 0 {
				spans = append(spans, ui.Span{Text: ", ", Color: pal.Punctuation})
			}
			spans = appendInlineValueSpan(spans, arrayItemAt(n.Value, i), pal)
		}
		if n.ChildLen > limit {
			spans = append(spans, ui.Span{Text: ", …", Color: pal.Punctuation})
		}
		spans = append(spans, ui.Span{Text: "]", Color: pal.Punctuation})

	case KindObject:
		if expanded {
			if n.Depth == 0 && cfg.KeepRootPreviewWhenExpanded && n.ChildLen > 0 {
				spans = appendInlineObjectSpans(spans, n.Value, n.ChildLen, inlineMax, pal)
			} else if n.Key == "" && n.Name == "" {
				spans = append(spans, ui.Span{Text: fmt.Sprintf("Object(%d)", n.ChildLen), Color: pal.Punctuation})
			}
			break
		}
		if n.ChildLen == 0 {
			spans = append(spans, ui.Span{Text: "{}", Color: pal.Punctuation})
			break
		}
		spans = appendInlineObjectSpans(spans, n.Value, n.ChildLen, inlineMax, pal)
	}

	return spans
}

func arrayItemAt(val any, idx int) any {
	switch v := val.(type) {
	case []any:
		return v[idx]
	case LazyArray:
		return v.ArrayItem(idx)
	default:
		return nil
	}
}

func objectEntryAt(val any, idx int) Entry {
	switch v := val.(type) {
	case OrderedObject:
		return v.Entries[idx]
	case LazyObject:
		return v.ObjectEntry(idx)
	default:
		return Entry{}
	}
}

func appendInlineObjectSpans(spans []ui.Span, obj any, total, inlineMax int, pal Palette) []ui.Span {
	spans = append(spans, ui.Span{Text: "{", Color: pal.Punctuation})
	limit := min(total, inlineMax)
	for i := 0; i < limit; i++ {
		if i > 0 {
			spans = append(spans, ui.Span{Text: ", ", Color: pal.Punctuation})
		}
		entry := objectEntryAt(obj, i)
		spans = append(spans,
			ui.Span{Text: entry.Key, Color: pal.Property},
			ui.Span{Text: ": ", Color: pal.Punctuation},
		)
		spans = appendInlineValueSpan(spans, entry.Value, pal)
	}
	if total > limit {
		spans = append(spans, ui.Span{Text: ", …", Color: pal.Punctuation})
	}
	spans = append(spans, ui.Span{Text: "}", Color: pal.Punctuation})
	return spans
}

func appendInlineValueSpan(spans []ui.Span, val any, pal Palette) []ui.Span {
	node := buildNode("", "", val, 0, "")
	switch node.Kind {
	case KindNull:
		return append(spans, ui.Span{Text: "null", Color: pal.Null})
	case KindBool:
		b, _ := node.Value.(bool)
		return append(spans, ui.Span{Text: strconv.FormatBool(b), Color: pal.Bool})
	case KindNumber:
		return append(spans, ui.Span{Text: formatNumberLiteral(node.Value), Color: pal.Number})
	case KindString:
		s, _ := node.Value.(string)
		return append(spans, ui.Span{Text: compactShortInlineString(s), Color: pal.String})
	case KindArray:
		if node.ChildLen == 0 {
			return append(spans, ui.Span{Text: "[]", Color: pal.Punctuation})
		}
		return append(spans, ui.Span{Text: fmt.Sprintf("Array(%d)", node.ChildLen), Color: pal.Array})
	case KindObject:
		if node.ChildLen == 0 {
			return append(spans, ui.Span{Text: "{}", Color: pal.Punctuation})
		}
		return append(spans, ui.Span{Text: "{…}", Color: pal.Object})
	default:
		return append(spans, ui.Span{Text: fmt.Sprint(node.Value), Color: pal.String})
	}
}

func compactShortInlineString(s string) string {
	return escapeCompactQuotedString(s, 48)
}
