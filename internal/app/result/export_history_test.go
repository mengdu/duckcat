package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/db"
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

type exportHistoryHarness struct {
	module  *Module
	doc     *Document
	tester  *ui.Tester
	mu      sync.Mutex
	queue   []func()
	opened  []string
	reveals []string
}

func newExportHistoryHarness(t *testing.T, homeDir string, savePath *string) *exportHistoryHarness {
	t.Helper()
	h := &exportHistoryHarness{}
	doc := &Document{State: &State{}, ID: "hist-doc", Title: "Sales"}
	doc.SetResult(&db.QueryResult{
		SQL: "SELECT id, name, amount\nFROM sales\nORDER BY id;",
		Fields: []db.Field{
			{Name: "id", Type: "INTEGER"},
			{Name: "name", Type: "VARCHAR"},
			{Name: "amount", Type: "DOUBLE"},
		},
		Data: [][]any{
			{1, "alpha", 10.5},
			{2, "beta", 20.5},
			{3, "gamma", 30.5},
		},
	})
	h.doc = doc
	h.module = &Module{
		Host: &host.Host{
			HomeDir: homeDir,
			DispatchOverride: func(fn func()) {
				h.mu.Lock()
				h.queue = append(h.queue, fn)
				h.mu.Unlock()
			},
			SaveDialogOverride: func(opts mygo.SaveDialogOptions) (string, error) {
				if savePath != nil {
					return *savePath, nil
				}
				return "", nil
			},
			OpenPathOverride: func(path string) error {
				h.opened = append(h.opened, path)
				return nil
			},
			RevealPathOverride: func(path string) {
				h.reveals = append(h.reveals, path)
			},
		},
	}
	t.Cleanup(func() {
		h.module.FlushExportHistory()
	})
	h.tester = ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Box(c).Grow(1).MinHeight(0).Children(func() {
				h.module.View(c, h.doc)
			})
			h.module.StatusBarView(c, h.doc, nil)
		})
	}, 1000, 600)
	h.tester.Frame()
	return h
}

func (h *exportHistoryHarness) drain() bool {
	h.mu.Lock()
	items := h.queue
	h.queue = nil
	h.mu.Unlock()
	for _, fn := range items {
		fn()
	}
	return len(items) > 0
}

func (h *exportHistoryHarness) pump() {
	for h.drain() {
		h.tester.Frame()
	}
	h.tester.Frame()
	for h.drain() {
		h.tester.Frame()
	}
}

