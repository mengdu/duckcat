package app

import (
	"duckcat/internal/app/savedquery"
	"math"
	"testing"
	"time"
)

func TestPerTabQueryLayoutToggleAndResize(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{Title: "Layout", Content: "SELECT 1 AS id"})
	tab := h.app.Query.ActiveTab()
	if tab.SideBySide {
		t.Fatal("new tab should use stacked layout")
	}
	assertLayout := func(sideBySide bool) {
		t.Helper()
		h.pump()
		ed, ok1 := h.tester.Find("Query editor pane")
		res, ok2 := h.tester.Find("Query results pane")
		status, ok3 := h.tester.Find("Results status bar")
		if !ok1 || !ok2 || !ok3 {
			t.Fatal("missing workspace panes or status bar")
		}
		if sideBySide {
			if ed.Y != res.Y || ed.H != res.H || math.Abs(float64(ed.X+ed.W-res.X)) > 1 {
				t.Fatalf("invalid side-by-side layout: editor=%+v results=%+v", ed, res)
			}
		} else if ed.X != res.X || ed.W != res.W || math.Abs(float64(ed.Y+ed.H-res.Y)) > 1 {
			t.Fatalf("invalid stacked layout: editor=%+v results=%+v", ed, res)
		}
		if status.X != ed.X || status.X+status.W != res.X+res.W || status.Y != res.Y+res.H {
			t.Fatalf("footer should span both panes: editor=%+v results=%+v status=%+v", ed, res, status)
		}
	}
	assertLayout(false)
	if err := h.tester.Click("Run"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, 3*time.Second, func() bool { return !tab.Querying && tab.QueryResult != nil })
	result := tab.QueryResult
	for _, sideBySide := range []bool{true, false} {
		label := "Switch to side-by-side layout"
		if !sideBySide {
			label = "Switch to stacked layout"
		}
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		assertLayout(sideBySide)
		grip, ok := h.tester.Find("Resize results pane")
		if !ok {
			t.Fatal("missing splitter")
		}
		x, y := grip.X+grip.W/2, grip.Y+grip.H/2
		dx, dy := float32(0), float32(40)
		if sideBySide {
			dx, dy = 40, 0
		}
		before := tab.SplitPercent
		h.tester.Press(x, y)
		h.tester.Move(x+dx, y+dy)
		h.tester.Release(x+dx, y+dy)
		h.pump()
		if tab.SplitPercent <= before {
			t.Fatalf("splitter did not resize layout %v: before=%v after=%v", sideBySide, before, tab.SplitPercent)
		}
		assertLayout(sideBySide)
		grip, _ = h.tester.Find("Resize results pane")
		h.tester.Advance(time.Second)
		x, y = grip.X+grip.W/2, grip.Y+grip.H/2
		h.tester.ClickAt(x, y)
		h.tester.ClickAt(x, y)
		h.pump()
		if tab.SplitPercent != 50 {
			t.Fatalf("double click should reset split: %v", tab.SplitPercent)
		}
	}
	if err := h.tester.Click("Switch to side-by-side layout"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	other := h.app.Query.NewScratchpadTab("", "", "SELECT 2", false)
	assertLayout(false)
	if other.SideBySide {
		t.Fatal("new tab inherited another tab's layout")
	}
	h.app.Query.SetActiveTab(tab.ID)
	assertLayout(true)
	if tab.QueryResult != result {
		t.Fatal("switching layout changed query results")
	}
	if tab.Editor.Buffer.String() != "SELECT 1 AS id" {
		t.Fatal("switching layout changed editor content")
	}
	for range 3 {
		h.pump()
	}
	assertLayout(true)
	for _, dark := range []bool{true, false} {
		h.app.Config.Appearance.Appearance = "light"
		if dark {
			h.app.Config.Appearance.Appearance = "dark"
		}
		h.tester.SetDark(dark)
		h.tester.Advance(time.Second)
		assertLayout(true)
	}
}
