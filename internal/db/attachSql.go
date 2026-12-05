package db

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// QuoteStringLiteral escapes a SQL single-quoted string literal.
func QuoteStringLiteral(value string) string {
	return `'` + strings.ReplaceAll(value, `'`, `''`) + `'`
}

// QuoteIdentifier escapes a SQL double-quoted identifier.
func QuoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func quoteStringLiteral(value string) string { return QuoteStringLiteral(value) }
func quoteIdentifier(identifier string) string { return QuoteIdentifier(identifier) }

// ResolveAttachAlias returns the effective DuckDB database alias for an Attach entry.
func ResolveAttachAlias(data Attach) string {
	if alias := strings.TrimSpace(data.Alias); alias != "" {
		return alias
	}
	attachType := strings.ToLower(strings.TrimSpace(data.Type))
	if attachType != "" && attachType != "duckdb" {
		return ""
	}
	p := strings.TrimSpace(data.Path)
	if p == "" || p == ":memory:" {
		return "memory"
	}
	base := filepath.Base(p)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}

func attachSql(data Attach) (string, error) {
	if strings.TrimSpace(data.Path) == "" {
		return "", errors.New("attach path is required")
	}

	attachType := strings.ToLower(strings.TrimSpace(data.Type))
	if attachType == "" {
		attachType = "duckdb"
	}

	chunks := []string{
		"ATTACH",
		quoteStringLiteral(data.Path),
	}

	alias := strings.TrimSpace(data.Alias)
	if attachType != "duckdb" && alias == "" {
		return "", fmt.Errorf("alias is required for attach type %q", attachType)
	}
	if alias != "" {
		chunks = append(chunks, "AS", quoteIdentifier(alias))
	}

	options := []string{"TYPE " + quoteStringLiteral(attachType)}

	if data.Readonly {
		options = append(options, "READ_ONLY")
	}
	if len(options) > 0 {
		chunks = append(chunks, "("+strings.Join(options, ", ")+")")
	}

	return strings.Join(chunks, " "), nil
}

func detachSql(alias string) (string, error) {
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return "", errors.New("detach alias is required")
	}
	return "DETACH IF EXISTS " + quoteIdentifier(alias), nil
}
