package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuri/excelize/v2"
)

func TestExportXLSXFromMenu(t *testing.T) {
	t.Run("exports sorted rows with raw headers and borders", func(t *testing.T) {
		doc := &Document{State: &State{}, ID: "xlsx-export", Title: "Sales Report"}
		doc.SetResult(&db.QueryResult{
			Fields: []db.Field{
				{Name: "ID", Type: "INTEGER"},
				{Name: "Name:font(monospace)", Type: "VARCHAR"},
				{Name: "Amount", Type: "DOUBLE"},
			},
			Data: [][]any{
				{10, "alpha", 12.5},
				{30, "gamma", nil},
				{20, "beta", 99.75},
			},
		})
		doc.Sort = datagrid.SortState{Col: 0, Dir: datagrid.SortDesc}

		dir := t.TempDir()
		outPath := filepath.Join(dir, "sales.xlsx")

		var (
			mu       sync.Mutex
			queue    []func()
			gotOpts  mygo.SaveDialogOptions
			gotSaved bool
		)
		module := &Module{Host: &host.Host{
			DispatchOverride: func(fn func()) {
				mu.Lock()
				queue = append(queue, fn)
				mu.Unlock()
			},
			SaveDialogOverride: func(opts mygo.SaveDialogOptions) (string, error) {
				mu.Lock()
				gotOpts = opts
				gotSaved = true
				mu.Unlock()
				return outPath, nil
			},
		}}

		drain := func() {
			mu.Lock()
			items := queue
			queue = nil
			mu.Unlock()
			for _, fn := range items {
				fn()
			}
		}

		tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 350)
		tt.Frame()

		if err := tt.Click("Export & Copy"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("Export XLSX…"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			drain()
			if module.ToastPending != "" {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		drain()

		if !gotSaved {
			t.Fatal("expected SaveDialogOverride to be called")
		}
		if filepath.Base(gotOpts.DefaultPath) != "Sales Report.xlsx" {
			t.Fatalf("DefaultPath base = %q, want %q", filepath.Base(gotOpts.DefaultPath), "Sales Report.xlsx")
		}
		if !gotOpts.CreateDirectories {
			t.Fatal("expected CreateDirectories=true")
		}
		if len(gotOpts.Filters) != 1 || !slices.Equal(gotOpts.Filters[0].Extensions, []string{"xlsx"}) {
			t.Fatalf("unexpected dialog Filters: %+v", gotOpts.Filters)
		}
		if wantToast := "Exported to " + outPath; module.ToastPending != wantToast {
			t.Fatalf("ToastPending = %q, want %q", module.ToastPending, wantToast)
		}

		f, err := excelize.OpenFile(outPath)
		if err != nil {
			t.Fatalf("OpenFile failed: %v", err)
		}
		defer func() { _ = f.Close() }()

		rows, err := f.GetRows("Sales Report")
		if err != nil {
			t.Fatalf("GetRows failed: %v", err)
		}
		wantRows := [][]string{
			{"ID", "Name:font(monospace)", "Amount"},
			{"30", "gamma"},
			{"20", "beta", "99.75"},
			{"10", "alpha", "12.5"},
		}
		if !slices.EqualFunc(rows, wantRows, slices.Equal) {
			t.Fatalf("exported rows = %v, want %v", rows, wantRows)
		}

		for _, ref := range []string{"A1", "A2", "C2"} {
			sid, err := f.GetCellStyle("Sales Report", ref)
			if err != nil || sid == 0 {
				t.Fatalf("expected non-zero style on %s, sid=%d err=%v", ref, sid, err)
			}
			st, err := f.GetStyle(sid)
			if err != nil {
				t.Fatal(err)
			}
			if len(st.Border) != 4 {
				t.Fatalf("expected 4 borders on %s, got %+v", ref, st.Border)
			}
		}
	})

	t.Run("canceled dialog skips file creation and toast", func(t *testing.T) {
		doc := &Document{State: &State{}, ID: "xlsx-cancel", Title: "Canceled"}
		doc.SetResult(&db.QueryResult{
			Fields: []db.Field{{Name: "a", Type: "INTEGER"}},
			Data:   [][]any{{1}},
		})

		dir := t.TempDir()
		done := make(chan struct{}, 1)
		module := &Module{Host: &host.Host{
			DispatchOverride: func(fn func()) {
				fn()
			},
			SaveDialogOverride: func(opts mygo.SaveDialogOptions) (string, error) {
				close(done)
				return "", nil
			},
		}}

		tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 900, 350)
		tt.Frame()
		if err := tt.Click("Export & Copy"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("Export XLSX…"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for canceled dialog")
		}
		time.Sleep(20 * time.Millisecond)

		if module.ToastPending != "" {
			t.Fatalf("expected empty ToastPending on cancel, got %q", module.ToastPending)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("expected no files written on cancel, got %v", entries)
		}
	})
}
