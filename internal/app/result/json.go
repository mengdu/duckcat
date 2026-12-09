package result

import (
	"duckcat/internal/components/objectviewer"
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
)

func (tab *State) ensureJSONViewer() {
	tab.ensureResultRows()
	tab.ensureVisibleColumns()
	res := tab.QueryResult
	if res == nil {
		return
	}

	key := fmt.Sprintf("%d|%d|%d|%d", tab.Sequence, tab.colVisSeq, tab.appliedSort.Col, tab.appliedSort.Dir)
	if tab.jsonCacheKey == key {
		return
	}
	tab.JSONViewer.Reset(len(tab.Rows), 0, 50)
	tab.jsonCacheKey = key
}

func (a *Module) resultJSONView(c *ui.Context, tab *Document) {
	tab.ensureJSONViewer()
	res := tab.QueryResult
	if res == nil {
		return
	}
	if len(tab.visibleCols) == 0 {
		a.resultNoVisibleColumnsView(c, tab)
		return
	}
	t := c.Theme()
	if len(tab.Rows) == 0 {
		ui.Column(c).Fill().Center().Children(func() {
			ui.Text(c, "No matching rows").FontSize(13).TextColor(t.TextMuted)
		})
		return
	}

	ovPal := a.CurrentPalette().ObjectViewerPalette()
	objectviewer.View(c, &tab.JSONViewer, objectviewer.Config{
		Count:                       len(tab.Rows),
		ExpandLevel:                 0,
		ShowInlineMax:               10,
		DefaultShowItems:            50,
		ShowIcon:                    true,
		ShowRootIcon:                false,
		ShowIndentLine:              true,
		CanClickLabelExpand:         true,
		KeepRootPreviewWhenExpanded: true,
		ShowCopy:                    true,
		RowHeight:                   22,
		FontSize:                    12.5,
		Palette:                     &ovPal,
		Label:                       "JSON result viewer",
		HighlightRoot:               tab.resultJSONMatchAt,
		Root: func(i int) (string, any) {
			origRow := tab.Rows[i]
			var row []any
			if origRow >= 0 && origRow < len(res.Data) {
				row = res.Data[origRow]
			}
			return strconv.Itoa(i + 1), buildRowObjectForViewer(res.Fields, row, tab.visibleCols)
		},
		OnCopy: func(_ *objectviewer.Node, _ string) {
			c.Toast("Copied to clipboard")
		},
	}).Fill()
}
