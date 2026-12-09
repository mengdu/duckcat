package app

import (
	"duckcat/internal/app/catalog"
	"duckcat/internal/app/query"
	"duckcat/internal/app/result"
	"duckcat/internal/app/savedquery"
	"duckcat/internal/app/settings"
	"duckcat/internal/components/datagrid"
	modalsize "duckcat/internal/components/modal"
	"duckcat/internal/config"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type testHarness struct {
	app    *App
	tester *ui.Tester

	mu    sync.Mutex
	queue []func()
}

func newTestHarness(t *testing.T, initialPanels ...savedquery.Panel) *testHarness {
	t.Helper()
	dir := t.TempDir()
	a := &App{}
	if err := a.InitAt(dir); err != nil {
		t.Fatalf("InitAt: %v", err)
	}
	t.Cleanup(func() {
		a.Catalog.CancelCompletionLoad()
		a.Query.FlushSession()
		a.Results.FlushExportHistory()
		if a.DB != nil {
			_ = a.DB.Close()
		}
	})

	for _, p := range initialPanels {
		if err := a.SavedQueries.Store.Save(p); err != nil {
			t.Fatalf("savePanel %s: %v", p.Title, err)
		}
	}

	h := &testHarness{app: a}
	a.DispatchOverride = func(fn func()) {
		h.mu.Lock()
		h.queue = append(h.queue, fn)
		h.mu.Unlock()
	}
	a.SaveDialogOverride = func(opts mygo.SaveDialogOptions) (string, error) {
		return filepath.Join(dir, filepath.Base(opts.DefaultPath)), nil
	}

	h.tester = ui.NewTester(a.View, 1200, 760)
	a.Catalog.Refresh()
	a.SavedQueries.Refresh()
	a.Catalog.LoadSQLCatalog()
	h.waitUntil(t, 3*time.Second, func() bool {
		return !a.Catalog.Loading && !a.Catalog.CompletionLoading && !a.SavedQueries.Loading && a.Catalog.Loaded
	})
	return h
}

func (h *testHarness) drain() bool {
	h.mu.Lock()
	items := h.queue
	h.queue = nil
	h.mu.Unlock()
	for _, fn := range items {
		fn()
	}
	return len(items) > 0
}

func (h *testHarness) pump() {
	for h.drain() {
		h.tester.Frame()
	}
	h.tester.Frame()
	for h.drain() {
		h.tester.Frame()
	}
}

func (h *testHarness) waitUntil(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		h.pump()
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	h.pump()
	if !cond() {
		t.Fatal("timed out waiting for condition")
	}
}

func TestDoubleClickEmptyTabStripCreatesQuery(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(fmt.Sprintf("empty=%v", empty), func(t *testing.T) {
			var panels []savedquery.Panel
			if !empty {
				panels = append(panels, savedquery.Panel{Title: "Existing", Content: "SELECT 1"})
			}
			h := newTestHarness(t, panels...)
			bar, ok := h.tester.Find("Tab bar")
			if !ok {
				t.Fatal("missing tab bar")
			}
			plus, ok := h.tester.Find("New Query (⌘N)")
			if !ok {
				t.Fatal("missing new query button")
			}
			left := bar.X
			if !empty {
				tab, ok := h.tester.Find("Query tab Existing")
				if !ok {
					t.Fatal("missing existing tab")
				}
				left = tab.X + tab.W
			}
			x, y := (left+plus.X)/2, bar.Y+bar.H/2
			before := len(h.app.Query.Tabs)
			h.tester.ClickAt(x, y)
			h.pump()
			if len(h.app.Query.Tabs) != before {
				t.Fatal("single click created a tab")
			}
			h.tester.Advance(time.Second)
			h.tester.ClickAt(x, y)
			h.tester.ClickAt(x, y)
			h.pump()
			if len(h.app.Query.Tabs) != before+1 {
				t.Fatalf("double click created %d tabs, want one", len(h.app.Query.Tabs)-before)
			}
			active := h.app.Query.ActiveTab()
			if active == nil || active.Content != "" || active.Temporarily {
				t.Fatal("new query was not an active empty scratchpad")
			}
			h.pump()
			h.pump()
			if len(h.app.Query.Tabs) != before+1 {
				t.Fatal("extra builds repeated double-click action")
			}
			// Double-clicking a preview still pins it, without creating a query.
			h.app.Query.OpenPanelTab(savedquery.Panel{Title: "Preview", Content: "SELECT 2"}, true)
			h.pump()
			preview := h.app.Query.ActiveTab()
			before = len(h.app.Query.Tabs)
			if err := h.tester.Click("Query tab Preview"); err != nil {
				t.Fatal(err)
			}
			if err := h.tester.Click("Query tab Preview"); err != nil {
				t.Fatal(err)
			}
			h.pump()
			if preview.Temporarily || len(h.app.Query.Tabs) != before {
				t.Fatal("preview double click created a tab instead of pinning")
			}
			if err := h.tester.Click("New Query (⌘N)"); err != nil {
				t.Fatal(err)
			}
			h.pump()
			if len(h.app.Query.Tabs) != before+1 {
				t.Fatal("new query button behavior changed")
			}
		})
	}
}

func TestTabsPreviewPinSaveAndCloseFlows(t *testing.T) {
	h := newTestHarness(t,
		savedquery.Panel{Title: "Alpha", Content: "SELECT 1 AS a;"},
		savedquery.Panel{Title: "Beta", Content: "SELECT 2 AS b;"},
	)

	// First panel opens automatically on loadPanels; test preview replacement on a fresh click.
	if len(h.app.Query.Tabs) != 1 || h.app.Query.Tabs[0].Title != "Alpha" {
		t.Fatalf("expected Alpha auto-opened, got %+v", h.app.Query.Tabs)
	}

	// Open Beta as preview (Temporarily = true).
	h.app.Query.OpenPanelTab(savedquery.Panel{Title: "Beta", Content: "SELECT 2 AS b;"}, true)
	h.pump()
	if len(h.app.Query.Tabs) != 2 || !h.app.Query.Tabs[1].Temporarily || h.app.Query.ActiveTabID != h.app.Query.Tabs[1].ID {
		t.Fatalf("expected Beta preview tab active, got len=%d", len(h.app.Query.Tabs))
	}

	// Open Gamma as preview -> should replace Beta preview slot in place.
	h.app.Query.OpenPanelTab(savedquery.Panel{Title: "Gamma", Content: "SELECT 3 AS c;"}, true)
	h.pump()
	if len(h.app.Query.Tabs) != 2 || h.app.Query.Tabs[1].Title != "Gamma" {
		t.Fatalf("expected Gamma to replace preview tab, got %+v", h.app.Query.Tabs)
	}

	// Cmd+B toggles sidebar.
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.pump()
	if !h.app.SidebarHidden {
		t.Fatal("expected Cmd+B to hide sidebar")
	}
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.pump()
	if h.app.SidebarHidden {
		t.Fatal("expected second Cmd+B to show sidebar")
	}

	// Cmd+N opens scratchpad tab, typing marks it dirty, Cmd+S opens Save As.
	h.tester.Key(ui.Cmd, ui.KeyN)
	h.pump()
	active := h.app.Query.ActiveTab()
	if active == nil || !strings.HasPrefix(active.Title, "Untitled") {
		t.Fatalf("expected Untitled tab, got %+v", active)
	}
	active.Editor.Insert("SELECT 42 AS answer;")
	h.pump()
	if !active.Dirty() {
		t.Fatal("expected edited scratchpad tab to be dirty")
	}

	// Cmd+S opens Save As dialog -> submit creates SavedQuery.
	h.tester.Key(ui.Cmd, ui.KeyS)
	h.pump()
	if !h.app.Query.SaveAsDialog.Open {
		t.Fatal("expected Save As dialog to open for untitled tab")
	}
	h.app.Query.SaveAsDialog.Name = "SavedQuery"
	h.app.Query.SubmitSaveAs()
	h.waitUntil(t, 2*time.Second, func() bool {
		return !h.app.Query.SaveAsDialog.Open && active.SavedName == "SavedQuery" && !active.Dirty()
	})
	if !slices.ContainsFunc(h.app.SavedQueries.Items, func(p savedquery.Item) bool { return p.Panel.Title == "SavedQuery" }) {
		t.Fatal("expected SavedQuery in panels list")
	}

	// Modify SavedQuery and trigger Cmd+W -> Unsaved changes modal -> Discard.
	active.Editor.Insert("\nSELECT 99;")
	h.pump()
	h.tester.Key(ui.Cmd, ui.KeyW)
	h.pump()
	if h.app.Query.ClosingTabID != active.ID {
		t.Fatalf("expected closingTabID=%s, got %s", active.ID, h.app.Query.ClosingTabID)
	}
	if err := h.tester.Click("Discard"); err != nil {
		t.Fatalf("Click Discard: %v", err)
	}
	h.pump()
	if h.app.Query.FindTab(active.ID) != nil {
		t.Fatal("expected discarded tab to be removed")
	}

	// Test Light and Dark theme frames without panic.
	h.tester.SetDark(false)
	h.pump()
	h.tester.SetDark(true)
	h.pump()

	// Test batch close (Close Others / Close All).
	h.app.Query.OpenPanelTab(savedquery.Panel{Title: "Beta", Content: "SELECT 2;"}, false)
	h.app.Query.OpenPanelTab(savedquery.Panel{Title: "Gamma", Content: "SELECT 3;"}, false)
	h.pump()
	if len(h.app.Query.Tabs) != 3 {
		t.Fatalf("expected 3 open tabs, got %d", len(h.app.Query.Tabs))
	}
	keepID := h.app.Query.Tabs[0].ID
	h.app.Query.CloseTabsMatching(func(tab *query.Tab, _ int) bool { return tab.ID != keepID })
	h.pump()
	if len(h.app.Query.Tabs) != 1 || h.app.Query.Tabs[0].ID != keepID {
		t.Fatalf("expected Close Others to leave only %s, got %d tabs", keepID, len(h.app.Query.Tabs))
	}
}

