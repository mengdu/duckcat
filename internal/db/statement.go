package db

import (
	"strings"
	"unicode"
)

// Statement represents a single executable SQL statement and its source location.
type Statement struct {
	SQL         string
	StartOffset int
	EndOffset   int
	StartLine   int // 0-based
	EndLine     int // 0-based
}

var starterKeywords = map[string]bool{
	"SELECT":     true,
	"SHOW":       true,
	"CREATE":     true,
	"DROP":       true,
	"ALTER":      true,
	"INSERT":     true,
	"UPDATE":     true,
	"DELETE":     true,
	"CALL":       true,
	"ATTACH":     true,
	"DETACH":     true,
	"INSTALL":    true,
	"LOAD":       true,
	"USE":        true,
	"PRAGMA":     true,
	"DESCRIBE":   true,
	"DESC":       true,
	"EXPLAIN":    true,
	"SUMMARIZE":  true,
	"COPY":       true,
	"FORCE":      true,
	"CHECKPOINT": true,
	"WITH":       true,
	"FROM":       true,
	"VALUES":     true,
	"PIVOT":      true,
	"UNPIVOT":    true,
	"SET":        true,
	"RESET":      true,
	"EXPORT":     true,
	"IMPORT":     true,
	"BEGIN":      true,
	"COMMIT":     true,
	"ROLLBACK":   true,
	"TRUNCATE":   true,
	"VACUUM":     true,
	"ANALYZE":    true,
}

var continuationKeywords = map[string]bool{
	"UNION":     true,
	"ALL":       true,
	"INTERSECT": true,
	"EXCEPT":    true,
	"AS":        true,
	"BY":        true,
	"AND":       true,
	"OR":        true,
	"ON":        true,
	"WHERE":     true,
	"SET":       true,
	"VALUES":    true,
	"IN":        true,
	"INTO":      true,
	"JOIN":      true,
	"USING":     true,
	"THEN":      true,
	"ELSE":      true,
	"CASE":      true,
	"WHEN":      true,
}

var cteMainKeywords = map[string]bool{
	"SELECT": true,
	"INSERT": true,
	"UPDATE": true,
	"DELETE": true,
	"FROM":   true,
	"VALUES": true,
}

var ddlKeywords = map[string]bool{
	"CREATE":  true,
	"DROP":    true,
	"ALTER":   true,
	"ATTACH":  true,
	"DETACH":  true,
	"INSTALL": true,
	"LOAD":    true,
	"USE":     true,
}

// SplitStatements splits SQL text into executable statements.
// It respects strings, comments, dollar-quoted blocks, parentheses, semicolons,
// blank-line boundaries, and Duckcat's semicolon-less line-separated statements.
func SplitStatements(sql string) []Statement {
	n := len(sql)
	if n == 0 {
		return nil
	}

	var out []Statement
	chunkStart := 0
	depth := 0
	hasCode := false
	firstKeyword := ""
	lastToken := ""
	seenCTEMain := false
	blankLinePending := false

	emit := func(end int) {
		if stmt, ok := trimStatement(sql, chunkStart, end); ok {
			out = append(out, stmt)
		}
		chunkStart = end
		hasCode = false
		firstKeyword = ""
		lastToken = ""
		seenCTEMain = false
		blankLinePending = false
	}

	for i := 0; i < n; {
		b := sql[i]

		// Line comment -- ...
		if b == '-' && i+1 < n && sql[i+1] == '-' {
			i += 2
			for i < n && sql[i] != '\n' {
				i++
			}
			continue
		}

		// Block comment /* ... */
		if b == '/' && i+1 < n && sql[i+1] == '*' {
			i += 2
			commentDepth := 1
			for i < n && commentDepth > 0 {
				if sql[i] == '/' && i+1 < n && sql[i+1] == '*' {
					commentDepth++
					i += 2
					continue
				}
				if sql[i] == '*' && i+1 < n && sql[i+1] == '/' {
					commentDepth--
					i += 2
					continue
				}
				i++
			}
			continue
		}

		// Single-quoted string '...'
		if b == '\'' {
			hasCode = true
			blankLinePending = false
			lastToken = "'"
			i++
			for i < n {
				if sql[i] == '\'' {
					i++
					if i < n && sql[i] == '\'' {
						i++
						continue
					}
					break
				}
				i++
			}
			continue
		}

		// Double-quoted identifier "..."
		if b == '"' {
			hasCode = true
			blankLinePending = false
			lastToken = `"`
			i++
			for i < n {
				if sql[i] == '"' {
					i++
					if i < n && sql[i] == '"' {
						i++
						continue
					}
					break
				}
				i++
			}
			continue
		}

		// Dollar-quoted string $tag$...$tag$
		if b == '$' {
			if tag, tagLen, ok := parseDollarTag(sql[i:]); ok {
				hasCode = true
				blankLinePending = false
				lastToken = "$"
				i += tagLen
				if endRel := strings.Index(sql[i:], tag); endRel >= 0 {
					i += endRel + len(tag)
				} else {
					i = n
				}
				continue
			}
		}

		// Newline handling for blank lines and line-start keyword detection.
		if b == '\n' {
			i++
			j := i
			for j < n && (sql[j] == ' ' || sql[j] == '\t' || sql[j] == '\r') {
				j++
			}
			if j < n && sql[j] == '\n' {
				if hasCode && depth == 0 {
					blankLinePending = true
				}
				continue
			}
			if hasCode && depth == 0 && j < n {
				if blankLinePending {
					// Split on blank line if next line isn't just a comment or continuation.
					if !startsComment(sql[j:]) {
						kw := leadingWordUpper(sql[j:])
						if !continuationKeywords[kw] {
							emit(j)
							i = j
							continue
						}
					}
				} else if shouldSplitAtLineStart(sql[j:], firstKeyword, lastToken, &seenCTEMain) {
					emit(j)
					i = j
					continue
				}
			}
			continue
		}

		if isSpace(b) {
			i++
			continue
		}

		if b == '(' {
			depth++
			hasCode = true
			blankLinePending = false
			lastToken = "("
			i++
			continue
		}
		if b == ')' {
			if depth > 0 {
				depth--
			}
			hasCode = true
			blankLinePending = false
			lastToken = ")"
			i++
			continue
		}
		if b == ';' && depth == 0 {
			emit(i + 1)
			i++
			continue
		}

		if isWordStart(b) {
			start := i
			i++
			for i < n && isWordPart(sql[i]) {
				i++
			}
			word := strings.ToUpper(sql[start:i])
			if !hasCode {
				firstKeyword = word
			}
			hasCode = true
			blankLinePending = false
			lastToken = word
			continue
		}

		hasCode = true
		blankLinePending = false
		lastToken = string(b)
		i++
	}

	if chunkStart < n {
		emit(n)
	}
	return out
}

