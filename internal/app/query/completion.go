package query

import (
	"duckcat/internal/db"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
)

var coreSQLKeywords = []string{
	"SELECT",
	"FROM",
	"WHERE",
	"LIMIT",
	"OFFSET",
	"ORDER",
	"ORDER BY",
	"GROUP",
	"GROUP BY",
	"HAVING",
	"JOIN",
	"LEFT",
	"LEFT JOIN",
	"INNER",
	"INNER JOIN",
	"RIGHT",
	"RIGHT JOIN",
	"FULL",
	"FULL OUTER JOIN",
	"CROSS",
	"CROSS JOIN",
	"OUTER",
	"ON",
	"USING",
	"AS",
	"DISTINCT",
	"ALL",
	"AND",
	"OR",
	"NOT",
	"IN",
	"IS",
	"IS NULL",
	"IS NOT NULL",
	"BETWEEN",
	"LIKE",
	"ILIKE",
	"SIMILAR TO",
	"EXISTS",
	"CASE",
	"WHEN",
	"THEN",
	"ELSE",
	"END",
	"ASC",
	"DESC",
	"NULLS FIRST",
	"NULLS LAST",
	"UNION",
	"UNION ALL",
	"INTERSECT",
	"EXCEPT",
	"WITH",
	"RECURSIVE",
	"VALUES",
	"INSERT",
	"INSERT INTO",
	"INTO",
	"UPDATE",
	"SET",
	"DELETE",
	"DELETE FROM",
	"CREATE",
	"CREATE TABLE",
	"CREATE OR REPLACE TABLE",
	"CREATE VIEW",
	"CREATE OR REPLACE VIEW",
	"CREATE SCHEMA",
	"TABLE",
	"VIEW",
	"SCHEMA",
	"DROP",
	"DROP TABLE",
	"DROP VIEW",
	"ALTER",
	"ALTER TABLE",
	"TRUNCATE",
	"COPY",
	"ATTACH",
	"DETACH",
	"USE",
	"SHOW",
	"DESCRIBE",
	"SUMMARIZE",
	"EXPLAIN",
	"EXPLAIN ANALYZE",
	"PRAGMA",
	"CALL",
	"CAST",
	"TRY_CAST",
	"COALESCE",
	"NULLIF",
	"OVER",
	"PARTITION BY",
	"WINDOW",
	"QUALIFY",
	"PIVOT",
	"UNPIVOT",
	"EXCLUDE",
	"REPLACE",
	"FILTER",
	"RETURNING",
	"BY",
	"TRUE",
	"FALSE",
	"NULL",
	"DEFAULT",
	"PRIMARY KEY",
	"UNIQUE",
	"CHECK",
	"REFERENCES",
	"INDEX",
	"TEMP",
	"TEMPORARY",
	"IF EXISTS",
	"IF NOT EXISTS",
}

var coreSQLTypes = []string{
	"INTEGER",
	"INT",
	"BIGINT",
	"SMALLINT",
	"TINYINT",
	"HUGEINT",
	"UBIGINT",
	"UINTEGER",
	"DOUBLE",
	"FLOAT",
	"DECIMAL",
	"VARCHAR",
	"TEXT",
	"BOOLEAN",
	"BLOB",
	"DATE",
	"TIME",
	"TIMESTAMP",
	"TIMESTAMPTZ",
	"INTERVAL",
	"UUID",
	"JSON",
	"LIST",
	"STRUCT",
	"MAP",
	"ENUM",
	"ARRAY",
}

