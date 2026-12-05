package db

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/mengdu/mo"
)

const MAX_ROWS_QUERY = 50000

var extensionNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

type cancelEntry struct {
	token  uint64
	cancel context.CancelFunc
}

type DB struct {
	DB        *sql.DB
	logFile   string
	pool      sync.Map
	cancelSet sync.Map
	nextToken atomic.Uint64
}

func (d *DB) SetLogFile(path string) {
	d.logFile = path
}

func (d *DB) LogFile() string {
	return d.logFile
}

func (d *DB) Init(file string) error {
	db, err := sql.Open("duckdb", file)
	if err != nil {
		return err
	}
	d.DB = db
	return nil
}

// Close interrupts active queries, closes pooled connections, and closes the DB.
func (d *DB) Close() error {
	d.cancelSet.Range(func(key, val any) bool {
		if entry, ok := val.(cancelEntry); ok && entry.cancel != nil {
			entry.cancel()
		}
		d.cancelSet.Delete(key)
		return true
	})
	d.pool.Range(func(key, val any) bool {
		if conn, ok := val.(*sql.Conn); ok && conn != nil {
			_ = conn.Close()
		}
		d.pool.Delete(key)
		return true
	})
	if d.DB != nil {
		return d.DB.Close()
	}
	return nil
}

type Attach struct {
	Id       int64
	Title    string
	Type     string
	Path     string
	Alias    string
	Manual   bool
	Readonly bool
}

func (d *DB) Attach(data Attach) error {
	query, err := attachSql(data)
	if err != nil {
		return err
	}

	_, err = d.DB.Exec(query)
	return err
}

func (d *DB) Detach(alias string) error {
	query, err := detachSql(alias)
	if err != nil {
		return err
	}
	_, err = d.DB.Exec(query)
	return err
}

type Database struct {
	Name     string
	Path     *string
	Type     string
	Readonly bool
}

func (d *DB) GetDatabases() ([]Database, error) {
	rows, err := d.DB.Query(`select database_name, path, type, readonly
		from duckdb_databases()
		where database_oid > 0 and internal = false
		order by database_name asc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return ScanRows(rows, func(v *Database) []any {
		return []any{&v.Name, &v.Path, &v.Type, &v.Readonly}
	})
}

type Schema struct {
	Name     string
	Internal bool
}

func (d *DB) GetSchemas(database string) ([]Schema, error) {
	rows, err := d.DB.Query(`select schema_name, internal
		from duckdb_schemas()
		where database_name = ?
		and schema_name not like 'pg_temp_%'
		and schema_name not like 'pg_toast%'
		and schema_name != 'pg_catalog'
		order by internal desc, schema_name asc`, database)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return ScanRows(rows, func(v *Schema) []any {
		return []any{&v.Name, &v.Internal}
	})
}

type Table struct {
	Schema        string
	Name          string
	Comment       *string
	EstimatedSize int
	ColumnCount   int
	IndexCount    int
}

func (d *DB) GetTables(database string, schema string) ([]Table, error) {
	rows, err := d.DB.Query(`select schema_name, table_name, comment, estimated_size, column_count, index_count
		from duckdb_tables()
		where database_name = ? and schema_name = ? and internal is false
		order by table_name asc`, database, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return ScanRows(rows, func(v *Table) []any {
		return []any{&v.Schema, &v.Name, &v.Comment, &v.EstimatedSize, &v.ColumnCount, &v.IndexCount}
	})
}

type View struct {
	Schema string
	Name   string
	SQL    *string
}

func (d *DB) GetViews(database string, schema string) ([]View, error) {
	rows, err := d.DB.Query(`select schema_name, view_name, sql
		from duckdb_views()
		where database_name = ? and schema_name = ? and internal is false
		order by view_name asc`, database, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return ScanRows(rows, func(v *View) []any {
		return []any{&v.Schema, &v.Name, &v.SQL}
	})
}

type Column struct {
	Name     string
	DataType string
	Nullable bool
	Default  *string
}

func (d *DB) GetColumns(database, schema, table string) ([]Column, error) {
	rows, err := d.DB.Query(`select column_name, data_type, is_nullable, column_default
		from duckdb_columns()
		where database_name = ? and schema_name = ? and table_name = ?
		order by column_index asc`, database, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return ScanRows(rows, func(v *Column) []any {
		return []any{&v.Name, &v.DataType, &v.Nullable, &v.Default}
	})
}

func (d *DB) GetTableDDL(database, schema, name string, isView bool) (string, error) {
	var row *sql.Row
	if isView {
		row = d.DB.QueryRow(`select sql from duckdb_views() where database_name = ? and schema_name = ? and view_name = ?`, database, schema, name)
	} else {
		row = d.DB.QueryRow(`select sql from duckdb_tables() where database_name = ? and schema_name = ? and table_name = ?`, database, schema, name)
	}
	var sqlText *string
	if err := row.Scan(&sqlText); err != nil {
		return "", err
	}
	if sqlText == nil {
		return "", nil
	}
	return *sqlText, nil
}

type Extension struct {
	Name        string
	Loaded      bool
	Installed   bool
	Description string
}

func (d *DB) GetExtensions() ([]Extension, error) {
	rows, err := d.DB.Query(`select extension_name, loaded, installed, coalesce(description, '')
		from duckdb_extensions()
		order by extension_name asc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return ScanRows(rows, func(v *Extension) []any {
		return []any{&v.Name, &v.Loaded, &v.Installed, &v.Description}
	})
}

// ValidateExtensionName checks that name is a valid DuckDB extension identifier.
func ValidateExtensionName(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("extension name is required")
	}
	if !extensionNamePattern.MatchString(trimmed) {
		return fmt.Errorf("invalid extension name %q", trimmed)
	}
	return nil
}

