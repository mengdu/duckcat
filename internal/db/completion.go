package db

import (
	"context"
	"fmt"
	"strings"
)

// CompletionEntry keeps the origin of each identifier so completions can span
// attached databases without conflating equally named schemas, tables or columns.
// Schemas without tables, and tables without columns, still have an entry.
type CompletionEntry struct {
	Database string
	Schema   string
	Table    string
	Kind     string // table or view; empty for a schema without objects
	Column   string
	DataType string
}

// GetCompletionEntries reads metadata for the sidebar's databases in one query,
// independently of which tree branches have been opened.
func (d *DB) GetCompletionEntries(ctx context.Context, databases []string) ([]CompletionEntry, error) {
	if len(databases) == 0 {
		return nil, nil
	}
	args := make([]any, len(databases))
	for i, name := range databases {
		args[i] = name
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(databases)), ",")
	rows, err := d.DB.QueryContext(ctx, `
		WITH objects AS (
			SELECT database_name, schema_name, table_name AS name, 'table' AS kind
			FROM duckdb_tables() WHERE internal = false
			UNION ALL
			SELECT database_name, schema_name, view_name AS name, 'view' AS kind
			FROM duckdb_views() WHERE internal = false
		)
		SELECT s.database_name, s.schema_name, coalesce(o.name, ''), coalesce(o.kind, ''),
			coalesce(c.column_name, ''), coalesce(c.data_type, '')
		FROM duckdb_schemas() s
		LEFT JOIN objects o ON o.database_name = s.database_name AND o.schema_name = s.schema_name
		LEFT JOIN duckdb_columns() c ON c.database_name = o.database_name
			AND c.schema_name = o.schema_name AND c.table_name = o.name
		WHERE s.database_name IN (`+placeholders+`)
			AND s.schema_name NOT LIKE 'pg_temp_%'
			AND s.schema_name NOT LIKE 'pg_toast%'
			AND s.schema_name != 'pg_catalog'
		ORDER BY s.database_name, s.schema_name, o.name, c.column_index`, args...)
	if err != nil {
		return nil, fmt.Errorf("load completion metadata: %w", err)
	}
	defer rows.Close()
	return ScanRows(rows, func(v *CompletionEntry) []any {
		return []any{&v.Database, &v.Schema, &v.Table, &v.Kind, &v.Column, &v.DataType}
	})
}
