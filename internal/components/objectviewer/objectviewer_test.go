package objectviewer

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func TestIndentBranchesFollowVisibleSiblings(t *testing.T) {
	cfg := Config{
		Count: 1, ExpandLevel: 3, DefaultShowItems: 1,
		Root: func(int) (string, any) {
			return "root", OrderedObject{Entries: []Entry{
				{Key: "first", Value: OrderedObject{Entries: []Entry{{Key: "x", Value: 1}}}},
				{Key: "last", Value: OrderedObject{Entries: []Entry{{Key: "y", Value: 2}}}},
			}}
		},
	}
	var st State
	st.sync(cfg)
	check := func(index int, last bool, ancestors ...bool) {
		t.Helper()
		row := st.RowAt(index, cfg)
		if row.lastChild != last || !slices.Equal(row.ancestorLines, ancestors) {
			t.Fatalf("row %d (%s): last=%v ancestors=%v, want last=%v ancestors=%v", index, row.Node.Key, row.lastChild, row.ancestorLines, last, ancestors)
		}
	}
	// The first subtree's ancestor branch continues to the Load More row.
	check(1, false)
	check(2, true, true)
	check(3, true)
	st.LoadMore(0, "", cfg)
	check(2, true, true)
	check(3, true)
	// The final subtree has its own branch but no ancestor line below it.
	check(4, true, false)
	st.Toggle(0, st.RowAt(1, cfg).Node.Path, cfg)
	check(1, false)
	check(2, true)
	check(3, true, false)
}

