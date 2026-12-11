package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/badge"
	"duckcat/internal/components/duckdbtypesicon"
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"
	"duckcat/internal/components/objectviewer"
	"duckcat/internal/db"
	"duckcat/internal/theme"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type InspectKind uint8

const (
	InspectNull InspectKind = iota
	InspectJSON
	InspectTree
	InspectText
	InspectNumber
	InspectBool
	InspectTime
	InspectBinary
	InspectGeometry
)

const (
	CellInspectorDefaultWidth  float32 = 360
	CellInspectorMinWidth      float32 = 240
	CellInspectorMaxWidth      float32 = 680
	CellInspectorMinGridWidth  float32 = 160
	inspectTextEditorThreshold         = 4096
)

type InspectorState struct {
	Open          bool
	tabID         string
	gridRow       int
	gridCol       int
	rowNum        int
	ColName       string
	colType       string
	Kind          InspectKind
	rawVal        any
	rawFormatted  bool
	rawIsJSON     bool
	rawText       string
	DisplayText   string
	charCount     int
	hasCharCount  bool
	binaryLen     int
	isUUID        bool
	boolVal       bool
	canToggleJSON bool
	ShowAsJSON    bool
	width         float32
	viewer        objectviewer.State
	viewerVal     any
	HasViewer     bool
	Editor        *editor.State

	selInit    bool
	lastSelRow int
	lastSelCol int
}

func newReadOnlyEditor(content string, jsonSyntax bool, label string) *editor.State {
	buf := editor.NewBuffer(content)
	if jsonSyntax {
		buf.SetLanguage(editor.LanguageNamed("json"))
	}
	return &editor.State{
		Buffer:          buf,
		ReadOnly:        true,
		SoftWrap:        true,
		NoScrollPastEnd: true,
		KeepScrollbars:  true,
		Font:            ui.Font{Size: host.EditorFontSize},
		Label:           label,
	}
}

func (d *InspectorState) ensureRawText() {
	if d.rawFormatted {
		return
	}
	d.rawFormatted = true
	formatted, isJSON := db.FormatInspect(d.rawVal, d.colType)
	d.rawText = formatted
	d.DisplayText = formatted
	d.rawIsJSON = isJSON
	d.charCount = utf8.RuneCountInString(formatted)
	d.hasCharCount = true
}

func (d *InspectorState) ensureRawEditor() {
	if d.Editor != nil {
		return
	}
	d.ensureRawText()
	label := "JSON cell inspector"
	if d.Kind == InspectText && !d.rawIsJSON {
		label = "Text cell inspector"
	}
	d.Editor = newReadOnlyEditor(d.DisplayText, d.rawIsJSON, label)
}

