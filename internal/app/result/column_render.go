package result

import (
	"duckcat/internal/components/badge"
	"duckcat/internal/components/objectviewer"
	"duckcat/internal/db"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

type renderKind string

const (
	renderImage        renderKind = "image"
	renderLink         renderKind = "link"
	renderBadge        renderKind = "badge"
	renderTags         renderKind = "tags"
	renderProgress     renderKind = "progress"
	renderBGProgress   renderKind = "bgProgress"
	renderColor        renderKind = "color"
	renderRelativeTime renderKind = "relativeTime"
	renderNumeric      renderKind = "number"
	renderFont         renderKind = "font"
	renderBG           renderKind = "bg"
)

type columnRender struct {
	Name          string
	Kind          renderKind
	Width, Height float32
	Radius        float32
	Max           float64
	AutoMax       bool
	Decimals      int
	Color         ui.Color
	Font          string
	HasColor      bool
}

// Only a complete, recognized trailing suffix changes presentation. Keep the
// database's field names and values intact for sorting, search and exports.
func parseColumnRender(name string) columnRender {
	plain := columnRender{Name: name}
	colon := strings.LastIndexByte(name, ':')
	if colon <= 0 || strings.TrimSpace(name[:colon]) == "" {
		return plain
	}
	typeName := name[colon+1:]
	var args []float64
	var specified []bool
	if open := strings.IndexByte(typeName, '('); open >= 0 {
		if !strings.HasSuffix(typeName, ")") {
			return plain
		}
		parameters := typeName[open+1 : len(typeName)-1]
		typeName = typeName[:open]
		if typeName == string(renderBG) || typeName == string(renderColor) {
			rule := columnRender{Name: name[:colon], Kind: renderKind(typeName)}
			if strings.TrimSpace(parameters) == "" {
				return rule
			}
			color, ok := parseColumnColor(parameters)
			if !ok {
				return plain
			}
			rule.Color, rule.HasColor = color, true
			return rule
		}
		if typeName == string(renderFont) {
			font, ok := parseColumnFont(parameters)
			if !ok {
				return plain
			}
			return columnRender{Name: name[:colon], Kind: renderFont, Font: font}
		}
		empty := strings.TrimSpace(parameters) == ""
		if empty && typeName != string(renderImage) && typeName != string(renderProgress) && typeName != string(renderBGProgress) && typeName != string(renderNumeric) {
			return plain
		}
		parts := strings.Split(parameters, ",")
		if empty && typeName != string(renderImage) {
			parts = nil
		}
		for _, arg := range parts {
			if strings.TrimSpace(arg) == "" && typeName == string(renderImage) {
				args, specified = append(args, 0), append(specified, false)
				continue
			}
			n, err := strconv.ParseFloat(strings.TrimSpace(arg), 64)
			if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || (n == 0 && typeName != string(renderImage) && typeName != string(renderNumeric)) {
				return plain
			}
			args = append(args, n)
			specified = append(specified, true)
		}
	}
	rule := columnRender{Name: name[:colon], Kind: renderKind(typeName), Max: 100, Decimals: -1}
	switch rule.Kind {
	case renderImage:
		rule.Width, rule.Height = 80, 48
		if len(args) > 3 {
			return plain
		}
		for index, n := range args {
			if specified[index] && index < 2 && (n <= 0 || math.Trunc(n) != n) {
				return plain
			}
		}
		if len(args) > 0 && specified[0] {
			rule.Width = float32(min(max(args[0], 8), 256))
			rule.Height = float32(min(max(args[0], 8), 128))
			if len(args) < 2 || !specified[1] {
				rule.Width = rule.Height
			}
		}
		if len(args) > 1 && specified[1] {
			rule.Height = float32(min(max(args[1], 8), 128))
		}
		if len(args) > 2 && specified[2] {
			rule.Radius = float32(min(args[2], float64(min(rule.Width, rule.Height)/2)))
		}
	case renderProgress, renderBGProgress:
		rule.Max = 0
		rule.AutoMax = len(args) == 0
		if len(args) > 1 {
			return plain
		}
		if len(args) == 1 {
			rule.Max = args[0]
		}
	case renderNumeric:
		if len(args) > 1 {
			return plain
		}
		if len(args) == 1 {
			if args[0] > 20 || math.Trunc(args[0]) != args[0] {
				return plain
			}
			rule.Decimals = int(args[0])
		}
	case renderLink, renderBadge, renderTags, renderRelativeTime, renderBG, renderColor:
		if len(args) > 0 {
			return plain
		}
	default:
		return plain
	}
	return rule
}

func (s *State) renderedRowHeight() float32 {
	height := float32(24)
	for i, rule := range s.renderers {
		if i < len(s.hiddenCols) && s.hiddenCols[i] {
			continue
		}
		height = max(height, rule.Height+8)
	}
	return height
}

func renderURL(value any) (string, bool) {
	s, ok := value.(string)
	if !ok {
		return "", false
	}
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	if err != nil || !ui.SafeToOpen(s) {
		return "", false
	}
	if u.Scheme == "mailto" {
		return s, u.Opaque != ""
	}
	return s, u.Hostname() != ""
}

func renderNumber(value any, dbType string) (float64, bool) {
	if !db.IsNumericType(dbType) {
		if _, ok := value.(string); !ok {
			return 0, false
		}
	}
	n, err := strconv.ParseFloat(db.FormatExportValue(value, dbType), 64)
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}

func renderTagValues(value any) ([]string, bool) {
	if raw, ok := value.(string); ok {
		parsed, err := objectviewer.ParseJSON(raw)
		if err != nil {
			return nil, false
		}
		value = parsed
	}
	var values []any
	switch v := value.(type) {
	case []any:
		values = v
	case []string:
		for _, s := range v {
			values = append(values, s)
		}
	default:
		return nil, false
	}
	labels := make([]string, 0, min(len(values), 6))
	for _, v := range values {
		switch v.(type) {
		case []any, map[string]any, objectviewer.OrderedObject:
			return nil, false
		}
		if len(labels) < 6 {
			labels = append(labels, db.FormatDisplayCellPreview(v, "", gridCellPreviewMaxRunes))
		}
	}
	if len(values) > 5 {
		labels = append(labels[:5], fmt.Sprintf("+%d", len(values)-5))
	}
	return labels, true
}

func renderBadgeView(c *ui.Context, text string, color ui.Color) {
	badge.View(c, text, color, color.Alpha(0.14)).Tooltip(text)
}

// Render only visible cells. Returning false lets the ordinary text renderer
// handle NULL, invalid values and failed image loads.
func (a *Module) renderTypedCell(c *ui.Context, tab *Document, origRow, col int, value any) bool {
	if value == nil || col >= len(tab.renderers) {
		return false
	}
	rule := tab.renderers[col]
	if rule.Kind == "" || rule.Kind == renderFont || rule.Kind == renderBG {
		return false
	}
	field := tab.QueryResult.Fields[col]
	switch rule.Kind {
	case renderImage:
		entry := a.columnImage(value, c.Services())
		if entry == nil || entry.err != nil {
			return false
		}
		thumbnail := ui.Box(c).Size(rule.Width, rule.Height).Radius(rule.Radius).Clip().Background(c.Theme().SurfaceHover).
			Label("Preview image " + rule.Name).Description("Hover to preview image").Children(func() {
			if entry.source != nil {
				ui.Image(c, entry.source).Fill().Fit(ui.Cover)
			} else {
				ui.Text(c, "…").FontSize(12).TextColor(c.Theme().TextMuted)
			}
		})
		a.imageHoverPreview(c, thumbnail, entry.source)
	case renderLink:
		if _, ok := renderURL(value); !ok {
			return false
		}
		text := tab.displayCellPreview(origRow, col, value, field.Type)
		tooltip := db.FormatDisplayCellPreview(value, field.Type, gridTooltipPreviewMaxRunes)
		ui.Text(c, text).FontSize(12).TextColor(a.CurrentPalette().Accent).SingleLine().Tooltip(tooltip).Cursor(ui.CursorPointer).Label("Open link " + rule.Name)
	case renderBadge:
		switch value.(type) {
		case []any, map[string]any, objectviewer.OrderedObject:
			return false
		}
		text := tab.displayCellPreview(origRow, col, value, field.Type)
		tooltip := db.FormatDisplayCellPreview(value, field.Type, gridTooltipPreviewMaxRunes)
		color := tab.badgeColor(col, text, c.Theme().Dark)
		badge.View(c, text, color, color.Alpha(0.14)).Tooltip(tooltip)
	case renderTags:
		labels, ok := renderTagValues(value)
		if !ok {
			return false
		}
		tooltip := db.FormatDisplayCellPreview(value, field.Type, gridTooltipPreviewMaxRunes)
		ui.Row(c).Gap(4).AlignItems(ui.Center).Clip().Tooltip(tooltip).Children(func() {
			for index, label := range labels {
				color := a.CurrentPalette().Muted
				if index < 5 {
					color = tab.badgeColor(col, label, c.Theme().Dark)
				}
				renderBadgeView(c, label, color)
			}
		})
	case renderProgress:
		if rule.AutoMax && !tab.progressMaxReady {
			tooltip := db.FormatDisplayCellPreview(value, field.Type, gridTooltipPreviewMaxRunes)
			ui.Text(c, "…").FontSize(12).Tooltip(tooltip)
			return true
		}
		number, ok := renderNumber(value, field.Type)
		if !ok {
			return false
		}
		tooltip := db.FormatDisplayCellPreview(value, field.Type, gridTooltipPreviewMaxRunes)
		ratio := progressRatio(number, rule.Max)
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Tooltip(tooltip).Children(func() {
			ui.Box(c).Grow(1).MinWidth(10).Height(6).Radius(3).Clip().Background(a.CurrentPalette().Border).Children(func() {
				ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).WidthPercent(float32(ratio) * 100).Background(a.CurrentPalette().Accent).Radius(3)
			})
			ui.Text(c, fmt.Sprintf("%.0f%%", ratio*100)).FontSize(11).SingleLine().TextColor(c.Theme().TextMuted)
		})
	case renderBGProgress:
		number, ok := renderNumber(value, field.Type)
		if !ok {
			return false
		}
		text := tab.displayCellPreview(origRow, col, value, field.Type)
		tooltip := db.FormatDisplayCellPreview(value, field.Type, gridTooltipPreviewMaxRunes)
		ui.Box(c).Absolute().Top(0).Left(0).Bottom(0).WidthPercent(float32(progressRatio(number, rule.Max)) * 100).
			Background(a.CurrentPalette().Accent.Alpha(0.18))
		ui.Text(c, text).FontSize(12).SingleLine().Tooltip(tooltip)
	case renderColor:
		text := tab.displayCellPreview(origRow, col, value, field.Type)
		tooltip := db.FormatDisplayCellPreview(value, field.Type, gridTooltipPreviewMaxRunes)
		color := rule.Color
		if !rule.HasColor {
			color = tab.badgeColor(col, text, c.Theme().Dark)
		}
		ui.Text(c, text).FontSize(12).SingleLine().TextColor(color).Tooltip(tooltip)
	case renderRelativeTime:
		formatted, ok := formatColumnRelativeTime(value, tab.receivedAt)
		if !ok {
			return false
		}
		tooltip := db.FormatDisplayCellPreview(value, field.Type, gridTooltipPreviewMaxRunes)
		ui.Text(c, formatted).FontSize(12).SingleLine().Tooltip(tooltip)
	case renderNumeric:
		formatted, ok := formatColumnNumber(value, field.Type, rule.Decimals)
		if !ok {
			return false
		}
		tooltip := db.FormatDisplayCellPreview(value, field.Type, gridTooltipPreviewMaxRunes)
		ui.Text(c, formatted).FontSize(12).SingleLine().FontFeatures("tnum").Tooltip(tooltip)
	default:
		return false
	}
	return true
}

func (a *Module) activateTypedCell(c *ui.Context, tab *Document, row, col int) {
	if row < 0 || row >= len(tab.Rows) || col < 0 || col >= len(tab.renderers) {
		return
	}
	orig := tab.Rows[row]
	if orig < 0 || orig >= len(tab.QueryResult.Data) || col >= len(tab.QueryResult.Data[orig]) {
		return
	}
	value := tab.QueryResult.Data[orig][col]
	if value == nil {
		return
	}
	rule := tab.renderers[col]
	switch rule.Kind {
	case renderLink:
		if target, ok := renderURL(value); ok {
			c.Services().OpenURL(target)
		}
	}
}
