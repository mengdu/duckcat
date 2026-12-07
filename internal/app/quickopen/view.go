package quickopen

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/lucide"
	"duckcat/internal/theme"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func matchSpans(p *theme.Palette, s string, positions []int, normal ui.Color) []ui.Span {
	if len(positions) == 0 {
		return []ui.Span{{Text: s, Color: normal}}
	}
	out := make([]ui.Span, 0, 4)
	k := 0
	for i, r := range s {
		for k < len(positions) && positions[k] < i {
			k++
		}
		on := k < len(positions) && positions[k] == i
		if n := len(out); n > 0 && (out[n-1].Weight == 650) == on {
			out[n-1].Text += string(r)
			continue
		}
		sp := ui.Span{Text: string(r), Color: normal}
		if on {
			sp.Color, sp.Weight = p.Accent, 650
		}
		out = append(out, sp)
	}
	return out
}

func quickShake(c *ui.Context, e ui.Element, at time.Time) {
	const dur = 360 * time.Millisecond
	since := c.Now().Sub(at)
	if at.IsZero() || since < 0 || since >= dur || c.Preferences().ReduceMotion {
		return
	}
	c.AnimationFrame()
	t := float64(since) / float64(dur)
	e.Translate(float32(7*(1-t)*math.Sin(t*6*math.Pi)), 0)
}

func quickKeycaps(c *ui.Context, p *theme.Palette, keys ...string) {
	ui.Row(c).Gap(3).Shrink(0).Children(func() {
		for _, k := range keys {
			ui.Text(c, k).FontSize(11).TextColor(p.Muted).TextAlign(ui.Center).
				MinWidth(18).Height(18).Padding(1, 4, 0).Radius(4).
				Background(p.Surface).Border(1, p.Border)
		}
	})
}

func (a *Module) View(c *ui.Context) {
	q := &a.State
	if !q.Open {
		return
	}
	p := a.CurrentPalette()
	items := a.Items()
	activeKey := a.ActiveKey()
	sig := quickOpenSignature(items, activeKey)
	if q.stale || q.shown != q.Query || q.shownSig != sig {
		q.Results = fuzzyMatchQueries(items, q.Query, a.recent, activeKey)
		q.shown = q.Query
		q.shownSig = sig
		q.stale = false
		q.Sel = 0
		q.moved = true
	}

	choose := func(i int) {
		if i < 0 || i >= len(q.Results) {
			q.shook = c.Now()
			return
		}
		chosen := q.Results[i].Item
		a.Close()
		a.OnSelect(chosen)
	}

	ui.Overlay(c, func() {
		back := ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).
			AlignItems(ui.Center).Modal()
		back.Children(func() {
			box := ui.Column(c.Key("quick-open-box")).
				Width(420).MaxWidthPercent(92).
				Margin(max(c.TitleBar().Height, host.TitleBarHeight)+8, 0, 0, 0).
				Radius(10).Clip().
				Material(frosted.Surface{Base: p.Surface}).Border(1, p.Border).
				Role(ui.RoleDialog).Label("Search Queries")
			if p.Dark {
				box.Shadow(0, 16, 40, 0, ui.RGBA(0, 0, 0, 0.40))
			} else {
				box.Shadow(0, 12, 32, 0, ui.RGBA(20, 20, 40, 0.16))
			}
			if !q.keyed && !c.Preferences().ReduceMotion {
				k := box.Keyframes("quick-in", []ui.Keyframe{
					{Value: 0},
					{At: 150 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
				})
				s := 0.98 + 0.02*k
				box.Opacity(k).TransformOrigin(0.5, 0).Scale(s, s)
			}
			quickShake(c, box, q.shook)

			box.Children(func() {
				ui.Row(c).Padding(10, 14).Gap(10).AlignItems(ui.Center).
					BorderWidth(0, 0, 1, 0).BorderColor(p.Border).Children(func() {
					ui.Icon(c, lucide.IconSearch).FontSize(15).TextColor(p.Muted)
					in := ui.TextInputBase(c.Key("quick-input"), &q.Query).
						Grow(1).FontSize(14).AutoFocus().Search().
						Placeholder("Search queries by name").PlaceholderColor(p.Placeholder).
						Label("Search Queries")
					if in.Shortcut(0, ui.KeyDown) && len(q.Results) > 0 {
						q.Sel, q.moved = min(q.Sel+1, len(q.Results)-1), true
					}
					if in.Shortcut(0, ui.KeyUp) && len(q.Results) > 0 {
						q.Sel, q.moved = max(q.Sel-1, 0), true
					}
					if in.Submitted() {
						choose(q.Sel)
					}
				})

				switch {
				case len(q.Results) == 0:
					msg := "No saved queries yet"
					if a.Loading() && len(items) == 0 {
						msg = "Loading queries…"
					} else if strings.TrimSpace(q.Query) != "" {
						msg = "No matching queries"
					}
					ui.Text(c, msg).FontSize(13).TextColor(p.Muted).Padding(14, 16)
				default:
					ui.Scroll(c.Key("quick-results")).MaxHeight(380).Padding(6).Children(func() {
						for i, m := range q.Results {
							item := m.Item
							selected := i == q.Sel
							row := ui.ButtonBase(c.Key("quick-item:"+item.Key)).
								FillWidth().MinHeight(30).Padding(5, 10).Gap(10).
								Radius(6).Justify(ui.Start).AlignItems(ui.Center).
								Label(item.Title)
							if selected {
								row.Background(p.Active)
							} else if row.Hovered() {
								row.Background(p.Hover)
							}
							if selected && q.moved {
								row.ScrollIntoView()
							}
							if row.Clicked() {
								choose(i)
							}
							subColor := p.Faint
							if selected {
								subColor = p.Muted
							}
							row.Children(func() {
								iconCol := p.Accent
								if item.Kind == Scratchpad {
									iconCol = p.Syntax[theme.SyntaxKeyword]
								}
								ui.Icon(c, lucide.IconFileCode).FontSize(15).TextColor(iconCol).Shrink(0)
								ui.RichText(c, matchSpans(p, item.Title, m.Positions, p.Text)...).
									FontSize(13).SingleLine().Shrink(0)
								if item.Subtitle != "" {
									ui.Text(c, item.Subtitle).FontSize(12).TextColor(subColor).
										SingleLine().Shrink(1).MinWidth(0)
								}
								ui.Spacer(c)
								if item.Open {
									label := "open"
									if item.Active {
										label = "active"
									}
									ui.Text(c, label).FontSize(11).TextColor(subColor).SingleLine().Shrink(0)
								}
							})
						}
					})
					q.moved = false
				}

				ui.Row(c).Height(30).FillWidth().Padding(0, 14).Gap(14).
					AlignItems(ui.Center).Background(p.Chrome).
					BorderWidth(1, 0, 0, 0).BorderColor(p.Border).Children(func() {
					hint := func(label string, keys ...string) {
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							quickKeycaps(c, p, keys...)
							ui.Text(c, label).FontSize(11.5).TextColor(p.Muted).SingleLine()
						})
					}
					hint("navigate", "↑", "↓")
					hint("open", "↵")
					hint("close", "esc")
					ui.Spacer(c)
					countText := fmt.Sprintf("%d queries", len(items))
					if strings.TrimSpace(q.Query) != "" {
						countText = fmt.Sprintf("%d / %d queries", len(q.Results), len(items))
					}
					ui.Text(c, countText).FontSize(11.5).TextColor(p.Faint).SingleLine()
				})
			})

			if box.PressedOutside() || back.OverlayShortcut(0, ui.KeyEscape) {
				a.Close()
			}
		})
	})
}
