package app

import (
	"duckcat/internal/app/savedquery"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSQLKeywordCaseTogglePersistsWithQuery(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{Title: "Keyword Case", Database: "duckcat", Schema: "main"})
	tab := h.app.Query.ActiveTab()
	if tab.UppercaseKeywords || tab.Dirty() {
		t.Fatal("existing queries without a case preference should default to lowercase")
	}
	stop, ok := h.tester.Find("Stop")
	if !ok {
		t.Fatal("missing Stop button")
	}
	button, ok := h.tester.Find("Toggle SQL keyword case")
	if !ok || button.X < stop.X+stop.W || button.Y != stop.Y {
		t.Fatalf("keyword case button should be immediately after Stop: stop=%+v button=%+v", stop, button)
	}
	if err := h.tester.Click("Toggle SQL keyword case"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if !tab.UppercaseKeywords || !tab.Dirty() || tab.Editor.Buffer.String() != "" {
		t.Fatal("case toggle did not update the query preference")
	}
	if err := h.tester.Click("SQL editor Keyword Case"); err != nil {
		t.Fatal(err)
	}
	h.tester.Type("sel")
	h.pump()
	if !slices.Contains(h.tester.Texts(), "SELECT") {
		t.Fatalf("uppercase preference did not affect completions: %v", h.tester.Texts())
	}
	h.tester.Key(0, ui.KeyTab)
	h.pump()
	if got := tab.Editor.Buffer.String(); got != "SELECT" {
		t.Fatalf("uppercase completion inserted %q", got)
	}
	h.app.Query.SaveTab(tab.ID, false)
	h.waitUntil(t, 3*time.Second, func() bool { return !tab.Dirty() })
	panels, err := h.app.SavedQueries.Store.List()
	if err != nil || len(panels) != 1 || !panels[0].UppercaseKeywords || panels[0].Content != "SELECT" {
		t.Fatalf("query file did not preserve keyword case: %+v, %v", panels, err)
	}
	h.app.Query.RemoveTab(tab.ID)
	h.app.Query.OpenPanelTab(panels[0], false)
	h.pump()
	tab = h.app.Query.ActiveTab()
	if !tab.UppercaseKeywords || tab.Dirty() {
		t.Fatal("reopening a saved query lost its case preference")
	}
	if err := h.tester.Click("Toggle SQL keyword case"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if tab.UppercaseKeywords || !tab.Dirty() {
		t.Fatal("switching back to lowercase did not mark the query dirty")
	}
	h.app.Query.SaveTab(tab.ID, false)
	h.waitUntil(t, 3*time.Second, func() bool { return !tab.Dirty() })
	// Mixed old/new query files must read correctly even when the new boolean
	// field is absent in all lowercase queries.
	if err := h.app.SavedQueries.Store.Save(savedquery.Panel{Title: "Uppercase", UppercaseKeywords: true}); err != nil {
		t.Fatal(err)
	}
	panels, err = h.app.SavedQueries.Store.List()
	if err != nil || len(panels) != 2 || panels[0].UppercaseKeywords || !panels[1].UppercaseKeywords {
		t.Fatalf("mixed query file preferences were not read correctly: %+v, %v", panels, err)
	}
	// Save As also carries the preference, independently of existing queries.
	newTab := h.app.Query.NewScratchpadTab("duckcat", "main", "select 2", false)
	newTab.UppercaseKeywords = true
	h.pump()
	h.app.Query.SaveTab(newTab.ID, false)
	h.app.Query.SaveAsDialog.Name = "New Upper"
	h.app.Query.SubmitSaveAs()
	h.waitUntil(t, 3*time.Second, func() bool { return newTab.SavedName == "New Upper" && !newTab.Dirty() })
	panels, err = h.app.SavedQueries.Store.List()
	if err != nil || !panels[1].UppercaseKeywords {
		t.Fatalf("Save As did not preserve keyword case: %+v, %v", panels, err)
	}
}

func TestCompletionLoadingAppearsInFooter(t *testing.T) {
	h := newTestHarness(t, savedquery.Panel{Title: "Footer Loading", Content: "select 1"})
	h.app.Catalog.RefreshCompletions()
	// Keep worker results queued while advancing the UI clock past the delay.
	h.tester.Frame()
	if _, ok := h.tester.Find("Loading completions"); ok {
		t.Fatal("completion loading indicator appeared immediately")
	}
	h.tester.Advance(time.Second)
	indicator, ok := h.tester.Find("Loading completions")
	if !ok {
		t.Fatal("slow completion load did not appear")
	}
	footer, ok := h.tester.Find("Results status bar")
	if !ok || indicator.Y < footer.Y || indicator.Y+indicator.H > footer.Y+footer.H {
		t.Fatalf("loading indicator is outside footer: indicator=%+v footer=%+v", indicator, footer)
	}
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.CompletionLoading })
	if _, ok := h.tester.Find("Loading completions"); ok {
		t.Fatal("completed metadata load left its indicator visible")
	}
}
