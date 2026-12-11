package result

import (
	"duckcat/internal/components/datagrid"
	"duckcat/internal/components/lucide"
	"duckcat/internal/db"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/duckdb/duckdb-go/v2"
	"github.com/egoist/mygo/ui"
)

const (
	resultFindAsyncThreshold   = 25000
	findPrefillMaxRunes        = 200
	resultFindLargeStringBytes = 4096
)

type FindState struct {
	Open           bool
	Query          string
	caseSensitive  bool
	wholeWord      bool
	UseRegex       bool
	inSelection    bool
	selectionScope datagrid.SelectionRange
	hasScope       bool

	inputHandle ui.Handle
	focusReq    bool

	cacheKey  string
	searchSeq uint64
	searching bool
	Err       string

	Matches   []datagrid.MatchTarget
	Current   int
	headerSet map[int]struct{}
	rowNumSet map[int]struct{}
	cellSet   map[uint64]struct{}
	rowSet    map[int]struct{}
}

type resultMatchSnapshot struct {
	matches   []datagrid.MatchTarget
	headerSet map[int]struct{}
	rowNumSet map[int]struct{}
	cellSet   map[uint64]struct{}
	rowSet    map[int]struct{}
}

func (f *FindState) resetResults() {
	f.searchSeq++
	f.searching = false
	f.cacheKey = ""
	f.Err = ""
	f.Matches = nil
	f.Current = -1
	f.headerSet = nil
	f.rowNumSet = nil
	f.cellSet = nil
	f.rowSet = nil
	f.inSelection = false
	f.hasScope = false
}

func (f *FindState) clear() {
	f.resetResults()
	f.Open = false
	f.Query = ""
	f.focusReq = false
}

func (f *FindState) applySnapshot(snap resultMatchSnapshot) {
	f.Matches = snap.matches
	f.headerSet = snap.headerSet
	f.rowNumSet = snap.rowNumSet
	f.cellSet = snap.cellSet
	f.rowSet = snap.rowSet
	if len(snap.matches) > 0 {
		f.Current = 0
	} else {
		f.Current = -1
	}
}

func resultCellKey(row, col int) uint64 {
	return uint64(uint32(row))<<32 | uint64(uint32(col))
}

func isResultWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func containsWholeWord(text, needle string, caseSensitive bool) bool {
	hay := text
	if !caseSensitive {
		hay = strings.ToLower(text)
	}
	if needle == "" || len(needle) > len(hay) {
		return false
	}
	offset := 0
	for offset <= len(hay)-len(needle) {
		idx := strings.Index(hay[offset:], needle)
		if idx < 0 {
			return false
		}
		start := offset + idx
		end := start + len(needle)
		leftOK := start == 0
		if !leftOK {
			prev, _ := utf8.DecodeLastRuneInString(hay[:start])
			leftOK = !isResultWordRune(prev)
		}
		rightOK := end == len(hay)
		if !rightOK {
			next, _ := utf8.DecodeRuneInString(hay[end:])
			rightOK = !isResultWordRune(next)
		}
		if leftOK && rightOK {
			return true
		}
		_, step := utf8.DecodeRuneInString(hay[start:])
		if step <= 0 {
			step = 1
		}
		offset = start + step
	}
	return false
}

func buildResultMatcher(query string, caseSensitive, wholeWord, useRegex bool) (func(string) bool, error) {
	if useRegex {
		pattern := query
		if wholeWord {
			pattern = `\b(?:` + pattern + `)\b`
		}
		if !caseSensitive {
			pattern = `(?i)` + pattern
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, err
		}
		return re.MatchString, nil
	}
	if wholeWord {
		needle := query
		if !caseSensitive {
			needle = strings.ToLower(query)
		}
		return func(s string) bool {
			return containsWholeWord(s, needle, caseSensitive)
		}, nil
	}
	if caseSensitive {
		return func(s string) bool {
			return strings.Contains(s, query)
		}, nil
	}
	needle := strings.ToLower(query)
	return func(s string) bool {
		return strings.Contains(strings.ToLower(s), needle)
	}, nil
}

