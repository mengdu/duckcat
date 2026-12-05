package query

import (
	"duckcat/internal/app/host"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSidebarVisibilitySessionRoundTrip(t *testing.T) {
	dir := t.TempDir()
	workspace := &Module{Host: &host.Host{HomeDir: dir}}
	workspace.RestoreSession()
	workspace.Tabs = []*Tab{{ID: "tab-1", Title: "Scratch", Content: "select 1"}}
	workspace.ActiveTabID = "tab-1"

	for _, hidden := range []bool{true, false} {
		workspace.SidebarHidden = hidden
		workspace.FlushSession()
		data, err := os.ReadFile(filepath.Join(dir, "state.json"))
		if err != nil {
			t.Fatal(err)
		}
		var saved map[string]json.RawMessage
		if err := json.Unmarshal(data, &saved); err != nil {
			t.Fatal(err)
		}
		var stored bool
		if value, ok := saved["sidebarHidden"]; !ok {
			t.Fatal("sidebar visibility missing from state.json")
		} else if err := json.Unmarshal(value, &stored); err != nil || stored != hidden {
			t.Fatalf("stored visibility = %v, want %v; error = %v", stored, hidden, err)
		}

		// Start from the opposite value to verify restoration explicitly applies
		// both states, including false, without losing the query session.
		restored := &Module{Host: &host.Host{HomeDir: dir, SidebarHidden: !hidden}}
		restored.RestoreSession()
		if restored.SidebarHidden != hidden {
			t.Fatalf("restored hidden = %v, want %v", restored.SidebarHidden, hidden)
		}
		if len(restored.Tabs) != 1 || restored.Tabs[0].Content != "select 1" || restored.ActiveTab() != restored.Tabs[0] {
			t.Fatal("saving sidebar visibility changed the open query session")
		}
		workspace = restored
	}
}

func TestLegacySessionKeepsSidebarVisible(t *testing.T) {
	dir := t.TempDir()
	legacy := []byte(`{"tabs":[{"title":"Legacy","content":"select 42"}],"active":0}`)
	if err := os.WriteFile(filepath.Join(dir, "state.json"), legacy, 0600); err != nil {
		t.Fatal(err)
	}
	workspace := &Module{Host: &host.Host{HomeDir: dir, SidebarHidden: true}}
	workspace.RestoreSession()
	if workspace.SidebarHidden || len(workspace.Tabs) != 1 || workspace.Tabs[0].Title != "Legacy" {
		t.Fatal("older sessions must restore their tabs with the sidebar visible")
	}
}
