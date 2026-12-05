package result

import (
	"bytes"
	"crypto/sha256"
	"duckcat/internal/app/host"
	"duckcat/internal/components/datagrid"
	"duckcat/internal/db"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestParseColumnRender(t *testing.T) {
	for _, tc := range []struct {
		name          string
		kind          renderKind
		width, height float32
		maximum       float64
	}{
		{"cover:image", renderImage, 80, 48, 100},
		{"cover:image(120,64)", renderImage, 120, 64, 100},
		{"cover:image(999,999)", renderImage, 256, 128, 100},
		{"scope:name:badge", renderBadge, 0, 0, 100},
		{"url:link", renderLink, 0, 0, 100},
		{"labels:tags", renderTags, 0, 0, 100},
		{"done:progress(200)", renderProgress, 0, 0, 200},
		{"bar:bgProgress(200)", renderBGProgress, 0, 0, 200},
		{"done:progress", renderProgress, 0, 0, 0},
		{"done:progress()", renderProgress, 0, 0, 0},
		{"bar:bgProgress", renderBGProgress, 0, 0, 0},
		{"bar:bgProgress()", renderBGProgress, 0, 0, 0},
		{"created:relativeTime", renderRelativeTime, 0, 0, 100},
		{"amount:number(2)", renderNumeric, 0, 0, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rule := parseColumnRender(tc.name)
			if rule.Kind != tc.kind || rule.Width != tc.width || rule.Height != tc.height || rule.Max != tc.maximum {
				t.Fatalf("unexpected rule: %+v", rule)
			}
		})
	}
	for _, name := range []string{"plain", "host:port", ":avatar", "x:avatar()", "x:avatar(1,2)", "x:avatar(-1)", "x:avatar(1.5)", "x:avatar(32)extra", "x:link(32)", "x:image(1,2,3,4)", "x:image(0)", "x:image(1,0)", "x:image(32,32,-1)", "x:avatar", "x:avatar(32)", "x:progress(0)", "x:progress(NaN)", "x:progress(+Inf)", "x:unknown", "details:json", "name:color(bad)", "n:number(21)", "n:number(1.5)", "b:bgProgress(0)"} {
		if rule := parseColumnRender(name); rule.Kind != "" || rule.Name != name {
			t.Errorf("invalid suffix %q did not preserve the original column: %+v", name, rule)
		}
	}
}

func TestOptionalImageParameters(t *testing.T) {
	for _, tc := range []struct {
		suffix                string
		width, height, radius float32
	}{
		{"image", 80, 48, 0}, {"image()", 80, 48, 0},
		{"image(32)", 32, 32, 0}, {"image(32,32)", 32, 32, 0},
		{"image(999)", 128, 128, 0},
		{"image(32,32,16)", 32, 32, 16}, {"image(32,32,0)", 32, 32, 0},
		{"image(80,48,1.5)", 80, 48, 1.5},
		{"image(,32)", 80, 32, 0}, {"image(32,,16)", 32, 32, 16},
		{"image(,,0)", 80, 48, 0}, {"image(,,)", 80, 48, 0},
		{"image(999,999,999)", 256, 128, 64}, {"image(,,999)", 80, 48, 24},
	} {
		t.Run(tc.suffix, func(t *testing.T) {
			rule := parseColumnRender("picture:" + tc.suffix)
			if rule.Kind != renderImage || rule.Width != tc.width || rule.Height != tc.height || rule.Radius != tc.radius {
				t.Fatalf("unexpected image dimensions or radius: %+v", rule)
			}
		})
	}
}

func TestColumnImageHoverPreview(t *testing.T) {
	module, doc, _ := columnRenderFixture(t)
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 1600, 600)
	moveTo := func(label string) ui.Rect {
		t.Helper()
		rect, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		tt.Move(rect.X+rect.W/2, rect.Y+rect.H/2)
		return rect
	}
	assertPreview := func(want bool) {
		t.Helper()
		_, shown := tt.Find("Full image preview")
		if shown != want {
			t.Fatalf("preview visible=%v, want %v", shown, want)
		}
	}
	moveTo("Preview image cover")
	tt.Advance(700 * time.Millisecond)
	assertPreview(false)
	tt.Advance(150 * time.Millisecond)
	assertPreview(true)
	// Another image must wait too, even while ordinary tooltips are warm.
	user := moveTo("Preview image user")
	tt.Advance(700 * time.Millisecond)
	assertPreview(false)
	tt.Advance(150 * time.Millisecond)
	assertPreview(true)
	tt.Key(0, ui.KeyEscape)
	assertPreview(false)
	tt.Move(1500, 550)
	tt.Frame()
	tt.Move(user.X+user.W/2, user.Y+user.H/2)
	tt.Advance(850 * time.Millisecond)
	assertPreview(true)
	tt.ClickAt(user.X+user.W/2, user.Y+user.H/2)
	assertPreview(false)
	tt.Move(1500, 550)
	tt.Frame()
	moveTo("Preview image cover")
	tt.Advance(850 * time.Millisecond)
	assertPreview(true)
	tt.Move(1500, 550)
	tt.Frame()
	assertPreview(false)
	moveTo("Preview image cover")
	tt.Advance(850 * time.Millisecond)
	assertPreview(true)
	doc.Clear()
	tt.Frame()
	assertPreview(false)
}