func computeResultMatches(
	fields []db.Field,
	visibleCols []int,
	data [][]any,
	displayRows []int,
	matchFn func(string) bool,
	useScope bool,
	scope datagrid.SelectionRange,
) resultMatchSnapshot {
	var snap resultMatchSnapshot
	numCols := len(visibleCols)
	numRows := len(displayRows)
	if numCols == 0 {
		return snap
	}

	colLo, colHi := 0, numCols-1
	rowLo, rowHi := 0, numRows-1
	checkHeaders := true
	checkRowNums := true

	if useScope {
		colLo = max(0, min(scope.TX, numCols-1))
		colHi = max(colLo, min(scope.BX, numCols-1))
		if numRows > 0 {
			rowLo = max(0, min(scope.TY, numRows-1))
			rowHi = max(rowLo, min(scope.BY, numRows-1))
		} else {
			rowLo, rowHi = 0, -1
		}
		checkHeaders = numRows > 0 && scope.TY <= 0 && scope.BY >= numRows-1
		checkRowNums = scope.TX <= 0 && scope.BX >= numCols-1
	}

	if checkHeaders {
		for col := colLo; col <= colHi; col++ {
			origCol := visibleCols[col]
			if origCol < 0 || origCol >= len(fields) {
				continue
			}
			if matchFn(fields[origCol].Name) {
				if snap.headerSet == nil {
					snap.headerSet = make(map[int]struct{})
				}
				snap.headerSet[col] = struct{}{}
				snap.matches = append(snap.matches, datagrid.MatchTarget{
					Kind: datagrid.MatchHeader,
					Row:  -1,
					Col:  col,
				})
			}
		}
	}

	if numRows == 0 || rowLo > rowHi {
		return snap
	}

	for r := rowLo; r <= rowHi; r++ {
		if checkRowNums && matchFn(strconv.Itoa(r+1)) {
			if snap.rowNumSet == nil {
				snap.rowNumSet = make(map[int]struct{})
			}
			if snap.rowSet == nil {
				snap.rowSet = make(map[int]struct{})
			}
			snap.rowNumSet[r] = struct{}{}
			snap.rowSet[r] = struct{}{}
			snap.matches = append(snap.matches, datagrid.MatchTarget{
				Kind: datagrid.MatchRowNumber,
				Row:  r,
				Col:  -1,
			})
		}

		origRow := displayRows[r]
		var rowVals []any
		if origRow >= 0 && origRow < len(data) {
			rowVals = data[origRow]
		}
		for col := colLo; col <= colHi; col++ {
			origCol := visibleCols[col]
			if origCol < 0 || origCol >= len(fields) {
				continue
			}
			var val any
			if origCol < len(rowVals) {
				val = rowVals[origCol]
			}
			txt := db.FormatDisplayCell(val, fields[origCol].Type)
			if matchFn(txt) {
				if snap.cellSet == nil {
					snap.cellSet = make(map[uint64]struct{})
				}
				if snap.rowSet == nil {
					snap.rowSet = make(map[int]struct{})
				}
				snap.cellSet[resultCellKey(r, col)] = struct{}{}
				snap.rowSet[r] = struct{}{}
				snap.matches = append(snap.matches, datagrid.MatchTarget{
					Kind: datagrid.MatchCell,
					Row:  r,
					Col:  col,
				})
			}
		}
	}
	return snap
}

func (a *Module) OpenFind(tab *Document, initialQuery string) {
	if tab == nil {
		return
	}
	hasInitialQuery := initialQuery != ""
	if !hasInitialQuery && tab.ViewMode == 0 && tab.Grid.HasSelection {
		tab.ensureResultRows()
		tab.ensureVisibleColumns()
		sel := tab.Grid.Selection
		res := tab.QueryResult
		origCol := tab.sourceCol(sel.TX)
		if res != nil && sel.TX == sel.BX && sel.TY == sel.BY &&
			sel.TY >= 0 && sel.TY < len(tab.Rows) && origCol >= 0 && origCol < len(res.Fields) {
			row := tab.Rows[sel.TY]
			if row >= 0 && row < len(res.Data) {
				var value any
				if origCol < len(res.Data[row]) {
					value = res.Data[row][origCol]
				}
				if prefix, truncated := db.FormatDisplayCellPrefix(value, res.Fields[origCol].Type, findPrefillMaxRunes); !truncated {
					initialQuery = prefix
					hasInitialQuery = true
				}
			}
		}
	}
	f := &tab.Find
	f.Open = true
	f.focusReq = true
	if hasInitialQuery {
		f.Query = initialQuery
		f.inSelection = false
		f.hasScope = false
		f.cacheKey = ""
	}
	a.syncResultFind(tab)
}

