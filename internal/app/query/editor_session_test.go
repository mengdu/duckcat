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