func shouldSplitAtLineStart(rest string, firstKeyword, lastToken string, seenCTEMain *bool) bool {
	if startsComment(rest) {
		return false
	}
	kw := leadingWordUpper(rest)
	if !starterKeywords[kw] {
		return false
	}
	if continuationKeywords[lastToken] || lastToken == "(" || lastToken == "," {
		return false
	}
	if firstKeyword == "WITH" && !*seenCTEMain && cteMainKeywords[kw] && lastToken == ")" {
		*seenCTEMain = true
		return false
	}
	return true
}

func startsComment(s string) bool {
	return strings.HasPrefix(s, "--") || strings.HasPrefix(s, "/*")
}

func parseDollarTag(s string) (string, int, bool) {
	if len(s) < 2 || s[0] != '$' {
		return "", 0, false
	}
	if s[1] == '$' {
		return "$$", 2, true
	}
	if !isWordStart(s[1]) {
		return "", 0, false
	}
	for i := 2; i < len(s); i++ {
		if s[i] == '$' {
			return s[:i+1], i + 1, true
		}
		if !isWordPart(s[i]) {
			return "", 0, false
		}
	}
	return "", 0, false
}

func leadingWordUpper(s string) string {
	if len(s) == 0 || !isWordStart(s[0]) {
		return ""
	}
	i := 1
	for i < len(s) && isWordPart(s[i]) {
		i++
	}
	return strings.ToUpper(s[:i])
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n'
}

func isWordStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isWordPart(b byte) bool {
	return isWordStart(b) || (b >= '0' && b <= '9')
}

func trimStatement(sql string, start, end int) (Statement, bool) {
	s, e := start, end
	for s < e && unicode.IsSpace(rune(sql[s])) {
		s++
	}
	for e > s && unicode.IsSpace(rune(sql[e-1])) {
		e--
	}
	for e > s && sql[e-1] == ';' {
		e--
		for e > s && unicode.IsSpace(rune(sql[e-1])) {
			e--
		}
	}
	// Strip leading comment-only lines so highlight & execution start on the SQL body.
	for s < e {
		if strings.HasPrefix(sql[s:e], "--") {
			nl := strings.IndexByte(sql[s:e], '\n')
			if nl < 0 {
				s = e
				break
			}
			s += nl + 1
			for s < e && unicode.IsSpace(rune(sql[s])) {
				s++
			}
			continue
		}
		if strings.HasPrefix(sql[s:e], "/*") {
			endIdx := strings.Index(sql[s+2:e], "*/")
			if endIdx < 0 {
				s = e
				break
			}
			s = s + 2 + endIdx + 2
			for s < e && unicode.IsSpace(rune(sql[s])) {
				s++
			}
			continue
		}
		break
	}
	if s >= e {
		return Statement{}, false
	}

	return Statement{
		SQL:         sql[s:e],
		StartOffset: s,
		EndOffset:   e,
		StartLine:   strings.Count(sql[:s], "\n"),
		EndLine:     strings.Count(sql[:e], "\n"),
	}, true
}

// StatementAtCursor returns the statement containing cursorOffset, or the nearest
// statement on the same line or preceding the cursor.
func StatementAtCursor(sql string, cursorOffset int) (Statement, bool) {
	stmts := SplitStatements(sql)
	if len(stmts) == 0 {
		return Statement{}, false
	}
	if cursorOffset < 0 {
		cursorOffset = 0
	}
	if cursorOffset > len(sql) {
		cursorOffset = len(sql)
	}

	cursorLine := strings.Count(sql[:cursorOffset], "\n")

	for _, st := range stmts {
		if cursorOffset >= st.StartOffset && cursorOffset <= st.EndOffset {
			return st, true
		}
	}
	// Cursor is on the same line after a semicolon or trailing spaces.
	for i := len(stmts) - 1; i >= 0; i-- {
		if cursorLine >= stmts[i].StartLine && cursorLine <= stmts[i].EndLine {
			return stmts[i], true
		}
	}
	// Nearest preceding statement, or first statement if cursor is before all statements.
	for i := len(stmts) - 1; i >= 0; i-- {
		if stmts[i].EndOffset <= cursorOffset {
			return stmts[i], true
		}
	}
	return stmts[0], true
}

// LooksLikeDDLOrCatalogChange reports whether sql contains statements that modify
// schemas, tables, views, attached databases, or extensions.
func LooksLikeDDLOrCatalogChange(sql string) bool {
	for _, st := range SplitStatements(sql) {
		kw := leadingWordUpper(st.SQL)
		if ddlKeywords[kw] {
			return true
		}
	}
	return false
}
