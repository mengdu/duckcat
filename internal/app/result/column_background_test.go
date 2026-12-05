package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestColumnBackgroundParameters(t *testing.T) {
	for _, name := range []string{"State:bg", "State:bg()", "State:bg( )"} {
		rule := parseColumnRender(name)
		if rule.Kind != renderBG || rule.HasColor {
			t.Fatalf("expected automatic background: %+v", rule)
		}
	}
	for _, color := range []string{"red", "#f00", "#f008", "#ff0000", "#ff000080", "#00000000"} {
		rule := parseColumnRender("State:bg(" + color + ")")
		if rule.Kind != renderBG || !rule.HasColor {
			t.Fatalf("expected fixed background: %+v", rule)
		}
	}
	for _, name := range []string{"State:bg(bad)", "State:bg(#zzzzzz)", "State:bg(red,blue)", "State:bg(2)"} {
		if rule := parseColumnRender(name); rule.Kind != "" || rule.Name != name {
			t.Fatalf("invalid background accepted: %+v", rule)
		}
	}
}

func TestColumnBackgroundRendering(t *testing.T) {
	doc := &Document{State: &State{}, ID: "background"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{{Name: "State:bg", Type: "VARCHAR"}, {Name: "Group:bg(#2563eb)", Type: "VARCHAR"}, {Name: "Blank:bg()", Type: "VARCHAR"}, {Name: "Clear:bg(#00000000)", Type: "VARCHAR"}},
		Data:   [][]any{{"success", "fixed-a", nil, "transparent"}, {"pending", "fixed-b", "pending", "clear"}, {"failed", nil, "failed", "clear"}, {"success", "fixed-c", "success", "clear"}},
	})
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) {
		module.Palette = module.ResolvePalette(c.Theme().Dark)
		module.Palette.ApplyUI(c)
		module.View(c, doc)
	}, 900, 320)
	assertFixedPixel := func() {
		t.Helper()
		rect, ok := tt.Find("fixed-a")
		if !ok {
			t.Fatal("missing fixed-color cell")
		}
		pixel := tt.Image().RGBAAt(int(rect.X+2), int(rect.Y+1))
		if pixel.R != 37 || pixel.G != 99 || pixel.B != 235 {
			t.Fatalf("fixed background was not painted: %v", pixel)
		}
	}
	assertFixedPixel()
	colors := make(map[ui.Color]bool)
	for row := 0; row < 3; row++ {
		color, ok := doc.columnBackground(row, 0, false)
		if !ok {
			t.Fatal("missing automatic background")
		}
		colors[color] = true
	}
	if len(colors) != 3 {
		t.Fatal("automatic backgrounds collide")
	}
	first, _ := doc.columnBackground(0, 0, false)
	if repeat, _ := doc.columnBackground(3, 0, false); repeat != first {
		t.Fatal("equal content changed background")
	}
	if _, ok := doc.columnBackground(0, 2, false); ok {
		t.Fatal("NULL allocated an automatic background")
	}
	if color, ok := doc.columnBackground(2, 1, false); !ok || color != ui.Hex("#2563eb") {
		t.Fatal("fixed background was missing from NULL cell")
	}
	if color, ok := doc.columnBackground(0, 3, false); !ok || color.A != 0 {
		t.Fatal("transparent background became automatic")
	}
	if _, ok := doc.badgeColors[1]; ok {
		t.Fatal("fixed background allocated category colors")
	}
	if err := tt.Click("fixed-a"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "fixed-a" {
		t.Fatal("background rendering changed copied data")
	}
	doc.Grid.ClearSelection()
	doc.Sort = datagrid.SortState{Col: 0, Dir: datagrid.SortDesc}
	tt.Frame()
	for row, original := range doc.Rows {
		if doc.QueryResult.Data[original][0] == "success" {
			color, _ := doc.columnBackground(row, 0, false)
			if color != first {
				t.Fatal("sorting changed background")
			}
		}
	}
	module.OpenFind(doc, "fixed-a")
	tt.Frame()
	if !tt.HasText("1 of 1") {
		t.Fatal("custom background lost search matching")
	}
	module.CloseFind(nil, doc)
	doc.Grid.ClearSelection()
	tt.Frame()
	tt.SetDark(true)
	tt.Frame()
	assertFixedPixel()
	tt.SetDark(false)
	tt.Frame()
	assertFixedPixel()
	doc.Clear()
	tt.Frame()
	if _, ok := doc.columnBackground(0, 0, false); ok {
		t.Fatal("clear retained background")
	}
}

func TestFixedBackgroundTextContrast(t *testing.T) {
	for _, tc := range []struct{ background, text string }{{"#000000", "#ffffff"}, {"#ffffff", "#000000"}, {"#2563eb", "#ffffff"}, {"#ffff00", "#000000"}} {
		if actual := backgroundTextColor(ui.Hex(tc.background)); actual != ui.Hex(tc.text) {
			t.Errorf("wrong text for %s: %+v", tc.background, actual)
		}
	}
}