func (a *Module) OpenInspector(tabID string, gridRow, gridCol, origRow int, field db.Field, val any) {
	prevWidth := a.Inspector.width
	if prevWidth <= 0 {
		prevWidth = CellInspectorDefaultWidth
	}

	state := InspectorState{
		Open:    true,
		tabID:   tabID,
		gridRow: gridRow,
		gridCol: gridCol,
		rowNum:  origRow + 1,
		ColName: field.Name,
		colType: field.Type,
		rawVal:  val,
		width:   prevWidth,
	}

	if val == nil {
		state.Kind = InspectNull
		state.rawText = "NULL"
		state.DisplayText = "NULL"
		state.rawFormatted = true
		a.Inspector = state
		return
	}

	cat := db.CategorizeType(field.Type)
	base := db.BaseType(field.Type)

	switch {
	case cat == db.TypeJSON:
		state.Kind = InspectJSON
		if raw, ok := val.(string); ok {
			state.charCount = utf8.RuneCountInString(raw)
			state.hasCharCount = true
			if parsed, err := objectviewer.ParseJSON(raw); err == nil {
				state.viewerVal = parsed
				state.HasViewer = true
				state.viewer.Reset(1, 3, 50)
				state.canToggleJSON = true
			} else {
				state.rawText = raw
				state.DisplayText = raw
				state.rawFormatted = true
				state.Editor = newReadOnlyEditor(raw, false, "JSON cell inspector")
			}
		} else {
			state.viewerVal = valueForObjectViewer(val, field.Type)
			state.HasViewer = true
			state.viewer.Reset(1, 3, 50)
			state.canToggleJSON = true
		}

	case cat == db.TypeComplex:
		state.Kind = InspectTree
		state.viewerVal = valueForObjectViewer(val, field.Type)
		state.HasViewer = true
		state.viewer.Reset(1, 3, 50)
		state.canToggleJSON = true

	case base == "GEOMETRY" || base == "WKB_BLOB":
		state.rawFormatted = true
		if b, ok := val.([]byte); ok {
			state.binaryLen = len(b)
			if wkt, ok := db.FormatGeometry(b); ok {
				state.Kind = InspectGeometry
				state.DisplayText = wkt
				state.rawText = wkt
				state.charCount = utf8.RuneCountInString(wkt)
				state.hasCharCount = true
			} else {
				state.Kind = InspectBinary
				state.rawText = hex.EncodeToString(b)
				state.Editor = newReadOnlyEditor(formatHexDump(b), false, "Binary hex inspector")
			}
		} else {
			state.Kind = InspectGeometry
		}

	case cat == db.TypeBinary || isByteSlice(val):
		state.rawFormatted = true
		state.Kind = InspectBinary
		if b, ok := val.([]byte); ok {
			state.binaryLen = len(b)
			if (base == "UUID" || base == "GUID") && len(b) == 16 {
				formatted, _ := db.FormatInspect(val, field.Type)
				state.isUUID = true
				state.DisplayText = formatted
				state.rawText = formatted
			} else {
				state.rawText = hex.EncodeToString(b)
				state.DisplayText = printableUTF8Preview(b)
				state.Editor = newReadOnlyEditor(formatHexDump(b), false, "Binary hex inspector")
			}
		}

	case cat == db.TypeBool:
		formatted, _ := db.FormatInspect(val, field.Type)
		state.rawText = formatted
		state.DisplayText = formatted
		state.rawFormatted = true
		state.Kind = InspectBool
		if b, ok := val.(bool); ok {
			state.boolVal = b
		} else {
			state.boolVal = strings.EqualFold(strings.TrimSpace(formatted), "true")
		}

	case cat == db.TypeNumber:
		formatted, _ := db.FormatInspect(val, field.Type)
		state.rawText = formatted
		state.DisplayText = formatted
		state.rawFormatted = true
		state.Kind = InspectNumber

	case cat == db.TypeTime:
		formatted, _ := db.FormatInspect(val, field.Type)
		state.rawText = formatted
		state.DisplayText = formatted
		state.rawFormatted = true
		state.Kind = InspectTime

	default:
		state.Kind = InspectText
		if raw, ok := val.(string); ok {
			state.rawText = raw
			state.DisplayText = raw
			state.rawFormatted = true
			state.charCount = utf8.RuneCountInString(raw)
			state.hasCharCount = true
			trimmed := strings.TrimSpace(raw)
			if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
				if parsed, err := objectviewer.ParseJSON(trimmed); err == nil {
					state.viewerVal = parsed
					state.HasViewer = true
					state.viewer.Reset(1, 3, 50)
					state.canToggleJSON = true
				}
			}
			if len(raw) > inspectTextEditorThreshold {
				state.Editor = newReadOnlyEditor(raw, false, "Text cell inspector")
			}
		} else {
			formatted, isJSON := db.FormatInspect(val, field.Type)
			state.rawText = formatted
			state.DisplayText = formatted
			state.rawFormatted = true
			state.rawIsJSON = isJSON
			state.charCount = utf8.RuneCountInString(formatted)
			state.hasCharCount = true
			if isJSON {
				state.canToggleJSON = true
				state.Editor = newReadOnlyEditor(formatted, true, "JSON cell inspector")
			}
		}
	}

	a.Inspector = state
}

func isByteSlice(v any) bool {
	_, ok := v.([]byte)
	return ok
}

