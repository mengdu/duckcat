package query

import (
	"duckcat/internal/app/host"
	"testing"
)

func TestIndentationSessionRoundTrip(t *testing.T) {
	workspace := &Module{Host: &host.Host{HomeDir: t.TempDir()}}
	workspace.RestoreSession()
	workspace.Tabs = []*Tab{{ID: "tab-1", Title: "Scratch", Content: "select 1", MaxRows: 1000000}}
	workspace.ActiveTabID = "tab-1"
	for _, useTabs := range []bool{true, false} {
		workspace.ActiveTab().UseTabs = useTabs
		workspace.FlushSession()
		restored := &Module{Host: &host.Host{HomeDir: workspace.HomeDir}}
		restored.RestoreSession()
		if tab := restored.ActiveTab(); tab == nil || tab.UseTabs != useTabs || tab.MaxRows != 1000000 {
			t.Fatalf("failed to restore indentation=%v and max rows: %+v", useTabs, tab)
		}
		workspace = restored
	}
}

func TestKeywordCaseSessionRoundTrip(t *testing.T) {
	workspace := &Module{Host: &host.Host{HomeDir: t.TempDir()}}
	workspace.RestoreSession()
	workspace.Tabs = []*Tab{
		{ID: "tab-1", Title: "Upper", SavedName: "Upper", Content: "select 1", UppercaseKeywords: true, savedUppercaseKeywords: true, savedContent: "select 1"},
		{ID: "tab-2", Title: "Lower", Content: "select 2"},
	}
	workspace.ActiveTabID = "tab-1"
	workspace.FlushSession()
	restored := &Module{Host: &host.Host{HomeDir: workspace.HomeDir}}
	restored.RestoreSession()
	if !restored.Tabs[0].UppercaseKeywords || restored.Tabs[1].UppercaseKeywords || restored.Tabs[0].Dirty() {
		t.Fatal("keyword case or its saved baseline was not restored per query")
	}
	restored.Tabs[0].UppercaseKeywords = false
	if !restored.Tabs[0].Dirty() {
		t.Fatal("changing keyword case did not mark the query dirty")
	}
	restored.FlushSession()
	again := &Module{Host: &host.Host{HomeDir: workspace.HomeDir}}
	again.RestoreSession()
	if again.Tabs[0].UppercaseKeywords || !again.Tabs[0].Dirty() {
		t.Fatal("unsaved keyword case changes did not survive session restoration")
	}
}