func (a *Module) CloseFind(c *ui.Context, tab *Document) {
	if tab == nil {
		return
	}
	tab.Find.Open = false
	tab.Find.focusReq = false
	if tab.ViewMode == 0 && c != nil {
		tab.Grid.Handle.Focus(c)
	}
}

func (a *Module) syncResultFind(tab *Document) bool {
	if tab == nil {
		return false
	}
	tab.ensureResultRows()
	tab.ensureVisibleColumns()
	f := &tab.Find
	res := tab.QueryResult
	if res == nil || len(res.Fields) == 0 {
		f.resetResults()
		return false
	}

	if !f.inSelection {
		f.hasScope = false
	} else if !f.hasScope {
		if tab.Grid.HasSelection {
			f.selectionScope = tab.Grid.Selection
			f.hasScope = true
		} else {
			f.inSelection = false
		}
	}

	useScope := f.inSelection && f.hasScope
	key := fmt.Sprintf("%d|%d|%d|%d|%q|%v|%v|%v|%v|%d,%d,%d,%d",
		tab.Sequence,
		tab.colVisSeq,
		tab.appliedSort.Col,
		tab.appliedSort.Dir,
		f.Query,
		f.caseSensitive,
		f.wholeWord,
		f.UseRegex,
		useScope,
		f.selectionScope.TX,
		f.selectionScope.TY,
		f.selectionScope.BX,
		f.selectionScope.BY,
	)
	if f.cacheKey == key {
		return false
	}
	f.cacheKey = key
	f.searchSeq++
	f.searching = false
	f.Err = ""

	if f.Query == "" {
		f.applySnapshot(resultMatchSnapshot{})
		return true
	}

	matchFn, err := buildResultMatcher(f.Query, f.caseSensitive, f.wholeWord, f.UseRegex)
	if err != nil {
		f.Err = err.Error()
		f.applySnapshot(resultMatchSnapshot{})
		return true
	}

	if !resultFindShouldRunAsync(res.Fields, tab.visibleCols, res.Data, tab.Rows) || (a.MainWindow == nil && a.DispatchOverride == nil) {
		snap := computeResultMatches(res.Fields, tab.visibleCols, res.Data, tab.Rows, matchFn, useScope, f.selectionScope)
		f.applySnapshot(snap)
		a.jumpToResultMatch(tab)
		return true
	}

	seq := f.searchSeq
	f.searching = true
	f.applySnapshot(resultMatchSnapshot{})

	tabID := tab.ID
	resSeq := tab.Sequence
	fields := slices.Clone(res.Fields)
	visibleCols := slices.Clone(tab.visibleCols)
	data := res.Data
	rows := slices.Clone(tab.Rows)
	scope := f.selectionScope
	window := a.MainWindow
	a.Invalidate()

	go func() {
		snap := computeResultMatches(fields, visibleCols, data, rows, matchFn, useScope, scope)
		a.DispatchFor(window, func() {
			// Resolve current state after the worker finishes: the tab may have
			// closed, or the user may have changed the result or search options.
			t := a.FindDocument(tabID)
			if t == nil {
				return
			}
			rf := &t.Find
			if rf.searchSeq != seq || t.Sequence != resSeq || rf.cacheKey != key {
				return
			}
			rf.searching = false
			rf.applySnapshot(snap)
			a.jumpToResultMatch(t)
		})
	}()
	return true
}

func resultFindShouldRunAsync(fields []db.Field, visibleCols []int, data [][]any, rows []int) bool {
	if len(rows)*len(visibleCols) > resultFindAsyncThreshold {
		return true
	}
	for _, origCol := range visibleCols {
		if origCol < 0 || origCol >= len(fields) {
			continue
		}
		cat := db.CategorizeType(fields[origCol].Type)
		if cat == db.TypeComplex || cat == db.TypeJSON {
			return true
		}
	}
	sampleRows := min(len(rows), 20)
	for r := range sampleRows {
		origRow := rows[r]
		if origRow < 0 || origRow >= len(data) {
			continue
		}
		rowVals := data[origRow]
		for _, origCol := range visibleCols {
			if origCol < 0 || origCol >= len(rowVals) {
				continue
			}
			switch v := rowVals[origCol].(type) {
			case string:
				if len(v) > resultFindLargeStringBytes {
					return true
				}
			case []any, map[string]any, duckdb.OrderedMap, *duckdb.OrderedMap:
				return true
			}
		}
	}
	return false
}

