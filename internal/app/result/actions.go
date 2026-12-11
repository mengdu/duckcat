package result

import (
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"time"

	"github.com/egoist/mygo/ui"
)

func (s *State) clearResult() {
	s.QueryResult = nil
	s.receivedAt = time.Time{}
	s.Sequence++
	s.Sort = datagrid.SortState{}
	s.appliedSort = datagrid.SortState{}
	s.appliedResultSeq = 0
	s.Rows, s.Columns = nil, nil
	s.hiddenCols, s.colOrder, s.dispColByOrig, s.visibleCols, s.visibleGridCols, s.savedColWidths = nil, nil, nil, nil, nil, nil
	s.colPickerOpen = false
	s.colPickerQuery = ""
	s.colPickerFocusReq = false
	s.colPickerList = ui.ListState{}
	s.colVisSeq++
	s.renderers = nil
	s.badgeColors = nil
	s.cellPreviewCache = nil
	s.progressMaxReady, s.progressMaxLoading = false, false
	s.Grid.Reset(0, nil)
	s.JSONViewer.Reset(0, 0, 50)
	s.jsonCacheKey = ""
}

// SetResult invalidates caches derived from the previous result while preserving
// the user's selected display mode. Existing searches are recomputed on demand.
func (s *State) SetResult(value *db.QueryResult) {
	s.clearResult()
	s.QueryResult = value
	s.receivedAt = time.Now()
	s.QueryError, s.QueryErrorSQL = "", ""
	s.Find.resetResults()
	s.Columns = buildGridColumns(value)
	s.rebuildVisibleSlices()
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

// SetError clears the previous result set and records a query error.
func (s *State) SetError(errMsg, sql string) {
	s.clearResult()
	s.QueryError = errMsg
	s.QueryErrorSQL = sql
	s.Find.clear()
}

func (s *State) Clear() {
	s.clearResult()
	s.QueryError, s.QueryErrorSQL = "", ""
	s.Find.clear()
}

func (a *Module) CloseInspectorFor(tabID string) {
	if a.Inspector.tabID == tabID {
		a.Inspector.Open = false
	}
}