func testColumnPNG(t *testing.T) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, 32, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			picture.SetRGBA(x, y, color.RGBA{uint8(80 + x*4), uint8(80 + y*6), 180, 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func columnRenderFixture(t *testing.T) (*Module, *Document, string) {
	t.Helper()
	data := testColumnPNG(t)
	source := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	doc := &Document{State: &State{}, ID: "render-test"}
	doc.SetResult(&db.QueryResult{
		Fields: []db.Field{
			{Name: "user:image(32,32,16)", Type: "VARCHAR"}, {Name: "cover:image(80,48)", Type: "VARCHAR"},
			{Name: "website:link", Type: "VARCHAR"}, {Name: "status:badge", Type: "VARCHAR"},
			{Name: "labels:tags", Type: "VARCHAR[]"}, {Name: "done:progress(200)", Type: "DOUBLE"},
			{Name: "details", Type: "VARCHAR"}, {Name: "plain:unknown", Type: "VARCHAR"},
		},
		Data: [][]any{{source, source, "https://example.com/profile", "active", []any{"Go", "DuckDB"}, 150.0, `{"name":"Alice","count":2}`, "ordinary"}},
	})
	module := &Module{Host: &host.Host{}}
	bitmap, err := loadColumnImage(data)
	if err != nil {
		t.Fatal(err)
	}
	module.images.entries = map[[32]byte]*columnImageEntry{sha256.Sum256([]byte(source)): {source: bitmap}}
	return module, doc, source
}

func TestColumnRenderersUI(t *testing.T) {
	module, doc, _ := columnRenderFixture(t)
	tt := ui.NewTester(func(c *ui.Context) { module.Palette = module.ResolvePalette(c.Theme().Dark); module.View(c, doc) }, 1600, 600)
	tt.Frame()
	for _, text := range []string{"user", "cover", "website", "active", "Go", "DuckDB", "75%", "plain:unknown"} {
		if !tt.HasText(text) {
			t.Fatalf("missing rendered text %q: %v", text, tt.Texts())
		}
	}
	if tt.HasText("website:link") || doc.QueryResult.Fields[2].Name != "website:link" {
		t.Fatal("renderer suffix should only be hidden in the header")
	}
	if doc.renderedRowHeight() != 56 {
		t.Fatalf("image did not raise row height: %v", doc.renderedRowHeight())
	}
	avatar, ok := tt.Find("Preview image user")
	if !ok || avatar.W != 32 || avatar.H != 32 {
		t.Fatalf("bad avatar size: %+v", avatar)
	}
	if err := tt.Click("Open link website"); err != nil {
		t.Fatal(err)
	}
	if len(tt.OpenedURLs()) != 1 || tt.OpenedURLs()[0] != "https://example.com/profile" {
		t.Fatalf("link did not open: %v", tt.OpenedURLs())
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "https://example.com/profile" {
		t.Fatalf("copy lost raw value: %q", tt.Clipboard())
	}
	link, _ := tt.Find("Open link website")
	status, _ := tt.Find("active")
	tt.Press(link.X+5, link.Y+link.H/2)
	tt.Move(status.X+5, status.Y+status.H/2)
	tt.Release(status.X+5, status.Y+status.H/2)
	if len(tt.OpenedURLs()) != 1 {
		t.Fatal("drag selection activated link")
	}
	if err := tt.Click("Preview image cover"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Full image preview"); ok {
		t.Fatal("clicking an image opened a preview")
	}
	if tt.HasText("Inspect JSON details") {
		t.Fatal("removed JSON renderer still active")
	}
	// Render through both themes and after the result (and its typed cells) disappears.
	tt.SetDark(true)
	tt.Frame()
	tt.SetDark(false)
	tt.Frame()
	doc.Clear()
	tt.Frame()
	if doc.renderedRowHeight() != 24 || len(doc.renderers) != 0 {
		t.Fatal("clearing results retained rendering rules")
	}
}

func TestColumnRenderingKeepsRawSortAndExport(t *testing.T) {
	module, doc, _ := columnRenderFixture(t)
	doc.QueryResult.Data = append(doc.QueryResult.Data, []any{nil, nil, "https://example.com/other", "blocked", []any{}, 25.0, `{}`, "other"})
	doc.Sort = datagrid.SortState{Col: 5, Dir: datagrid.SortAsc}
	doc.ensureResultRows()
	if doc.Rows[0] != 1 {
		t.Fatal("progress column sorting did not use raw number")
	}
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 1600, 400)
	if err := tt.Click("Open link website"); err != nil {
		t.Fatal(err)
	}
	if len(tt.OpenedURLs()) != 1 || tt.OpenedURLs()[0] != "https://example.com/other" {
		t.Fatalf("sorted cell opened wrong value: %v", tt.OpenedURLs())
	}
	var exported map[string]any
	if err := json.Unmarshal([]byte(db.FormatRowJSON(doc.QueryResult.Fields, doc.QueryResult.Data[0])), &exported); err != nil {
		t.Fatal(err)
	}
	if exported["done:progress(200)"] != float64(150) {
		t.Fatalf("export lost original column or value: %v", exported)
	}
	for _, value := range []any{nil, "bad", true} {
		if _, ok := renderNumber(value, "DOUBLE"); ok {
			t.Errorf("invalid progress value accepted: %v", value)
		}
	}
	for _, value := range []any{"javascript:alert(1)", "file:///tmp/image", "https://", 42} {
		if _, ok := renderURL(value); ok {
			t.Errorf("invalid link accepted: %v", value)
		}
	}
	for _, value := range []any{"not JSON", `["ok",{}]`, 42} {
		if _, ok := renderTagValues(value); ok {
			t.Errorf("invalid tags accepted: %v", value)
		}
	}
}

func TestColumnRendererFallbacks(t *testing.T) {
	module, doc, _ := columnRenderFixture(t)
	doc.SetResult(&db.QueryResult{Fields: doc.QueryResult.Fields, Data: [][]any{{"bad-avatar", "bad-image", "javascript:alert(1)", nil, "bad-tags", "bad-progress", "bad-json", "plain-text"}}})
	tt := ui.NewTester(func(c *ui.Context) { module.View(c, doc) }, 1800, 400)
	tt.Frame()
	for _, text := range []string{"bad-avatar", "bad-image", "javascript:alert(1)", "(NULL)", "bad-tags", "bad-progress", "bad-json", "plain-text"} {
		if !tt.HasText(text) {
			t.Errorf("missing fallback text %q", text)
		}
	}
	for _, label := range []string{"Open link website", "Preview image user", "Inspect JSON details"} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("invalid value kept action %q", label)
		}
	}

}