func (a *Module) syncCellInspectorWithSelection(tab *Document) {
	d := &a.Inspector
	if !d.Open || tab == nil || d.tabID != tab.ID || tab.QueryResult == nil || !tab.Grid.HasSelection {
		return
	}
	sel := tab.Grid.Selection
	if sel.TX != sel.BX || sel.TY != sel.BY {
		return
	}
	origCol := tab.sourceCol(sel.TX)
	if origCol < 0 || origCol >= len(tab.QueryResult.Fields) {
		return
	}
	if !d.selInit {
		d.lastSelRow = sel.TY
		d.lastSelCol = origCol
		d.selInit = true
		return
	}
	if sel.TY == d.lastSelRow && origCol == d.lastSelCol {
		return
	}
	if sel.TY < 0 || sel.TY >= len(tab.Rows) {
		return
	}
	origRow := tab.Rows[sel.TY]
	var val any
	if origRow >= 0 && origRow < len(tab.QueryResult.Data) && origCol < len(tab.QueryResult.Data[origRow]) {
		val = tab.QueryResult.Data[origRow][origCol]
	}
	a.OpenInspector(tab.ID, sel.TY, origCol, origRow, tab.QueryResult.Fields[origCol], val)
	a.Inspector.lastSelRow = sel.TY
	a.Inspector.lastSelCol = origCol
	a.Inspector.selInit = true
}

