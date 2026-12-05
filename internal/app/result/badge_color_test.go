package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBadgePaletteResolvesCollisions(t *testing.T) {
	var state State
	var labels []string
	// Force all values into the same initial slot to exercise collision
	// handling independently of whichever words happen to hash together.
	for i := 0; len(labels) < 16; i++ {
		label := fmt.Sprintf("category-%d", i)
		if badgeHash(label)%16 == 0 {
			labels = append(labels, label)
		}
	}
	assigned := make(map[ui.Color]string)
	before := make(map[string]ui.Color)
	for _, label := range labels {
		color := state.badgeColor(0, label, false)
		if previous, ok := assigned[color]; ok {
			t.Fatalf("%s and %s share a color", previous, label)
		}
		assigned[color], before[label] = label, color
	}
	for i := len(labels) - 1; i >= 0; i-- {
		if got := state.badgeColor(0, labels[i], false); got != before[labels[i]] {
			t.Fatal("reordered values changed colors")
		}
	}
	// Another column has its own allocation and cannot change this column.
	state.badgeColor(1, labels[1], false)
	if got := state.badgeColor(1, labels[0], false); got == before[labels[0]] {
		t.Fatal("columns shared color allocation")
	}
	if state.badgeColor(0, labels[0], false) != before[labels[0]] {
		t.Fatal("another column changed existing colors")
	}
}

func TestBadgeGeneratedColorsAreStableAndBounded(t *testing.T) {
	var state State
	for i := 0; i < 16; i++ {
		state.badgeColor(0, fmt.Sprint(i), false)
	}
	colors := make(map[ui.Color]bool)
	for i := 16; i < 1016; i++ {
		text := fmt.Sprintf("user_%d", i)
		first := state.badgeColor(0, text, false)
		colors[first] = true
		state.badgeColor(0, text, true)
		if state.badgeColor(0, text, false) != first {
			t.Fatal("theme switching changed base color")
		}
	}
	if len(colors) < 900 {
		t.Fatalf("generated colors still cluster: %d colors for 1000 IDs", len(colors))
	}
	if len(state.badgeColors[0].values) != 16 {
		t.Fatal("high-cardinality values grew the allocation cache")
	}
}

func TestBadgeColorsSurviveResultNavigation(t *testing.T) {
	doc := &Document{State: &State{}, ID: "badge-test"}
	result := &db.QueryResult{Fields: []db.Field{{Name: "status:badge", Type: "VARCHAR"}, {Name: "labels:tags", Type: "VARCHAR[]"}}}
	statuses := []string{"success", "pending", "failed"}
	for i := 0; i < 600; i++ {
		result.Data = append(result.Data, []any{statuses[i%3], []any{statuses[i%3], "other"}})
	}
	doc.SetResult(result)
	module := &Module{Host: &host.Host{}}
	tt := ui.NewTester(func(c *ui.Context) { module.Palette = module.ResolvePalette(c.Theme().Dark); module.View(c, doc) }, 640, 360)
	tt.Frame()
	before := make(map[string]ui.Color)
	unique := make(map[ui.Color]bool)
	for _, text := range statuses {
		before[text] = doc.badgeColor(0, text, false)
		unique[before[text]] = true
	}
	if len(unique) != 3 {
		t.Fatal("success, pending and failed still share colors")
	}
	if len(doc.badgeColors[1].values) != 4 {
		t.Fatal("tags did not use per-column allocation")
	}
	doc.Grid.EnsureVisible(500, 0)
	tt.Frame()
	doc.Sort = datagrid.SortState{Col: 0, Dir: datagrid.SortDesc}
	tt.Frame()
	module.OpenFind(doc, "pending")
	tt.Frame()
	tt.SetDark(true)
	tt.Frame()
	tt.SetDark(false)
	tt.Frame()
	for _, text := range statuses {
		if doc.badgeColor(0, text, false) != before[text] {
			t.Fatalf("navigation changed %s", text)
		}
	}
	doc.SetResult(result)
	if len(doc.badgeColors) != 0 {
		t.Fatal("replacement result retained old allocations")
	}
	tt.Frame()
	doc.Clear()
	tt.Frame()
	if len(doc.badgeColors) != 0 {
		t.Fatal("clearing result retained allocations")
	}
}
