package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestColumnNumberFormatting(t *testing.T) {
	for _, tc := range []struct {
		value     any
		precision int
		want      string
	}{
		{int64(9007199254740993), -1, "9,007,199,254,740,993"},
		{"1234567.895", 2, "1,234,567.90"}, {"-1234567.895", 2, "-1,234,567.90"},
		{"1234.500", -1, "1,234.500"}, {"1234.5", 0, "1,235"},
		{"1.234e6", -1, "1,234,000"}, {".005", 2, "0.01"},
	} {
		got, ok := formatColumnNumber(tc.value, "", tc.precision)
		if !ok || got != tc.want {
			t.Errorf("format %v: %q (%v), want %q", tc.value, got, ok, tc.want)
		}
	}
	for _, value := range []any{nil, true, "NaN", "Infinity", "bad", "1/2", "1e999999"} {
		if _, ok := formatColumnNumber(value, "", 2); ok {
			t.Errorf("invalid number accepted: %v", value)
		}
	}
}

func TestColumnColorParameters(t *testing.T) {
	for _, name := range []string{"name:color", "name:color()", "name:color( )"} {
		rule := parseColumnRender(name)
		if rule.Kind != renderColor || rule.HasColor {
			t.Errorf("expected automatic text color: %+v", rule)
		}
	}
	for _, value := range []string{"#f00", "#f008", "#ff0000", "#ff000080", "red"} {
		rule := parseColumnRender("name:color(" + value + ")")
		if rule.Kind != renderColor || !rule.HasColor || rule.Color.R != 255 || rule.Color.G != 0 || rule.Color.B != 0 {
			t.Errorf("bad color: %+v", rule)
		}
	}
	for _, value := range []string{"#zzzzzz", "#ff", "#fffff", "#123456789", "unknown", "red,blue", "#+ff"} {
		if rule := parseColumnRender("name:color(" + value + ")"); rule.Kind != "" {
			t.Errorf("invalid color accepted: %s", value)
		}
	}
}

func TestAutomaticColumnTextColors(t *testing.T) {
	doc := &Document{State: &State{}, ID: "text-colors"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{{Name: "State:color", Type: "VARCHAR"}, {Name: "Fixed:color(#00ff00)", Type: "VARCHAR"}},
		Data:   [][]any{{"success", "fixed"}, {"pending", "fixed"}, {"failed", "fixed"}, {"success", "fixed"}, {nil, nil}},
	})
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) {
		module.Palette = module.ResolvePalette(c.Theme().Dark)
		module.Palette.ApplyUI(c)
		module.View(c, doc)
	}, 600, 300)
	if len(doc.badgeColors[0].values) != 3 {
		t.Fatal("automatic text colors did not use category allocation")
	}
	if _, ok := doc.badgeColors[1]; ok {
		t.Fatal("specified text color used category allocation")
	}
	before := make(map[string]ui.Color)
	unique := make(map[ui.Color]bool)
	for _, value := range []string{"success", "pending", "failed"} {
		before[value] = doc.badgeColor(0, value, false)
		unique[before[value]] = true
	}
	if len(unique) != 3 {
		t.Fatal("different values share text colors")
	}
	if !tt.HasText("State") || tt.HasText("State:color") || !tt.HasText("(NULL)") {
		t.Fatal("automatic color lost header or NULL display")
	}
	if err := tt.Click("pending"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "pending" {
		t.Fatal("color changed copied content")
	}
	doc.Sort = datagrid.SortState{Col: 0, Dir: datagrid.SortDesc}
	tt.Frame()
	tt.SetDark(true)
	tt.Frame()
	tt.SetDark(false)
	tt.Frame()
	for value, color := range before {
		if doc.badgeColor(0, value, false) != color {
			t.Fatal("sorting or theme switching reassigned colors")
		}
	}
	doc.Clear()
	tt.Frame()
	if len(doc.badgeColors) != 0 {
		t.Fatal("clear retained color assignments")
	}
}

func TestNewColumnRenderersUI(t *testing.T) {
	reference := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	data := &db.QueryResult{
		Fields: []db.Field{{Name: "Value:bgProgress(100)", Type: "DOUBLE"}, {Name: "Name:color(#ff0000)", Type: "VARCHAR"}, {Name: "Created:relativeTime", Type: "TIMESTAMPTZ"}, {Name: "Count:number", Type: "BIGINT"}, {Name: "Amount:number(2)", Type: "VARCHAR"}, {Name: "Details:json", Type: "VARCHAR"}},
		Data:   [][]any{{25.0, "red text", reference.Add(-time.Hour), int64(9007199254740993), "1234567.895", `{"a":1}`}, {"bad", "other", reference.Add(48 * time.Hour), nil, "bad", `{}`}},
	}
	doc := &Document{State: &State{}, ID: "new-renderers"}
	doc.SetResult(data)
	doc.receivedAt = reference
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) {
		module.Palette = module.ResolvePalette(c.Theme().Dark)
		module.Palette.ApplyUI(c)
		module.View(c, doc)
	}, 1600, 400)
	for _, text := range []string{"Value", "red text", "1 hour ago", "in 2 days", "9,007,199,254,740,993", "1,234,567.90", "Details:json", `{"a":1}`, "bad"} {
		if !tt.HasText(text) {
			t.Errorf("missing %q: %v", text, tt.Texts())
		}
	}
	if err := tt.Click(`{"a":1}`); err != nil {
		t.Fatal(err)
	}
	if module.Inspector.Open {
		t.Fatal("removed JSON alias opened inspector on single click")
	}
	tt.Advance(2 * time.Hour)
	if !tt.HasText("1 hour ago") || !doc.receivedAt.Equal(reference) {
		t.Fatal("relative time refreshed after the result arrived")
	}
	tt.SetDark(true)
	tt.Frame()
	tt.SetDark(false)
	tt.Frame()
	queryStarted := time.Now()
	doc.SetResult(data)
	if doc.receivedAt.Before(queryStarted) || doc.receivedAt.Equal(reference) {
		t.Fatal("new query did not capture a new reference time")
	}
	doc.receivedAt = reference.Add(2 * time.Hour)
	tt.Frame()
	if !tt.HasText("3 hours ago") {
		t.Fatal("replacement result reused old relative time")
	}
	doc.Clear()
	tt.Frame()
	if !doc.receivedAt.IsZero() {
		t.Fatal("clear retained result time")
	}
}

func TestRelativeTimeInputs(t *testing.T) {
	reference := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		value any
		want  string
	}{
		{"2026-12-05T11:00:00Z", "1 hour ago"},
		{"2026-12-05 20:00:00+09:00", "1 hour ago"},
		{"2026-12-05 11:59:30", "30 seconds ago"},
		{"2026-12-04", "1 day ago"}, {reference, "just now"},
		{reference.AddDate(-500, 0, 0), "500 years ago"},
	} {
		got, ok := formatColumnRelativeTime(tc.value, reference)
		if !ok || got != tc.want {
			t.Errorf("%v: got %q, want %q", tc.value, got, tc.want)
		}
	}
	for _, value := range []any{"bad", nil, 123, time.Time{}} {
		if _, ok := formatColumnRelativeTime(value, reference); ok {
			t.Errorf("invalid time accepted: %v", value)
		}
	}
}