func (a *Module) stepResultFind(tab *Document, delta int) {
	if tab == nil {
		return
	}
	a.syncResultFind(tab)
	f := &tab.Find
	n := len(f.Matches)
	if n == 0 {
		return
	}
	if f.Current < 0 || f.Current >= n {
		if delta < 0 {
			f.Current = n - 1
		} else {
			f.Current = 0
		}
	} else {
		f.Current = (f.Current + delta%n + n) % n
	}
	a.jumpToResultMatch(tab)
}

func (a *Module) jumpToResultMatch(tab *Document) {
	if tab == nil {
		return
	}
	f := &tab.Find
	if f.Current < 0 || f.Current >= len(f.Matches) {
		return
	}
	target := f.Matches[f.Current]
	if tab.ViewMode == 0 {
		tab.Grid.ScrollToMatch(target)
		if target.Kind == datagrid.MatchCell {
			tab.Grid.SelectCell(target.Row, target.Col, false)
		}
		return
	}
	if target.Kind == datagrid.MatchCell || target.Kind == datagrid.MatchRowNumber {
		if flat := tab.JSONViewer.FlatIndexOfRoot(target.Row); flat >= 0 {
			tab.JSONViewer.List.ScrollTo(flat, ui.Center)
		}
	}
}

func (tab *State) resultMatchAt(kind datagrid.MatchKind, row, col int) (matched, current bool) {
	f := &tab.Find
	if !f.Open || f.Query == "" || len(f.Matches) == 0 {
		return false, false
	}
	switch kind {
	case datagrid.MatchHeader:
		_, matched = f.headerSet[col]
	case datagrid.MatchRowNumber:
		_, matched = f.rowNumSet[row]
	case datagrid.MatchCell:
		_, matched = f.cellSet[resultCellKey(row, col)]
	}
	if !matched {
		return false, false
	}
	if f.Current >= 0 && f.Current < len(f.Matches) {
		cur := f.Matches[f.Current]
		current = cur.Kind == kind && cur.Row == row && cur.Col == col
	}
	return matched, current
}

func (tab *State) resultJSONMatchAt(rootIdx int) (matched, current bool) {
	f := &tab.Find
	if !f.Open || f.Query == "" || len(f.Matches) == 0 {
		return false, false
	}
	_, matched = f.rowSet[rootIdx]
	if !matched {
		return false, false
	}
	if f.Current >= 0 && f.Current < len(f.Matches) {
		cur := f.Matches[f.Current]
		if (cur.Kind == datagrid.MatchCell || cur.Kind == datagrid.MatchRowNumber) && cur.Row == rootIdx {
			current = true
		}
	}
	return matched, current
}

