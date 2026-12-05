package query

import (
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

func (a *Module) dotQualifiedCompletions(tab *Tab, qualifiers []string) []editor.Completion {
	seen := make(map[string]bool)
	var items []editor.Completion
	add := func(label string, kind editor.CompletionKind, detail string) {
		if label == "" || seen[strings.ToLower(label)] {
			return
		}
		seen[strings.ToLower(label)] = true
		items = append(items, editor.Completion{
			Label:  label,
			Kind:   kind,
			Detail: detail,
		})
	}

	switch len(qualifiers) {
	case 1:
		q := qualifiers[0]
		for _, dbNode := range a.Catalog.Databases {
			if strings.EqualFold(dbNode.Label, q) {
				for _, schemaName := range a.Catalog.SchemasByDB[dbNode.Label] {
					add(schemaName, editor.CompletionModule, "schema")
				}
				for _, schemaNode := range dbNode.Children {
					add(schemaNode.Label, editor.CompletionModule, "schema")
				}
			}
		}
		for dbName, schemas := range a.Catalog.SchemasByDB {
			if strings.EqualFold(dbName, q) {
				for _, schemaName := range schemas {
					add(schemaName, editor.CompletionModule, "schema")
				}
			}
		}

		// Also support schema.table against the active database (or any loaded database).
		activeDB := ""
		if tab != nil {
			activeDB = tab.Database
		}
		for _, dbNode := range a.Catalog.Databases {
			if activeDB != "" && !strings.EqualFold(dbNode.Label, activeDB) {
				continue
			}
			for _, schemaNode := range dbNode.Children {
				if strings.EqualFold(schemaNode.Label, q) {
					for _, obj := range schemaNode.Children {
						add(obj.Label, editor.CompletionType, obj.Type)
					}
				}
			}
		}
	case 2:
		dbQ, schemaQ := qualifiers[0], qualifiers[1]
		for _, dbNode := range a.Catalog.Databases {
			if !strings.EqualFold(dbNode.Label, dbQ) {
				continue
			}
			for _, schemaNode := range dbNode.Children {
				if strings.EqualFold(schemaNode.Label, schemaQ) {
					for _, obj := range schemaNode.Children {
						add(obj.Label, editor.CompletionType, obj.Type)
					}
				}
			}
		}
	}
	return items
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
		dotItems := a.dotQualifiedCompletions(tab, qualifiers)
		if len(dotItems) > 0 {
			return dotItems
		}
		if !req.Explicit && req.Prefix == "" {
			return nil
		}
	} else if !req.Explicit && req.Prefix == "" {
		return nil
	}

	preferLower := req.Prefix != "" && !strings.ContainsFunc(req.Prefix, unicode.IsUpper)

	seen := make(map[string]bool, len(coreSQLKeywords)+len(a.Catalog.Keywords)+len(a.Catalog.Functions)+32)
	items := make([]editor.Completion, 0, len(coreSQLKeywords)+len(a.Catalog.Keywords)+len(a.Catalog.Functions)+32)

	add := func(label string, kind editor.CompletionKind, detail string, matchTypedCase bool) {
		if label == "" {
			return
		}
		key := strings.ToLower(label)
		if seen[key] {
			return
		}
		seen[key] = true
		comp := editor.Completion{
			Label:  label,
			Kind:   kind,
			Detail: detail,
		}
		if matchTypedCase && preferLower {
			comp.FilterText = key
		}
		items = append(items, comp)
	}

	for _, kw := range coreSQLKeywords {
		add(kw, editor.CompletionKeyword, "keyword", true)
	}
	for _, kw := range a.Catalog.Keywords {
		add(strings.ToUpper(kw), editor.CompletionKeyword, "keyword", true)
	}
	for _, typ := range coreSQLTypes {
		add(typ, editor.CompletionType, "type", true)
	}
	for _, dbNode := range a.Catalog.Databases {
		add(dbNode.Label, editor.CompletionModule, "database", false)
		for _, schemaNode := range dbNode.Children {
			add(schemaNode.Label, editor.CompletionModule, "schema", false)
			for _, obj := range schemaNode.Children {
				add(obj.Label, editor.CompletionType, obj.Type, false)
			}
		}
	}
	if tab != nil && tab.Database != "" {
		for _, s := range a.Catalog.SchemasByDB[tab.Database] {
			add(s, editor.CompletionModule, "schema", false)
		}
	}
	for _, fn := range a.Catalog.Functions {
		add(fn, editor.CompletionFunction, "function", false)
	}

	return items
}
