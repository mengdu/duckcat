package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestColumnFontParameters(t *testing.T) {
	for _, font := range []string{"monospace", "system-ui", "sans-serif", "serif", "Menlo", "Courier New", "Menlo, monospace", "'Courier New', monospace", "PingFang SC"} {
		rule := parseColumnRender("Value:font(" + font + ")")
		if rule.Kind != renderFont || rule.Font != font || rule.Name != "Value" {
			t.Errorf("bad font rule: %+v", rule)
		}
	}
	for _, suffix := range []string{"font", "font()", "font(,)", "font(Menlo,)", "font('')", "font('Menlo)", "font(Menlo\n)", "font(foo(bar))"} {
		name := "Value:" + suffix
		if rule := parseColumnRender(name); rule.Kind != "" || rule.Name != name {
			t.Errorf("invalid font accepted: %q", suffix)
		}
	}
}

func TestColumnFontRendersMonospacedAndFallsBack(t *testing.T) {
	doc := &Document{State: &State{}, ID: "fonts"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{{Name: "Mono:font(monospace)", Type: "VARCHAR"}, {Name: "Fallback:font(Duckcat Missing Font, monospace)", Type: "VARCHAR"}, {Name: "Number:font(Menlo, monospace)", Type: "INTEGER"}},
		Data:   [][]any{{"iiii", "fallback iiii", 10001}, {"WWWW", "fallback WWWW", 11111}, {nil, "中文", nil}},
	})
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) {
		module.Palette = module.ResolvePalette(c.Theme().Dark)
		module.Palette.ApplyUI(c)
		module.View(c, doc)
	}, 900, 320)
	for _, pair := range [][2]string{{"iiii", "WWWW"}, {"fallback iiii", "fallback WWWW"}} {
		first, ok1 := tt.Find(pair[0])
		second, ok2 := tt.Find(pair[1])
		if !ok1 || !ok2 || math.Abs(float64(first.W-second.W)) > 0.5 {
			t.Fatalf("font was not monospaced for %v: %v, %v", pair, first, second)
		}
	}
	if !tt.HasText("Mono") || tt.HasText("Mono:font(monospace)") || !tt.HasText("(NULL)") || !tt.HasText("中文") {
		t.Fatal("font renderer lost header or cell content")
	}
	if doc.Columns[2].Align != ui.End {
		t.Fatal("numeric font column lost right alignment")
	}
	if err := tt.Click("10001"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "10001" {
		t.Fatalf("copy changed raw value: %q", tt.Clipboard())
	}
	doc.Sort = datagrid.SortState{Col: 2, Dir: datagrid.SortDesc}
	tt.Frame()
	if doc.QueryResult.Fields[0].Name != "Mono:font(monospace)" {
		t.Fatal("font renderer changed raw field name")
	}
	tt.SetDark(true)
	tt.Frame()
	tt.SetDark(false)
	tt.Frame()
	doc.Clear()
	tt.Frame()
}
