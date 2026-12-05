package app

import (
	"duckcat/internal/app/query"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSidebarToggleAutosavesVisibility(t *testing.T) {
	h := newTestHarness(t)
	path := filepath.Join(h.app.HomeDir, "state.json")
	if err := h.tester.Click("Hide Sidebar (⌘B)"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if !h.app.SidebarHidden {
		t.Fatal("titlebar button did not hide the sidebar")
	}
	h.waitUntil(t, 3*time.Second, func() bool {
		data, err := os.ReadFile(path)
		var state query.Session
		return err == nil && json.Unmarshal(data, &state) == nil && state.SidebarHidden
	})

	h.tester.Key(ui.Cmd, ui.KeyB)
	h.pump()
	if h.app.SidebarHidden {
		t.Fatal("keyboard shortcut did not show the sidebar")
	}
	// Closing the window must capture the latest toggle even before debounce.
	h.app.Query.FlushSession()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var state query.Session
	if err := json.Unmarshal(data, &state); err != nil {
		t.Fatal(err)
	}
	if state.SidebarHidden {
		t.Fatal("immediate flush persisted an earlier sidebar state")
	}
}