func TestParseJSONAndOrderedMarshal(t *testing.T) {
	raw := `{"z":1,"a":{"nested":[true,null,"<tag>&"]},"big":9223372036854775807}`
	val, err := ParseJSON(raw)
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}

	obj, ok := val.(OrderedObject)
	if !ok || len(obj.Entries) != 3 {
		t.Fatalf("expected OrderedObject with 3 entries, got %#v", val)
	}
	if obj.Entries[0].Key != "z" || obj.Entries[1].Key != "a" || obj.Entries[2].Key != "big" {
		t.Fatalf("expected insertion order preserved, got %+v", obj.Entries)
	}
	num, ok := obj.Entries[2].Value.(json.Number)
	if !ok || num.String() != "9223372036854775807" {
		t.Fatalf("expected exact json.Number, got %#v", obj.Entries[2].Value)
	}

	marshaled, err := MarshalValueJSON(obj)
	if err != nil {
		t.Fatalf("MarshalValueJSON failed: %v", err)
	}
	if string(marshaled) != raw {
		t.Fatalf("expected %s, got %s", raw, string(marshaled))
	}

	// Scalar JSON and invalid JSON checks.
	scalar, err := ParseJSON(`"hello"`)
	if err != nil || scalar != "hello" {
		t.Fatalf("expected scalar string hello, got %#v err=%v", scalar, err)
	}
	if _, err := ParseJSON(`{"a":1} trailing`); err == nil {
		t.Fatal("expected error for trailing JSON token")
	}
	if _, err := ParseJSON(`{broken`); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestStateLazyLargeRootsExpandAndLoadMore(t *testing.T) {
	const totalRoots = 50000
	materialized := 0

	cfg := Config{
		Count:            totalRoots,
		DefaultShowItems: 3,
		Root: func(i int) (string, any) {
			materialized++
			return fmt.Sprintf("%d", i+1), OrderedObject{
				Entries: []Entry{
					{Key: "id", Value: i + 1},
					{Key: "items", Value: []any{"a", "b", "c", "d", "e"}},
				},
			}
		},
	}

	var st State
	st.sync(cfg)
	if st.TotalRows() != totalRoots {
		t.Fatalf("expected TotalRows=%d, got %d", totalRoots, st.TotalRows())
	}
	if materialized != 0 {
		t.Fatalf("expected 0 materialized roots after sync, got %d", materialized)
	}

	// RowKeyAt must not materialize collapsed roots.
	_ = st.RowKeyAt(0)
	_ = st.RowKeyAt(49999)
	if materialized != 0 {
		t.Fatalf("expected RowKeyAt not to materialize collapsed roots, got %d", materialized)
	}

	// Expand root 1 (2 children -> total increases by 2).
	st.Toggle(1, "", cfg)
	if st.TotalRows() != totalRoots+2 {
		t.Fatalf("expected TotalRows=%d after expanding root 1, got %d", totalRoots+2, st.TotalRows())
	}
	r2 := st.RowAt(2, cfg)
	if r2.RootIndex != 1 || r2.Node.Key != "id" || r2.Depth != 1 {
		t.Fatalf("unexpected row at flatIdx=2: %+v", r2)
	}
	r4 := st.RowAt(4, cfg)
	if r4.RootIndex != 2 || r4.Depth != 0 {
		t.Fatalf("expected root 2 at flatIdx=4, got %+v", r4)
	}

	// Expand nested "items" inside root 1 (5 items, DefaultShowItems=3 -> 3 items + 1 LoadMore = 4 rows).
	itemsRow := st.RowAt(3, cfg)
	st.Toggle(1, itemsRow.Node.Path, cfg)
	if st.TotalRows() != totalRoots+2+4 {
		t.Fatalf("expected TotalRows=%d after expanding items, got %d", totalRoots+6, st.TotalRows())
	}
	moreRow := st.RowAt(7, cfg)
	if moreRow.Kind != RowLoadMore || moreRow.Remaining != 2 || moreRow.ShowNext != 2 {
		t.Fatalf("expected LoadMore row at flatIdx=7, got %+v", moreRow)
	}

	// LoadMore reveals remaining 2 items and removes LoadMore row (+1 net row).
	st.LoadMore(1, moreRow.Node.Path, cfg)
	if st.TotalRows() != totalRoots+2+5 {
		t.Fatalf("expected TotalRows=%d after LoadMore, got %d", totalRoots+7, st.TotalRows())
	}

	// Expand last root 49999 too.
	st.Toggle(49999, "", cfg)
	lastIdx := st.TotalRows() - 1
	lastRow := st.RowAt(lastIdx, cfg)
	if lastRow.RootIndex != 49999 || lastRow.Node.Key != "items" {
		t.Fatalf("unexpected last row after expanding root 49999: %+v", lastRow)
	}

	// ExpandLevel=3 auto-expands up to depth 3.
	var auto State
	autoCfg := Config{
		Count:            1,
		ExpandLevel:      3,
		DefaultShowItems: 10,
		Root: func(i int) (string, any) {
			return "", OrderedObject{
				Entries: []Entry{
					{Key: "lvl1", Value: OrderedObject{
						Entries: []Entry{
							{Key: "lvl2", Value: OrderedObject{
								Entries: []Entry{{Key: "lvl3", Value: "deep"}},
							}},
						},
					}},
				},
			}
		},
	}
	auto.sync(autoCfg)
	// Depth 0 (root) + depth 1 (lvl1) + depth 2 (lvl2) + depth 3 (lvl3) = 4 rows.
	if auto.TotalRows() != 4 {
		t.Fatalf("expected 4 auto-expanded rows for ExpandLevel=3, got %d", auto.TotalRows())
	}
}

