package result

import (
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"time"

	"github.com/egoist/mygo/ui"
)

// SetResult invalidates caches derived from the previous result while preserving
// the user's selected display mode. Existing searches are recomputed on demand.
func (s *State) SetResult(value *db.QueryResult) {
	s.QueryResult = value
	s.receivedAt = time.Now()
	s.QueryError, s.QueryErrorSQL = "", ""
	s.Sequence++
	s.Sort = datagrid.SortState{}
	s.Find.resetResults()
	s.Columns = buildGridColumns(value)
	s.hiddenCols = nil
	s.colOrder = nil
	s.dispColByOrig = nil
	s.savedColWidths = nil
	s.colPickerOpen = false
	s.colPickerQuery = ""
	s.colPickerFocusReq = false
	s.colPickerList = ui.ListState{}
	s.colVisSeq++
	s.rebuildVisibleSlices()
	s.renderers = nil
	s.badgeColors = nil
	s.progressMaxReady, s.progressMaxLoading = false, false
	if value != nil {
		for _, field := range value.Fields {
			s.renderers = append(s.renderers, parseColumnRender(field.Name))
		}
	}
	count := 0
	if value != nil {
		count = len(value.Data)
	}
	s.Grid.Reset(count, s.visibleGridCols)
	s.ensureResultRows()
}

func (s *State) Clear() {
	s.QueryResult = nil
	s.receivedAt = time.Time{}
	s.QueryError, s.QueryErrorSQL = "", ""
	s.Find.clear()
	s.Rows, s.Columns = nil, nil
	s.hiddenCols, s.colOrder, s.dispColByOrig, s.visibleCols, s.visibleGridCols, s.savedColWidths = nil, nil, nil, nil, nil, nil
	s.colPickerOpen = false
	s.colPickerQuery = ""
	s.colPickerFocusReq = false
	s.colPickerList = ui.ListState{}
	s.colVisSeq++
	s.renderers = nil
	s.badgeColors = nil
	s.progressMaxReady, s.progressMaxLoading = false, false
	s.Grid.Reset(0, nil)
	s.JSONViewer.Reset(0, 0, 50)
	s.jsonCacheKey = ""
}

func (a *Module) CloseInspectorFor(tabID string) {
	if a.Inspector.tabID == tabID {
		a.Inspector.Open = false
	}
}