func (a *Module) resultFindBarView(c *ui.Context, tab *Document) {
	f := &tab.Find
	if !f.Open {
		return
	}

	a.syncResultFind(tab)
	t := c.Theme()
	p := a.CurrentPalette()

	bar := ui.Row(c.Key("result-find-bar")).
		Absolute().Top(6).Right(12).
		Padding(4, 6).Gap(6).AlignItems(ui.Center).
		Radius(6).Background(p.Chrome).Border(1, p.Border).
		Role(ui.RoleToolbar).Label("Find in results").
		Cursor(ui.CursorDefault).
		HandleInput(func(ui.InputEvent) bool { return false })
	if p.Dark {
		bar.Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.36))
	} else {
		bar.Shadow(0, 4, 14, 0, ui.RGBA(20, 20, 40, 0.14))
	}

	bar.Children(func() {
		inputBorder := p.Border
		switch {
		case f.Err != "":
			inputBorder = t.Danger
		case f.inputHandle.Focused(c):
			inputBorder = p.Accent
		}

		ui.Row(c).Height(24).Padding(0, 3, 0, 7).Gap(2).AlignItems(ui.Center).
			Radius(4).Background(p.Surface).Border(1, inputBorder).Children(func() {
			in := ui.TextInputBase(c.Key("result-find-input"), &f.Query).
				Bind(&f.inputHandle).
				Width(165).MinWidth(80).FontSize(12).
				Placeholder("Find").PlaceholderColor(p.Placeholder).
				FocusRing(false).Label("Find in results input")
			if f.focusReq {
				f.focusReq = false
				in.Focus().SetTextSelection(0, utf8.RuneCountInString(f.Query))
			}
			in.OnTextKey(func(k ui.TextKey) bool {
				switch {
				case k.Key == ui.KeyEnter && k.Mods == 0:
					a.stepResultFind(tab, 1)
					return true
				case k.Key == ui.KeyEnter && k.Mods == ui.Shift:
					a.stepResultFind(tab, -1)
					return true
				case k.Key == ui.KeyEscape && k.Mods == 0:
					a.CloseFind(c, tab)
					return true
				case k.Key == ui.KeyG && k.Mods == ui.Cmd:
					a.stepResultFind(tab, 1)
					return true
				case k.Key == ui.KeyG && k.Mods == (ui.Cmd|ui.Shift):
					a.stepResultFind(tab, -1)
					return true
				case k.Key == ui.KeyF && k.Mods == ui.Cmd:
					f.inputHandle.SelectAll(c)
					return true
				}
				return false
			})

			optionToggle := func(on *bool, icon *ui.SVG, label string) {
				b := ui.ToggleBase(c, on).Size(20, 20).Radius(3).Center().
					KeepFocus().FocusRing(false).Label(label).Tooltip(label)
				col := p.Muted
				if *on {
					b.Background(p.Accent.Alpha(0.20))
					col = p.Accent
				} else if b.Hovered() {
					b.Background(p.Hover)
					col = p.Text
				}
				b.Children(func() {
					ui.Icon(c, icon).FontSize(12).TextColor(col)
				})
			}

			optionToggle(&f.caseSensitive, lucide.IconCase, "Match Case")
			optionToggle(&f.wholeWord, lucide.IconWord, "Match Whole Word")
			optionToggle(&f.UseRegex, lucide.IconRegex, "Use Regular Expression")
		})

		if a.syncResultFind(tab) {
			c.Invalidate()
		}

		statusText := ""
		statusCol := t.TextMuted
		switch {
		case f.Err != "":
			statusText = "Invalid regex"
			statusCol = t.Danger
		case f.searching:
			statusText = "Searching…"
		case f.Query != "" && len(f.Matches) == 0:
			statusText = "No results"
			statusCol = t.Danger
		case len(f.Matches) > 0:
			statusText = fmt.Sprintf("%d of %d", f.Current+1, len(f.Matches))
		}
		statusEl := ui.Text(c, statusText).FontSize(11.5).TextColor(statusCol).
			FontFeatures("tnum").MinWidth(48).SingleLine().Role(ui.RoleStatus)
		if f.Err != "" {
			statusEl.Tooltip(f.Err)
		}

		navButton := func(icon *ui.SVG, label, tip string, disabled bool) bool {
			b := ui.ButtonBase(c).Size(22, 22).Radius(4).Center().
				KeepFocus().FocusRing(false).Disabled(disabled).
				Label(label).Tooltip(tip)
			col := p.Muted
			if b.Pressed() && !disabled {
				b.Background(p.SurfacePressed)
				col = p.Text
			} else if b.Hovered() && !disabled {
				b.Background(p.Hover)
				col = p.Text
			}
			b.Children(func() {
				ui.Icon(c, icon).FontSize(13).TextColor(col)
			})
			return b.Clicked()
		}

		noMatches := len(f.Matches) == 0
		if navButton(lucide.IconArrowUp, "Previous Match", "Previous Match (⇧↵)", noMatches) {
			a.stepResultFind(tab, -1)
			c.Invalidate()
		}
		if navButton(lucide.IconArrowDown, "Next Match", "Next Match (↵)", noMatches) {
			a.stepResultFind(tab, 1)
			c.Invalidate()
		}

		if tab.ViewMode == 0 {
			canScope := f.inSelection || tab.Grid.HasSelection
			selToggle := ui.ToggleBase(c, &f.inSelection).Size(22, 22).Radius(4).Center().
				KeepFocus().FocusRing(false).Disabled(!canScope).
				Label("Find in Selection").Tooltip("Find in Selection")
			selCol := p.Muted
			if f.inSelection {
				selToggle.Background(p.Accent.Alpha(0.20))
				selCol = p.Accent
			} else if selToggle.Hovered() && canScope {
				selToggle.Background(p.Hover)
				selCol = p.Text
			}
			selToggle.Children(func() {
				ui.Icon(c, lucide.IconFindInSelection).FontSize(13).TextColor(selCol)
			})
		}

		if navButton(lucide.IconX, "Close Find", "Close (Esc)", false) {
			a.CloseFind(c, tab)
		}
	})

	if a.syncResultFind(tab) {
		c.Invalidate()
	}
}