func inSQLCommentOrString(sql string, offset int) bool {
	if offset < 0 {
		return false
	}
	if offset > len(sql) {
		offset = len(sql)
	}
	const (
		stateNormal = iota
		stateSingleQuote
		stateDoubleQuote
		stateLineComment
		stateBlockComment
	)
	state := stateNormal
	for i := 0; i < offset; i++ {
		ch := sql[i]
		switch state {
		case stateNormal:
			if ch == '\'' {
				state = stateSingleQuote
			} else if ch == '"' {
				state = stateDoubleQuote
			} else if ch == '-' && i+1 < offset && sql[i+1] == '-' {
				state = stateLineComment
				i++
			} else if ch == '/' && i+1 < offset && sql[i+1] == '*' {
				state = stateBlockComment
				i++
			}
		case stateSingleQuote:
			if ch == '\'' {
				if i+1 < offset && sql[i+1] == '\'' {
					i++
				} else {
					state = stateNormal
				}
			}
		case stateDoubleQuote:
			if ch == '"' {
				if i+1 < offset && sql[i+1] == '"' {
					i++
				} else {
					state = stateNormal
				}
			}
		case stateLineComment:
			if ch == '\n' {
				state = stateNormal
			}
		case stateBlockComment:
			if ch == '*' && i+1 < offset && sql[i+1] == '/' {
				state = stateNormal
				i++
			}
		}
	}
	return state == stateSingleQuote || state == stateLineComment || state == stateBlockComment
}

func isSQLIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// dotCompletionContext extracts dot-separated qualifiers right before wordStart
// (for example, "duckcat.main." -> ["duckcat", "main"]).
func dotCompletionContext(sql string, wordStart int) ([]string, bool) {
	if wordStart <= 0 || wordStart > len(sql) {
		return nil, false
	}
	pos := wordStart
	if sql[pos-1] != '.' {
		return nil, false
	}

	var parts []string
	for pos > 0 && sql[pos-1] == '.' {
		pos-- // skip '.'
		if pos == 0 {
			return nil, false
		}
		var ident string
		if sql[pos-1] == '"' {
			end := pos - 1
			j := end - 1
			for j >= 0 {
				if sql[j] == '"' {
					if j > 0 && sql[j-1] == '"' {
						j -= 2
						continue
					}
					break
				}
				j--
			}
			if j < 0 {
				return nil, false
			}
			ident = strings.ReplaceAll(sql[j+1:end], `""`, `"`)
			pos = j
		} else {
			end := pos
			for pos > 0 {
				r, size := utf8.DecodeLastRuneInString(sql[:pos])
				if !isSQLIdentRune(r) {
					break
				}
				pos -= size
			}
			ident = sql[pos:end]
		}
		if ident == "" || isAllDigits(ident) {
			return nil, false
		}
		parts = append(parts, ident)
	}
	if len(parts) == 0 {
		return nil, false
	}
	slices.Reverse(parts)
	return parts, true
}

