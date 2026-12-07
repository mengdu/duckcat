package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/db"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestResultHeaderSummary(t *testing.T) {
	for _, tc := range []struct {
		name   string
		rows   int
		cols   int
		usedMs int
		want   string
	}{
		{
			name:   "ten thousand rows",
			rows:   10000,
			cols:   17,
			usedMs: 41,
			want:   "10,000 rows, 17 columns returned in 0.041s",
		},
		{
			name:   "multi thousand rows and cols",
			rows:   1234567,
			cols:   1234,
			usedMs: 1250,
			want:   "1,234,567 rows, 1,234 columns returned in 1.250s",
		},
		{
			name:   "zero counts",
			rows:   0,
			cols:   0,
			usedMs: 0,
			want:   "0 rows, 0 columns returned in 0.000s",
		},
		{
			name:   "boundary below and at thousand",
			rows:   999,
			cols:   1000,
			usedMs: 5,
			want:   "999 rows, 1,000 columns returned in 0.005s",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &Document{State: &State{}, ID: "header-summary"}
			doc.SetResult(&db.QueryResult{
				Fields: make([]db.Field, tc.cols),
				Data:   make([][]any, tc.rows),
				Used:   tc.usedMs,
			})
			module := &Module{Host: &host.Host{}}
			tt := ui.NewTester(func(c *ui.Context) { module.resultHeaderView(c, doc) }, 900, 80)
			tt.Frame()
			if !tt.HasText(tc.want) {
				t.Fatalf("expected summary text %q", tc.want)
			}
		})
	}
}

func TestStatusBarZoomIndicator(t *testing.T) {
	doc := &Document{State: &State{}, ID: "status-zoom"}
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Box(c).Grow(1).MinHeight(0)
			module.StatusBarView(c, doc, nil)
		})
	}, 900, 500)
	tt.Frame()

	if _, ok := tt.Find("Zoom level"); ok {
		t.Fatal("expected Zoom level button hidden at default 100% zoom")
	}

	module.SetZoom(1.25)
	tt.Frame()
	if _, ok := tt.Find("Zoom level"); !ok {
		t.Fatal("expected Zoom level button visible at 125% zoom")
	}
	if !tt.HasText("125%") {
		t.Fatal("expected 125% text in status bar")
	}

	if err := tt.Click("Zoom level"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	checked125, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "125%")
	if !ok || !checked125.Checked {
		t.Fatalf("expected 125%% menu item checked, ok=%v item=%+v", ok, checked125)
	}
	item100, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "100%")
	if !ok || item100.Checked {
		t.Fatalf("expected 100%% menu item unchecked, ok=%v item=%+v", ok, item100)
	}

	if err := tt.Click("75%"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := module.CurrentZoom(); got != 0.75 {
		t.Fatalf("CurrentZoom() = %v, want 0.75", got)
	}
	if !tt.HasText("75%") {
		t.Fatal("expected 75% text in status bar")
	}

	if err := tt.Click("Zoom level"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("100%"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()

	if got := module.CurrentZoom(); got != 1 {
		t.Fatalf("CurrentZoom() after reset = %v, want 1", got)
	}
	if _, ok := tt.Find("Zoom level"); ok {
		t.Fatal("expected Zoom level button hidden after resetting to 100%")
	}

	module.SetZoom(0.9)
	tt.Frame()
	if _, ok := tt.Find("Zoom level"); !ok {
		t.Fatal("expected Zoom level button to reappear at 90% zoom")
	}
	if !tt.HasText("90%") {
		t.Fatal("expected 90% text in status bar")
	}
}

func TestStatusBarSQLCopyOnHover(t *testing.T) {
	for _, tc := range []struct {
		name  string
		sql   string
		short bool
	}{
		{
			name:  "short multiline sql",
			sql:   "SELECT\n  1;",
			short: true,
		},
		{
			name: "long truncated sql",
			sql:  strings.Repeat("SELECT 'value' || ", 20) + "'end'",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &Document{State: &State{}, ID: "status-sql-copy"}
			doc.SetResult(&db.QueryResult{SQL: tc.sql})
			module := &Module{Host: &host.Host{}}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Children(func() {
					ui.Box(c).Grow(1).MinHeight(0)
					module.StatusBarView(c, doc, func() {
						ui.Text(c, "Trailing").FontSize(11).Label("Trailing marker")
					})
				})
			}, 900, 120)
			tt.Frame()

			if _, ok := tt.Find("Copy SQL"); ok {
				t.Fatal("expected Copy SQL button hidden before hover")
			}

			sqlRect, ok := tt.Find("Executed SQL")
			if !ok {
				t.Fatal("Executed SQL element not found")
			}
			trailingRect, ok := tt.Find("Trailing marker")
			if !ok {
				t.Fatal("Trailing marker element not found")
			}

			// Clicking the SQL text itself should not copy.
			tt.ClickAt(sqlRect.X+10, sqlRect.Y+sqlRect.H/2)
			tt.Frame()
			if got := tt.Clipboard(); got != "" {
				t.Fatalf("expected clicking SQL text not to copy, got %q", got)
			}

			// Hovering the SQL row reveals Copy SQL at the trailing edge.
			tt.Move(sqlRect.X+10, sqlRect.Y+sqlRect.H/2)
			tt.Frame()
			copyRect, ok := tt.Find("Copy SQL")
			if !ok {
				t.Fatal("expected Copy SQL button visible on hover")
			}
			if copyRect.X <= sqlRect.X {
				t.Fatalf("expected Copy SQL (%+v) to sit right of SQL start (%+v)", copyRect, sqlRect)
			}
			if copyRect.X+copyRect.W > trailingRect.X {
				t.Fatalf("Copy SQL (%+v) overlaps trailing marker (%+v)", copyRect, trailingRect)
			}
			if tc.short && copyRect.X >= 200 {
				t.Fatalf("expected Copy SQL close to short SQL text, got x=%.1f", copyRect.X)
			}

			// Moving pointer onto Copy SQL keeps it visible.
			tt.Move(copyRect.X+copyRect.W/2, copyRect.Y+copyRect.H/2)
			tt.Frame()
			if _, ok := tt.Find("Copy SQL"); !ok {
				t.Fatal("expected Copy SQL button to remain visible while hovered")
			}

			if err := tt.Click("Copy SQL"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if got := tt.Clipboard(); got != tc.sql {
				t.Fatalf("copied SQL = %q, want %q", got, tc.sql)
			}

			// Moving pointer away hides Copy SQL again.
			tt.Move(0, 0)
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("Copy SQL"); ok {
				t.Fatal("expected Copy SQL button hidden after pointer leaves")
			}
		})
	}
}
