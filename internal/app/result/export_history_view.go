package result

import (
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

type exportHistoryItemKey string

type exportSpinTimer struct {
	active bool
	start  time.Time
}

func drawExportSpinRing(p *ui.Painter, r ui.Rect, start time.Time, still bool, strokeWidth float32, color ui.Color) {
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	rad := min(r.W, r.H)/2 - strokeWidth
	if rad <= 1 {
		return
	}
	circumference := float32(2 * math.Pi * float64(rad))
	const dashes = 8
	period := circumference / dashes
	dashLen := period * 0.45
	gapLen := period - dashLen

	var offset float32
	if !still {
		p.AnimationFrame()
		const spinPeriod = 2200 * time.Millisecond
		ran := p.Now().Sub(start)
		phase := float64(ran) / float64(spinPeriod)
		offset = -float32(phase) * circumference
	}

	var ring ui.Path
	ring.Circle(cx, cy, rad).Cap(ui.RoundCap).Dash(offset, dashLen, gapLen)
	p.StrokePath(&ring, strokeWidth, color)
}

func (a *Module) exportHistoryStatusButton(c *ui.Context, fg ui.Color) {
	t := c.Theme()
	p := a.CurrentPalette()
	services := c.Services()

	written, total, running := a.ExportHistory.RunningProgress()
	unread := a.ExportHistory.HasUnread
	unreadFailed := a.ExportHistory.UnreadFailed
	open := a.ExportHistory.Open

	tip := "Export History"
	switch {
	case running && total > 0 && written >= total:
		tip = "Exporting… Finalizing"
	case running && total > 0 && written > 0:
		pct := min(99, written*100/total)
		tip = fmt.Sprintf("Exporting… %d%% (%s / %s rows)",
			pct,
			formatGroupedNumber(strconv.Itoa(written)),
			formatGroupedNumber(strconv.Itoa(total)))
	case running:
		tip = "Exporting…"
	case unread:
		tip = "Export History (new)"
	}

	btn := ui.ButtonBase(c.Key("export-history-btn")).Bind(&a.ExportHistory.triggerHandle).
		Size(20, 20).Radius(t.Radius).Center().Shrink(0).
		Label("Export History").Tooltip(tip).
		OnClick(func() {
			a.ExportHistory.MarkRead()
			a.ExportHistory.Open = !a.ExportHistory.Open
			if a.ExportHistory.Open {
				a.RefreshExportHistoryFiles()
			}
		})

	spin := ui.Local(btn, "export-spin", func() exportSpinTimer { return exportSpinTimer{} })
	iconCol := fg
	iconSize := float32(13)

	if running {
		if !spin.active {
			spin.active = true
			spin.start = c.Now()
		}
		if open {
			btn.Background(p.Active)
		} else if btn.Pressed() {
			btn.Background(t.SurfacePressed)
		} else if btn.Hovered() {
			btn.Background(t.SurfaceHover)
		}
		iconCol = p.Accent
		iconSize = 9.5

		spinStart := spin.start
		still := c.Preferences().ReduceMotion
		ringColor := p.Accent
		btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
			drawExportSpinRing(p, r, spinStart, still, 1.35, ringColor)
		})
	} else {
		spin.active = false
		switch {
		case unread:
			iconCol = p.Accent
			if unreadFailed {
				iconCol = t.Danger
			}
			if btn.Pressed() || btn.Hovered() {
				btn.Background(iconCol.Alpha(0.24))
			} else {
				btn.Background(iconCol.Alpha(0.16))
			}
		case open:
			btn.Background(p.Active)
			iconCol = t.Text
		case btn.Pressed():
			btn.Background(t.SurfacePressed)
			iconCol = t.Text
		case btn.Hovered():
			btn.Background(t.SurfaceHover)
			iconCol = t.Text
		}
	}

	btn.Children(func() {
		ui.Icon(c, lucide.IconDownload).FontSize(iconSize).TextColor(iconCol)
	})

	ui.PopoverBase(c.Key("export-history-popover"), btn, &a.ExportHistory.Open, func(panel ui.Element) {
		winW, _ := c.Size()
		tb := a.ExportHistory.triggerHandle.Bounds(c)
		pad := t.Space(1)

		panelW := float32(360)
		if winW > 0 {
			panelW = min(float32(360), max(float32(260), winW-24))
		}
		maxPanelH := float32(420)
		if tb.Y > 0 {
			maxPanelH = min(maxPanelH, max(float32(160), tb.Y-pad-12))
		}
		maxListH := max(float32(80), maxPanelH-48)

		frosted.StylePanel(panel)
		panel.AttachTo(btn, ui.AnchorTopEnd, ui.AnchorBottomEnd).
			Margin(0, 0, pad, 0).
			Width(panelW).MaxHeight(maxPanelH).
			Radius(t.Radius+4).
			Background(t.Background).Border(1, t.Border).
			Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.22)).
			Label("Recent Exports")

		panel.Children(func() {
			ui.Column(c).FillWidth().Children(func() {
				ui.Row(c).Height(34).FillWidth().Shrink(0).Padding(0, 10).Gap(6).AlignItems(ui.Center).
					BorderWidth(0, 0, a.BorderWidth(), 0).BorderColor(t.Border).Children(func() {
					ui.Text(c, "Recent Exports").FontSize(12.5).FontWeight(600).TextColor(t.Text).
						SingleLine().Grow(1).MinWidth(0)

					clearDisabled := !a.ExportHistory.HasClearable()
					clearBtn := ui.ButtonBase(c.Key("export-history-clear")).Height(22).Padding(0, 7).
						Radius(4).Center().Shrink(0).Disabled(clearDisabled).
						Label("Clear export history").Tooltip("Clear export history").
						OnClick(a.ClearExportHistory)
					clearCol := t.TextMuted
					if clearDisabled {
						clearCol = t.TextMuted.Alpha(0.45)
					} else if clearBtn.Pressed() {
						clearBtn.Background(t.SurfacePressed)
						clearCol = t.Text
					} else if clearBtn.Hovered() {
						clearBtn.Background(t.SurfaceHover)
						clearCol = t.Text
					}
					clearBtn.Children(func() {
						ui.Text(c, "Clear").FontSize(11.5).FontWeight(500).TextColor(clearCol).SingleLine()
					})

					iconbutton.Small(c.Key("export-history-close"), "Close Export History", lucide.IconX).
						Shrink(0).OnClick(func() { a.ExportHistory.Open = false })
				})

				if len(a.ExportHistory.Items) == 0 {
					ui.Column(c).FillWidth().Center().Padding(28, 16).Gap(6).Children(func() {
						ui.Icon(c, lucide.IconDownload).FontSize(18).TextColor(t.TextMuted.Alpha(0.6))
						ui.Text(c, "No export history yet").FontSize(12.5).FontWeight(500).TextColor(t.TextMuted).SingleLine()
						ui.Text(c, "Exported files will appear here.").FontSize(11.5).TextColor(t.TextMuted.Alpha(0.8)).SingleLine()
					})
					return
				}

				now := a.exportNow()
				ui.Scroll(c.Key("export-history-scroll")).FillWidth().MaxHeight(maxListH).Padding(4).Gap(2).Children(func() {
					for _, item := range a.ExportHistory.Items {
						c.Key(exportHistoryItemKey(item.ID))
						rec := item
						canOpen := rec.Status == ExportStatusDone && !rec.Missing

						row := ui.Row(c).FillWidth().Padding(7, 8).Gap(9).Radius(6).AlignItems(ui.Center).
							Label("Export entry " + rec.FileName)
						hovered := row.Hovered()
						if hovered {
							row.Background(t.SurfaceHover)
						}

						row.Children(func() {
							main := ui.Row(c).Grow(1).MinWidth(0).Gap(9).AlignItems(ui.Center)
							if canOpen {
								main.Cursor(ui.CursorPointer).OnClick(func() {
									a.openExportedFile(c, rec.ID)
								})
							}
							main.Children(func() {
								iconBox := ui.Box(c).Size(28, 28).Radius(6).Center().Shrink(0)
								switch {
								case rec.Status == ExportStatusRunning:
									iconBox.Background(p.Accent.Alpha(0.12)).Children(func() {
										ringBox := ui.Box(c).Size(20, 20).Center()
										rowSpin := ui.Local(ringBox, "row-spin", func() exportSpinTimer {
											return exportSpinTimer{active: true, start: c.Now()}
										})
										if !rowSpin.active {
											rowSpin.active = true
											rowSpin.start = c.Now()
										}
										spinStart := rowSpin.start
										still := c.Preferences().ReduceMotion
										ringColor := p.Accent
										ringBox.DrawOver(func(p *ui.Painter, r ui.Rect) {
											drawExportSpinRing(p, r, spinStart, still, 1.35, ringColor)
										})
										ringBox.Children(func() {
											ui.Icon(c, lucide.IconDownload).FontSize(9.5).TextColor(p.Accent)
										})
									})
								case rec.Status == ExportStatusFailed:
									iconBox.Background(t.Danger.Alpha(0.12)).Children(func() {
										ui.Icon(c, lucide.IconTriangleAlert).FontSize(14).TextColor(t.Danger)
									})
								case rec.Missing:
									iconBox.Background(t.Surface).Children(func() {
										ui.Icon(c, exportFormatIcon(rec.Format)).FontSize(14).TextColor(t.TextMuted.Alpha(0.6))
									})
								default:
									iconBox.Background(t.Surface).Children(func() {
										ui.Icon(c, exportFormatIcon(rec.Format)).FontSize(14).TextColor(p.Accent)
									})
								}

								ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
									nameCol := t.Text
									if rec.Missing {
										nameCol = t.TextMuted
									}
									ui.Text(c, rec.FileName).FontSize(12).FontWeight(500).TextColor(nameCol).
										SingleLine().Tooltip(rec.Path)

									sub := formatExportSubtitle(rec, now)
									subCol := t.TextMuted
									switch rec.Status {
									case ExportStatusRunning:
										subCol = t.Accent
									case ExportStatusFailed:
										subCol = t.Danger
									}
									subTxt := ui.Text(c, sub).FontSize(11).TextColor(subCol).SingleLine()
									if rec.Status == ExportStatusFailed && rec.Error != "" {
										subTxt.Tooltip(rec.Error)
									}

									if rec.SQL != "" {
										ui.Text(c, compactExportSQL(rec.SQL)).FontSize(10.5).
											TextColor(t.TextMuted.Alpha(0.85)).SingleLine().Tooltip(rec.SQL)
									}

									if rec.Status == ExportStatusRunning {
										if rec.Rows > 0 && rec.WrittenRows > 0 {
											pct := min(float32(99), float32(rec.WrittenRows)*100/float32(rec.Rows))
											ui.Box(c).FillWidth().Height(2).Margin(2, 0, 0, 0).Radius(1).
												Background(t.Border).Clip().Children(func() {
												ui.Box(c).FillHeight().WidthPercent(pct).Background(t.Accent)
											})
										} else {
											ui.Progress(c.Key("progress"), -1).FillWidth().Height(2).Margin(2, 0, 0, 0).Label("Exporting")
										}
									}
								})
							})

							if hovered {
								if rec.SQL != "" {
									iconbutton.Small(c.Key("copy-sql"), "Copy SQL", lucide.IconCopy).
										Shrink(0).OnClick(func() {
										services.WriteClipboard(rec.SQL)
										c.Toast("SQL copied")
									})
								}
								if canOpen {
									iconbutton.Small(c.Key("reveal"), "Show in Folder", lucide.IconFolder).
										Shrink(0).OnClick(func() { a.revealExportedFile(c, rec.ID) })
									iconbutton.Small(c.Key("open"), "Open File", lucide.IconOpenFile).
										Shrink(0).OnClick(func() { a.openExportedFile(c, rec.ID) })
								}
								if rec.Status != ExportStatusRunning {
									iconbutton.Small(c.Key("remove"), "Remove from History", lucide.IconX).
										Shrink(0).OnClick(func() { a.RemoveExportRecord(rec.ID) })
								}
							}
						})
					}
				})
			})
		})
	})
}

func exportFormatIcon(format string) *ui.SVG {
	switch format {
	case "xlsx", "csv":
		return lucide.IconFileSpreadsheet
	case "json", "ndjson":
		return lucide.IconFileJSON
	case "sql":
		return lucide.IconFileCode
	default:
		return lucide.IconFileText
	}
}
