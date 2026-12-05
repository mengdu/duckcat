package quickopen

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func (a *Module) Open(keyed bool) {
	q := &a.State
	q.Open = true
	q.keyed = keyed
	q.Query = ""
	q.Sel = 0
	q.stale = true
	q.moved = true
	q.shook = time.Time{}
	a.BeforeOpen()
}

func (a *Module) Close() {
	a.State.Open = false
}

func (a *Module) Remember(key string) {
	if key == "" {
		return
	}
	a.recent = slices.DeleteFunc(a.recent, func(k string) bool { return k == key })
	a.recent = slices.Insert(a.recent, 0, key)
	if len(a.recent) > 32 {
		a.recent = a.recent[:32]
	}
}

func FirstNonEmptyLine(s string) string {
	for line := range strings.SplitSeq(s, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func FormatDBContext(database, schema string) string {
	if database == "" {
		return schema
	}
	if schema != "" && schema != "main" {
		return database + "." + schema
	}
	return database
}

func quickOpenSignature(items []Item, activeKey string) string {
	var b strings.Builder
	b.WriteString(activeKey)
	for _, it := range items {
		b.WriteByte('\n')
		b.WriteString(it.Key)
		b.WriteByte('|')
		b.WriteString(it.Title)
		b.WriteByte('|')
		b.WriteString(it.Subtitle)
		if it.Open {
			b.WriteString("|1")
		}
	}
	return b.String()
}

func fuzzyMatchQueries(items []Item, query string, recent []string, activeKey string) []Match {
	trimmed := strings.ToLower(strings.ReplaceAll(query, " ", ""))
	if trimmed == "" {
		byKey := make(map[string]int, len(items))
		for i, it := range items {
			byKey[it.Key] = i
		}
		out := make([]Match, 0, len(items))
		seen := make(map[int]bool, len(items))

		// Put non-active recent items first so pressing Enter flips to the previous query cleanly.
		for _, k := range recent {
			if k == activeKey && len(items) > 1 {
				continue
			}
			if idx, ok := byKey[k]; ok && !seen[idx] {
				out = append(out, Match{Item: items[idx]})
				seen[idx] = true
			}
		}
		if activeKey != "" {
			if idx, ok := byKey[activeKey]; ok && !seen[idx] {
				out = append(out, Match{Item: items[idx]})
				seen[idx] = true
			}
		}
		for i, it := range items {
			if !seen[i] {
				out = append(out, Match{Item: it})
			}
		}
		return out
	}

	q := []rune(trimmed)
	var out []Match
	pos := make([]int, len(q))
	for _, it := range items {
		if sc, ok := scoreFuzzyString(it.Title, q, pos); ok {
			pCopy := slices.Clone(pos)
			out = append(out, Match{Item: it, Score: sc + 100, Positions: pCopy})
			continue
		}
		if it.Subtitle != "" {
			if sc, ok := scoreFuzzyString(it.Subtitle, q, pos); ok {
				out = append(out, Match{Item: it, Score: sc})
			}
		}
	}

	slices.SortStableFunc(out, func(x, y Match) int {
		if x.Score != y.Score {
			return y.Score - x.Score
		}
		if len(x.Item.Title) != len(y.Item.Title) {
			return len(x.Item.Title) - len(y.Item.Title)
		}
		return strings.Compare(x.Item.Title, y.Item.Title)
	})
	if len(out) > 80 {
		out = out[:80]
	}
	return out
}

func scoreFuzzyString(s string, q []rune, pos []int) (int, bool) {
	j := 0
	for i := 0; i < len(s) && j < len(q); {
		r := rune(s[i])
		size := 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRuneInString(s[i:])
		}
		if lowerRune(r) == q[j] {
			j++
		}
		i += size
	}
	if j < len(q) {
		return 0, false
	}

	k := len(q) - 1
	for i := len(s); i > 0 && k >= 0; {
		r, size := rune(s[i-1]), 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeLastRuneInString(s[:i])
		}
		i -= size
		if lowerRune(r) == q[k] {
			pos[k] = i
			k--
		}
	}
	if k >= 0 {
		return 0, false
	}

	total := scoreFuzzyPositions(s, q, pos)
	pulled := slices.Clone(pos)
	moved := false
	for n := 1; n < len(q); n++ {
		next := pulled[n-1] + utf8.RuneLen(q[n-1])
		if next >= pulled[n] {
			continue
		}
		if r, _ := utf8.DecodeRuneInString(s[next:]); lowerRune(r) == q[n] {
			pulled[n] = next
			moved = true
		}
	}
	if moved {
		if t := scoreFuzzyPositions(s, q, pulled); t > total {
			total = t
			copy(pos, pulled)
		}
	}
	return total, true
}

func scoreFuzzyPositions(s string, q []rune, pos []int) int {
	total := 0
	for n, p := range pos {
		total += 10
		if p == 0 || isFuzzyBoundary(s, p) {
			total += 12
		}
		if n > 0 && pos[n-1]+utf8.RuneLen(q[n-1]) == p {
			total += 15
		}
		if n == 0 && p == 0 {
			total += 10
		}
	}
	total -= len(s) / 4
	return total
}

func lowerRune(r rune) rune {
	if r < utf8.RuneSelf {
		if 'A' <= r && r <= 'Z' {
			r += 'a' - 'A'
		}
		return r
	}
	return unicode.ToLower(r)
}

func isFuzzyBoundary(s string, i int) bool {
	prev, _ := utf8.DecodeLastRuneInString(s[:i])
	cur, _ := utf8.DecodeRuneInString(s[i:])
	switch prev {
	case '/', '_', '-', '.', ' ':
		return true
	}
	return unicode.IsLower(prev) && unicode.IsUpper(cur)
}
