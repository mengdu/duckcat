package service

import (
	"changeme/utils"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mengdu/mo"
	"github.com/wailsapp/wails/v3/pkg/application"
	"gopkg.in/yaml.v3"
)

const MAX_COUNT = 50000

type QueryService struct {
	db        *sql.DB
	workDir   string
	logFile   string
	pool      sync.Map
	app       *application.App
	cancelSet sync.Map
	configMu  sync.Mutex
}

func NewQueryService(db *sql.DB, dir string, logfile string) *QueryService {
	query := &QueryService{
		db:      db,
		workDir: dir,
		logFile: logfile,
	}

	if err := query.InitExtensions(); err != nil {
		log.Printf("init extensions fail: %s", err.Error())
	}
	if err := query.InitAttach(); err != nil {
		log.Printf("init attach fail: %s", err.Error())
	}

	return query
}

type QueryResult struct {
	SQL      string
	Fields   []utils.Field
	Data     [][]any
	Used     int // ms
	MaxCount int
	HasMore  bool
}

type AutocompleteKeyword struct {
	Name     string
	Category string
}

type AutocompleteFunction struct {
	Database    string
	Schema      string
	Name        string
	Type        string
	Description string
	ReturnType  string
	Parameters  string
}

type AutocompleteSchema struct {
	Database string
	Name     string
}

type AutocompleteRelation struct {
	Database  string
	Schema    string
	Name      string
	Type      string
	Temporary bool
}

type AutocompleteColumn struct {
	Database string
	Schema   string
	Table    string
	Name     string
	DataType string
}

type AutocompleteData struct {
	Keywords  []AutocompleteKeyword
	Functions []AutocompleteFunction
	Databases []string
	Schemas   []AutocompleteSchema
	Relations []AutocompleteRelation
	Columns   []AutocompleteColumn
}

func (a *QueryService) SetApp(app *application.App) {
	a.app = app
}