func (d *DB) InstallExtension(name string) error {
	name = strings.TrimSpace(name)
	if err := ValidateExtensionName(name); err != nil {
		return err
	}
	_, err := d.DB.Exec("INSTALL " + name)
	return err
}

func (d *DB) LoadExtension(name string) error {
	name = strings.TrimSpace(name)
	if err := ValidateExtensionName(name); err != nil {
		return err
	}
	_, err := d.DB.Exec("LOAD " + name)
	return err
}

func (d *DB) GetKeywords() ([]string, error) {
	rows, err := d.DB.Query(`select keyword_name from duckdb_keywords() order by keyword_name asc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return ScanRows(rows, func(v *string) []any { return []any{v} })
}

func (d *DB) GetFunctions() ([]string, error) {
	rows, err := d.DB.Query(`select distinct function_name from duckdb_functions() order by function_name asc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return ScanRows(rows, func(v *string) []any { return []any{v} })
}

type QueryParams struct {
	Id           string
	SQL          string
	Database     string
	Schema       string
	MaxRowsQuery int
}

type QueryResult struct {
	SQL          string
	Fields       []Field
	Data         [][]any
	Used         int // ms
	MaxRowsQuery int
	HasMore      bool
}

func (d *DB) Query(query QueryParams) (res *QueryResult, err error) {
	start := time.Now()
	defer func() {
		fields := []mo.Field{
			mo.Value("sql", query.SQL),
			mo.Value("database", query.Database),
			mo.Value("schema", query.Schema),
		}
		if query.Id != "" {
			fields = append(fields, mo.Value("panel", query.Id))
		}
		if res != nil {
			fields = append(fields, mo.Value("used", res.Used))
			fields = append(fields, mo.Value("fields", len(res.Fields)))
			fields = append(fields, mo.Value("rows", len(res.Data)))
		}

		if err != nil {
			fields = append(fields, mo.Value("used", time.Since(start).Milliseconds()))
			fields = append(fields, mo.Value("err", err.Error()))
			mo.Errorw("querylog", fields...)
		} else {
			mo.Infow("querylog", fields...)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	token := d.nextToken.Add(1)
	if query.Id != "" {
		d.cancelSet.Store(query.Id, cancelEntry{token: token, cancel: cancel})
		defer func() {
			if cur, ok := d.cancelSet.Load(query.Id); ok {
				if entry, ok := cur.(cancelEntry); ok && entry.token == token {
					d.cancelSet.Delete(query.Id)
				}
			}
		}()
	} else {
		defer cancel()
	}

	var conn *sql.Conn
	if strings.TrimSpace(query.Id) == "" {
		c, err := d.DB.Conn(ctx)
		if err != nil {
			return nil, err
		}
		conn = c
		defer c.Close()
	} else {
		existing, ok := d.pool.Load(query.Id)
		if !ok {
			c, err := d.DB.Conn(ctx)
			if err != nil {
				return nil, err
			}
			d.pool.Store(query.Id, c)
			conn = c
		} else {
			conn = existing.(*sql.Conn)
		}
	}

	if query.Database != "" || query.Schema != "" {
		target := ""
		if query.Database != "" {
			target = quoteIdentifier(query.Database)
		}
		if query.Schema != "" {
			if target != "" {
				target += "."
			}
			target += quoteIdentifier(query.Schema)
		}
		if _, err := conn.ExecContext(ctx, fmt.Sprintf("USE %s", target)); err != nil {
			return nil, err
		}
	}

	rows, err := conn.QueryContext(ctx, query.SQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	maxRowsQuery := query.MaxRowsQuery
	if maxRowsQuery == 0 {
		maxRowsQuery = MAX_ROWS_QUERY
	}
	fields, data, hasMore, err := ScanAll(rows, maxRowsQuery)
	if err != nil {
		return nil, err
	}

	return &QueryResult{
		SQL:          query.SQL,
		Fields:       fields,
		Data:         data,
		HasMore:      hasMore,
		MaxRowsQuery: maxRowsQuery,
		Used:         int(time.Since(start).Milliseconds()),
	}, nil
}

func (d *DB) InterruptQuery(panelId string) {
	val, ok := d.cancelSet.Load(panelId)
	if ok && val != nil {
		if entry, ok := val.(cancelEntry); ok && entry.cancel != nil {
			entry.cancel()
		}
	}
	d.cancelSet.Delete(panelId)
}

func (d *DB) ReleaseQuery(panelId string) error {
	d.InterruptQuery(panelId)

	conn, ok := d.pool.Load(panelId)
	if ok {
		d.pool.Delete(panelId)
		if err := conn.(*sql.Conn).Close(); err != nil {
			return err
		}
	}
	return nil
}