func TestQueryExecutionGridFilterSortCopyJSONAndInspector(t *testing.T) {
	sql := `SELECT 1 AS id, 'alpha' AS name, true AS flag, false AS flag
UNION ALL
SELECT 2 AS id, 'beta' AS name, false AS flag, true AS flag;`

	h := newTestHarness(t, savedquery.Panel{
		Title:    "MainQuery",
		Database: "duckcat",
		Schema:   "main",
		Content:  sql,
	})

	tab := h.app.Query.ActiveTab()
	if tab == nil || tab.Title != "MainQuery" {
		t.Fatalf("expected MainQuery active, got %+v", tab)
	}

	// Verify real schemas loaded for duckcat.
	h.waitUntil(t, 2*time.Second, func() bool {
		return slices.Contains(h.app.Catalog.SchemasByDB["duckcat"], "main")
	})

	// Focus the editor and run via Cmd+R, ensuring no text is inserted.
	if err := h.tester.Click("SQL editor MainQuery"); err != nil {
		t.Fatalf("focus SQL editor: %v", err)
	}
	h.pump()
	beforeContent := tab.Editor.Buffer.String()
	h.tester.Key(ui.Cmd, ui.KeyR)
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil
	})
	if tab.Editor.Buffer.String() != beforeContent {
		t.Fatalf("Cmd+R modified editor buffer: %q", tab.Editor.Buffer.String())
	}

	res := tab.QueryResult
	if len(res.Data) != 2 || len(res.Fields) != 4 {
		t.Fatalf("unexpected query result shape: rows=%d cols=%d", len(res.Data), len(res.Fields))
	}
	if len(tab.Columns) != 4 {
		t.Fatalf("expected 4 grid columns, got %d", len(tab.Columns))
	}
	if !h.tester.HasText("alpha") || !h.tester.HasText("beta") {
		t.Fatal("expected result grid to render alpha and beta")
	}

	// Find in results -> non-destructive jump/highlight without hiding rows.
	h.app.Results.OpenFind(tab.ResultDocument(), "beta")
	h.pump()
	if len(tab.Rows) != 2 {
		t.Fatalf("expected non-destructive Find to keep all 2 rows, got %v", tab.Rows)
	}
	if !h.tester.HasText("1 of 1") {
		t.Fatalf("expected Find count '1 of 1', texts=%v", h.tester.Texts())
	}
	if !tab.Grid.HasSelection || tab.Grid.Selection.TY != 1 || tab.Grid.Selection.TX != 1 {
		t.Fatalf("expected Find jump to select beta at (1,1), got %+v", tab.Grid.Selection)
	}

	// Close Find & test 3-state sort cycle via Sort button on column 0 (none -> desc -> asc -> none).
	h.app.Results.CloseFind(nil, tab.ResultDocument())
	h.pump()
	if err := h.tester.Click("Sort id"); err != nil {
		t.Fatalf("click Sort id (desc): %v", err)
	}
	h.pump()
	if tab.Sort != (datagrid.SortState{Col: 0, Dir: datagrid.SortDesc}) {
		t.Fatalf("expected SortDesc on col 0, got %+v", tab.Sort)
	}
	if len(tab.Rows) != 2 || tab.Rows[0] != 1 || tab.Rows[1] != 0 {
		t.Fatalf("expected desc sorted displayRows=[1 0], got %v", tab.Rows)
	}
	if err := h.tester.Click("Sort id"); err != nil {
		t.Fatalf("click Sort id (asc): %v", err)
	}
	h.pump()
	if tab.Sort != (datagrid.SortState{Col: 0, Dir: datagrid.SortAsc}) || tab.Rows[0] != 0 {
		t.Fatalf("expected SortAsc on col 0, got %+v rows=%v", tab.Sort, tab.Rows)
	}
	if err := h.tester.Click("Sort id"); err != nil {
		t.Fatalf("click Sort id (clear): %v", err)
	}
	h.pump()
	if tab.Sort.Dir != datagrid.SortNone {
		t.Fatalf("expected SortNone on 3rd click, got %+v", tab.Sort)
	}

	// Click cell "beta" and copy via Cmd+C.
	if err := h.tester.Click("beta"); err != nil {
		t.Fatalf("click cell beta: %v", err)
	}
	h.pump()
	h.tester.Key(ui.Cmd, ui.KeyC)
	h.pump()
	if got := h.tester.Clipboard(); got != "beta" {
		t.Fatalf("expected clipboard 'beta' after Cmd+C, got %q", got)
	}

	// Press Enter on focused cell to open right-side floating cell inspector.
	h.tester.Key(0, ui.KeyEnter)
	h.pump()
	if !h.app.Results.Inspector.Open || !h.tester.HasText("selection") {
		t.Fatal("expected right-side floating inspector panel open via Enter")
	}
	if _, ok := h.tester.Find("Resize cell inspector"); !ok {
		t.Fatal("expected Resize cell inspector splitter")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.pump()
	if h.app.Results.Inspector.Open {
		t.Fatal("expected Esc to close floating cell inspector")
	}

	// Verify compact Results header (26px), resize splitter, and aligned sidebar/workspace strips.
	hdrRect, ok := h.tester.Find("Results header")
	if !ok || hdrRect.H != 26 {
		t.Fatalf("expected Results header height 26, ok=%v rect=%+v", ok, hdrRect)
	}
	if _, ok := h.tester.Find("Resize results pane"); !ok {
		t.Fatal("expected Resize results pane splitter")
	}
	sbHdr, ok1 := h.tester.Find("Sidebar header")
	tabBar, ok2 := h.tester.Find("Tab bar")
	if !ok1 || !ok2 || sbHdr.Y != tabBar.Y || sbHdr.H != tabBar.H {
		t.Fatalf("expected Sidebar header and Tab bar aligned: sbHdr=%+v (%v) tabBar=%+v (%v)", sbHdr, ok1, tabBar, ok2)
	}
	settingsRect, ok1 := h.tester.Find("settings")
	statusRect, ok2 := h.tester.Find("Results status bar")
	if !ok1 || !ok2 || settingsRect.Y != statusRect.Y || settingsRect.H != statusRect.H {
		t.Fatalf("expected settings and Results status bar aligned: settings=%+v (%v) status=%+v (%v)", settingsRect, ok1, statusRect, ok2)
	}

	// Switch to JSON view -> renders ObjectViewer rows.
	if err := h.tester.Click("JSON"); err != nil {
		t.Fatalf("click JSON segment: %v", err)
	}
	h.pump()
	if _, ok := h.tester.Find("JSON result viewer"); !ok {
		t.Fatal("expected JSON result viewer mounted")
	}
	if !h.tester.HasText(`name: "alpha"`) || !h.tester.HasText(`name: "beta"`) {
		t.Fatalf("expected ObjectViewer inline rows for alpha and beta, texts=%v", h.tester.Texts())
	}
	// Expand row 1 to reveal nested field keys.
	if err := h.tester.Click("Expand 1"); err != nil {
		t.Fatalf("click Expand 1: %v", err)
	}
	h.pump()
	if !h.tester.HasText(`id: 1`) {
		t.Fatalf("expected expanded field id: 1, texts=%v", h.tester.Texts())
	}

	// Switch back to GRID view and open Cell Inspector programmatically.
	if err := h.tester.Click("GRID"); err != nil {
		t.Fatalf("click GRID segment: %v", err)
	}
	h.pump()
	h.app.Results.OpenInspector(tab.ID, 0, 1, 0, res.Fields[1], res.Data[0][1])
	h.pump()
	if !h.app.Results.Inspector.Open {
		t.Fatal("expected floating cell inspector open")
	}
	if err := h.tester.Click("Close Inspector"); err != nil {
		t.Fatalf("click Close Inspector: %v", err)
	}
	h.pump()
	if h.app.Results.Inspector.Open {
		t.Fatal("expected Close Inspector button to close panel")
	}

	// Test SQL error handling & log-backed Query Logs popover.
	tab.Editor.Buffer.Set("SELECT * FROM missing_table_xyz;")
	h.pump()
	if err := h.tester.Click("Run"); err != nil {
		t.Fatalf("click Run: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryError != ""
	})
	if !h.tester.HasText(tab.QueryError) {
		t.Fatalf("expected query error text %q, texts=%v", tab.QueryError, h.tester.Texts())
	}
	if h.tester.HasText("Query Error") || h.tester.HasText("Copy Error") {
		t.Fatalf("expected no Query Error banner chrome, texts=%v", h.tester.Texts())
	}

	if err := h.tester.Click("Query Logs"); err != nil {
		t.Fatalf("click Query Logs: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return h.app.QueryLogs.State.Open && !h.app.QueryLogs.State.Loading && len(h.app.QueryLogs.State.Logs) >= 2
	})
	if !h.tester.HasText("Query Logs") || !h.tester.HasText("missing_table_xyz") {
		t.Fatalf("expected Query Logs popover with missing_table_xyz, texts=%v", h.tester.Texts())
	}
	// Newest log should be the error query.
	if h.app.QueryLogs.State.Logs[0].Level != "error" || !strings.Contains(h.app.QueryLogs.State.Logs[0].SQL, "missing_table_xyz") {
		t.Fatalf("expected newest log to be error query, got %+v", h.app.QueryLogs.State.Logs[0])
	}
	// Expand newest log row to inspect its fields via ObjectViewer.
	if err := h.tester.Click("Expand root"); err != nil {
		t.Fatalf("expand first query log entry: %v", err)
	}
	h.pump()
	if !h.tester.HasText(`msg: "querylog"`) {
		t.Fatalf("expected expanded query log details in ObjectViewer, texts=%v", h.tester.Texts())
	}

	// Filter by keyword.
	h.app.QueryLogs.State.Keyword = "missing_table_xyz"
	h.app.QueryLogs.Refresh()
	h.waitUntil(t, 3*time.Second, func() bool {
		return !h.app.QueryLogs.State.Loading && len(h.app.QueryLogs.State.Logs) == 1
	})

	// Filter by level = error.
	h.app.QueryLogs.State.Keyword = ""
	h.app.QueryLogs.State.Level = "error"
	h.app.QueryLogs.Refresh()
	h.waitUntil(t, 3*time.Second, func() bool {
		return !h.app.QueryLogs.State.Loading && len(h.app.QueryLogs.State.Logs) == 1
	})
	if h.app.QueryLogs.State.Logs[0].Level != "error" {
		t.Fatalf("expected error-only log, got %+v", h.app.QueryLogs.State.Logs[0])
	}

	if err := h.tester.Click("Close Query Logs"); err != nil {
		t.Fatalf("click Close Query Logs: %v", err)
	}
	h.pump()
	if h.app.QueryLogs.State.Open {
		t.Fatal("expected Query Logs popover closed")
	}
}