// GetAutocomplete returns the catalog data used by SQL editor completion.
// DuckDB's metadata table functions include objects from attached databases.
func (a *QueryService) GetAutocomplete(panelId string) (*AutocompleteData, error) {
	result := &AutocompleteData{
		Keywords:  make([]AutocompleteKeyword, 0),
		Functions: make([]AutocompleteFunction, 0),
		Databases: make([]string, 0),
		Schemas:   make([]AutocompleteSchema, 0),
		Relations: make([]AutocompleteRelation, 0),
		Columns:   make([]AutocompleteColumn, 0),
	}
	queryer := interface {
		QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	}(a.db)
	if conn, ok := a.pool.Load(panelId); ok {
		queryer = conn.(*sql.Conn)
	}

	ctx := context.Background()
	rows, err := queryer.QueryContext(ctx, `select keyword_name, keyword_category
		from duckdb_keywords()
		order by keyword_name`)
	if err != nil {
		return nil, err
	}

	result.Keywords, err = utils.ScanRows(rows, func(v *AutocompleteKeyword) []any {
		return []any{&v.Name, &v.Category}
	})
	if err != nil {
		return nil, err
	}

	rows, err = queryer.QueryContext(ctx, `select distinct
		coalesce(database_name, ''), coalesce(schema_name, ''), function_name,
		function_type, coalesce(description, ''), coalesce(return_type, ''),
		coalesce(array_to_string(parameter_types, ', '), '')
		from duckdb_functions()
		where function_name is not null
		order by function_name, function_type, 7`)
	if err != nil {
		return nil, err
	}

	result.Functions, err = utils.ScanRows(rows, func(v *AutocompleteFunction) []any {
		return []any{
			&v.Database,
			&v.Schema,
			&v.Name,
			&v.Type,
			&v.Description,
			&v.ReturnType,
			&v.Parameters,
		}
	})
	if err != nil {
		return nil, err
	}

	rows, err = queryer.QueryContext(ctx, `select database_name
		from duckdb_databases()
		where database_oid > 0 and not internal
		order by database_name`)
	if err != nil {
		return nil, err
	}

	result.Databases, err = utils.ScanRows(rows, func(v *string) []any {
		return []any{v}
	})
	if err != nil {
		return nil, err
	}

	rows, err = queryer.QueryContext(ctx, `select database_name, schema_name
		from duckdb_schemas()
		where database_name not in ('system', 'temp')
			and schema_name not in ('information_schema', 'pg_catalog')
		order by database_name, schema_name`)
	if err != nil {
		return nil, err
	}

	result.Schemas, err = utils.ScanRows(rows, func(v *AutocompleteSchema) []any {
		return []any{&v.Database, &v.Name}
	})
	if err != nil {
		return nil, err
	}

	rows, err = queryer.QueryContext(ctx, `select database_name, schema_name, table_name, 'table', temporary
		from duckdb_tables()
		where not internal and schema_name not in ('information_schema', 'pg_catalog')
		union all
		select database_name, schema_name, view_name, 'view', temporary
		from duckdb_views()
		where not internal and schema_name not in ('information_schema', 'pg_catalog')
		order by 1, 2, 3`)
	if err != nil {
		return nil, err
	}

	result.Relations, err = utils.ScanRows(rows, func(v *AutocompleteRelation) []any {
		return []any{&v.Database, &v.Schema, &v.Name, &v.Type, &v.Temporary}
	})
	if err != nil {
		return nil, err
	}

	rows, err = queryer.QueryContext(ctx, `select database_name, schema_name, table_name, column_name, data_type
		from duckdb_columns()
		where not internal and schema_name not in ('information_schema', 'pg_catalog')
		order by database_name, schema_name, table_name, column_index`)
	if err != nil {
		return nil, err
	}

	result.Columns, err = utils.ScanRows(rows, func(v *AutocompleteColumn) []any {
		return []any{&v.Database, &v.Schema, &v.Table, &v.Name, &v.DataType}
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

type QueryParams struct {
	Sql      string
	PanelId  string
	DBName   string
	Schema   string
	MaxCount int
}

func (a *QueryService) Query(params QueryParams) (res *QueryResult, err error) {
	start := time.Now()
	defer func() {
		fields := []mo.Field{
			mo.Value("sql", params.Sql),
			mo.Value("panel", params.PanelId),
			mo.Value("dbname", params.DBName),
			mo.Value("schema", params.Schema),
		}
		if res != nil {
			fields = append(fields, mo.Value("used", res.Used))
			fields = append(fields, mo.Value("fields", len(fields)))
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

	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	a.cancelSet.Store(params.PanelId, cancel)
	defer a.cancelSet.Delete(params.PanelId)

	var db *sql.Conn
	if strings.Trim(params.PanelId, " ") == "" {
		conn, err := a.db.Conn(ctx)
		if err != nil {
			return nil, err
		}
		db = conn
		defer conn.Close()
	} else {
		conn, ok := a.pool.Load(params.PanelId)
		if !ok {
			conn, err := a.db.Conn(ctx)
			if err != nil {
				return nil, err
			}
			a.pool.Store(params.PanelId, conn)
			db = conn
		} else {
			db = conn.(*sql.Conn)
		}
	}

	if params.DBName != "" || params.Schema != "" {
		target := quoteIdentifier(params.DBName)
		if params.DBName == "" {
			target = ""
		}
		if params.Schema != "" {
			if target != "" {
				target += "."
			}
			target += quoteIdentifier(params.Schema)
		}
		if _, err := db.ExecContext(ctx, fmt.Sprintf("USE %s", target)); err != nil {
			return nil, err
		}
	}

	rows, err := db.QueryContext(ctx, params.Sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	maxCount := params.MaxCount
	if maxCount == 0 {
		maxCount = MAX_COUNT
	}
	fields, data, hasMore, err := utils.ScanAll(rows, maxCount)
	if err != nil {
		return nil, err
	}

	result := &QueryResult{
		SQL:      params.Sql,
		Fields:   fields,
		Data:     data,
		HasMore:  hasMore,
		MaxCount: maxCount,
		Used:     int(time.Since(start).Milliseconds()),
	}

	return result, nil
}

func (a *QueryService) InterruptQuery(panelId string) {
	cancel, ok := a.cancelSet.Load(panelId)
	if ok && cancel != nil {
		cancel.(context.CancelFunc)()
	}
	a.cancelSet.Delete(panelId)
}

func (a *QueryService) ReleaseQuery(panelId string) error {
	a.InterruptQuery(panelId)

	conn, ok := a.pool.Load(panelId)
	if ok {
		if err := conn.(*sql.Conn).Close(); err != nil {
			return err
		}
		a.pool.Delete(panelId)
	}
	return nil
}

func (a *QueryService) ExporResultToCsv(text string) (string, error) {
	if a.app == nil {
		return "", errors.New("application is not initialized")
	}

	path, err := a.app.Dialog.SaveFile().
		SetFilename(fmt.Sprintf("export-%s.csv", time.Now().Format("2006-01-02-15-04-05"))).
		AddFilter("CSV Files", "*.csv").
		PromptForSingleSelection()
	if err != nil {
		return "", err
	}

	if path == "" {
		return "", fmt.Errorf("Export canceled")
	}

	const utf8BOM = "\xEF\xBB\xBF"
	if !strings.HasPrefix(text, utf8BOM) {
		text = utf8BOM + text
	}

	if err := os.WriteFile(path, []byte(text), 0644); err != nil {
		return "", err
	}
	return path, nil
}

type Database struct {
	Name     string
	Path     *string
	Type     string
	Readonly bool
}

func (a *QueryService) GetDatabases() ([]Database, error) {
	rows, err := a.db.Query(`select database_name, path, type, readonly from duckdb_databases()
		where database_oid > 0 and internal = false
		order by database_name asc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	arr, err := utils.ScanRows(rows, func(v *Database) []any {
		return []any{&v.Name, &v.Path, &v.Type, &v.Readonly}
	})
	if err != nil {
		return nil, err
	}
	return arr, nil
}

type Schema struct {
	Name     string
	Internal bool
}

func (a *QueryService) GetSchemas(dbname string) ([]Schema, error) {
	rows, err := a.db.Query(`select schema_name, internal from duckdb_schemas()
		where database_name = ?
		order by schema_name asc`, dbname)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	arr, err := utils.ScanRows(rows, func(v *Schema) []any {
		return []any{&v.Name, &v.Internal}
	})
	if err != nil {
		return nil, err
	}
	return arr, nil
}

func (a *QueryService) DetachDatabase(name string) error {
	sql := fmt.Sprintf("DETACH DATABASE %s", quoteIdentifier(name))
	_, err := a.db.Exec(sql)
	return err
}

type Attach struct {
	Id       int64  `yaml:"id"`
	Title    string `yaml:"title"`
	Type     string `yaml:"type"`
	Path     string `yaml:"path"`
	Alias    string `yaml:"alias"`
	Manual   bool   `yaml:"manual"` // Manual attach
	Readonly bool   `yaml:"readonly"`
}

type Config struct {
	Attachs    []Attach `yaml:"attachs,omitempty"`
	Extensions []string `yaml:"extensions,omitempty"`
}

type Extension struct {
	Name          string
	Loaded        bool
	Installed     bool
	Description   string
	Version       string
	InstallMode   string
	InstalledFrom string
	AutoLoad      bool
}

func (a *QueryService) GetConfig() (*Config, error) {
	conf := &Config{}
	configfile := filepath.Join(a.workDir, "config.yml")
	if _, err := os.Stat(configfile); errors.Is(err, os.ErrNotExist) {
		return conf, nil
	} else if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(configfile)
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(data, conf); err != nil {
		return nil, fmt.Errorf("parse YAML metadata: %w", err)
	}

	return conf, nil
}

func (a *QueryService) SaveConfig(conf *Config) error {
	configfile := filepath.Join(a.workDir, "config.yml")
	buf, err := yaml.Marshal(conf)
	if err != nil {
		return err
	}

	return os.WriteFile(configfile, buf, 0600)
}

func normalizeExtensionName(name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return "", errors.New("extension name is required")
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' {
			return "", fmt.Errorf("invalid extension name %q", name)
		}
	}
	return name, nil
}

func (a *QueryService) GetExtensions() ([]Extension, error) {
	conf, err := a.GetConfig()
	if err != nil {
		return nil, err
	}

	autoLoad := make(map[string]bool, len(conf.Extensions))
	for _, name := range conf.Extensions {
		if normalized, err := normalizeExtensionName(name); err == nil {
			autoLoad[normalized] = true
		}
	}

	rows, err := a.db.Query(`select extension_name, loaded, installed,
		coalesce(description, ''), coalesce(extension_version, ''),
		coalesce(install_mode, ''), coalesce(installed_from, '')
		from duckdb_extensions()
		order by extension_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	extensions := make([]Extension, 0)
	seen := make(map[string]bool)
	for rows.Next() {
		var extension Extension
		if err := rows.Scan(
			&extension.Name,
			&extension.Loaded,
			&extension.Installed,
			&extension.Description,
			&extension.Version,
			&extension.InstallMode,
			&extension.InstalledFrom,
		); err != nil {
			return nil, err
		}
		extension.AutoLoad = autoLoad[extension.Name]
		seen[extension.Name] = true
		extensions = append(extensions, extension)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for name := range autoLoad {
		if !seen[name] {
			extensions = append(extensions, Extension{Name: name, AutoLoad: true})
		}
	}
	sort.Slice(extensions, func(i, j int) bool {
		return extensions[i].Name < extensions[j].Name
	})
	return extensions, nil
}

func (a *QueryService) InstallExtension(name string, repository string) error {
	name, err := normalizeExtensionName(name)
	if err != nil {
		return err
	}

	repository = strings.ToLower(strings.TrimSpace(repository))
	if repository == "" {
		repository = "core"
	}
	if repository != "core" && repository != "community" {
		return fmt.Errorf("unsupported extension repository %q", repository)
	}

	_, err = a.db.Exec("INSTALL " + name + " FROM " + repository)
	return err
}

func (a *QueryService) LoadExtension(name string) error {
	name, err := normalizeExtensionName(name)
	if err != nil {
		return err
	}

	_, err = a.db.Exec("LOAD " + name)
	return err
}

func (a *QueryService) SetExtensionAutoLoad(name string, enabled bool) error {
	name, err := normalizeExtensionName(name)
	if err != nil {
		return err
	}

	a.configMu.Lock()
	defer a.configMu.Unlock()

	conf, err := a.GetConfig()
	if err != nil {
		return err
	}

	extensions := make([]string, 0, len(conf.Extensions)+1)
	for _, item := range conf.Extensions {
		normalized, itemErr := normalizeExtensionName(item)
		if itemErr != nil || normalized == name {
			continue
		}
		extensions = append(extensions, normalized)
	}
	if enabled {
		extensions = append(extensions, name)
	}
	sort.Strings(extensions)
	conf.Extensions = extensions
	return a.SaveConfig(conf)
}

func (a *QueryService) InitExtensions() error {
	conf, err := a.GetConfig()
	if err != nil {
		return err
	}

	var errs []error
	for _, name := range conf.Extensions {
		if err := a.LoadExtension(name); err != nil {
			errs = append(errs, fmt.Errorf("load extension %q: %w", name, err))
		}
	}
	return errors.Join(errs...)
}

func (a *QueryService) Attach(data Attach) error {
	query, err := buildAttachStatement(data)
	if err != nil {
		return err
	}

	_, err = a.db.Exec(query)
	return err
}

func buildAttachStatement(data Attach) (string, error) {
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

func quoteStringLiteral(value string) string {
	return `'` + strings.ReplaceAll(value, `'`, `''`) + `'`
}

func quoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func (a *QueryService) InitAttach() error {
	attachs, err := a.GetAttachList()
	if err != nil {
		return err
	}

	for _, e := range attachs {
		if e.Manual {
			continue
		}
		if err := a.Attach(e); err != nil {
			return err
		}
	}
	return nil
}

func (a *QueryService) GetAttachList() ([]Attach, error) {
	conf, err := a.GetConfig()
	return conf.Attachs, err
}

func (a *QueryService) SaveAttach(data Attach) error {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	conf, err := a.GetConfig()
	if err != nil {
		return err
	}

	isEdit := false
	for i, v := range conf.Attachs {
		if v.Id != data.Id {
			if v.Alias != "" && v.Alias == data.Alias {
				return fmt.Errorf("\"%s\" alias exists", v.Alias)
			}
		} else {
			conf.Attachs[i].Title = data.Title
			conf.Attachs[i].Type = data.Type
			conf.Attachs[i].Path = data.Path
			conf.Attachs[i].Alias = data.Alias
			conf.Attachs[i].Manual = data.Manual
			conf.Attachs[i].Readonly = data.Readonly
			isEdit = true
		}
	}

	if data.Id == 0 {
		data.Id = time.Now().UnixMilli()
	}

	if !isEdit {
		conf.Attachs = append(conf.Attachs, data)
		if !data.Manual {
			if err := a.Attach(data); err != nil {
				return err
			}
		}
	}
	return a.SaveConfig(conf)
}

func (a *QueryService) RemoveAttach(id int64) error {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	conf, err := a.GetConfig()
	if err != nil {
		return err
	}

	arr := []Attach{}
	for _, e := range conf.Attachs {
		if e.Id != id {
			arr = append(arr, e)
		}
	}

	conf.Attachs = arr
	return a.SaveConfig(conf)
}

const (
	defaultQueryLogLimit = 200
	maxQueryLogLimit     = 5000
)

type QueryLogParams struct {
	Level   string
	Keyword string
	Limit   int
}

type QueryLog struct {
	Ts     string
	Level  string
	Msg    string
	SQL    string
	Panel  string
	DBName string
	Schema string
	Used   int64
	Rows   int64
	Fields int64
	Err    string
}

func (a *QueryService) GetQueryLogs(params QueryLogParams) ([]QueryLog, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = defaultQueryLogLimit
	} else if limit > maxQueryLogLimit {
		limit = maxQueryLogLimit
	}

	level := strings.TrimSpace(params.Level)
	keyword := strings.TrimSpace(params.Keyword)
	rows, err := a.db.QueryContext(context.Background(), `
	select
		coalesce(ts, ''),
		coalesce(level, ''),
		coalesce(msg, ''),
		coalesce(panel, ''),
		coalesce(dbname, ''),
		coalesce(schema, ''),
		coalesce(sql, ''),
		coalesce(fields, -1),
		coalesce(rows, -1),
		coalesce(used, -1),
		coalesce(err, '')
	from read_json(?,
		format = 'newline_delimited',
		ignore_errors = true,
		columns = {
			ts: 'TIMESTAMPTZ',
			level: 'VARCHAR',
			msg: 'VARCHAR',
			panel: 'VARCHAR',
			dbname: 'VARCHAR',
			schema: 'VARCHAR',
			sql: 'VARCHAR',
			fields: 'INTEGER',
			rows: 'INTEGER',
			used: 'INTEGER',
			err: 'VARCHAR'
		}
	)
	where
		msg = 'querylog'
		and (? = '' or lower(coalesce("level", '')) = lower(?))
		and (? = ''
			or contains(lower(coalesce("sql", '')), lower(?))
			or contains(lower(coalesce("err", '')), lower(?))
		)
	order by "ts" desc
	limit ?`, a.logFile, level, level, keyword, keyword, keyword, limit)
	if err != nil {
		return nil, fmt.Errorf("query logs: %w", err)
	}

	logs, err := utils.ScanRows(rows, func(v *QueryLog) []any {
		return []any{
			&v.Ts,
			&v.Level,
			&v.Msg,
			&v.Panel,
			&v.DBName,
			&v.Schema,
			&v.SQL,
			&v.Fields,
			&v.Rows,
			&v.Used,
			&v.Err,
		}
	})
	if err != nil {
		return nil, fmt.Errorf("scan query logs: %w", err)
	}
	return logs, nil
}
