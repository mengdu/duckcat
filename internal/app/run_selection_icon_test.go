package app

import (
	"bytes"
	"duckcat/internal/app/savedquery"
	"duckcat/internal/components/lucide"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRunButtonIndicatesSelection(t *testing.T) {
	if unsupported := lucide.IconPlaySelection.Unsupported(); len(unsupported) != 0 {
		t.Fatalf("IconPlaySelection has unsupported SVG features: %v", unsupported)
	}

	h := newTestHarness(t, savedquery.Panel{
		Title:    "Run Sel",
		Database: "duckcat",
		Schema:   "main",
		Content:  "SELECT 1;\nSELECT 2;",
	})
	tab := h.app.Query.ActiveTab()
	if tab == nil || tab.Editor == nil {
		t.Fatal("missing active query tab or editor")
	}

	snapshotRect := func(r ui.Rect) []byte {
		img := h.tester.Image()
		x0 := max(0, int(r.X))
		y0 := max(0, int(r.Y))
		x1 := min(img.Bounds().Max.X, int(r.X+r.W))
		y1 := min(img.Bounds().Max.Y, int(r.Y+r.H))
		var out []byte
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				c := img.RGBAAt(x, y)
				out = append(out, c.R, c.G, c.B, c.A)
			}
		}
		return out
	}

	focusEditorClean := func() {
		if err := h.tester.Click("SQL editor Run Sel"); err != nil {
			t.Fatalf("click SQL editor: %v", err)
		}
		h.tester.Move(0, 0)
		h.pump()
	}

	// 1. No selection: IconPlay + "Run Selection or All (⌘R)" tooltip.
	focusEditorClean()
	runRect0, ok := h.tester.Find("Run")
	if !ok {
		t.Fatal("missing Run button")
	}
	stopRect0, ok := h.tester.Find("Stop")
	if !ok {
		t.Fatal("missing Stop button")
	}
	idlePixels := snapshotRect(runRect0)

	h.tester.Move(runRect0.X+runRect0.W/2, runRect0.Y+runRect0.H/2)
	h.tester.Advance(time.Second)
	if !h.tester.HasText("Run Selection or All (⌘R)") {
		t.Fatalf("expected default Run tooltip, texts=%v", h.tester.Texts())
	}

	// 2. Non-empty selection: IconPlaySelection + "Run Selection (⌘R)" tooltip, button size unchanged.
	focusEditorClean()
	tab.Editor.Select(10, 19) // "SELECT 2;"
	h.pump()

	runRect1, ok := h.tester.Find("Run")
	if !ok {
		t.Fatal("missing Run button with selection")
	}
	stopRect1, ok := h.tester.Find("Stop")
	if !ok {
		t.Fatal("missing Stop button with selection")
	}
	if runRect1 != runRect0 || stopRect1 != stopRect0 {
		t.Fatalf("toolbar shifted on selection: run %+v->%+v stop %+v->%+v", runRect0, runRect1, stopRect0, stopRect1)
	}
	selPixels := snapshotRect(runRect1)
	if bytes.Equal(selPixels, idlePixels) {
		t.Fatal("expected Run button icon pixels to change when editor has a selection")
	}

	h.tester.Move(runRect1.X+runRect1.W/2, runRect1.Y+runRect1.H/2)
	h.tester.Advance(time.Second)
	if !h.tester.HasText("Run Selection (⌘R)") {
		t.Fatalf("expected Run Selection tooltip, texts=%v", h.tester.Texts())
	}
	if h.tester.HasText("Run Selection or All (⌘R)") {
		t.Fatal("unexpected default Run tooltip while selection is active")
	}

	if err := h.tester.Click("Run"); err != nil {
		t.Fatalf("click Run: %v", err)
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		return !tab.Querying && tab.QueryResult != nil
	})
	if tab.QueryResult.SQL != "SELECT 2;" {
		t.Fatalf("expected Run button to execute selected SQL %q, got %q", "SELECT 2;", tab.QueryResult.SQL)
	}

	// 3. Selection cleared: icon and tooltip revert cleanly.
	focusEditorClean()
	tab.Editor.Select(0, 0)
	h.pump()

	runRect2, ok := h.tester.Find("Run")
	if !ok {
		t.Fatal("missing Run button after clearing selection")
	}
	clearedPixels := snapshotRect(runRect2)
	if !bytes.Equal(clearedPixels, idlePixels) {
		t.Fatal("expected Run button icon pixels to revert after clearing selection")
	}

	h.tester.Move(runRect2.X+runRect2.W/2, runRect2.Y+runRect2.H/2)
	h.tester.Advance(time.Second)
	if !h.tester.HasText("Run Selection or All (⌘R)") {
		t.Fatalf("expected default Run tooltip after clearing selection, texts=%v", h.tester.Texts())
	}
}