func TestObjectViewerUIInteractions(t *testing.T) {
	var st State
	data := OrderedObject{
		Entries: []Entry{
			{Key: "service", Value: "crm"},
			{Key: "tags", Value: []any{"t1", "t2", "t3", "t4"}},
		},
	}
	cfg := Config{
		Count:               1,
		ExpandLevel:         0,
		ShowInlineMax:       5,
		DefaultShowItems:    2,
		ShowIcon:            true,
		ShowIndentLine:      true,
		CanClickLabelExpand: true,
		ShowCopy:            true,
		Root: func(i int) (string, any) {
			return "1", data
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		View(c, &st, cfg)
	}, 640, 360)
	tt.Frame()

	// Collapsed root renders inline preview.
	if !tt.HasText(`service: "crm"`) {
		t.Fatalf("expected inline preview text, texts=%v", tt.Texts())
	}

	// Text is selectable; the arrow still expands the root.
	if err := tt.Click("Expand 1"); err != nil {
		t.Fatalf("click root arrow: %v", err)
	}
	tt.Frame()
	if !tt.HasText("service") || !tt.HasText("tags") {
		t.Fatalf("expected expanded keys service and tags, texts=%v", tt.Texts())
	}

	// Click tags to expand array (DefaultShowItems=2 -> shows t1, t2, and LoadMore).
	if err := tt.Click("Expand tags"); err != nil {
		t.Fatalf("click Expand tags: %v", err)
	}
	tt.Frame()
	if !tt.HasText(`"t1"`) || !tt.HasText(`"t2"`) || tt.HasText(`"t3"`) {
		t.Fatalf("expected paginated array items t1/t2 only, texts=%v", tt.Texts())
	}
	if err := tt.Click("Show 2 more"); err != nil {
		t.Fatalf("click Show 2 more: %v", err)
	}
	tt.Frame()
	if !tt.HasText(`"t3"`) || !tt.HasText(`"t4"`) {
		t.Fatalf("expected remaining items t3/t4 after LoadMore, texts=%v", tt.Texts())
	}

	// Hover service row so copy button becomes interactive, then click Copy service.
	rect, ok := tt.Find("service")
	if !ok {
		t.Fatal("service label not found")
	}
	tt.Move(rect.X+4, rect.Y+rect.H/2)
	tt.Frame()
	if err := tt.Click("Copy service"); err != nil {
		t.Fatalf("click Copy service: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "crm" {
		t.Fatalf("expected clipboard 'crm', got %q", got)
	}

	// Verify dark and light themes render without panic.
	tt.SetDark(true)
	tt.Frame()
	tt.SetDark(false)
	tt.Frame()
	if strings.TrimSpace(strings.Join(tt.Texts(), "")) == "" {
		t.Fatal("expected non-empty rendered text")
	}
}

func TestObjectViewerSelectAndCopyText(t *testing.T) {
	for _, expanded := range []bool{false, true} {
		t.Run(fmt.Sprintf("expanded=%v", expanded), func(t *testing.T) {
			var st State
			cfg := Config{
				Count: 1, ShowIcon: true, CanClickLabelExpand: true,
				Root: func(int) (string, any) {
					return "root", OrderedObject{Entries: []Entry{{Key: "message", Value: "你好 hello"}}}
				},
			}
			if expanded {
				cfg.ExpandLevel = 1
			}
			tt := ui.NewTester(func(c *ui.Context) { View(c, &st, cfg) }, 640, 200)
			tt.Frame()
			index := 0
			if expanded {
				index = 1
			}
			row := st.RowAt(index, cfg)
			spans := buildNodeSpans(row.Node, row.Expanded, DefaultPalette(nil), cfg)
			var text strings.Builder
			for _, span := range spans {
				text.WriteString(span.Text)
			}
			rect, ok := tt.Find(text.String())
			if !ok {
				t.Fatal("key/value text not found")
			}
			layout := ui.ShapeRichText(spans, ui.Font{Family: monoFont, Size: defaultFontSize}, rect.W)
			// Select just the key, then copy it through the context menu.
			start := strings.Index(text.String(), "message")
			from, to := layout.Caret(start), layout.Caret(start+len("message"))
			y := rect.Y + rect.H/2
			tt.Press(rect.X+from.X, y)
			tt.Move(rect.X+to.X, y)
			tt.Release(rect.X+to.X, y)
			tt.RightClickAt(rect.X+(from.X+to.X)/2, y)
			if err := tt.ChooseMenuItem("Copy"); err != nil {
				t.Fatal(err)
			}
			if got := tt.Clipboard(); got != "message" {
				t.Fatalf("copied selection = %q, want message", got)
			}
			// Select All and Cmd+C include both key and value, preserving Unicode.
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got != text.String() {
				t.Fatalf("copied paragraph = %q, want %q", got, text.String())
			}
			if st.TotalRows() != 1+index {
				t.Fatal("selecting text changed expansion")
			}
		})
	}
}

type countingLazyArray struct {
	n      int
	access map[int]int
}

func (a *countingLazyArray) ArrayLen() int { return a.n }
func (a *countingLazyArray) ArrayItem(i int) any {
	a.access[i]++
	return OrderedObject{Entries: []Entry{{Key: "idx", Value: i}}}
}

type countingLazyObject struct {
	n      int
	access map[int]int
}

func (o *countingLazyObject) ObjectLen() int { return o.n }
func (o *countingLazyObject) ObjectEntry(i int) Entry {
	o.access[i]++
	return Entry{Key: fmt.Sprintf("k%d", i), Value: i}
}

func TestLazyArrayAndObjectPagination(t *testing.T) {
	arr := &countingLazyArray{n: 100000, access: make(map[int]int)}
	obj := &countingLazyObject{n: 50000, access: make(map[int]int)}

	var st State
	cfg := Config{
		Count:            1,
		ExpandLevel:      0,
		ShowInlineMax:    5,
		DefaultShowItems: 3,
		Root: func(int) (string, any) {
			return "1", OrderedObject{Entries: []Entry{
				{Key: "arr", Value: arr},
				{Key: "obj", Value: obj},
			}}
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		View(c, &st, cfg)
	}, 640, 360)
	tt.Frame()

	// Collapsed inline preview never touches items beyond ShowInlineMax.
	if len(arr.access) != 0 || len(obj.access) != 0 {
		t.Fatalf("expected 0 lazy accesses while root is collapsed, arr=%d obj=%d", len(arr.access), len(obj.access))
	}

	// Expand root: inline preview for arr/obj accesses at most ShowInlineMax items.
	if err := tt.Click("Expand 1"); err != nil {
		t.Fatalf("click Expand 1: %v", err)
	}
	tt.Frame()
	if len(arr.access) > cfg.ShowInlineMax || len(obj.access) > cfg.ShowInlineMax {
		t.Fatalf("inline preview accessed too many lazy children: arr=%d obj=%d", len(arr.access), len(obj.access))
	}

	// Expand arr: DefaultShowItems=3 only materializes first 3 children + LoadMore row.
	if err := tt.Click("Expand arr"); err != nil {
		t.Fatalf("click Expand arr: %v", err)
	}
	tt.Frame()
	if len(arr.access) > 5 {
		t.Fatalf("expanding paginated lazy array accessed too many items: %d", len(arr.access))
	}
	if !tt.HasText("Show 3 more") {
		t.Fatalf("expected Show 3 more row, texts=%v", tt.Texts())
	}
	// Clicking Show 3 more reveals next batch (3..5) without scanning 100,000 items.
	if err := tt.Click("Show 3 more"); err != nil {
		t.Fatalf("click Show 3 more: %v", err)
	}
	tt.Frame()
	if len(arr.access) > 6 {
		t.Fatalf("LoadMore accessed too many items: %d", len(arr.access))
	}
}

func TestBoundedStringPreviews(t *testing.T) {
	longStr := strings.Repeat("中文\"line\"\n\t", 2000)
	inline := compactInlineString(longStr)
	if !utf8.ValidString(inline) || !strings.Contains(inline, "…") {
		t.Fatalf("expected bounded valid UTF-8 inline string, got %q", inline)
	}
	if utf8.RuneCountInString(inline) > 130 {
		t.Fatalf("compactInlineString too long: %d runes", utf8.RuneCountInString(inline))
	}

	shortInline := compactShortInlineString(longStr)
	if !utf8.ValidString(shortInline) || utf8.RuneCountInString(shortInline) > 55 {
		t.Fatalf("compactShortInlineString too long: %d runes", utf8.RuneCountInString(shortInline))
	}

	node := BuildRoot("s", longStr)
	tip := node.TooltipText()
	if !utf8.ValidString(tip) || !strings.HasSuffix(tip, "…") || utf8.RuneCountInString(tip) != 501 {
		t.Fatalf("unexpected tooltip: valid=%v len=%d", utf8.ValidString(tip), utf8.RuneCountInString(tip))
	}
	if BuildRoot("short", "abc").TooltipText() != "" {
		t.Fatal("expected empty tooltip for short string")
	}
}