func (a *Module) cellInspectorPanelView(c *ui.Context, tab *Document) {
	d := &a.Inspector
	if !d.Open || tab == nil || d.tabID != tab.ID {
		return
	}

	t := c.Theme()
	p := a.CurrentPalette()
	services := c.Services()

	bodyBounds := tab.bodyHandle.Bounds(c)
	availW := bodyBounds.W
	if availW <= 0 {
		winW, _ := c.Size()
		if a.SidebarHidden {
			availW = max(320, winW)
		} else {
			availW = max(320, winW-a.SidebarWidth)
		}
	}
	minGridW := min(CellInspectorMinGridWidth, availW*0.45)
	maxAvail := max(0, availW-minGridW)
	minW := min(CellInspectorMinWidth, maxAvail)
	maxW := min(CellInspectorMaxWidth, max(minW, maxAvail))
	if d.width <= 0 {
		d.width = CellInspectorDefaultWidth
	}
	panelW := min(max(d.width, minW), maxW)

	panel := ui.Box(c.Key("cell-inspector-panel")).
		Width(panelW).FillHeight().Shrink(0).Clip().
		Background(p.Editor).
		BorderWidth(0, 0, 0, a.BorderWidth()).BorderColor(t.Border).
		Label("Cell inspector panel")

	panel.Children(func() {
		c.OnShortcut(0, ui.KeyEscape, func() { d.Open = false })

		ui.Column(c).Fill().Children(func() {
			a.cellInspectorHeaderView(c, d, services)
			ui.Box(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Clip().Children(func() {
				a.cellInspectorBodyView(c, d)
			})
			ui.Box(c).FillWidth().Height(a.BorderWidth()).Shrink(0).Background(t.Border)
			a.cellInspectorFooterView(c, d)
		})

		a.cellInspectorResizeControl(c, d, panelW, minW, maxW)
	})
}

func (a *Module) cellInspectorHeaderView(c *ui.Context, d *InspectorState, services ui.Services) {
	t := c.Theme()
	ui.Row(c).FillWidth().Height(GridHeaderHeight).Padding(0, 8).Gap(5).AlignItems(ui.Center).Shrink(0).
		BorderWidth(0, 0, a.BorderWidth(), 0).BorderColor(t.Border).Label("Cell inspector header").Children(func() {
		ui.Text(c, "selection").FontSize(12).TextColor(t.TextMuted).Shrink(0)
		ui.Icon(c, lucide.IconChevronRight).FontSize(12).TextColor(t.TextMuted).Shrink(0)
		ui.Icon(c, duckdbtypesicon.ForType(d.colType)).FontSize(13).TextColor(t.TextMuted).Shrink(0)
		ui.Text(c, d.ColName).FontSize(12).FontWeight(600).SingleLine().Grow(1).MinWidth(0)

		if d.canToggleJSON {
			otherLabel := "JSON"
			switch d.Kind {
			case InspectJSON, InspectTree:
				if d.ShowAsJSON {
					otherLabel = "Tree"
				} else {
					otherLabel = "Raw"
				}
			default:
				if d.ShowAsJSON {
					otherLabel = "Text"
				}
			}
			btn := ui.ButtonBase(c).Height(19).Padding(0, 6).Radius(t.Radius).Center().
				Background(t.Surface).Border(a.BorderWidth(), t.Border).Label("Toggle inspector view mode")
			if d.ShowAsJSON {
				btn.Background(t.Accent.Alpha(0.14)).Border(a.BorderWidth(), t.Accent.Alpha(0.45))
			} else if btn.Hovered() {
				btn.Background(t.SurfaceHover)
			}
			btn.Children(func() {
				txt := ui.Text(c, otherLabel).FontSize(10.5).FontWeight(500).SingleLine()
				if d.ShowAsJSON {
					txt.TextColor(t.Accent)
				} else {
					txt.TextColor(t.TextMuted)
				}
			})
			btn.OnClick(func() {
				d.ShowAsJSON = !d.ShowAsJSON
				if d.ShowAsJSON && (d.Kind == InspectJSON || d.Kind == InspectTree) {
					d.ensureRawEditor()
				}
			})
		}

		copyBtn := iconbutton.View(c, "Copy Value", lucide.IconCopy).Size(20, 20)
		copyBtn.OnClick(func() {
			d.ensureRawText()
			services.WriteClipboard(d.rawText)
			c.Toast("Value copied to clipboard")
		})
		closeBtn := iconbutton.View(c, "Close Inspector", lucide.IconX).Size(20, 20)
		closeBtn.OnClick(func() {
			d.Open = false
		})
	})
}

func (a *Module) cellInspectorFooterView(c *ui.Context, d *InspectorState) {
	t := c.Theme()
	ui.Row(c).FillWidth().Height(24).Padding(0, 10).Gap(8).AlignItems(ui.Center).Shrink(0).
		Background(t.Surface.Alpha(0.45)).Children(func() {
		ui.Text(c, fmt.Sprintf("Row %d", d.rowNum)).FontSize(11).TextColor(t.TextMuted).SingleLine()
		if d.colType != "" {
			ui.Text(c, "·").FontSize(11).TextColor(t.TextMuted)
			shortType, typeTruncated := formatCompactColumnType(d.colType, 64)
			typeEl := ui.Text(c, shortType).FontSize(11).TextColor(t.TextMuted).SingleLine().Grow(1).MinWidth(0)
			if typeTruncated {
				typeEl.Tooltip(db.FormatDisplayCellPreview(d.colType, "", gridTooltipPreviewMaxRunes))
			}
		} else {
			ui.Box(c).Grow(1)
		}
		if d.Kind == InspectBinary && !d.isUUID {
			ui.Text(c, db.FormatSize(int64(d.binaryLen))).FontSize(11).TextColor(t.TextMuted).SingleLine()
		} else if d.hasCharCount && (d.Kind == InspectText || d.Kind == InspectJSON || d.Kind == InspectGeometry) {
			ui.Text(c, fmt.Sprintf("%d chars", d.charCount)).
				FontSize(11).TextColor(t.TextMuted).SingleLine()
		}
	})
}

func (a *Module) cellInspectorResizeControl(c *ui.Context, d *InspectorState, panelW, minW, maxW float32) {
	t := c.Theme()
	grip := ui.Box(c.Key("cell-inspector-resize-grip")).Absolute().Top(0).Bottom(0).Left(0).Width(6).
		Cursor(ui.CursorResizeEW).Role(ui.RoleSplitter).Label("Resize cell inspector")
	overshoot := ui.Local(grip, "overshoot", func() float32 { return 0 })
	if grip.DoubleClicked() {
		d.width = CellInspectorDefaultWidth
		*overshoot = 0
	}
	dx, _, held := grip.Dragged()
	if held {
		want := panelW - dx + *overshoot
		clamped := min(max(want, minW), maxW)
		d.width = clamped
		*overshoot = want - clamped
	} else {
		*overshoot = 0
	}
	if held || grip.Hovered() {
		grip.Children(func() {
			ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Width(2).Background(t.Accent)
		})
	}
}

func (a *Module) cellInspectorBodyView(c *ui.Context, d *InspectorState) {
	t := c.Theme()
	p := a.CurrentPalette()

	switch d.Kind {
	case InspectNull:
		ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
			badge.View(c, "NULL", t.TextMuted, t.Surface)
			ui.Text(c, "This cell contains a SQL NULL value.").FontSize(12).TextColor(t.TextMuted).FillWidth()
		})

	case InspectJSON:
		if !d.ShowAsJSON && d.HasViewer {
			a.renderCellObjectViewer(c, d, "JSON cell inspector")
			return
		}
		if d.ShowAsJSON {
			d.ensureRawEditor()
		}
		if d.Editor != nil {
			d.Editor.Theme = p.EditorTheme()
			d.Editor.Font = ui.Font{Size: host.EditorFontSize}
			editor.View(c, d.Editor).Fill()
			return
		}
		a.scrollTextBody(c, d.DisplayText, p.Text)

	case InspectTree:
		if d.ShowAsJSON {
			d.ensureRawEditor()
			if d.Editor != nil {
				d.Editor.Theme = p.EditorTheme()
				d.Editor.Font = ui.Font{Size: host.EditorFontSize}
				editor.View(c, d.Editor).Fill()
				return
			}
		}
		if d.HasViewer {
			a.renderCellObjectViewer(c, d, "Object cell inspector")
			return
		}
		a.scrollTextBody(c, d.DisplayText, p.Text)

	case InspectNumber:
		grouped := formatGroupedNumber(d.DisplayText)
		ui.Scroll(c).Fill().Padding(14, 14).Gap(10).Children(func() {
			ui.Column(c).FillWidth().Padding(12).Gap(6).Radius(t.Radius).
				Background(t.Surface).Border(a.BorderWidth(), t.Border).Children(func() {
				ui.Text(c, grouped).FontSize(20).FontWeight(600).
					TextColor(p.Syntax[theme.SyntaxNumber]).Selectable().FillWidth()
				if grouped != d.DisplayText {
					ui.Text(c, "Raw: "+d.DisplayText).FontSize(12).
						TextColor(t.TextMuted).Selectable().FillWidth()
				}
			})
		})

	case InspectBool:
		fg := p.Syntax[theme.SyntaxConstant]
		bg := t.Accent.Alpha(0.14)
		label := "true"
		if !d.boolVal {
			fg = t.TextMuted
			bg = t.Surface
			label = "false"
		}
		ui.Column(c).Fill().Padding(14).Gap(10).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Box(c).Padding(4, 10).Radius(t.Radius).Background(bg).Children(func() {
					ui.Text(c, label).FontSize(14).FontWeight(600).TextColor(fg)
				})
			})
		})

	case InspectTime:
		ui.Scroll(c).Fill().Padding(14).Gap(8).Children(func() {
			ui.Column(c).FillWidth().Padding(12).Gap(6).Radius(t.Radius).
				Background(t.Surface).Border(a.BorderWidth(), t.Border).Children(func() {
				ui.Text(c, d.DisplayText).FontSize(14).FontWeight(500).Selectable().FillWidth()
			})
		})

	case InspectGeometry:
		ui.Scroll(c).Fill().Padding(12).Gap(8).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				badge.View(c, "WKT", t.Accent, t.Accent.Alpha(0.12))
				if d.binaryLen > 0 {
					ui.Text(c, db.FormatSize(int64(d.binaryLen))).FontSize(11).TextColor(t.TextMuted)
				}
			})
			ui.Box(c).FillWidth().Padding(10).Radius(t.Radius).
				Background(t.Surface).Border(a.BorderWidth(), t.Border).Children(func() {
				ui.Text(c, d.DisplayText).FontSize(13).Selectable().FillWidth()
			})
		})

	case InspectBinary:
		if d.isUUID {
			ui.Scroll(c).Fill().Padding(14).Gap(8).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					badge.View(c, "UUID", t.Accent, t.Accent.Alpha(0.12))
				})
				ui.Box(c).FillWidth().Padding(12).Radius(t.Radius).
					Background(t.Surface).Border(a.BorderWidth(), t.Border).Children(func() {
					ui.Text(c, d.DisplayText).FontSize(14).FontWeight(500).Selectable().FillWidth()
				})
			})
			return
		}
		ui.Column(c).Fill().Children(func() {
			if d.DisplayText != "" {
				ui.Column(c).FillWidth().Padding(8, 12).Gap(4).Shrink(0).
					Background(t.Surface.Alpha(0.45)).Children(func() {
					ui.Text(c, "UTF-8 preview").FontSize(11).TextColor(t.TextMuted)
					ui.Text(c, d.DisplayText).FontSize(12).Selectable().FillWidth().MaxHeight(96)
				})
				ui.Box(c).FillWidth().Height(a.BorderWidth()).Shrink(0).Background(t.Border)
			}
			if d.Editor != nil {
				d.Editor.Theme = p.EditorTheme()
				d.Editor.Font = ui.Font{Size: host.EditorFontSize}
				editor.View(c, d.Editor).Grow(1).Basis(0).MinHeight(0).FillWidth()
			}
		})

	default:
		if d.ShowAsJSON && d.HasViewer {
			a.renderCellObjectViewer(c, d, "JSON cell inspector")
			return
		}
		if d.Editor != nil {
			d.Editor.Theme = p.EditorTheme()
			d.Editor.Font = ui.Font{Size: host.EditorFontSize}
			editor.View(c, d.Editor).Fill()
			return
		}
		a.scrollTextBody(c, d.DisplayText, p.Text)
	}
}

