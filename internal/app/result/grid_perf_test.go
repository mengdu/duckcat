package result

import (
	"duckcat/internal/app/host"
	"duckcat/internal/db"
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func TestLargeCellGridPreviewInspectorAndFind(t *testing.T) {
	bigItems := make([]any, 5000)
	for i := range bigItems {
		bigItems[i] = map[string]any{
			"issue": i + 1,
			"red":   []any{"01", "02", "03", "04", "05", "06"},
			"blue":  "16",
		}
	}
	hugeText := strings.Repeat("双色球开奖记录_", 1000)
	hugeJSONMap := map[string]any{
		"name":  "ssq",
		"count": 5000,
		"list":  bigItems,
	}
	rawJSONBytes, err := json.Marshal(hugeJSONMap)
	if err != nil {
		t.Fatal(err)
	}
	rawJSON := string(rawJSONBytes)

	res := &db.QueryResult{
		Fields: []db.Field{
			{Name: "items", Type: "STRUCT(issue BIGINT, red VARCHAR[], blue VARCHAR)[]"},
			{Name: "payload", Type: "JSON"},
			{Name: "notes", Type: "VARCHAR"},
		},
		Data: [][]any{
			{bigItems, rawJSON, hugeText},
		},
	}

	doc := &Document{State: &State{}, ID: "large-cell-test"}
	doc.SetResult(res)
	updates := make(chan func(), 4)
	module := &Module{
		Host: &host.Host{
			DispatchOverride: func(fn func()) { updates <- fn },
		},
		FindDocument: func(id string) *Document {
			if id == doc.ID {
				return doc
			}
			return nil
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		module.Palette = module.ResolvePalette(c.Theme().Dark)
		module.Palette.ApplyUI(c)
		module.View(c, doc)
	}, 1000, 400)
	tt.Frame()

	// Rendered text in the grid must be bounded and include an ellipsis, never megabytes.
	rendered := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(rendered, "…") {
		t.Fatalf("expected truncated cell preview with ellipsis, got %q", rendered)
	}
	for _, txt := range tt.Texts() {
		if utf8.RuneCountInString(txt) > gridCellPreviewMaxRunes+10 {
			t.Fatalf("grid rendered unbounded text (%d runes)", utf8.RuneCountInString(txt))
		}
	}

	// Selecting a truncated cell and pressing Cmd+C still copies the full un-truncated value.
	doc.Grid.SelectCell(0, 2, false)
	tt.Frame()
	if err := tt.Click("Data grid"); err != nil {
		t.Fatalf("focus data grid: %v", err)
	}
	doc.Grid.SelectCell(0, 2, false)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != hugeText {
		t.Fatalf("Cmd+C copied len=%d, want full len=%d", len(got), len(hugeText))
	}

	// OpenFind with empty initialQuery must NOT auto-seed giant cell text into Find box.
	module.OpenFind(doc, "")
	if doc.Find.Query != "" {
		t.Fatalf("expected OpenFind not to seed giant cell text, got len=%d", len(doc.Find.Query))
	}

	// Typing a Find query on a 1-row complex/large result must run asynchronously when DispatchOverride is present.
	doc.Find.Query = "双色球"
	module.syncResultFind(doc)
	if !doc.Find.searching {
		t.Fatal("expected Find on large/complex result to run asynchronously")
	}
	select {
	case fn := <-updates:
		fn()
	case <-time.After(3 * time.Second):
		t.Fatal("async find timed out")
	}
	if doc.Find.searching || len(doc.Find.Matches) == 0 {
		t.Fatalf("expected async find match, searching=%v matches=%d", doc.Find.searching, len(doc.Find.Matches))
	}
	module.CloseFind(nil, doc)

	// OpenInspector on complex column uses lazy Tree and avoids eager Editor creation until Raw is toggled.
	module.OpenInspector(doc.ID, 0, 0, 0, res.Fields[0], res.Data[0][0])
	tt.Frame()
	if !module.Inspector.Open || module.Inspector.Kind != InspectTree || !module.Inspector.HasViewer {
		t.Fatalf("expected lazy InspectTree viewer, got open=%v kind=%v hasViewer=%v", module.Inspector.Open, module.Inspector.Kind, module.Inspector.HasViewer)
	}
	if module.Inspector.Editor != nil {
		t.Fatal("expected Inspector.Editor to stay nil before toggling Raw view")
	}

	// Toggling to Raw lazily builds the read-only editor.
	if err := tt.Click("Toggle inspector view mode"); err != nil {
		t.Fatalf("toggle inspector view mode: %v", err)
	}
	tt.Frame()
	if !module.Inspector.ShowAsJSON || module.Inspector.Editor == nil || !module.Inspector.Editor.ReadOnly {
		t.Fatal("expected lazy read-only Raw editor after toggle")
	}

	// OpenInspector on huge VARCHAR uses virtualized read-only Editor instead of plain ui.Text.
	module.OpenInspector(doc.ID, 0, 2, 0, res.Fields[2], res.Data[0][2])
	tt.Frame()
	if module.Inspector.Kind != InspectText || module.Inspector.Editor == nil || !module.Inspector.Editor.ReadOnly {
		t.Fatalf("expected large text to use read-only Editor, got kind=%v editor=%v", module.Inspector.Kind, module.Inspector.Editor)
	}

	// Theme switch and Clear remain clean.
	tt.SetDark(true)
	tt.Frame()
	doc.Clear()
	tt.Frame()
}
