package query

import (
	"duckcat/internal/app/host"
	"duckcat/internal/db"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Dirty reports whether the tab has unsaved changes.
func (tab *Tab) Dirty() bool {
	if tab.SavedName == "" {
		return strings.TrimSpace(tab.Content) != "" || tab.UppercaseKeywords
	}
	return tab.Content != tab.savedContent ||
		tab.Database != tab.savedDatabase ||
		tab.Schema != tab.savedSchema ||
		tab.UppercaseKeywords != tab.savedUppercaseKeywords
}

// syncEditor ensures the editor state exists, mirrors buffer edits, and refreshes active statement highlighting.
func (tab *Tab) syncEditor(a *Module, theme *ui.Theme) {
	if tab.SplitPercent <= 0 {
		tab.SplitPercent = 50
	}
	if tab.MaxRows <= 0 {
		tab.MaxRows = db.MAX_ROWS_QUERY
	}
	if tab.Editor == nil {
		buffer := editor.NewBuffer(tab.Content)
		buffer.SetLanguage(editor.LanguageNamed("sql"))
		tab.Editor = &editor.State{
			Buffer:         buffer,
			Label:          "SQL editor " + tab.Title,
			Font:           ui.Font{Size: host.EditorFontSize},
			SoftWrap:       tab.SoftWrap,
			KeepScrollbars: true,
		}
		suppressAltText := false
		tab.Editor.OnInput = func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputText {
				if suppressAltText {
					suppressAltText = false
					return true
				}
				return false
			}
			suppressAltText = false
			if ev.Kind != ui.InputKeyDown {
				return false
			}
			switch {
			case ev.Mods == ui.Cmd && ev.Key == ui.KeyR:
				a.RunQuery(tab, false)
				return true
			case ev.Mods == (ui.Cmd|ui.Shift) && ev.Key == ui.KeyR:
				a.RunQuery(tab, true)
				return true
			case ev.Mods == ui.Cmd && ev.Key == ui.KeyPeriod && tab.Querying:
				a.StopQuery(tab)
				return true
			case ev.Mods == ui.Alt && ev.Key == ui.KeyZ:
				if !ev.Repeat {
					tab.SoftWrap = !tab.SoftWrap
					tab.Editor.SoftWrap = tab.SoftWrap
					a.Invalidate()
				}
				suppressAltText = true
				return true
			case ev.Mods == (ui.Alt|ui.Shift) && ev.Key == ui.KeyI:
				if !ev.Repeat {
					addCursorsToLineEnds(tab.Editor)
				}
				suppressAltText = true
				return true
			}
			return false
		}
		tab.Editor.ContextMenu = func(m *ui.Menu) {
			m.Separator()
			if m.Item("Run Selection or All").Shortcut(ui.Cmd, ui.KeyR).Disabled(tab.Querying).Chosen() {
				a.RunQuery(tab, false)
			}
			if m.Item("Run All Statements").Shortcut(ui.Cmd|ui.Shift, ui.KeyR).Disabled(tab.Querying).Chosen() {
				a.RunQuery(tab, true)
			}
		}
		tab.Editor.OnCompletion = func(req editor.CompletionRequest) {
			items := a.buildSQLCompletions(tab, req)
			start := req.Offset - len(req.Prefix)
			tab.Editor.ShowCompletions(start, items)
		}
		tab.Editor.RenderCompletions = renderSQLCompletions
	}

	tab.Editor.Font = ui.Font{Size: host.EditorFontSize}
	tab.Editor.SoftWrap = tab.SoftWrap
	tab.Editor.Indent = editor.IndentSpaces
	if tab.UseTabs {
		tab.Editor.Indent = editor.IndentTabs
	}
	tab.Editor.Theme = a.CurrentPalette().EditorTheme()

	version := tab.Editor.Buffer.Version()
	if version != tab.editorVersion {
		tab.Content = tab.Editor.Buffer.String()
		tab.editorVersion = version
	}
	if tab.Dirty() {
		tab.Temporarily = false
	}

	if theme != nil {
		tab.refreshActiveStatementHighlight(version, theme)
	}
}

func (tab *Tab) refreshActiveStatementHighlight(version uint64, theme *ui.Theme) {
	if tab.Editor == nil {
		return
	}
	cursorPos := tab.Editor.CursorPos()
	selEmpty := tab.Editor.Selection().Empty()
	if version == tab.lastHighlightVersion &&
		cursorPos.Line == tab.lastCursorLine &&
		selEmpty == tab.lastSelectedEmpty &&
		theme.Accent == tab.lastHighlightAccent {
		return
	}
	tab.lastHighlightVersion = version
	tab.lastCursorLine = cursorPos.Line
	tab.lastSelectedEmpty = selEmpty
	tab.lastHighlightAccent = theme.Accent

	if !selEmpty {
		tab.hasActiveStmt = false
		tab.Editor.LineBackgrounds = nil
		return
	}

	stmt, ok := db.StatementAtCursor(tab.Content, tab.Editor.Cursor())
	tab.activeStmt = stmt
	tab.hasActiveStmt = ok
	if !ok {
		tab.Editor.LineBackgrounds = nil
		return
	}
	tab.Editor.LineBackgrounds = []editor.LineBackground{
		{
			First: stmt.StartLine,
			Last:  stmt.EndLine,
			Color: theme.Accent.Alpha(0.06),
		},
	}
}

// addCursorsToLineEnds places a collapsed caret at the end of every line spanned
// by the current selections (matching VS Code's Shift+Option+I / Alt+Shift+I).
func addCursorsToLineEnds(ed *editor.State) bool {
	if ed == nil || ed.Buffer == nil {
		return false
	}
	sels := ed.Selections()
	if len(sels) == 0 {
		return false
	}
	snap := ed.Buffer.Snapshot()
	var next []editor.Selection
	for _, s := range sels {
		start, end := s.Start(), s.End()
		firstLine, lastLine := snap.LineOf(start), snap.LineOf(end)
		if lastLine > firstLine && end == snap.LineStart(lastLine) {
			lastLine--
		}
		for line := firstLine; line <= lastLine; line++ {
			at := snap.LineEnd(line)
			next = append(next, editor.Selection{Anchor: at, Head: at})
		}
	}
	if len(next) == 0 {
		return false
	}
	ed.SetSelections(next...)
	return true
}