// catalogCompletions includes every loaded database regardless of the active
// editor context. Qualifiers only narrow an explicitly qualified identifier.
func (a *Module) catalogCompletions(tab *Tab, qualifiers []string) []editor.Completion {
	var items []editor.Completion
	seen := make(map[string]bool)
	loadedDatabases := make(map[string]bool, len(a.Catalog.Databases))
	for _, node := range a.Catalog.Databases {
		loadedDatabases[strings.ToLower(node.Label)] = true
	}
	add := func(label string, kind editor.CompletionKind, detail, insert string) {
		key := fmt.Sprintf("%d:%s:%s", kind, strings.ToLower(label), detail)
		if label == "" || seen[key] {
			return
		}
		seen[key] = true
		items = append(items, editor.Completion{Label: label, Kind: kind, Detail: detail, Insert: insert})
	}
	matches := func(parts ...string) bool {
		if len(qualifiers) != len(parts) {
			return false
		}
		for i, part := range parts {
			if !strings.EqualFold(qualifiers[i], part) {
				return false
			}
		}
		return true
	}
	if len(qualifiers) == 0 {
		for _, node := range a.Catalog.Databases {
			add(node.Label, editor.CompletionModule, "database", completionIdentifier(node.Label))
		}
	}
	for _, entry := range a.Catalog.CompletionEntries {
		if !loadedDatabases[strings.ToLower(entry.Database)] {
			continue
		}
		if len(qualifiers) == 0 || matches(entry.Database) {
			add(entry.Schema, editor.CompletionModule, "schema · "+entry.Database, completionIdentifier(entry.Schema))
		}
		if entry.Table == "" {
			continue
		}
		if len(qualifiers) == 0 || matches(entry.Schema) || matches(entry.Database, entry.Schema) {
			insert := completionIdentifier(entry.Table)
			if len(qualifiers) == 0 && (tab == nil || !strings.EqualFold(entry.Database, tab.Database) || !strings.EqualFold(entry.Schema, tab.Schema)) {
				insert = db.QuoteIdentifier(entry.Database) + "." + db.QuoteIdentifier(entry.Schema) + "." + db.QuoteIdentifier(entry.Table)
			}
			add(entry.Table, editor.CompletionType, entry.Kind+" · "+entry.Database+"."+entry.Schema, insert)
		}
		if entry.Column != "" && (len(qualifiers) == 0 || matches(entry.Table) || matches(entry.Schema, entry.Table) || matches(entry.Database, entry.Schema, entry.Table)) {
			detail := "column · " + entry.Database + "." + entry.Schema + "." + entry.Table + " · " + entry.DataType
			add(entry.Column, editor.CompletionField, detail, completionIdentifier(entry.Column))
		}
	}
	return items
}

// Keep ordinary names readable and quote names containing spaces, punctuation
// or a leading digit. Quoted identifiers also work after quoted qualifiers.
func completionIdentifier(name string) string {
	for i, r := range name {
		if !(unicode.IsLetter(r) || r == '_' || i > 0 && unicode.IsDigit(r)) {
			return db.QuoteIdentifier(name)
		}
	}
	return name
}

func (a *Module) buildSQLCompletions(tab *Tab, req editor.CompletionRequest) []editor.Completion {
	sql := ""
	if tab != nil && tab.Editor != nil {
		sql = tab.Editor.Buffer.String()
	}
	if !req.Explicit && inSQLCommentOrString(sql, req.Offset) {
		return nil
	}

	wordStart := max(0, req.Offset-len(req.Prefix))
	if qualifiers, hasDot := dotCompletionContext(sql, wordStart); hasDot {
		if items := a.catalogCompletions(tab, qualifiers); len(items) > 0 {
			return items
		}
		if !req.Explicit && req.Prefix == "" {
			return nil
		}
	} else if !req.Explicit && req.Prefix == "" {
		return nil
	}

	preferLower := req.Prefix != "" && !strings.ContainsFunc(req.Prefix, unicode.IsUpper)
	keywordCase := strings.ToLower
	if tab != nil && tab.UppercaseKeywords {
		keywordCase = strings.ToUpper
	}
	seen := make(map[string]bool)
	var items []editor.Completion
	add := func(label string, kind editor.CompletionKind, detail string, matchTypedCase bool) {
		key := fmt.Sprintf("%d:%s", kind, strings.ToLower(label))
		if label == "" || seen[key] {
			return
		}
		seen[key] = true
		comp := editor.Completion{Label: label, Kind: kind, Detail: detail}
		if matchTypedCase && preferLower {
			comp.FilterText = strings.ToLower(label)
		}
		items = append(items, comp)
	}
	for _, kw := range coreSQLKeywords {
		add(keywordCase(kw), editor.CompletionKeyword, "keyword", true)
	}
	for _, kw := range a.Catalog.Keywords {
		add(keywordCase(kw), editor.CompletionKeyword, "keyword", true)
	}
	for _, typ := range coreSQLTypes {
		add(keywordCase(typ), editor.CompletionType, "type", true)
	}
	items = append(items, a.catalogCompletions(tab, nil)...)
	for _, fn := range a.Catalog.Functions {
		add(fn, editor.CompletionFunction, "function", false)
	}
	return items
}