func TestThemeSettingsAndCustomThemes(t *testing.T) {
	dir := t.TempDir()
	oceanDir := filepath.Join(dir, "themes", "ocean-dark")
	if err := os.MkdirAll(oceanDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oceanDir, "info.json"), []byte(`{
  "name": "Ocean Dark",
  "description": "Deep ocean dark palette with default light fallback"
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oceanDir, "theme-dark.json"), []byte(`{
  "colors": {
    "editor": "#0f172a",
    "chrome": "#0b1120",
    "text": "#e2e8f0",
    "accent": "#38bdf8",
    "fill": "#0284c7",
    "fillText": "#ffffff"
  },
  "syntax": {
    "keyword": "#f472b6",
    "string": "#34d399"
  }
}`), 0o644); err != nil {
		t.Fatal(err)
	}

	a := &App{}
	if err := a.InitAt(dir); err != nil {
		t.Fatalf("InitAt: %v", err)
	}
	t.Cleanup(func() {
		if a.DB != nil {
			_ = a.DB.Close()
		}
	})
	if err := a.SavedQueries.Store.Save(savedquery.Panel{Title: "Main", Content: "SELECT 1;"}); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var queue []func()
	a.DispatchOverride = func(fn func()) {
		mu.Lock()
		queue = append(queue, fn)
		mu.Unlock()
	}

	var gotSources []mygo.ThemeSource
	a.ThemeSourceOverride = func(src mygo.ThemeSource) {
		gotSources = append(gotSources, src)
	}

	openCalls := 0
	a.Settings.OpenOverride = func() {
		openCalls++
	}

	opts := ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
		Dark:        true,
	}
	mainTester := ui.NewTesterWith(a.View, 1200, 760, opts)
	settingsTester := ui.NewTesterWith(a.Settings.View, settings.WindowWidth, settings.WindowHeight, opts)

	a.Catalog.Refresh()
	a.SavedQueries.Refresh()
	a.Catalog.LoadSQLCatalog()

	pumpAll := func() {
		for {
			mu.Lock()
			items := queue
			queue = nil
			mu.Unlock()
			if len(items) == 0 {
				break
			}
			for _, fn := range items {
				fn()
			}
			mainTester.Frame()
		}
		mainTester.Frame()
		settingsTester.Frame()
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		pumpAll()
		if !a.Catalog.Loading && !a.SavedQueries.Loading && a.Catalog.Loaded && len(a.Query.Tabs) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(a.Query.Tabs) == 0 {
		t.Fatal("expected initial tab loaded")
	}

	// Settings window uses fixed size without resize/minimize/maximize/fullscreen/StateKey.
	winOpts := a.Settings.WindowOptions()
	if winOpts.Width != settings.WindowWidth || winOpts.Height != settings.WindowHeight ||
		!winOpts.DisableResize || !winOpts.DisableMinimize || !winOpts.DisableMaximize || !winOpts.DisableFullScreen ||
		winOpts.MinWidth != 0 || winOpts.MinHeight != 0 || winOpts.StateKey != "" {
		t.Fatalf("unexpected settings window options: %+v", winOpts)
	}

	// Left sidebar is hidden in Settings window, leaving only Appearance/Theme settings.
	if _, ok := settingsTester.Find("themes/"); ok || settingsTester.HasText("config.yaml") {
		t.Fatalf("expected Settings left sidebar hidden, texts=%v", settingsTester.Texts())
	}

	// Sidebar Settings button, Cmd+, shortcut, and Application menu item all open Settings.
	if err := mainTester.Click("Settings"); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	pumpAll()
	mainTester.Key(ui.Cmd, ui.KeyComma)
	pumpAll()
	menuItem := a.Settings.SettingsMenuItem()
	if menuItem.ID != "settings" || menuItem.Label != "Settings…" || menuItem.Accelerator != "CmdOrCtrl+," || menuItem.Click == nil {
		t.Fatalf("unexpected SettingsMenuItem: %+v", menuItem)
	}
	menuItem.Click(menuItem, nil)
	if openCalls != 3 {
		t.Fatalf("expected OpenSettings called 3 times, got %d", openCalls)
	}

	// Merged One Dark Pro supports both Dark (#282c34) and Light (#fafafa).
	if err := settingsTester.Click("One Dark Pro"); err != nil {
		t.Fatalf("click One Dark Pro: %v", err)
	}
	pumpAll()
	if a.Config.Appearance.Theme != "one-dark-pro" {
		t.Fatalf("expected theme one-dark-pro, got %q", a.Config.Appearance.Theme)
	}
	if a.Query.Tabs[0].Editor == nil || a.Query.Tabs[0].Editor.Theme == nil || a.Query.Tabs[0].Editor.Theme.Background != ui.Hex("#282c34") {
		t.Fatalf("expected One Dark Pro dark editor background #282c34, got %+v", a.Query.Tabs[0].Editor)
	}
	if err := settingsTester.Click("Light"); err != nil {
		t.Fatalf("click Light appearance on One Dark Pro: %v", err)
	}
	pumpAll()
	if a.Config.Appearance.Appearance != "light" || gotSources[len(gotSources)-1] != mygo.ThemeLight {
		t.Fatalf("expected One Dark Pro light appearance and ThemeLight, ap=%q sources=%+v", a.Config.Appearance.Appearance, gotSources)
	}
	if a.Query.Tabs[0].Editor.Theme.Background != ui.Hex("#fafafa") {
		t.Fatalf("expected One Dark Pro light editor background #fafafa, got %+v", a.Query.Tabs[0].Editor.Theme.Background)
	}

	reloadedCfg, err := config.Load(a.ConfigFile)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if reloadedCfg.Appearance.Theme != "one-dark-pro" || reloadedCfg.Appearance.Appearance != "light" {
		t.Fatalf("expected persisted theme one-dark-pro / light, got %+v", reloadedCfg.Appearance)
	}

	// Built-in fixed-dark Mayoi theme (The Matrix) locks ThemeDark even while Appearance is light.
	if err := settingsTester.Click("The Matrix"); err != nil {
		t.Fatalf("click The Matrix: %v", err)
	}
	pumpAll()
	if gotSources[len(gotSources)-1] != mygo.ThemeDark || a.Query.Tabs[0].Editor.Theme.Background != ui.Hex("#050d08") {
		t.Fatalf("expected The Matrix locked dark (#050d08), got bg=%+v sources=%+v", a.Query.Tabs[0].Editor.Theme.Background, gotSources)
	}

	// Custom theme loaded from <homeDir>/themes/ocean-dark/info.json + theme-dark.json
	// uses default light fallback (#fcfcfd) when Light is selected, and #0f172a in Dark.
	if err := settingsTester.Click("Ocean Dark"); err != nil {
		t.Fatalf("click Ocean Dark custom theme: %v", err)
	}
	pumpAll()
	if a.Config.Appearance.Theme != "custom:ocean-dark" {
		t.Fatalf("expected theme custom:ocean-dark, got %q", a.Config.Appearance.Theme)
	}
	if a.Query.Tabs[0].Editor.Theme.Background != ui.Hex("#fcfcfd") {
		t.Fatalf("expected Ocean Dark default light fallback #fcfcfd, got %+v", a.Query.Tabs[0].Editor.Theme.Background)
	}
	if err := settingsTester.Click("Dark"); err != nil {
		t.Fatalf("click Dark appearance: %v", err)
	}
	pumpAll()
	if a.Query.Tabs[0].Editor.Theme.Background != ui.Hex("#0f172a") {
		t.Fatalf("expected Ocean Dark custom dark background #0f172a, got %+v", a.Query.Tabs[0].Editor.Theme.Background)
	}

	// Add a new light-only custom theme folder on disk and click Reload Themes.
	mintDir := filepath.Join(dir, "themes", "mint-light")
	if err := os.MkdirAll(mintDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mintDir, "info.json"), []byte(`{
  "name": "Mint Light",
  "description": "Fresh light theme with default dark fallback"
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mintDir, "theme-light.json"), []byte(`{
  "colors": {
    "editor": "#ecfdf5",
    "accent": "#059669"
  }
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := settingsTester.Click("Reload Themes"); err != nil {
		t.Fatalf("click Reload Themes: %v", err)
	}
	pumpAll()
	if err := settingsTester.Click("Mint Light"); err != nil {
		t.Fatalf("click Mint Light after reload: %v", err)
	}
	pumpAll()
	// Currently Appearance is Dark -> Mint Light omits theme-dark.json so falls back to #18181d.
	if a.Config.Appearance.Theme != "custom:mint-light" || a.Query.Tabs[0].Editor.Theme.Background != ui.Hex("#18181d") {
		t.Fatalf("expected custom:mint-light default dark fallback #18181d, got theme=%q bg=%+v", a.Config.Appearance.Theme, a.Query.Tabs[0].Editor.Theme.Background)
	}
	if err := settingsTester.Click("Light"); err != nil {
		t.Fatalf("click Light for Mint Light: %v", err)
	}
	pumpAll()
	if a.Query.Tabs[0].Editor.Theme.Background != ui.Hex("#ecfdf5") {
		t.Fatalf("expected Mint Light editor background #ecfdf5, got %+v", a.Query.Tabs[0].Editor.Theme.Background)
	}
}

func TestSidebarDatabasesAndQuerySwitcher(t *testing.T) {
	h := newTestHarness(t,
		savedquery.Panel{Title: "Alpha", Content: "SELECT 1;"},
		savedquery.Panel{Title: "Beta", Content: "SELECT 2;"},
	)

	// Sidebar defaults to Databases view.
	if h.app.sidebarTab != sidebarDatabases {
		t.Fatalf("expected default sidebarTab=sidebarDatabases, got %v", h.app.sidebarTab)
	}
	if !h.tester.HasText("DATABASES") || !h.tester.HasText("duckcat") {
		t.Fatalf("expected DATABASES header and duckcat node, texts=%v", h.tester.Texts())
	}
	if h.tester.HasText("Beta") {
		t.Fatalf("did not expect saved query Beta in Databases view, texts=%v", h.tester.Texts())
	}

	// Switch to Query view via top sidebar switcher button.
	if err := h.tester.Click("Query"); err != nil {
		t.Fatalf("click Query switch: %v", err)
	}
	h.pump()
	if h.app.sidebarTab != sidebarQueries || !h.tester.HasText("QUERY") || !h.tester.HasText("Beta") {
		t.Fatalf("expected QUERY view with Beta visible, sidebarTab=%v texts=%v", h.app.sidebarTab, h.tester.Texts())
	}

	// Clicking a saved query opens its preview tab.
	if err := h.tester.Click("Beta"); err != nil {
		t.Fatalf("click Beta query: %v", err)
	}
	h.pump()
	if active := h.app.Query.ActiveTab(); active == nil || active.Title != "Beta" {
		t.Fatalf("expected active tab Beta, got %+v", active)
	}

	// Add Query button in header opens panelDialog; Cancel closes it.
	if err := h.tester.Click("Add Query"); err != nil {
		t.Fatalf("click Add Query: %v", err)
	}
	h.pump()
	if !h.app.SavedQueries.Dialog.Open {
		t.Fatal("expected panelDialog open from Query header Add Query")
	}
	if err := h.tester.Click("Cancel"); err != nil {
		t.Fatalf("click Cancel: %v", err)
	}
	h.pump()
	if h.app.SavedQueries.Dialog.Open {
		t.Fatal("expected panelDialog closed")
	}

	// Switch back to Databases view.
	if err := h.tester.Click("Databases"); err != nil {
		t.Fatalf("click Databases switch: %v", err)
	}
	h.pump()
	if h.app.sidebarTab != sidebarDatabases || !h.tester.HasText("DATABASES") {
		t.Fatalf("expected Databases view restored, sidebarTab=%v", h.app.sidebarTab)
	}
}

func TestTitleBarAndQuickOpenQueryPicker(t *testing.T) {
	h := newTestHarness(t,
		savedquery.Panel{Title: "Alpha", Database: "duckcat", Schema: "main", Content: "SELECT 1;"},
		savedquery.Panel{Title: "Beta", Database: "duckcat", Schema: "analytics", Content: "SELECT 2;"},
		savedquery.Panel{Title: "GammaStats", Database: "duckcat", Schema: "main", Content: "SELECT 3;"},
	)

	// Open a scratchpad tab too so Quick Open covers both saved and unsaved tabs.
	scratch := h.app.Query.NewScratchpadTab("duckcat", "main", "SELECT 4;", false)
	h.pump()
	if active := h.app.Query.ActiveTab(); active == nil || active.ID != scratch.ID {
		t.Fatalf("expected scratchpad active, got %+v", active)
	}

	// Click centered titlebar Search Queries pill to open Quick Open dropdown.
	if err := h.tester.Click("Search Queries"); err != nil {
		t.Fatalf("click Search Queries pill: %v", err)
	}
	h.pump()
	if !h.app.QuickOpen.State.Open {
		t.Fatal("expected quickOpen overlay open after clicking Search Queries")
	}
	if !h.tester.HasText("Alpha") || !h.tester.HasText("Beta") || !h.tester.HasText("GammaStats") || !h.tester.HasText(scratch.Title) {
		t.Fatalf("expected saved queries and scratchpad in Quick Open, texts=%v", h.tester.Texts())
	}

	// Type fuzzy query and submit with Enter -> opens non-preview tab and closes Quick Open.
	h.tester.Type("gms")
	h.pump()
	if len(h.app.QuickOpen.State.Results) != 1 || h.app.QuickOpen.State.Results[0].Item.Title != "GammaStats" {
		t.Fatalf("expected GammaStats fuzzy match for 'gms', got %+v", h.app.QuickOpen.State.Results)
	}
	h.tester.Key(0, ui.KeyEnter)
	h.pump()
	if h.app.QuickOpen.State.Open {
		t.Fatal("expected quickOpen to close on Enter")
	}
	if active := h.app.Query.ActiveTab(); active == nil || active.Title != "GammaStats" || active.Temporarily {
		t.Fatalf("expected GammaStats opened as non-preview tab, got %+v", active)
	}

	// Press Cmd+P -> open Quick Open, navigate with KeyDown/KeyUp, Escape closes without switching tab.
	h.tester.Key(ui.Cmd, ui.KeyP)
	h.pump()
	if !h.app.QuickOpen.State.Open {
		t.Fatal("expected Cmd+P to open quickOpen")
	}
	if len(h.app.QuickOpen.State.Results) < 2 {
		t.Fatalf("expected >= 2 results, got %d", len(h.app.QuickOpen.State.Results))
	}
	h.tester.Key(0, ui.KeyDown)
	h.pump()
	if h.app.QuickOpen.State.Sel != 1 {
		t.Fatalf("expected KeyDown to move sel to 1, got %d", h.app.QuickOpen.State.Sel)
	}
	h.tester.Key(0, ui.KeyUp)
	h.pump()
	if h.app.QuickOpen.State.Sel != 0 {
		t.Fatalf("expected KeyUp to move sel back to 0, got %d", h.app.QuickOpen.State.Sel)
	}
	h.tester.Key(0, ui.KeyEscape)
	h.pump()
	if h.app.QuickOpen.State.Open {
		t.Fatal("expected Escape to close quickOpen")
	}
	if active := h.app.Query.ActiveTab(); active == nil || active.Title != "GammaStats" {
		t.Fatalf("expected Escape not to switch active tab, got %+v", active)
	}

	// Re-open with Cmd+K, filter to non-matching query, press Enter -> stays open without panic.
	h.tester.Key(ui.Cmd, ui.KeyK)
	h.pump()
	h.tester.Type("zzznomatch")
	h.pump()
	if len(h.app.QuickOpen.State.Results) != 0 || !h.tester.HasText("No matching queries") {
		t.Fatalf("expected No matching queries state, results=%d texts=%v", len(h.app.QuickOpen.State.Results), h.tester.Texts())
	}
	h.tester.Key(0, ui.KeyEnter)
	h.pump()
	if !h.app.QuickOpen.State.Open {
		t.Fatal("expected quickOpen to remain open when Enter submitted with no matches")
	}

	// Render Light and Dark frames cleanly while Quick Open is open, then click a result row.
	h.app.QuickOpen.State.Query = ""
	h.pump()
	h.tester.SetDark(false)
	h.pump()
	h.tester.SetDark(true)
	h.pump()

	if err := h.tester.Click("Beta"); err != nil {
		t.Fatalf("click Beta inside Quick Open: %v", err)
	}
	h.pump()
	if h.app.QuickOpen.State.Open {
		t.Fatal("expected quickOpen to close after clicking Beta")
	}
	if active := h.app.Query.ActiveTab(); active == nil || active.Title != "Beta" {
		t.Fatalf("expected Beta tab active after clicking row, got %+v", active)
	}
}

func TestOpaqueActiveThemeShowsTextAndIcons(t *testing.T) {
	h := newTestHarness(t,
		savedquery.Panel{Title: "Hello", Database: "duckcat", Content: "SELECT 1;"},
		savedquery.Panel{Title: "World", Database: "duckcat", Content: "SELECT 2;"},
	)
	h.tester.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.app.SetTheme("one-dark-pro")

	countDistinctPixels := func(r ui.Rect) int {
		img := h.tester.Image()
		b := img.Bounds()
		sx := float32(b.Dx()) / 1200
		sy := float32(b.Dy()) / 760
		x0 := max(b.Min.X, int((r.X+2)*sx))
		y0 := max(b.Min.Y, int((r.Y+2)*sy))
		x1 := min(b.Max.X, int((r.X+r.W-2)*sx))
		y1 := min(b.Max.Y, int((r.Y+r.H-2)*sy))
		seen := make(map[uint32]bool)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				// Bucket slightly so antialiasing/alpha variations don't hide uniform fills.
				key := (uint32(px.R/8) << 16) | (uint32(px.G/8) << 8) | uint32(px.B/8)
				seen[key] = true
			}
		}
		return len(seen)
	}

	for _, dark := range []bool{false, true} {
		h.tester.SetDark(dark)
		h.pump()

		// Active sidebar switcher button ("Databases") must paint its icon over p.Active.
		dbBtnRect, ok := h.tester.Find("Databases")
		if !ok {
			t.Fatalf("dark=%v: Databases switch button not found", dark)
		}
		if distinct := countDistinctPixels(dbBtnRect); distinct < 2 {
			t.Fatalf("dark=%v: expected active Databases icon visible over background, distinct buckets=%d rect=%+v", dark, distinct, dbBtnRect)
		}

		// Selected Quick Open row (row 0, with opaque p.Active) must paint icon and title over p.Active.
		h.app.QuickOpen.Open(true)
		h.pump()
		if len(h.app.QuickOpen.State.Results) == 0 {
			t.Fatalf("dark=%v: expected quick open results", dark)
		}
		selTitle := h.app.QuickOpen.State.Results[0].Item.Title
		rowRect, ok := h.tester.Find(selTitle)
		if !ok {
			t.Fatalf("dark=%v: selected Quick Open row %q not found", dark, selTitle)
		}
		if distinct := countDistinctPixels(rowRect); distinct < 3 {
			t.Fatalf("dark=%v: expected selected Quick Open row %q icon & text visible over p.Active, distinct buckets=%d rect=%+v", dark, selTitle, distinct, rowRect)
		}
		h.app.QuickOpen.Close()
		h.pump()
	}
}

func TestSQLEditorKeywordAndObjectCompletions(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{
		Title:    "CompTest",
		Database: "duckcat",
		Schema:   "main",
		Content:  "",
	})
	h.waitUntil(t, 2*time.Second, func() bool {
		return h.app.Catalog.Loaded && slices.Contains(h.app.Catalog.SchemasByDB["duckcat"], "main")
	})

	tab := h.app.Query.ActiveTab()
	if tab == nil || tab.Title != "CompTest" {
		t.Fatalf("expected CompTest tab active, got %+v", tab)
	}
	if err := h.tester.Click("SQL editor CompTest"); err != nil {
		t.Fatalf("click SQL editor CompTest: %v", err)
	}
	h.pump()

	// Typing "sel" shows select and Tab accepts it.
	h.tester.Type("sel")
	h.pump()
	if !h.tester.HasText("select") {
		t.Fatalf("expected SELECT in completion popup after 'sel', texts=%v", h.tester.Texts())
	}
	h.tester.Key(0, ui.KeyTab)
	h.pump()
	if got := tab.Editor.Buffer.String(); got != "select" {
		t.Fatalf("expected buffer 'select' after Tab, got %q", got)
	}

	// Typing " * from t wh" shows where in popup; continuing "er" and pressing Tab accepts where.
	h.tester.Type(" * from t ")
	h.tester.Type("wh")
	h.pump()
	if !h.tester.HasText("where") {
		t.Fatalf("expected WHERE in completion popup after 'wh', texts=%v", h.tester.Texts())
	}
	h.tester.Type("er")
	h.pump()
	h.tester.Key(0, ui.KeyTab)
	h.pump()
	if got := tab.Editor.Buffer.String(); !strings.HasSuffix(got, "where") {
		t.Fatalf("expected buffer to end with where, got %q", got)
	}

	// Typing " a = 1 lim" shows limit and Enter accepts it.
	h.tester.Type(" a = 1 ")
	h.tester.Type("lim")
	h.pump()
	if !h.tester.HasText("limit") {
		t.Fatalf("expected LIMIT in completion popup after 'lim', texts=%v", h.tester.Texts())
	}
	h.tester.Key(0, ui.KeyEnter)
	h.pump()
	if got := tab.Editor.Buffer.String(); !strings.HasSuffix(got, "limit") {
		t.Fatalf("expected buffer to end with limit after Enter, got %q", got)
	}

	clearEditor := func() {
		h.tester.Key(0, ui.KeyEscape)
		h.pump()
		h.tester.Key(ui.Cmd, ui.KeyA)
		h.tester.Key(0, ui.KeyBackspace)
		h.pump()
	}

	// DuckDB functions remain searchable.
	clearEditor()
	h.tester.Type("read_js")
	h.pump()
	if !h.tester.HasText("read_json") {
		t.Fatalf("expected read_json completion after 'read_js', texts=%v", h.tester.Texts())
	}

	// Dot completion after database name offers its schemas.
	clearEditor()
	h.tester.Type("duckcat.")
	h.pump()
	if !h.tester.HasText("main") || !h.tester.HasText("schema") {
		t.Fatalf("expected main schema completion after 'duckcat.', texts=%v", h.tester.Texts())
	}

	// No auto-completion popup inside string literals.
	clearEditor()
	h.tester.Type("SELECT 'sel")
	h.pump()
	if slices.Contains(h.tester.Texts(), "keyword") {
		t.Fatalf("did not expect completion popup inside string literal, texts=%v", h.tester.Texts())
	}

	// No auto-completion popup inside SQL line comments.
	clearEditor()
	h.tester.Type("-- sel")
	h.pump()
	if slices.Contains(h.tester.Texts(), "keyword") {
		t.Fatalf("did not expect completion popup inside SQL comment, texts=%v", h.tester.Texts())
	}
}

func TestSidebarAttachsCRUDAndManualAttach(t *testing.T) {
	h := newTestHarness(t)

	// Switch to Attachs tab in sidebar.
	if err := h.tester.Click("Attachs"); err != nil {
		t.Fatalf("click Attachs switch: %v", err)
	}
	h.pump()
	if h.app.sidebarTab != sidebarAttachs || !h.tester.HasText("ATTACHS") {
		t.Fatalf("expected ATTACHS sidebar tab, got %v texts=%v", h.app.sidebarTab, h.tester.Texts())
	}

	// Open Add Attach dialog and add a manual :memory: DuckDB attach.
	if err := h.tester.Click("Add Attach"); err != nil {
		t.Fatalf("click Add Attach: %v", err)
	}
	h.pump()
	if !h.app.Attach.Dialog.Open {
		t.Fatal("expected attach dialog open")
	}
	h.app.Attach.Dialog.Title = "MemScratch"
	h.app.Attach.Dialog.Path = ":memory:"
	h.app.Attach.Dialog.Alias = "memscratch"
	h.app.Attach.Dialog.Manual = true
	h.pump()

	if err := h.tester.Click("Save"); err != nil {
		t.Fatalf("click Save attach: %v", err)
	}
	h.pump()
	if h.app.Attach.Dialog.Open {
		t.Fatalf("expected attach dialog closed after Save, err=%v", h.app.Attach.Dialog.Err)
	}
	if len(h.app.Config.Attachs) != 1 || h.app.Config.Attachs[0].Title != "MemScratch" || !h.app.Config.Attachs[0].Manual {
		t.Fatalf("expected saved manual attach MemScratch, got %+v", h.app.Config.Attachs)
	}
	if slices.ContainsFunc(h.app.Catalog.Databases, func(n catalog.Node) bool { return n.Label == "memscratch" }) {
		t.Fatal("did not expect manual attach to be auto-attached")
	}

	cfg, err := config.Load(h.app.ConfigFile)
	if err != nil || len(cfg.Attachs) != 1 || cfg.Attachs[0].Alias != "memscratch" {
		t.Fatalf("expected persisted attach in config.yaml, err=%v cfg=%+v", err, cfg)
	}

	// Manual Attach -> appears in databases list.
	if err := h.tester.Click("Attach MemScratch"); err != nil {
		t.Fatalf("click Attach MemScratch: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return h.app.Attach.BusyID == 0 && !h.app.Catalog.Loading &&
			slices.ContainsFunc(h.app.Catalog.Databases, func(n catalog.Node) bool { return n.Label == "memscratch" })
	})

	// Edit attach title -> persists to config.yaml.
	if err := h.tester.Click("Edit MemScratch"); err != nil {
		t.Fatalf("click Edit MemScratch: %v", err)
	}
	h.pump()
	if !h.app.Attach.Dialog.Open || !h.app.Attach.Dialog.Editing {
		t.Fatal("expected Edit Attach dialog open")
	}
	h.app.Attach.Dialog.Title = "MemScratchEdited"
	h.pump()
	if err := h.tester.Click("Save"); err != nil {
		t.Fatalf("click Save edited attach: %v", err)
	}
	h.pump()

	cfg, err = config.Load(h.app.ConfigFile)
	if err != nil || len(cfg.Attachs) != 1 || cfg.Attachs[0].Title != "MemScratchEdited" {
		t.Fatalf("expected updated attach title in config.yaml, err=%v cfg=%+v", err, cfg)
	}

	// Detach -> removed from live databases list.
	if err := h.tester.Click("Detach MemScratchEdited"); err != nil {
		t.Fatalf("click Detach MemScratchEdited: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return h.app.Attach.BusyID == 0 && !h.app.Catalog.Loading &&
			!slices.ContainsFunc(h.app.Catalog.Databases, func(n catalog.Node) bool { return n.Label == "memscratch" })
	})

	// Delete -> confirmation modal -> removed from config & disk.
	if err := h.tester.Click("Delete MemScratchEdited"); err != nil {
		t.Fatalf("click Delete MemScratchEdited: %v", err)
	}
	h.pump()
	if !h.app.Attach.Dialog.Open || !h.app.Attach.Dialog.Removing {
		t.Fatal("expected Delete Attach confirmation modal")
	}
	if err := h.tester.Click("Delete"); err != nil {
		t.Fatalf("click confirm Delete: %v", err)
	}
	h.pump()
	if len(h.app.Config.Attachs) != 0 {
		t.Fatalf("expected attachs empty after delete, got %+v", h.app.Config.Attachs)
	}
	cfg, err = config.Load(h.app.ConfigFile)
	if err != nil || len(cfg.Attachs) != 0 {
		t.Fatalf("expected empty attachs in config.yaml, err=%v cfg=%+v", err, cfg)
	}
}

func TestSidebarExtensionsStartupAndManagement(t *testing.T) {
	h := newTestHarness(t)

	// Switch to Extensions tab -> fetches available extensions.
	if err := h.tester.Click("Extensions"); err != nil {
		t.Fatalf("click Extensions switch: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return !h.app.Extensions.Loading && len(h.app.Extensions.Items) > 0
	})
	if h.app.sidebarTab != sidebarExtensions || !h.tester.HasText("EXTENSIONS") {
		t.Fatalf("expected EXTENSIONS view, tab=%v", h.app.sidebarTab)
	}

	// Open Add Startup Extension modal -> reject invalid extension name.
	if err := h.tester.Click("Add Startup Extension"); err != nil {
		t.Fatalf("click Add Startup Extension: %v", err)
	}
	h.pump()
	h.app.Extensions.Dialog.Name = "bad name!"
	h.app.Extensions.Dialog.LoadNow = false
	h.pump()
	if err := h.tester.Click("Add"); err != nil {
		t.Fatalf("click Add invalid extension: %v", err)
	}
	h.pump()
	if !h.app.Extensions.Dialog.Open || h.app.Extensions.Dialog.Err == nil {
		t.Fatalf("expected validation error keeping modal open, dialog=%+v", h.app.Extensions.Dialog)
	}

	// Add valid startup extension ("json") -> persisted to config.yaml.
	h.app.Extensions.Dialog.Name = "json"
	h.app.Extensions.Dialog.Err = nil
	h.pump()
	if err := h.tester.Click("Add"); err != nil {
		t.Fatalf("click Add valid extension: %v", err)
	}
	h.pump()
	if h.app.Extensions.Dialog.Open || !slices.Contains(h.app.Config.Extensions, "json") {
		t.Fatalf("expected json added to startup extensions, dialog=%+v exts=%v", h.app.Extensions.Dialog, h.app.Config.Extensions)
	}

	cfg, err := config.Load(h.app.ConfigFile)
	if err != nil || !slices.Contains(cfg.Extensions, "json") {
		t.Fatalf("expected json in config.yaml extensions, err=%v cfg=%+v", err, cfg)
	}

	// Pick another known extension to pin/unpin from the available list.
	var targetExt string
	for _, ext := range h.app.Extensions.Items {
		if ext.Name != "json" {
			targetExt = ext.Name
			break
		}
	}
	if targetExt == "" {
		t.Fatal("expected at least one non-json extension in duckdb_extensions()")
	}
	h.app.Extensions.Filter = targetExt
	h.pump()
	if err := h.tester.Click("Toggle startup " + targetExt); err != nil {
		t.Fatalf("pin %s: %v", targetExt, err)
	}
	h.pump()
	if !slices.Contains(h.app.Config.Extensions, strings.ToLower(targetExt)) {
		t.Fatalf("expected %s pinned in startup extensions, got %v", targetExt, h.app.Config.Extensions)
	}
	if err := h.tester.Click("Toggle startup " + targetExt); err != nil {
		t.Fatalf("unpin %s: %v", targetExt, err)
	}
	h.pump()
	if slices.Contains(h.app.Config.Extensions, strings.ToLower(targetExt)) {
		t.Fatalf("expected %s unpinned from startup extensions, got %v", targetExt, h.app.Config.Extensions)
	}
	h.app.Extensions.Filter = ""
	h.pump()

	// Remove startup json via startup row delete button.
	if err := h.tester.Click("Remove startup json"); err != nil {
		t.Fatalf("click Remove startup json: %v", err)
	}
	h.pump()
	if slices.Contains(h.app.Config.Extensions, "json") {
		t.Fatalf("expected json removed from startup extensions, got %v", h.app.Config.Extensions)
	}
	cfg, err = config.Load(h.app.ConfigFile)
	if err != nil || slices.Contains(cfg.Extensions, "json") {
		t.Fatalf("expected json removed from config.yaml, err=%v cfg=%+v", err, cfg)
	}

	// Non-fatal startup load on missing/invalid extension does not panic.
	h.app.Config.Extensions = []string{"nonexistent_ext_xyz"}
	h.app.Extensions.Init()
}

func TestCellInspectorFloatingPanelByColumnType(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{
		Title:    "TypesQuery",
		Database: "duckcat",
		Schema:   "main",
	})
	tab := h.app.Query.ActiveTab()
	if tab == nil {
		t.Fatal("expected active tab")
	}

	tab.Editor.Buffer.Set(`SELECT
		1234567::BIGINT AS num_col,
		true AS bool_col,
		'hello duck'::VARCHAR AS text_col,
		'{"service":"crm","count":42}'::JSON AS json_col,
		MAP {'service.name': 'crm-backend', 'ip': NULL} AS map_col,
		{'env': 'prod', 'replicas': 3} AS struct_col,
		[10, 20]::INTEGER[] AS list_col,
		DATE '2026-12-03' AS date_col,
		'\xDE\xAD\xBE\xEF'::BLOB AS blob_col,
		NULL::VARCHAR AS null_col;`)
	h.pump()
	if err := h.tester.Click("Run"); err != nil {
		t.Fatalf("click Run: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil
	})
	h.pump()

	res := tab.QueryResult
	if len(res.Data) != 1 || len(res.Fields) != 10 {
		t.Fatalf("unexpected query result shape: %d rows x %d cols", len(res.Data), len(res.Fields))
	}

	openCol := func(colIdx int) {
		t.Helper()
		h.app.Results.OpenInspector(tab.ID, 0, colIdx, 0, res.Fields[colIdx], res.Data[0][colIdx])
		h.pump()
		if !h.app.Results.Inspector.Open {
			t.Fatalf("expected inspector open for col %s", res.Fields[colIdx].Name)
		}
		if !h.tester.HasText("selection") || !h.tester.HasText(res.Fields[colIdx].Name) {
			t.Fatalf("expected breadcrumb selection > %s", res.Fields[colIdx].Name)
		}
	}

	// 0: Number column with grouped display + copy button + matching grid header height.
	openCol(0)
	if hdrRect, ok := h.tester.Find("Cell inspector header"); !ok || hdrRect.H != result.GridHeaderHeight {
		t.Fatalf("expected Cell inspector header height %.1f, ok=%v rect=%+v", result.GridHeaderHeight, ok, hdrRect)
	}
	if h.app.Results.Inspector.Kind != result.InspectNumber || !h.tester.HasText("1,234,567") {
		t.Fatalf("expected grouped numeric view for BIGINT, got kind=%v", h.app.Results.Inspector.Kind)
	}
	if err := h.tester.Click("Copy Value"); err != nil {
		t.Fatalf("click Copy Value: %v", err)
	}
	h.pump()
	if got := h.tester.Clipboard(); got != "1234567" {
		t.Fatalf("expected clipboard '1234567', got %q", got)
	}

	// 1: Bool column.
	openCol(1)
	if h.app.Results.Inspector.Kind != result.InspectBool || !h.tester.HasText("true") {
		t.Fatalf("expected bool view, got kind=%v", h.app.Results.Inspector.Kind)
	}

	// 2: VARCHAR column.
	openCol(2)
	if h.app.Results.Inspector.Kind != result.InspectText || !h.tester.HasText("hello duck") {
		t.Fatalf("expected text view, got kind=%v", h.app.Results.Inspector.Kind)
	}

	// 3: JSON column renders in ObjectViewer by default and can toggle to Raw JSON editor.
	openCol(3)
	if h.app.Results.Inspector.Kind != result.InspectJSON || !h.app.Results.Inspector.HasViewer {
		t.Fatalf("expected ObjectViewer for JSON column, got kind=%v hasViewer=%v", h.app.Results.Inspector.Kind, h.app.Results.Inspector.HasViewer)
	}
	if _, ok := h.tester.Find("JSON cell inspector"); !ok {
		t.Fatal("expected JSON cell inspector ObjectViewer mounted")
	}
	if !h.tester.HasText(`service: "crm"`) || !h.tester.HasText(`count: 42`) {
		t.Fatalf("expected JSON fields rendered in ObjectViewer, texts=%v", h.tester.Texts())
	}
	if err := h.tester.Click("Toggle inspector view mode"); err != nil {
		t.Fatalf("toggle JSON inspector to Raw: %v", err)
	}
	h.pump()
	if !h.app.Results.Inspector.ShowAsJSON || h.app.Results.Inspector.Editor == nil || !h.app.Results.Inspector.Editor.ReadOnly {
		t.Fatal("expected showAsJSON toggled true with read-only raw JSON editor")
	}
	if !strings.Contains(h.app.Results.Inspector.Editor.Buffer.String(), `"service": "crm"`) {
		t.Fatalf("expected formatted JSON in raw editor, got %q", h.app.Results.Inspector.Editor.Buffer.String())
	}
	if err := h.tester.Click("Toggle inspector view mode"); err != nil {
		t.Fatalf("toggle JSON inspector back to Tree: %v", err)
	}
	h.pump()
	if h.app.Results.Inspector.ShowAsJSON {
		t.Fatal("expected showAsJSON toggled back false")
	}

	// 4: MAP column renders collapsible key/value tree in ObjectViewer + supports toggling Raw JSON mode.
	openCol(4)
	if h.app.Results.Inspector.Kind != result.InspectTree || !h.app.Results.Inspector.HasViewer {
		t.Fatalf("expected ObjectViewer inspector for MAP, got kind=%v hasViewer=%v", h.app.Results.Inspector.Kind, h.app.Results.Inspector.HasViewer)
	}
	if !h.tester.HasText(`service.name: "crm-backend"`) || !h.tester.HasText(`ip: null`) {
		t.Fatalf("expected MAP tree keys and formatted values in floating panel, texts=%v", h.tester.Texts())
	}
	if err := h.tester.Click("Toggle inspector view mode"); err != nil {
		t.Fatalf("toggle MAP inspector to Raw: %v", err)
	}
	h.pump()
	if !h.app.Results.Inspector.ShowAsJSON {
		t.Fatal("expected showAsJSON toggled true")
	}
	if err := h.tester.Click("Toggle inspector view mode"); err != nil {
		t.Fatalf("toggle MAP inspector back to Tree: %v", err)
	}
	h.pump()
	if h.app.Results.Inspector.ShowAsJSON {
		t.Fatal("expected showAsJSON toggled back false")
	}

	// 5: STRUCT and 6: LIST columns.
	openCol(5)
	if h.app.Results.Inspector.Kind != result.InspectTree || !h.tester.HasText(`env: "prod"`) {
		t.Fatalf("expected STRUCT ObjectViewer inspector, got kind=%v texts=%v", h.app.Results.Inspector.Kind, h.tester.Texts())
	}
	openCol(6)
	if h.app.Results.Inspector.Kind != result.InspectTree || !h.tester.HasText(`Array(2)`) || !h.tester.HasText(`0: 10`) {
		t.Fatalf("expected LIST ObjectViewer inspector, got kind=%v texts=%v", h.app.Results.Inspector.Kind, h.tester.Texts())
	}

	// 7: DATE column.
	openCol(7)
	if h.app.Results.Inspector.Kind != result.InspectTime || !h.tester.HasText("2026-12-03") {
		t.Fatalf("expected time inspector for DATE, got kind=%v text=%q", h.app.Results.Inspector.Kind, h.app.Results.Inspector.DisplayText)
	}

	// 8: BLOB column.
	openCol(8)
	if h.app.Results.Inspector.Kind != result.InspectBinary || h.app.Results.Inspector.Editor == nil || !h.app.Results.Inspector.Editor.ReadOnly {
		t.Fatalf("expected read-only hex inspector for BLOB, got kind=%v", h.app.Results.Inspector.Kind)
	}

	// 9: NULL value.
	openCol(9)
	if h.app.Results.Inspector.Kind != result.InspectNull || !h.tester.HasText("NULL") {
		t.Fatalf("expected NULL inspector view, got kind=%v", h.app.Results.Inspector.Kind)
	}

	// Verify live selection-follow when moving selection in grid while panel is open.
	tab.Grid.SelectCell(0, 0, false)
	h.pump() // initial selection recorded / synced
	tab.Grid.SelectCell(0, 2, false)
	h.pump()
	if h.app.Results.Inspector.ColName != "text_col" || h.app.Results.Inspector.Kind != result.InspectText {
		t.Fatalf("expected inspector to follow grid selection to text_col, got col=%q kind=%v", h.app.Results.Inspector.ColName, h.app.Results.Inspector.Kind)
	}

	// Close with Esc.
	h.tester.Key(0, ui.KeyEscape)
	h.pump()
	if h.app.Results.Inspector.Open {
		t.Fatal("expected Esc to close floating cell inspector")
	}
}

func TestTabContextMenuActions(t *testing.T) {
	for _, action := range []string{"Duplicate", "Close", "Close Others", "Close to the Right", "Close Saved", "Close All"} {
		t.Run(action, func(t *testing.T) {
			h := newTestHarness(t, savedquery.Panel{Title: "MenuFirst"}, savedquery.Panel{Title: "MenuSecond"})
			h.app.Query.OpenPanelTab(h.app.SavedQueries.Items[0].Panel, false)
			h.app.Query.OpenPanelTab(h.app.SavedQueries.Items[1].Panel, false)
			h.pump()
			if err := h.tester.RightClick("MenuFirst"); err != nil {
				t.Fatal(err)
			}
			if err := h.tester.Click(action); err != nil {
				t.Fatal(err)
			}
			h.pump()
			want := 1
			if action == "Duplicate" {
				want = 3
			}
			if action == "Close Saved" || action == "Close All" {
				want = 0
			}
			if len(h.app.Query.Tabs) != want {
				t.Fatalf("%s: got %d tabs, want %d", action, len(h.app.Query.Tabs), want)
			}
			if action == "Duplicate" && h.app.Query.ActiveTab().Editor == nil {
				t.Fatal("duplicate editor not initialized")
			}
		})
	}
}

func TestSavedQueryContextMenu(t *testing.T) {
	for _, opened := range []bool{false, true} {
		t.Run(fmt.Sprint(opened), func(t *testing.T) {
			h := newTestHarness(t, savedquery.Panel{Title: "Original", Content: "SELECT 42;"})
			h.app.sidebarTab = sidebarQueries
			if opened {
				h.app.Query.OpenPanelTab(h.app.SavedQueries.Items[0].Panel, false)
			}
			h.pump()
			if err := h.tester.RightClick("Saved query Original"); err != nil {
				t.Fatal(err)
			}
			if err := h.tester.Click("Rename…"); err != nil {
				t.Fatal(err)
			}
			h.app.Query.RenameDialog.Name = "Renamed"
			h.app.Query.SubmitRename()
			h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Query.RenameDialog.Busy })
			if h.app.Query.RenameDialog.Err != nil {
				t.Fatal(h.app.Query.RenameDialog.Err)
			}
			if h.app.SavedQueries.Items[0].Panel.Title != "Renamed" || h.app.SavedQueries.Items[0].Panel.Content != "SELECT 42;" {
				t.Fatal("rename did not preserve query")
			}
			if opened && h.app.Query.ActiveTab().SavedName != "Renamed" {
				t.Fatal("open tab was not renamed")
			}
			if err := h.tester.RightClick("Saved query Renamed"); err != nil {
				t.Fatal(err)
			}
			if err := h.tester.Click("Delete…"); err != nil {
				t.Fatal(err)
			}
			if !h.app.SavedQueries.Dialog.Open || !h.app.SavedQueries.Dialog.Removing {
				t.Fatal("missing delete confirmation")
			}
			h.app.SavedQueries.Submit()
			h.waitUntil(t, 3*time.Second, func() bool { return !h.app.SavedQueries.Dialog.Busy })
			if h.app.SavedQueries.Dialog.Err != nil {
				t.Fatal(h.app.SavedQueries.Dialog.Err)
			}
			if len(h.app.SavedQueries.Items) != 0 || len(h.app.Query.Tabs) != 0 {
				t.Fatal("deleted query or tab remains")
			}
		})
	}
}

func TestDialogAndPopoverWidths(t *testing.T) {
	assertWidth := func(t *testing.T, tester *ui.Tester, label string, want float32) {
		t.Helper()
		r, ok := tester.Find(label)
		if !ok {
			t.Fatalf("missing panel %q", label)
		}
		if r.W != want {
			t.Fatalf("%s width = %.1f, want %.1f", label, r.W, want)
		}
	}

	h := newTestHarness(t, savedquery.Panel{Title: "WidthCheck", Database: "duckcat", Schema: "main", Content: "SELECT 1;"})

	// 1. Query Logs uses a larger popover anchored above the footer button.
	if err := h.tester.Click("Query Logs"); err != nil {
		t.Fatalf("click Query Logs: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return h.app.QueryLogs.State.Open && !h.app.QueryLogs.State.Loading
	})
	h.pump()
	assertWidth(t, h.tester, "Query Logs popover", 720)
	panel, ok := h.tester.Find("Query Logs popover")
	if !ok {
		t.Fatal("missing Query Logs popover")
	}
	trigger, ok := h.tester.Find("Query Logs")
	if !ok || panel.Y+panel.H > trigger.Y || panel.H != 560 {
		t.Fatalf("expected tall popover above footer, panel=%+v trigger=%+v", panel, trigger)
	}
	if _, ok := h.tester.AccessByRole(ui.RolePopup, "Query Logs popover"); !ok {
		t.Fatal("expected Query Logs to use popup accessibility role")
	}
	if err := h.tester.Click("Log Level"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	h.tester.Key(0, ui.KeyEscape)
	h.pump()
	if !h.app.QueryLogs.State.Open {
		t.Fatal("expected closing the level menu to keep Query Logs open")
	}
	if err := h.tester.Click("Query Logs"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if h.app.QueryLogs.State.Open {
		t.Fatal("expected clicking trigger again to close Query Logs")
	}
	if err := h.tester.Click("Query Logs"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	h.tester.Key(0, ui.KeyEscape)
	h.pump()
	if h.app.QueryLogs.State.Open {
		t.Fatal("expected Escape to close Query Logs")
	}
	if err := h.tester.Click("Query Logs"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	h.tester.ClickAt(300, 40)
	h.pump()
	if h.app.QueryLogs.State.Open {
		t.Fatal("expected outside click to close Query Logs")
	}

	// 2. Attach Add & Edit -> 360; Attach Delete -> 320
	h.app.Attach.OpenAdd()
	h.pump()
	assertWidth(t, h.tester, "Attach dialog", modalsize.Form)

	att := config.Attach{Id: 99, Title: "Tmp", Type: "duckdb", Path: ":memory:", Alias: "tmp"}
	h.app.Attach.OpenEdit(att)
	h.pump()
	assertWidth(t, h.tester, "Attach dialog", modalsize.Form)

	h.app.Attach.OpenDelete(att)
	h.pump()
	assertWidth(t, h.tester, "Attach dialog", modalsize.Compact)
	h.app.Attach.Dialog.Open = false
	h.pump()

	// 3. Extension dialog -> 320
	h.app.Extensions.OpenAdd()
	h.pump()
	assertWidth(t, h.tester, "Extension dialog", modalsize.Compact)
	h.app.Extensions.Dialog.Open = false
	h.pump()

	// 4. Panel Add & Delete -> 320
	h.app.SavedQueries.Dialog = savedquery.DialogState{Open: true}
	h.pump()
	assertWidth(t, h.tester, "Panel dialog", modalsize.Compact)
	h.app.SavedQueries.Dialog = savedquery.DialogState{Open: true, Removing: true, Panel: savedquery.Panel{Title: "WidthCheck"}}
	h.pump()
	assertWidth(t, h.tester, "Panel dialog", modalsize.Compact)
	h.app.SavedQueries.Dialog.Open = false
	h.pump()

	// 5. Save Query, Rename Query, Close Tab -> 320
	h.app.Query.SaveAsDialog = query.SaveAsDialogState{Open: true, TabID: h.app.Query.ActiveTabID}
	h.pump()
	assertWidth(t, h.tester, "Save query dialog", modalsize.Compact)
	h.app.Query.SaveAsDialog.Open = false
	h.pump()

	h.app.Query.RenameDialog = query.RenameDialogState{Open: true, TabID: h.app.Query.ActiveTabID, OldTitle: "WidthCheck", Name: "WidthCheck"}
	h.pump()
	assertWidth(t, h.tester, "Rename query dialog", modalsize.Compact)
	h.app.Query.RenameDialog.Open = false
	h.pump()

	tab := h.app.Query.ActiveTab()
	tab.Editor.Buffer.Set("SELECT 2;")
	h.pump()
	h.app.Query.RequestCloseTab(tab.ID)
	h.pump()
	assertWidth(t, h.tester, "Close tab dialog", modalsize.Compact)
	h.app.Query.ClosingTabID = ""
	h.pump()

	// 6. Narrow windows leave room at the edges and stack the filters.
	narrowTester := ui.NewTester(h.app.View, 400, 600)
	h.app.QueryLogs.State.Open = true
	narrowTester.Frame()
	assertWidth(t, narrowTester, "Query Logs popover", 376)
	narrowPanel, _ := narrowTester.Find("Query Logs popover")
	if narrowPanel.X < 0 || narrowPanel.X+narrowPanel.W > 400 || narrowPanel.Y < 0 || narrowPanel.Y+narrowPanel.H > 600 {
		t.Fatalf("popover extends outside narrow window: %+v", narrowPanel)
	}
	for _, label := range []string{"Log Level", "Search", "Close Query Logs"} {
		control, ok := narrowTester.Find(label)
		if !ok || control.X < narrowPanel.X || control.X+control.W > narrowPanel.X+narrowPanel.W || control.Y < narrowPanel.Y || control.Y+control.H > narrowPanel.Y+narrowPanel.H {
			t.Fatalf("%s is outside narrow popover: %+v, panel=%+v", label, control, narrowPanel)
		}
	}
}

func TestCellInspectorDockedLayoutAndResize(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{
		Title:    "DockedInspect",
		Database: "duckcat",
		Schema:   "main",
		Content:  "SELECT 1 AS c1, 'alpha' AS c2, 'beta' AS c3, 'gamma' AS c4;",
	})
	tab := h.app.Query.ActiveTab()
	if tab == nil {
		t.Fatal("expected active tab")
	}
	if err := h.tester.Click("Run"); err != nil {
		t.Fatalf("click Run: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil
	})
	h.pump()

	fullGrid, ok := h.tester.Find("Data grid")
	if !ok {
		t.Fatal("expected Data grid before opening inspector")
	}

	// Open cell inspector -> docks beside DataGrid without overlapping it.
	res := tab.QueryResult
	h.app.Results.OpenInspector(tab.ID, 0, 1, 0, res.Fields[1], res.Data[0][1])
	h.pump()

	gridOpen, ok1 := h.tester.Find("Data grid")
	panelOpen, ok2 := h.tester.Find("Cell inspector panel")
	if !ok1 || !ok2 {
		t.Fatalf("expected Data grid (%v) and Cell inspector panel (%v)", ok1, ok2)
	}
	if panelOpen.W != result.CellInspectorDefaultWidth {
		t.Fatalf("inspector width = %.1f, want %.1f", panelOpen.W, result.CellInspectorDefaultWidth)
	}
	if gridOpen.X+gridOpen.W != panelOpen.X {
		t.Fatalf("grid and inspector overlap or have gap: grid=%+v panel=%+v", gridOpen, panelOpen)
	}
	if gridOpen.W+panelOpen.W != fullGrid.W {
		t.Fatalf("grid+panel width = %.1f, want %.1f", gridOpen.W+panelOpen.W, fullGrid.W)
	}
	if gridOpen.Y != panelOpen.Y || gridOpen.H != panelOpen.H {
		t.Fatalf("grid and inspector height mismatch: grid=%+v panel=%+v", gridOpen, panelOpen)
	}

	// Drag left-edge resizer 80 DIPs to the left -> widens inspector and shrinks grid equally.
	grip, ok := h.tester.Find("Resize cell inspector")
	if !ok {
		t.Fatal("expected Resize cell inspector splitter")
	}
	gx, gy := grip.X+grip.W/2, grip.Y+grip.H/2
	h.tester.Press(gx, gy)
	h.tester.Move(gx-80, gy)
	h.tester.Release(gx-80, gy)
	h.pump()

	gridResized, ok1 := h.tester.Find("Data grid")
	panelResized, ok2 := h.tester.Find("Cell inspector panel")
	if !ok1 || !ok2 {
		t.Fatalf("expected Data grid (%v) and Cell inspector panel (%v) after resize", ok1, ok2)
	}
	if panelResized.W != result.CellInspectorDefaultWidth+80 {
		t.Fatalf("resized inspector width = %.1f, want %.1f", panelResized.W, result.CellInspectorDefaultWidth+80)
	}
	if gridResized.X+gridResized.W != panelResized.X || gridResized.W+panelResized.W != fullGrid.W {
		t.Fatalf("resized layout mismatch: grid=%+v panel=%+v full=%.1f", gridResized, panelResized, fullGrid.W)
	}

	// Drag far left past maxW -> clamps to cellInspectorMaxWidth and keeps at least cellInspectorMinGridWidth for grid.
	grip, ok = h.tester.Find("Resize cell inspector")
	if !ok {
		t.Fatal("expected Resize cell inspector splitter")
	}
	gx, gy = grip.X+grip.W/2, grip.Y+grip.H/2
	h.tester.Press(gx, gy)
	h.tester.Move(gx-600, gy)
	h.tester.Release(gx-600, gy)
	h.pump()

	gridMax, ok1 := h.tester.Find("Data grid")
	panelMax, ok2 := h.tester.Find("Cell inspector panel")
	if !ok1 || !ok2 {
		t.Fatalf("expected Data grid (%v) and Cell inspector panel (%v) after max drag", ok1, ok2)
	}
	if panelMax.W > result.CellInspectorMaxWidth {
		t.Fatalf("inspector width %.1f exceeded max %.1f", panelMax.W, result.CellInspectorMaxWidth)
	}
	if gridMax.W < result.CellInspectorMinGridWidth {
		t.Fatalf("grid width %.1f dropped below min %.1f", gridMax.W, result.CellInspectorMinGridWidth)
	}

	// Close inspector -> Data grid reclaims full width.
	if err := h.tester.Click("Close Inspector"); err != nil {
		t.Fatalf("click Close Inspector: %v", err)
	}
	h.pump()
	gridClosed, ok := h.tester.Find("Data grid")
	if !ok || gridClosed.W != fullGrid.W {
		t.Fatalf("expected Data grid width restored to %.1f, ok=%v got=%+v", fullGrid.W, ok, gridClosed)
	}
}

func TestQueryToolbarOptions(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{Title: "ToolbarOptions", Content: "SELECT 1;"})
	tab := h.app.Query.ActiveTab()
	openSubmenu := func(submenu string) {
		t.Helper()
		for _, label := range []string{"Query Actions", submenu} {
			if err := h.tester.Click(label); err != nil {
				t.Fatalf("click %s: %v", label, err)
			}
			h.pump()
		}
	}
	for _, tc := range []struct {
		label string
		want  string
	}{{"Tabs", "\t"}, {"Spaces", "  "}} {
		openSubmenu("Indentation")
		if _, ok := h.tester.AccessByRole(ui.RoleMenuItemCheckBox, tc.label); !ok {
			t.Fatalf("%s: expected RoleMenuItemCheckBox", tc.label)
		}
		if err := h.tester.Click(tc.label); err != nil {
			t.Fatalf("click %s: %v", tc.label, err)
		}
		h.pump()
		if err := h.tester.Click("SQL editor ToolbarOptions"); err != nil {
			t.Fatal(err)
		}
		tab.Editor.Select(0, 0)
		h.pump()
		before := tab.Editor.Buffer.String()
		h.tester.Key(0, ui.KeyTab)
		h.pump()
		if got := tab.Editor.Buffer.String(); got != tc.want+before {
			t.Fatalf("%s indentation: got %q, want %q", tc.label, got, tc.want+before)
		}
		h.tester.Key(ui.Cmd, ui.KeyZ)
		h.pump()
	}
	// Unsaved edits no longer add a Save button to the toolbar.
	h.tester.Type(" ")
	h.pump()
	if _, ok := h.tester.Find("Save"); ok {
		t.Fatal("unexpected Save button in query toolbar")
	}
	for _, tc := range []struct {
		label    string
		trailing string
		limit    int
	}{
		{"1K", "1,000", 1000},
		{"10K", "10,000", 10000},
		{"50K", "50,000", 50000},
		{"100K", "100,000", 100000},
		{"200K", "200,000", 200000},
		{"500K", "500,000", 500000},
		{"1M", "1,000,000", 1000000},
		{"2M", "2,000,000", 2000000},
		{"5M", "5,000,000", 5000000},
		{"10M", "10,000,000", 10000000},
	} {
		openSubmenu("Max Rows")
		if !slices.Contains(h.tester.Texts(), tc.trailing) {
			t.Fatalf("%s: missing trailing text %q in %q", tc.label, tc.trailing, h.tester.Texts())
		}
		item, ok := h.tester.AccessByRole(ui.RoleMenuItemCheckBox, tc.label)
		if !ok {
			t.Fatalf("%s: expected RoleMenuItemCheckBox", tc.label)
		}
		if item.Checked != (tab.MaxRows == tc.limit) {
			t.Fatalf("%s: checked = %v, want %v", tc.label, item.Checked, tab.MaxRows == tc.limit)
		}
		if err := h.tester.Click(tc.label); err != nil {
			t.Fatalf("click %s: %v", tc.label, err)
		}
		h.pump()
		if tab.MaxRows != tc.limit {
			t.Fatalf("%s: max rows = %d, want %d", tc.label, tab.MaxRows, tc.limit)
		}
	}
}

func TestResultFindPrefillsSelectedCell(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{
		Title: "FindSelectedCell", Database: "duckcat", Schema: "main",
		Content: "SELECT * FROM (VALUES ('zebra'), (''), ('alpha')) t(value)",
	})
	tab := h.app.Query.ActiveTab()
	if err := h.tester.Click("Run"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil
	})
	tab.Sort = datagrid.SortState{Col: 0, Dir: datagrid.SortAsc}
	h.pump()
	for _, tc := range []struct {
		row  int
		want string
	}{{1, "alpha"}, {0, ""}} {
		if err := h.tester.Click("Data grid"); err != nil {
			t.Fatal(err)
		}
		tab.Grid.SelectCell(tc.row, 0, false)
		h.pump()
		h.tester.Key(ui.Cmd, ui.KeyF)
		h.pump()
		if !tab.Find.Open || tab.Find.Query != tc.want || !h.tester.Focused("Find in results input") {
			t.Fatalf("row %d: expected focused find input with %q, got open=%v query=%q", tc.row, tc.want, tab.Find.Open, tab.Find.Query)
		}
		// The prefilled value is selected, so typing replaces it immediately.
		h.tester.Type("replacement")
		h.pump()
		if tab.Find.Query != "replacement" {
			t.Fatalf("expected typing to replace the selected query, got %q", tab.Find.Query)
		}
		h.tester.Key(0, ui.KeyEscape)
		h.pump()
	}
}

func TestResultFindHeadersRowNumbersCellsAndVirtualJump(t *testing.T) {
	sql := `SELECT
		(1000 + i) AS id,
		CASE WHEN i IN (5, 180) THEN 'HitTarget' WHEN i = 10 THEN 'hittarget_extra' ELSE 'item_' || i END AS label,
		'c2_' || i AS col_2,
		'c3_' || i AS col_3,
		'c4_' || i AS col_4,
		'c5_' || i AS col_5,
		'c6_' || i AS col_6,
		'c7_' || i AS col_7,
		'c8_' || i AS col_8,
		'c9_' || i AS col_9,
		'c10_' || i AS col_10,
		'c11_' || i AS col_11
	FROM range(1, 201) t(i);`
	h := newTestHarness(t, savedquery.Panel{
		Title:    "FindVirtualGrid",
		Database: "duckcat",
		Schema:   "main",
		Content:  sql,
	})
	tab := h.app.Query.ActiveTab()
	if tab == nil {
		t.Fatal("expected active tab")
	}
	if err := h.tester.Click("Run"); err != nil {
		t.Fatalf("click Run: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil
	})
	h.pump()

	// 1. Cmd+F inside SQL editor must NOT open the Results find bar.
	if err := h.tester.Click("SQL editor FindVirtualGrid"); err != nil {
		t.Fatalf("focus SQL editor: %v", err)
	}
	h.pump()
	h.tester.Key(ui.Cmd, ui.KeyF)
	h.pump()
	if tab.Find.Open {
		t.Fatal("Cmd+F inside SQL editor should not open Results find bar")
	}

	// 2. Focus DataGrid and press Cmd+F -> opens floating find bar and focuses input.
	if err := h.tester.Click("Data grid"); err != nil {
		t.Fatalf("focus Data grid: %v", err)
	}
	h.pump()
	h.tester.Key(ui.Cmd, ui.KeyF)
	h.pump()
	if !tab.Find.Open {
		t.Fatal("expected Cmd+F on Data grid to open Results find bar")
	}
	if !h.tester.Focused("Find in results input") {
		t.Fatal("expected Results find input focused after Cmd+F")
	}

	// 3. Search column header ("col_10") -> matches MatchHeader and scrolls horizontally.
	h.tester.Type("col_10")
	h.pump()
	if len(tab.Rows) != 200 {
		t.Fatalf("expected all 200 rows preserved, got %d", len(tab.Rows))
	}
	if !h.tester.HasText("1 of 1") {
		t.Fatalf("expected '1 of 1' for col_10 header, texts=%v", h.tester.Texts())
	}
	if got := tab.Find.Matches[tab.Find.Current]; got.Kind != datagrid.MatchHeader || got.Col != 10 {
		t.Fatalf("expected header match col 10, got %+v", got)
	}
	if tab.Grid.ScrollX <= 0 {
		t.Fatalf("expected horizontal scroll to reveal col_10, got ScrollX=%.1f", tab.Grid.ScrollX)
	}
	h.tester.Key(ui.Cmd, ui.KeyF)
	h.pump()

	// 4. Search row number ("175") -> matches MatchRowNumber (row index 174) and jumps vertically.
	h.tester.Type("^175$")
	h.pump()
	if err := h.tester.Click("Use Regular Expression"); err != nil {
		t.Fatalf("enable regex: %v", err)
	}
	h.pump()
	if !h.tester.HasText("1 of 1") {
		t.Fatalf("expected '1 of 1' for ^175$ (query=%q regex=%v err=%q matches=%v), texts=%v",
			tab.Find.Query, tab.Find.UseRegex, tab.Find.Err, len(tab.Find.Matches), h.tester.Texts())
	}
	if got := tab.Find.Matches[tab.Find.Current]; got.Kind != datagrid.MatchRowNumber || got.Row != 174 {
		t.Fatalf("expected row number match row 174, got %+v", got)
	}
	fr, lr := tab.Grid.VisibleRows(0)
	if 174 < fr || 174 > lr {
		t.Fatalf("expected row 174 visible after jump, got [%d, %d]", fr, lr)
	}
	if err := h.tester.Click("Use Regular Expression"); err != nil {
		t.Fatalf("disable regex: %v", err)
	}
	h.pump()

	// 5. Search cell matches ("HitTarget") and step Next/Previous with wraparound across virtualized rows.
	h.tester.Key(ui.Cmd, ui.KeyF)
	h.pump()
	h.tester.Type("HitTarget")
	h.pump()
	if !h.tester.HasText("1 of 3") {
		t.Fatalf("expected '1 of 3' for HitTarget, texts=%v", h.tester.Texts())
	}

	// Match Case + Match Whole Word narrows to 2 exact matches (rows 5 and 180 -> indices 4 and 179).
	if err := h.tester.Click("Match Case"); err != nil {
		t.Fatalf("enable Match Case: %v", err)
	}
	if err := h.tester.Click("Match Whole Word"); err != nil {
		t.Fatalf("enable Match Whole Word: %v", err)
	}
	h.pump()
	if !h.tester.HasText("1 of 2") {
		t.Fatalf("expected '1 of 2' with Aa+ab, texts=%v", h.tester.Texts())
	}
	if tab.Grid.Selection.TY != 4 || tab.Grid.Selection.TX != 1 {
		t.Fatalf("expected first match at (row=4,col=1), got %+v", tab.Grid.Selection)
	}

	// Next match via button -> jumps to row index 179 and updates selection & virtual viewport.
	if err := h.tester.Click("Next Match"); err != nil {
		t.Fatalf("click Next Match: %v", err)
	}
	h.pump()
	if !h.tester.HasText("2 of 2") {
		t.Fatalf("expected '2 of 2' after Next Match, texts=%v", h.tester.Texts())
	}
	if tab.Grid.Selection.TY != 179 || tab.Grid.Selection.TX != 1 {
		t.Fatalf("expected second match at (row=179,col=1), got %+v", tab.Grid.Selection)
	}
	fr, lr = tab.Grid.VisibleRows(0)
	if 179 < fr || 179 > lr {
		t.Fatalf("expected row 179 visible after Next Match jump, got [%d, %d]", fr, lr)
	}

	// Wrap forward via Enter -> back to 1 of 2 (row 4).
	h.tester.Key(0, ui.KeyEnter)
	h.pump()
	if !h.tester.HasText("1 of 2") || tab.Grid.Selection.TY != 4 {
		t.Fatalf("expected wrap forward to 1 of 2 (row 4), sel=%+v texts=%v", tab.Grid.Selection, h.tester.Texts())
	}

	// Wrap backward via Previous Match -> back to 2 of 2 (row 179).
	if err := h.tester.Click("Previous Match"); err != nil {
		t.Fatalf("click Previous Match: %v", err)
	}
	h.pump()
	if !h.tester.HasText("2 of 2") || tab.Grid.Selection.TY != 179 {
		t.Fatalf("expected wrap backward to 2 of 2 (row 179), sel=%+v texts=%v", tab.Grid.Selection, h.tester.Texts())
	}

	// Keyboard stepping: Shift+Enter goes to Previous (1 of 2), Cmd+G goes to Next (2 of 2).
	h.tester.Key(ui.Shift, ui.KeyEnter)
	h.pump()
	if !h.tester.HasText("1 of 2") || tab.Grid.Selection.TY != 4 {
		t.Fatalf("expected Shift+Enter to jump to 1 of 2 (row 4), sel=%+v texts=%v", tab.Grid.Selection, h.tester.Texts())
	}
	h.tester.Key(ui.Cmd, ui.KeyG)
	h.pump()
	if !h.tester.HasText("2 of 2") || tab.Grid.Selection.TY != 179 {
		t.Fatalf("expected Cmd+G to jump to 2 of 2 (row 179), sel=%+v texts=%v", tab.Grid.Selection, h.tester.Texts())
	}

	// Find in Selection scopes matches to selected row range [0..20].
	tab.Grid.SelectCell(0, 0, false)
	tab.Grid.SelectCell(20, 2, true)
	h.pump()
	if err := h.tester.Click("Find in Selection"); err != nil {
		t.Fatalf("enable Find in Selection: %v", err)
	}
	h.pump()
	if !h.tester.HasText("1 of 1") || tab.Grid.Selection.TY != 4 {
		t.Fatalf("expected scoped match '1 of 1' at row 4, sel=%+v texts=%v", tab.Grid.Selection, h.tester.Texts())
	}

	// Invalid regex reports Invalid regex cleanly without crashing.
	if err := h.tester.Click("Use Regular Expression"); err != nil {
		t.Fatalf("enable regex: %v", err)
	}
	h.tester.Key(ui.Cmd, ui.KeyF)
	h.pump()
	h.tester.Type("[")
	h.pump()
	if !h.tester.HasText("Invalid regex") {
		t.Fatalf("expected Invalid regex status, texts=%v", h.tester.Texts())
	}

	// Escape closes find bar.
	h.tester.Key(0, ui.KeyEscape)
	h.pump()
	if tab.Find.Open {
		t.Fatal("expected Esc to close Results find bar")
	}
}

func TestWelcomeEmptyWorkspaceActions(t *testing.T) {
	h := newTestHarness(t)
	h.pump()

	if len(h.app.Query.Tabs) != 0 {
		t.Fatalf("expected no initial tabs, got %d", len(h.app.Query.Tabs))
	}
	if appIconBitmap() == nil {
		t.Fatal("expected embedded welcome_icon.png to decode cleanly")
	}
	if !h.tester.HasText("Duckcat") || !h.tester.HasText("START") {
		t.Fatalf("expected welcome screen branding and START header, texts=%v", h.tester.Texts())
	}
	scrollBox, okScroll := h.tester.Find("Welcome scroll")
	welcomeBox, ok := h.tester.Find("Welcome")
	if !okScroll || !ok || welcomeBox.W <= 0 || welcomeBox.H <= 0 {
		t.Fatalf("expected visible Welcome scroll (%v %+v) and Welcome (%v %+v)", okScroll, scrollBox, ok, welcomeBox)
	}
	absDiff := func(a, b float32) float32 {
		if a < b {
			return b - a
		}
		return a - b
	}
	if dx := absDiff(welcomeBox.X+welcomeBox.W/2, scrollBox.X+scrollBox.W/2); dx > 2 {
		t.Fatalf("expected horizontal centering: welcome=%+v scroll=%+v dx=%.2f", welcomeBox, scrollBox, dx)
	}
	if dy := absDiff(welcomeBox.Y+welcomeBox.H/2, scrollBox.Y+scrollBox.H/2); dy > 2 {
		t.Fatalf("expected vertical centering: welcome=%+v scroll=%+v dy=%.2f", welcomeBox, scrollBox, dy)
	}

	// The footer opens the project repository through the platform URL service.
	if err := h.tester.Click("Star on GitHub"); err != nil {
		t.Fatalf("click Star on GitHub: %v", err)
	}
	h.pump()
	if urls := h.tester.OpenedURLs(); len(urls) != 1 || urls[0] != "https://github.com/mengdu/duckcat" {
		t.Fatalf("unexpected GitHub link target: %v", urls)
	}

	// Search Queries…
	if err := h.tester.Click("Search Queries…"); err != nil {
		t.Fatalf("click Search Queries…: %v", err)
	}
	h.pump()
	if !h.app.QuickOpen.State.Open {
		t.Fatal("expected Search Queries… to open quickOpen")
	}
	h.app.QuickOpen.Close()
	h.pump()

	// Add Saved Query…
	if err := h.tester.Click("Add Saved Query…"); err != nil {
		t.Fatalf("click Add Saved Query…: %v", err)
	}
	h.pump()
	if !h.app.SavedQueries.Dialog.Open {
		t.Fatal("expected Add Saved Query… to open panelDialog")
	}
	h.app.SavedQueries.Dialog.Open = false
	h.pump()

	// Attach Database…
	if err := h.tester.Click("Attach Database…"); err != nil {
		t.Fatalf("click Attach Database…: %v", err)
	}
	h.pump()
	if !h.app.Attach.Dialog.Open {
		t.Fatal("expected Attach Database… to open attachDialog")
	}
	h.app.Attach.Dialog.Open = false
	h.pump()

	// Query Logs
	if err := h.tester.Click("Query Logs"); err != nil {
		t.Fatalf("click Query Logs: %v", err)
	}
	h.pump()
	if !h.app.QueryLogs.State.Open {
		t.Fatal("expected Query Logs to open queryLogs popover")
	}
	if _, ok := h.tester.AccessByRole(ui.RolePopup, "Query Logs popover"); !ok {
		t.Fatal("expected welcome action to show Query Logs as a popover")
	}
	h.app.QueryLogs.State.Open = false
	h.pump()

	// Toggle Sidebar
	if err := h.tester.Click("Toggle Sidebar"); err != nil {
		t.Fatalf("click Toggle Sidebar: %v", err)
	}
	h.pump()
	if !h.app.SidebarHidden {
		t.Fatal("expected Toggle Sidebar to hide sidebar")
	}
	if err := h.tester.Click("Toggle Sidebar"); err != nil {
		t.Fatalf("click Toggle Sidebar second time: %v", err)
	}
	h.pump()
	if h.app.SidebarHidden {
		t.Fatal("expected Toggle Sidebar to show sidebar again")
	}

	// Color Theme…
	settingsOpened := false
	h.app.Settings.OpenOverride = func() { settingsOpened = true }
	if err := h.tester.Click("Color Theme…"); err != nil {
		t.Fatalf("click Color Theme…: %v", err)
	}
	h.pump()
	if !settingsOpened {
		t.Fatal("expected Color Theme… to invoke openSettings")
	}

	// New Query creates a scratchpad tab and leaves the welcome view.
	if err := h.tester.Click("New Query"); err != nil {
		t.Fatalf("click New Query: %v", err)
	}
	h.pump()
	if len(h.app.Query.Tabs) != 1 {
		t.Fatalf("expected New Query to create 1 tab, got %d", len(h.app.Query.Tabs))
	}
}

func TestViewMenuZoomActions(t *testing.T) {
	h := newTestHarness(t)
	viewMenu := h.app.ViewMenuItem()
	if viewMenu.Role != mygo.RoleViewMenu {
		t.Fatalf("ViewMenuItem role = %q, want %q", viewMenu.Role, mygo.RoleViewMenu)
	}
	byRole := map[mygo.MenuRole]*mygo.MenuItem{}
	byID := map[string]*mygo.MenuItem{}
	for _, item := range viewMenu.Submenu {
		if item.Role != "" {
			byRole[item.Role] = item
		}
		if item.ID != "" {
			byID[item.ID] = item
		}
	}
	if byRole[mygo.RoleReload] != nil || byRole[mygo.RoleForceReload] != nil {
		t.Fatalf("expected Reload and ForceReload omitted from View menu, got reload=%v forceReload=%v",
			byRole[mygo.RoleReload] != nil, byRole[mygo.RoleForceReload] != nil)
	}
	if (byRole[mygo.RoleToggleDevTools] != nil) != mygo.IsDev() {
		t.Fatalf("ToggleDevTools presence = %v, want %v (IsDev)", byRole[mygo.RoleToggleDevTools] != nil, mygo.IsDev())
	}
	toggleSidebar := byID["toggle-sidebar"]
	if toggleSidebar == nil || toggleSidebar.Accelerator != "CmdOrCtrl+B" || toggleSidebar.Click == nil {
		t.Fatalf("unexpected toggle-sidebar menu item: %+v", toggleSidebar)
	}
	toggleSidebar.Click(toggleSidebar, nil)
	h.pump()
	if !h.app.SidebarHidden {
		t.Fatal("expected toggle-sidebar Click to hide sidebar")
	}
	toggleSidebar.Click(toggleSidebar, nil)
	h.pump()
	if h.app.SidebarHidden {
		t.Fatal("expected second toggle-sidebar Click to restore sidebar")
	}
	for _, role := range []mygo.MenuRole{mygo.RoleResetZoom, mygo.RoleZoomIn, mygo.RoleZoomOut} {
		it := byRole[role]
		if it == nil || it.Click == nil {
			t.Fatalf("missing Click handler for View menu role %q", role)
		}
	}

	byRole[mygo.RoleZoomIn].Click(byRole[mygo.RoleZoomIn], nil)
	h.pump()
	if got := h.app.CurrentZoom(); got != 1.1 {
		t.Fatalf("after RoleZoomIn Click: zoom = %v, want 1.1", got)
	}
	cfg, err := config.Load(h.app.ConfigFile)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if cfg.Appearance.Zoom != 1.1 {
		t.Fatalf("persisted config Zoom = %v, want 1.1", cfg.Appearance.Zoom)
	}

	h.tester.Key(ui.Cmd, ui.KeyEqual)
	h.pump()
	if got := h.app.CurrentZoom(); got != 1.25 {
		t.Fatalf("after Cmd+=: zoom = %v, want 1.25", got)
	}

	h.tester.Key(ui.Cmd, ui.KeyMinus)
	h.pump()
	if got := h.app.CurrentZoom(); got != 1.1 {
		t.Fatalf("after Cmd+-: zoom = %v, want 1.1", got)
	}

	byRole[mygo.RoleResetZoom].Click(byRole[mygo.RoleResetZoom], nil)
	h.pump()
	if got := h.app.CurrentZoom(); got != 1 {
		t.Fatalf("after RoleResetZoom Click: zoom = %v, want 1", got)
	}
	cfg, err = config.Load(h.app.ConfigFile)
	if err != nil {
		t.Fatalf("config.Load after reset: %v", err)
	}
	if cfg.Appearance.Zoom != 0 {
		t.Fatalf("persisted config Zoom after reset = %v, want 0", cfg.Appearance.Zoom)
	}

	byRole[mygo.RoleZoomOut].Click(byRole[mygo.RoleZoomOut], nil)
	h.pump()
	if got := h.app.CurrentZoom(); got != 0.9 {
		t.Fatalf("after RoleZoomOut Click: zoom = %v, want 0.9", got)
	}

	h.tester.Key(ui.Cmd, ui.Key0)
	h.pump()
	if got := h.app.CurrentZoom(); got != 1 {
		t.Fatalf("after Cmd+0: zoom = %v, want 1", got)
	}
}

func TestFailedQueryResetsResultBeforeNextRun(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{
		Title:    "ErrReset",
		Database: "duckcat",
		Schema:   "main",
		Content:  "SELECT 1 AS id, 'first_list_row' AS name",
	})
	h.pump()

	tab := h.app.Query.ActiveTab()
	if tab == nil {
		t.Fatal("expected active query tab")
	}

	// 1. Run initial query and verify its result grid is displayed.
	h.app.Query.RunQuery(tab, false)
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil
	})
	h.pump()
	if !h.tester.HasText("first_list_row") {
		t.Fatalf("expected first query row visible, texts=%v", h.tester.Texts())
	}

	// 2. Run a failing query and verify the previous result set is cleared.
	tab.Editor.Buffer.Set("SELECT * FROM missing_table_xyz")
	h.app.Query.RunQuery(tab, false)
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryError != ""
	})
	h.pump()
	if tab.QueryResult != nil || len(tab.Rows) != 0 || len(tab.Columns) != 0 {
		t.Fatalf("expected failed query to clear previous result, result=%v rows=%d cols=%d",
			tab.QueryResult != nil, len(tab.Rows), len(tab.Columns))
	}
	if h.tester.HasText("first_list_row") {
		t.Fatalf("expected first query row gone after failure, texts=%v", h.tester.Texts())
	}
	if !h.tester.HasText(tab.QueryError) {
		t.Fatalf("expected query error %q, texts=%v", tab.QueryError, h.tester.Texts())
	}

	// 3. Start a third query and inspect the in-flight frame before draining DispatchOverride:
	// the old first query result list must NOT reappear while Querying is true.
	tab.Editor.Buffer.Set("SELECT 2 AS id, 'third_list_row' AS name")
	h.app.Query.RunQuery(tab, false)
	h.tester.Frame()
	if !tab.Querying || tab.QueryResult != nil {
		t.Fatalf("expected in-flight third query with nil result, querying=%v result=%v", tab.Querying, tab.QueryResult != nil)
	}
	if h.tester.HasText("first_list_row") {
		t.Fatalf("stale first query result resurfaced during third query, texts=%v", h.tester.Texts())
	}
	if !h.tester.HasText("Executing query…") {
		t.Fatalf("expected Executing query indicator, texts=%v", h.tester.Texts())
	}
	if _, ok := h.tester.Find("Columns"); ok {
		t.Fatal("expected Columns button hidden while third query runs after prior failure")
	}

	// Wait for the third query to complete and show its own result.
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil
	})
	h.pump()
	if !h.tester.HasText("third_list_row") || h.tester.HasText("first_list_row") {
		t.Fatalf("expected only third query result visible, texts=%v", h.tester.Texts())
	}
}

func TestSQLEditorOptionZAndMultiCursorLineEnds(t *testing.T) {
	const initial = "alpha\nbeta\ngamma\ndelta"
	h := newTestHarness(t, savedquery.Panel{
		Title:   "EditorKeys",
		Content: initial,
	})
	h.pump()

	tab := h.app.Query.ActiveTab()
	if tab == nil {
		t.Fatal("expected active query tab")
	}
	if err := h.tester.Click("SQL editor EditorKeys"); err != nil {
		t.Fatal(err)
	}
	h.pump()

	// 1. Option+Z toggles SoftWrap and suppresses macOS "Ω" text input.
	if tab.SoftWrap || tab.Editor.SoftWrap {
		t.Fatalf("expected SoftWrap initially false, tab=%v editor=%v", tab.SoftWrap, tab.Editor.SoftWrap)
	}
	h.tester.TypeKey(ui.Alt, ui.KeyZ, "Ω")
	h.pump()
	if !tab.SoftWrap || !tab.Editor.SoftWrap {
		t.Fatalf("expected SoftWrap enabled after Option+Z, tab=%v editor=%v", tab.SoftWrap, tab.Editor.SoftWrap)
	}
	if got := tab.Editor.Buffer.String(); got != initial {
		t.Fatalf("Option+Z leaked character into buffer: %q", got)
	}

	// Held auto-repeat should not re-toggle or leak "Ω".
	h.tester.KeyRepeat(ui.Alt, ui.KeyZ)
	h.tester.Type("Ω")
	h.pump()
	if !tab.SoftWrap || tab.Editor.Buffer.String() != initial {
		t.Fatalf("repeat Option+Z toggled or leaked text: wrap=%v text=%q", tab.SoftWrap, tab.Editor.Buffer.String())
	}

	// Toolbar Soft Wrap menu item reflects the toggled state.
	if err := h.tester.Click("Query Actions"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	wrapItem, ok := h.tester.AccessByRole(ui.RoleMenuItemCheckBox, "Soft Wrap")
	if !ok || !wrapItem.Checked {
		t.Fatalf("expected Soft Wrap menu item checked, ok=%v item=%+v", ok, wrapItem)
	}
	h.tester.Key(0, ui.KeyEscape)
	h.pump()
	if err := h.tester.Click("SQL editor EditorKeys"); err != nil {
		t.Fatal(err)
	}
	h.pump()

	// Second Option+Z turns SoftWrap back off without inserting "Ω".
	h.tester.TypeKey(ui.Alt, ui.KeyZ, "Ω")
	h.pump()
	if tab.SoftWrap || tab.Editor.SoftWrap || tab.Editor.Buffer.String() != initial {
		t.Fatalf("second Option+Z failed: tabWrap=%v editorWrap=%v text=%q", tab.SoftWrap, tab.Editor.SoftWrap, tab.Editor.Buffer.String())
	}

	// Key without InputText (e.g. non-macOS) clears suppression on KeyReleased so subsequent typing works.
	tab.Editor.Select(0, 0)
	h.pump()
	h.tester.Key(ui.Alt, ui.KeyZ)
	h.tester.Type("!")
	h.pump()
	if !tab.SoftWrap || tab.Editor.Buffer.String() != "!"+initial {
		t.Fatalf("expected typing after non-text Option+Z to work, wrap=%v text=%q", tab.SoftWrap, tab.Editor.Buffer.String())
	}
	h.tester.Key(ui.Cmd, ui.KeyZ)
	h.pump()
	if tab.Editor.Buffer.String() != initial {
		t.Fatalf("expected undo to restore initial text, got %q", tab.Editor.Buffer.String())
	}

	// 2. Shift+Option+I splits multiline selection into carets at each line end and suppresses "ˆ".
	tab.Editor.Select(0, len("alpha\nbeta\ngamma"))
	h.pump()
	h.tester.TypeKey(ui.Alt|ui.Shift, ui.KeyI, "ˆ")
	h.pump()
	if got := tab.Editor.Buffer.String(); got != initial {
		t.Fatalf("Shift+Option+I leaked character into buffer: %q", got)
	}
	sels := tab.Editor.Selections()
	wantOffsets := []int{5, 10, 16}
	if len(sels) != len(wantOffsets) {
		t.Fatalf("expected %d carets, got %+v", len(wantOffsets), sels)
	}
	for i, want := range wantOffsets {
		if sels[i].Anchor != want || sels[i].Head != want {
			t.Fatalf("caret %d = %+v, want collapsed at %d", i, sels[i], want)
		}
	}

	h.tester.Type(",")
	h.pump()
	if got := tab.Editor.Buffer.String(); got != "alpha,\nbeta,\ngamma,\ndelta" {
		t.Fatalf("multi-cursor typing mismatch: %q", got)
	}

	// Selection ending at column 0 of line 2 should not place a caret on line 2.
	tab.Editor.Select(0, len("alpha,\nbeta,\n"))
	h.pump()
	h.tester.TypeKey(ui.Alt|ui.Shift, ui.KeyI, "ˆ")
	h.pump()
	if got := len(tab.Editor.Selections()); got != 2 {
		t.Fatalf("expected 2 carets when selection ends at line start, got %d (%+v)", got, tab.Editor.Selections())
	}
	h.tester.Type("!")
	h.pump()
	if got := tab.Editor.Buffer.String(); got != "alpha,!\nbeta,!\ngamma,\ndelta" {
		t.Fatalf("multi-cursor typing after line-start selection mismatch: %q", got)
	}
}
