package query

import (
	"duckcat/internal/app/host"
	"os"
	"path/filepath"
	"testing"
)

func TestLayoutSessionRoundTrip(t *testing.T) {
	workspace := &Module{Host: &host.Host{HomeDir: t.TempDir()}}
	workspace.RestoreSession()
	workspace.Tabs = []*Tab{
		{ID: "tab-1", Title: "Stacked", SplitPercent: 35},
		{ID: "tab-2", Title: "Side by side", SideBySide: true, SplitPercent: 65},
	}
	workspace.ActiveTabID = "tab-2"
	workspace.FlushSession()

	restored := &Module{Host: &host.Host{HomeDir: workspace.HomeDir}}
	restored.RestoreSession()
	if len(restored.Tabs) != 2 || restored.Tabs[0].SideBySide || !restored.Tabs[1].SideBySide ||
		restored.Tabs[0].SplitPercent != 35 || restored.Tabs[1].SplitPercent != 65 || restored.ActiveTab() != restored.Tabs[1] {
		t.Fatalf("failed to restore per-tab layout: %+v", restored.Tabs)
	}
	restored.Tabs[1].SideBySide = false
	restored.FlushSession()
	again := &Module{Host: &host.Host{HomeDir: workspace.HomeDir}}
	again.RestoreSession()
	if again.Tabs[1].SideBySide {
		t.Fatal("switching back to stacked layout was not persisted")
	}
}

func TestLegacySessionDefaultsToStackedLayout(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte(`{"tabs":[{"title":"Legacy","content":"SELECT 1"}],"active":0}`), 0600); err != nil {
		t.Fatal(err)
	}
	workspace := &Module{Host: &host.Host{HomeDir: dir}}
	workspace.RestoreSession()
	if workspace.ActiveTab() == nil || workspace.ActiveTab().SideBySide {
		t.Fatal("legacy tabs should default to stacked layout")
	}
}
