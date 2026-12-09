package query

import (
	"duckcat/internal/app/catalog"
	"duckcat/internal/app/host"
	"duckcat/internal/app/result"
	"duckcat/internal/app/savedquery"
	"duckcat/internal/db"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const queryProgressDelay = 150 * time.Millisecond

// Tab owns the editor and execution state of one workspace tab. Result display
// state is embedded so it survives tab switches without coupling result to query.
type Tab struct {
	ID                string
	Title             string
	SavedName         string
	Database          string
	Schema            string
	Content           string
	UppercaseKeywords bool
	Temporarily       bool

	Editor                 *editor.State
	editorVersion          uint64
	savedPanel             savedquery.Panel
	savedContent           string
	savedDatabase          string
	savedSchema            string
	savedUppercaseKeywords bool
	saving                 bool
	saveError              error

	SideBySide           bool
	SplitPercent         float32
	splitHandle          ui.Handle
	SoftWrap             bool
	UseTabs              bool
	MaxRows              int
	lastCursorLine       int
	lastHighlightVersion uint64
	lastSelectedEmpty    bool
	lastHighlightAccent  ui.Color
	activeStmt           db.Statement
	hasActiveStmt        bool

	Querying       bool
	QueryRunID     uint64
	queryStartedAt time.Time
	result.State
}

type SaveAsDialogState struct {
	Open       bool
	TabID      string
	Name       string
	closeAfter bool
	busy       bool
	err        error
}

type RenameDialogState struct {
	Open     bool
	TabID    string
	OldTitle string
	Name     string
	Busy     bool
	Err      error
}

type queryTabDrag struct{ ID string }

// Module owns tabs and execution. Catalog and SavedQueries provide the data
// needed by the editor; application-level navigation is supplied as callbacks.
type Module struct {
	*host.Host
	Catalog          *catalog.Module
	SavedQueries     *savedquery.Module
	Results          *result.Module
	Tabs             []*Tab
	ActiveTabID      string
	nextTabSeq       int
	untitledSeq      int
	activePanelID    string
	ClosingTabID     string
	pendingCloseIDs  []string
	SaveAsDialog     SaveAsDialogState
	RenameDialog     RenameDialogState
	session          *sessionStore
	EmptyView        func(*ui.Context)
	OnActivated      func(string)
	QueryLogsButton  func(*ui.Context)
	OnCatalogChanged func(string)
}

func (tab *Tab) ResultDocument() *result.Document {
	return &result.Document{State: &tab.State, ID: tab.ID, Title: tab.Title, Querying: tab.Querying, Editor: tab.Editor}
}