func (a *Module) renderCellObjectViewer(c *ui.Context, d *InspectorState, label string) {
	ovPal := a.CurrentPalette().ObjectViewerPalette()
	objectviewer.View(c, &d.viewer, objectviewer.Config{
		Count:               1,
		ExpandLevel:         3,
		ShowInlineMax:       5,
		DefaultShowItems:    50,
		ShowIcon:            true,
		ShowRootIcon:        true,
		ShowIndentLine:      true,
		CanClickLabelExpand: true,
		ShowCopy:            true,
		RowHeight:           22,
		FontSize:            12.5,
		Palette:             &ovPal,
		Label:               label,
		Root: func(int) (string, any) {
			return "", d.viewerVal
		},
		OnCopy: func(_ *objectviewer.Node, _ string) {
			c.Toast("Value copied to clipboard")
		},
	}).Fill()
}

func (a *Module) scrollTextBody(c *ui.Context, text string, fg ui.Color) {
	ui.Scroll(c).Fill().Padding(12, 14).Children(func() {
		ui.Text(c, text).FontSize(13).TextColor(fg).Selectable().FillWidth()
	})
}

func formatGroupedNumber(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, "eENnIi") {
		return s
	}
	sign := ""
	if s[0] == '-' || s[0] == '+' {
		sign = s[:1]
		s = s[1:]
	}
	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if len(intPart) <= 3 {
		if hasDot {
			return sign + intPart + "." + fracPart
		}
		return sign + intPart
	}
	for _, r := range intPart {
		if r < '0' || r > '9' {
			if hasDot {
				return sign + intPart + "." + fracPart
			}
			return sign + intPart
		}
	}
	var out strings.Builder
	rem := len(intPart) % 3
	if rem == 0 {
		rem = 3
	}
	out.WriteString(sign)
	out.WriteString(intPart[:rem])
	for i := rem; i < len(intPart); i += 3 {
		out.WriteByte(',')
		out.WriteString(intPart[i : i+3])
	}
	if hasDot {
		out.WriteByte('.')
		out.WriteString(fracPart)
	}
	return out.String()
}

func printableUTF8Preview(b []byte) string {
	if len(b) == 0 || !utf8.Valid(b) {
		return ""
	}
	sample := b
	if len(sample) > 512 {
		sample = sample[:512]
	}
	for _, r := range string(sample) {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			return ""
		}
	}
	return string(sample)
}

func formatHexDump(b []byte) string {
	const lineWidth = 16
	if len(b) == 0 {
		return "(0 bytes)"
	}
	var sb strings.Builder
	for off := 0; off < len(b); off += lineWidth {
		end := min(off+lineWidth, len(b))
		chunk := b[off:end]
		fmt.Fprintf(&sb, "%08x  ", off)
		for i := 0; i < lineWidth; i++ {
			if i < len(chunk) {
				fmt.Fprintf(&sb, "%02x ", chunk[i])
			} else {
				sb.WriteString("   ")
			}
			if i == 7 {
				sb.WriteByte(' ')
			}
		}
		sb.WriteString(" |")
		for _, ch := range chunk {
			if ch >= 0x20 && ch <= 0x7e {
				sb.WriteByte(ch)
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteString("|\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}