func TestColumnImageLoadingAndCache(t *testing.T) {
	data := testColumnPNG(t)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1); _, _ = w.Write(data) }))
	defer server.Close()
	updates := make(chan func(), 8)
	module := &Module{Host: &host.Host{}}
	module.columnImage(server.URL, ui.Services{})
	if len(module.images.entries) != 0 {
		t.Fatal("request was cached before window dispatch was ready")
	}
	module.DispatchOverride = func(fn func()) { updates <- fn }
	entry := module.columnImage(server.URL, ui.Services{})
	if entry == nil || !entry.loading {
		t.Fatal("image did not start loading")
	}
	if module.columnImage(server.URL, ui.Services{}) != entry {
		t.Fatal("duplicate request was not cached")
	}
	select {
	case publish := <-updates:
		publish()
	case <-time.After(3 * time.Second):
		t.Fatal("image load timed out")
	}
	if entry.loading || entry.source == nil || entry.err != nil || requests.Load() != 1 {
		t.Fatalf("image load failed: %+v, requests=%d", entry, requests.Load())
	}
	if module.columnImage(server.URL, ui.Services{}) != entry || module.images.active != 0 {
		t.Fatal("loaded image was not reused")
	}
	for _, value := range []any{"data:image/png;base64,broken", []byte("not an image")} {
		if _, err := loadColumnImage(value); err == nil {
			t.Fatal("invalid image accepted")
		}
	}
	failed := module.columnImage([]byte("not an image"), ui.Services{})
	select {
	case publish := <-updates:
		publish()
	case <-time.After(3 * time.Second):
		t.Fatal("failed image load timed out")
	}
	if failed.err == nil || failed.source != nil || failed.loading {
		t.Fatal("failed image did not finish as a text fallback")
	}
	if module.columnImage([]byte("not an image"), ui.Services{}) != failed {
		t.Fatal("failed image was requested repeatedly")
	}
	for i := 0; i < 4; i++ {
		if module.columnImage(server.URL+"/"+string(rune('a'+i)), ui.Services{}) == nil {
			t.Fatal("load slot unavailable")
		}
	}
	if module.columnImage(server.URL+"/waiting", ui.Services{}) != nil {
		t.Fatal("too many concurrent image loads")
	}
	for i := 0; i < 4; i++ {
		select {
		case publish := <-updates:
			publish()
		case <-time.After(3 * time.Second):
			t.Fatal("queued load timed out")
		}
	}
	if module.columnImage(server.URL+"/waiting", ui.Services{}) == nil {
		t.Fatal("visible image did not retry after slot became available")
	}
	select {
	case publish := <-updates:
		publish()
	case <-time.After(3 * time.Second):
		t.Fatal("retry load timed out")
	}
}