func (h *exportHistoryHarness) waitUntil(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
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

func TestExportHistoryFlowUnreadReadActionsAndClear(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "sales.xlsx")
	h := newExportHistoryHarness(t, dir, &outPath)

	// Initial state: no unread exports.
	if h.module.ExportHistory.HasUnread {
		t.Fatal("expected HasUnread false initially")
	}
	btnNode, ok := h.tester.Access("Export History")
	if !ok {
		t.Fatal("missing Export History button in footerbar")
	}
	if btnNode.Description != "Export History" {
		t.Fatalf("initial tooltip = %q, want %q", btnNode.Description, "Export History")
	}

	// Trigger XLSX export via Export & Copy menu.
	if err := h.tester.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if err := h.tester.Click("Export XLSX…"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, func() bool {
		return len(h.module.ExportHistory.Items) == 1 && h.module.ExportHistory.Items[0].Status == ExportStatusDone
	})
	h.pump()

	// Unread highlight active before clicking the footerbar button.
	if !h.module.ExportHistory.HasUnread || h.module.ExportHistory.UnreadFailed {
		t.Fatalf("expected HasUnread=true UnreadFailed=false, got unread=%v failed=%v",
			h.module.ExportHistory.HasUnread, h.module.ExportHistory.UnreadFailed)
	}
	rec := h.module.ExportHistory.Items[0]
	wantSQL := "SELECT id, name, amount\nFROM sales\nORDER BY id;"
	if rec.FileName != "sales.xlsx" || rec.Format != "xlsx" || rec.Size <= 0 || rec.Rows != 3 || rec.Cols != 3 || rec.SQL != wantSQL {
		t.Fatalf("unexpected export record: %+v", rec)
	}
	btnNode, ok = h.tester.Access("Export History")
	if !ok || btnNode.Description != "Export History (new)" {
		t.Fatalf("expected unread tooltip 'Export History (new)', ok=%v node=%+v", ok, btnNode)
	}

	// Clicking the footerbar button marks exports read and opens the Recent Exports popover.
	if err := h.tester.Click("Export History"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if h.module.ExportHistory.HasUnread || !h.module.ExportHistory.Open {
		t.Fatalf("expected read & open after click, unread=%v open=%v",
			h.module.ExportHistory.HasUnread, h.module.ExportHistory.Open)
	}
	btnNode, _ = h.tester.Access("Export History")
	if btnNode.Description != "Export History" {
		t.Fatalf("expected read tooltip 'Export History', got %q", btnNode.Description)
	}
	if !h.tester.HasText("Recent Exports") || !h.tester.HasText("sales.xlsx") {
		t.Fatalf("expected Recent Exports popover with sales.xlsx, texts=%v", h.tester.Texts())
	}
	if !h.tester.HasText("SELECT id, name, amount FROM sales ORDER BY id;") {
		t.Fatalf("expected compacted SQL preview in popover, texts=%v", h.tester.Texts())
	}

	// Hover entry row to reveal Copy SQL, Show in Folder & Open File buttons.
	entryRect, ok := h.tester.Find("Export entry sales.xlsx")
	if !ok {
		t.Fatal("missing Export entry row")
	}
	h.tester.Move(entryRect.X+20, entryRect.Y+entryRect.H/2)
	h.pump()

	if err := h.tester.Click("Copy SQL"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if got := h.tester.Clipboard(); got != wantSQL {
		t.Fatalf("copied SQL = %q, want %q", got, wantSQL)
	}
	if len(h.opened) != 0 {
		t.Fatalf("clicking Copy SQL should not trigger OpenPathOverride, opened=%v", h.opened)
	}

	h.tester.Move(entryRect.X+20, entryRect.Y+entryRect.H/2)
	h.pump()
	if err := h.tester.Click("Show in Folder"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if len(h.reveals) != 1 || h.reveals[0] != outPath {
		t.Fatalf("reveals = %v, want [%s]", h.reveals, outPath)
	}
	if len(h.opened) != 0 {
		t.Fatalf("clicking Show in Folder should not trigger OpenPathOverride, opened=%v", h.opened)
	}

	// Re-hover and click Open File.
	h.tester.Move(entryRect.X+20, entryRect.Y+entryRect.H/2)
	h.pump()
	if err := h.tester.Click("Open File"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if len(h.opened) != 1 || h.opened[0] != outPath {
		t.Fatalf("opened = %v, want [%s]", h.opened, outPath)
	}

	// Clear history.
	if err := h.tester.Click("Clear export history"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if len(h.module.ExportHistory.Items) != 0 {
		t.Fatalf("expected empty items after Clear, got %+v", h.module.ExportHistory.Items)
	}
	if !h.tester.HasText("No export history yet") {
		t.Fatalf("expected empty state message, texts=%v", h.tester.Texts())
	}
}

func TestExportHistoryDeletedFileDetection(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "deleted.csv")
	h := newExportHistoryHarness(t, dir, &outPath)

	if err := h.tester.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if err := h.tester.Click("Export CSV…"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, func() bool {
		return len(h.module.ExportHistory.Items) == 1 && h.module.ExportHistory.Items[0].Status == ExportStatusDone
	})

	// Delete file before opening popover.
	if err := os.Remove(outPath); err != nil {
		t.Fatal(err)
	}

	if err := h.tester.Click("Export History"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, func() bool {
		return h.module.ExportHistory.Items[0].Missing
	})
	h.pump()
	if !h.tester.HasText("Deleted") {
		t.Fatalf("expected 'Deleted' subtitle, texts=%v", h.tester.Texts())
	}

	// Also verify clicking Open File after deletion marks Missing and does not invoke OpenPathOverride.
	h.module.ExportHistory.Items[0].Missing = false
	h.pump()
	entryRect, ok := h.tester.Find("Export entry deleted.csv")
	if !ok {
		t.Fatal("missing entry row")
	}
	h.tester.ClickAt(entryRect.X+20, entryRect.Y+entryRect.H/2)
	h.pump()
	if !h.module.ExportHistory.Items[0].Missing {
		t.Fatal("expected Missing=true after clicking deleted file")
	}
	if len(h.opened) != 0 {
		t.Fatalf("expected deleted file not to call OpenPathOverride, got %v", h.opened)
	}

	// Deleted entry still allows copying its SQL on hover.
	h.tester.Move(entryRect.X+20, entryRect.Y+entryRect.H/2)
	h.pump()
	if err := h.tester.Click("Copy SQL"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if got := h.tester.Clipboard(); got != "SELECT id, name, amount\nFROM sales\nORDER BY id;" {
		t.Fatalf("copied SQL from deleted entry = %q", got)
	}
}

func TestExportHistoryFailedExport(t *testing.T) {
	dir := t.TempDir()
	// Using an existing directory path as file path causes os.Create to fail.
	badPath := dir
	h := newExportHistoryHarness(t, dir, &badPath)

	if err := h.tester.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if err := h.tester.Click("Export CSV…"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, func() bool {
		return len(h.module.ExportHistory.Items) == 1 && h.module.ExportHistory.Items[0].Status == ExportStatusFailed
	})
	h.pump()

	if !h.module.ExportHistory.HasUnread || !h.module.ExportHistory.UnreadFailed {
		t.Fatalf("expected HasUnread=true UnreadFailed=true, got unread=%v failed=%v",
			h.module.ExportHistory.HasUnread, h.module.ExportHistory.UnreadFailed)
	}

	if err := h.tester.Click("Export History"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if h.module.ExportHistory.HasUnread || h.module.ExportHistory.UnreadFailed {
		t.Fatal("expected unread state cleared on click")
	}
	foundFailed := false
	for _, txt := range h.tester.Texts() {
		if strings.HasPrefix(txt, "Failed · ") {
			foundFailed = true
			break
		}
	}
	if !foundFailed {
		t.Fatalf("expected Failed subtitle in popover, texts=%v", h.tester.Texts())
	}
}

func TestExportHistoryPersistenceAndRemoval(t *testing.T) {
	homeDir := t.TempDir()
	outPath := filepath.Join(homeDir, "persisted.csv")
	h := newExportHistoryHarness(t, homeDir, &outPath)

	if err := h.tester.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if err := h.tester.Click("Export CSV…"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, func() bool {
		return len(h.module.ExportHistory.Items) == 1 && h.module.ExportHistory.Items[0].Status == ExportStatusDone
	})
	h.module.FlushExportHistory()

	// Reload into a fresh Module pointing to the same HomeDir.
	reloaded := &Module{Host: &host.Host{HomeDir: homeDir}}
	reloaded.LoadExportHistory()
	if reloaded.ExportHistory.HasUnread {
		t.Fatal("expected reloaded history to have HasUnread=false")
	}
	if len(reloaded.ExportHistory.Items) != 1 {
		t.Fatalf("expected 1 reloaded record, got %d", len(reloaded.ExportHistory.Items))
	}
	got := reloaded.ExportHistory.Items[0]
	wantSQL := "SELECT id, name, amount\nFROM sales\nORDER BY id;"
	if got.FileName != "persisted.csv" || got.Path != outPath || got.Format != "csv" || got.Size <= 0 || got.Rows != 3 || got.Cols != 3 || got.SQL != wantSQL || got.Status != ExportStatusDone {
		t.Fatalf("unexpected reloaded record: %+v", got)
	}

	// Single-entry removal via hover button + Escape closes popover.
	secondPath := filepath.Join(homeDir, "second.json")
	outPath = secondPath
	if err := h.tester.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if err := h.tester.Click("Export JSON…"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, func() bool {
		return len(h.module.ExportHistory.Items) == 2 && h.module.ExportHistory.Items[0].Status == ExportStatusDone
	})

	if err := h.tester.Click("Export History"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	rowRect, ok := h.tester.Find("Export entry second.json")
	if !ok {
		t.Fatal("missing second.json entry")
	}
	h.tester.Move(rowRect.X+20, rowRect.Y+rowRect.H/2)
	h.pump()
	if err := h.tester.Click("Remove from History"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if len(h.module.ExportHistory.Items) != 1 || h.module.ExportHistory.Items[0].FileName != "persisted.csv" {
		t.Fatalf("expected only persisted.csv remaining, got %+v", h.module.ExportHistory.Items)
	}

	h.tester.Key(0, ui.KeyEscape)
	h.pump()
	if h.module.ExportHistory.Open {
		t.Fatal("expected Escape to close Export History popover")
	}

	// Clear and verify empty history persists across reload.
	h.module.ClearExportHistory()
	h.module.FlushExportHistory()
	reloaded2 := &Module{Host: &host.Host{HomeDir: homeDir}}
	reloaded2.LoadExportHistory()
	if len(reloaded2.ExportHistory.Items) != 0 {
		t.Fatalf("expected empty persisted history after clear, got %+v", reloaded2.ExportHistory.Items)
	}
}

func TestExportHistoryRunningProgressAndSpinRing(t *testing.T) {
	dir := t.TempDir()
	h := newExportHistoryHarness(t, dir, nil)
	outPath := filepath.Join(dir, "large.xlsx")

	h.module.beginExportRecord("run-1", outPath, "xlsx", "", 1000, 3)
	h.pump()

	if !h.module.ExportHistory.HasRunning() {
		t.Fatal("expected HasRunning=true")
	}
	btnNode, ok := h.tester.Access("Export History")
	if !ok || btnNode.Description != "Exporting…" {
		t.Fatalf("initial running tooltip = %q (ok=%v), want %q", btnNode.Description, ok, "Exporting…")
	}

	// Advance tester clock across frames to exercise dashed spin ring painting.
	h.tester.Advance(250 * time.Millisecond)
	h.tester.Frame()

	// Update progress to 450 / 1000.
	h.module.updateExportProgress("run-1", 450, 1000)
	h.pump()
	btnNode, _ = h.tester.Access("Export History")
	if want := "Exporting… 45% (450 / 1,000 rows)"; btnNode.Description != want {
		t.Fatalf("running 45%% tooltip = %q, want %q", btnNode.Description, want)
	}

	// Open popover while running and verify subtitle, spinning row icon, and empty-SQL omits Copy SQL.
	if err := h.tester.Click("Export History"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if !h.tester.HasText("Exporting… 45% · 450 / 1,000 rows") {
		t.Fatalf("expected 45%% subtitle in popover, texts=%v", h.tester.Texts())
	}
	entryRect, ok := h.tester.Find("Export entry large.xlsx")
	if !ok {
		t.Fatal("missing Export entry large.xlsx")
	}
	h.tester.Move(entryRect.X+20, entryRect.Y+entryRect.H/2)
	h.pump()
	if _, ok := h.tester.Find("Copy SQL"); ok {
		t.Fatal("expected Copy SQL button hidden when entry SQL is empty")
	}

	h.tester.Advance(250 * time.Millisecond)
	h.tester.Frame()

	// Update progress to 1000 / 1000 while still finalizing file write.
	h.module.updateExportProgress("run-1", 1000, 1000)
	h.pump()
	btnNode, _ = h.tester.Access("Export History")
	if want := "Exporting… Finalizing"; btnNode.Description != want {
		t.Fatalf("finalizing tooltip = %q, want %q", btnNode.Description, want)
	}
	if !h.tester.HasText("Finalizing…") {
		t.Fatalf("expected 'Finalizing…' subtitle in popover, texts=%v", h.tester.Texts())
	}

	// Close popover before finishing so completion marks unread.
	h.tester.Key(0, ui.KeyEscape)
	h.pump()

	if err := os.WriteFile(outPath, []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.module.finishExportRecord("run-1", outPath, "xlsx", "", 1000, 3, 2, nil)
	h.pump()

	if h.module.ExportHistory.HasRunning() {
		t.Fatal("expected HasRunning=false after finish")
	}
	if !h.module.ExportHistory.HasUnread {
		t.Fatal("expected HasUnread=true after background finish")
	}
	btnNode, _ = h.tester.Access("Export History")
	if btnNode.Description != "Export History (new)" {
		t.Fatalf("unread tooltip = %q, want %q", btnNode.Description, "Export History (new)")
	}

	if err := h.tester.Click("Export History"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if h.module.ExportHistory.HasUnread {
		t.Fatal("expected HasUnread=false after clicking button")
	}
	btnNode, _ = h.tester.Access("Export History")
	if btnNode.Description != "Export History" {
		t.Fatalf("read tooltip = %q, want %q", btnNode.Description, "Export History")
	}
}

func TestExportDialogRemembersLastDirAndExtension(t *testing.T) {
	homeDir := t.TempDir()
	dir1 := filepath.Join(homeDir, "exports-one")
	dir2 := filepath.Join(homeDir, "exports-two")
	if err := os.MkdirAll(dir1, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir2, 0o755); err != nil {
		t.Fatal(err)
	}

	var (
		mu          sync.Mutex
		nextOutPath = filepath.Join(dir1, "first.xlsx")
		gotOpts     mygo.SaveDialogOptions
	)
	h := newExportHistoryHarness(t, homeDir, nil)
	h.module.SaveDialogOverride = func(opts mygo.SaveDialogOptions) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		gotOpts = opts
		return nextOutPath, nil
	}

	// 1. Export first file to dir1 -> LastDir updates and persists.
	if err := h.tester.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if err := h.tester.Click("Export XLSX…"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, func() bool {
		return len(h.module.ExportHistory.Items) == 1 && h.module.ExportHistory.Items[0].Status == ExportStatusDone
	})
	if h.module.ExportHistory.LastDir != dir1 {
		t.Fatalf("LastDir = %q, want %q", h.module.ExportHistory.LastDir, dir1)
	}

	// 2. Second export opens in dir1 with full filename + extension.
	mu.Lock()
	nextOutPath = filepath.Join(dir1, "second.csv")
	mu.Unlock()
	if err := h.tester.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if err := h.tester.Click("Export CSV…"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, func() bool {
		return len(h.module.ExportHistory.Items) == 2 && h.module.ExportHistory.Items[0].Status == ExportStatusDone
	})

	mu.Lock()
	opts2 := gotOpts
	mu.Unlock()
	if wantDefault := filepath.Join(dir1, "Sales.csv"); opts2.DefaultPath != wantDefault {
		t.Fatalf("second export DefaultPath = %q, want %q", opts2.DefaultPath, wantDefault)
	}
	if !opts2.CreateDirectories {
		t.Fatal("expected CreateDirectories=true")
	}
	if len(opts2.Filters) != 1 || !slices.Equal(opts2.Filters[0].Extensions, []string{"csv"}) {
		t.Fatalf("unexpected Filters: %+v", opts2.Filters)
	}

	// 3. Clearing history keeps LastDir persisted across reload.
	h.module.ClearExportHistory()
	h.module.FlushExportHistory()
	reloaded := &Module{Host: &host.Host{HomeDir: homeDir}}
	reloaded.LoadExportHistory()
	if len(reloaded.ExportHistory.Items) != 0 {
		t.Fatalf("expected empty items after Clear, got %+v", reloaded.ExportHistory.Items)
	}
	if reloaded.ExportHistory.LastDir != dir1 {
		t.Fatalf("reloaded LastDir = %q, want %q", reloaded.ExportHistory.LastDir, dir1)
	}

	// 4. Removing dir1 falls back cleanly instead of pointing into a deleted folder.
	if err := os.RemoveAll(dir1); err != nil {
		t.Fatal(err)
	}
	fallbackPath := reloaded.defaultExportPath("Sales.xlsx")
	if filepath.Dir(fallbackPath) == dir1 || filepath.Base(fallbackPath) != "Sales.xlsx" {
		t.Fatalf("unexpected fallback defaultExportPath = %q", fallbackPath)
	}

	// 5. Missing extension returned from dialog gets the default extension appended.
	mu.Lock()
	nextOutPath = filepath.Join(dir2, "noext")
	mu.Unlock()
	if err := h.tester.Click("Export & Copy"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if err := h.tester.Click("Export XLSX…"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, func() bool {
		return len(h.module.ExportHistory.Items) == 1 && h.module.ExportHistory.Items[0].Status == ExportStatusDone
	})
	rec := h.module.ExportHistory.Items[0]
	wantAppended := filepath.Join(dir2, "noext.xlsx")
	if rec.Path != wantAppended || rec.FileName != "noext.xlsx" {
		t.Fatalf("recorded path/name = (%q, %q), want (%q, %q)", rec.Path, rec.FileName, wantAppended, "noext.xlsx")
	}
	if _, err := os.Stat(wantAppended); err != nil {
		t.Fatalf("expected appended file %q to exist: %v", wantAppended, err)
	}

	// 6. Sanitized default filenames.
	for _, tc := range []struct {
		title, ext, want string
	}{
		{"2026/09: Sales", ".xlsx", "2026_09_ Sales.xlsx"},
		{"", ".csv", "results.csv"},
		{"query.sql", ".sql", "query.sql"},
		{"...dot...", ".json", "dot.json"},
	} {
		if got := defaultExportFileName(tc.title, tc.ext); got != tc.want {
			t.Errorf("defaultExportFileName(%q, %q) = %q, want %q", tc.title, tc.ext, got, tc.want)
		}
	}
}
