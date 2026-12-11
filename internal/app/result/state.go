package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/components/objectviewer"
	"duckcat/internal/db"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// State owns one result set, including selection, search and display caches.
// The query module publishes new data through SetResult, SetError and Clear.
type State struct {
	QueryError    string
	QueryErrorSQL string
	QueryResult   *db.QueryResult
	Sequence      uint64

	ViewMode           int // 0: GRID, 1: JSON
	Find               FindState
	appliedSort        datagrid.SortState
	appliedResultSeq   uint64
	Rows               []int
	Columns            []datagrid.ColumnDef
	hiddenCols         []bool
	colOrder           []int
	dispColByOrig      []int
	visibleCols        []int
	visibleGridCols    []datagrid.ColumnDef
	savedColWidths     []float32
	colVisSeq          uint64
	colPickerOpen      bool
	colPickerQuery     string
	colPickerFocusReq  bool
	colPickerHandle    ui.Handle
	colPickerList      ui.ListState
	renderers          []columnRender
	badgeColors        map[int]*badgeColors
	cellPreviewCache   map[uint64]string
	receivedAt         time.Time
	progressMaxReady   bool
	progressMaxLoading bool
	Grid               datagrid.State
	Sort               datagrid.SortState
	bodyHandle         ui.Handle

	JSONViewer   objectviewer.State
	jsonCacheKey string
}

// Document borrows the current tab metadata for rendering and actions. State is
// persistent; the title, running indicator and editor may change between builds.
// No UI elements or contexts are retained here.
type Document struct {
	*State
	ID       string
	Title    string
	Querying bool
	Editor   *editor.State
}

// Module owns the shared cell inspector and export history. FindDocument resolves
// asynchronous search results against the current workspace instead of retaining a closed tab.
type Module struct {
	*host.Host
	Inspector     InspectorState
	ExportHistory ExportHistoryState
	FindDocument  func(string) *Document
	FooterStatus  func(*ui.Context)
	images        columnImageCache
}
