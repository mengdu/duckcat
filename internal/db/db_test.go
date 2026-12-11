package db

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/duckdb/duckdb-go/v2"
	"github.com/xuri/excelize/v2"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	d := &DB{}
	if err := d.Init(":memory:"); err != nil {
		t.Fatalf("Init memory db: %v", err)
	}
	t.Cleanup(func() {
		_ = d.Close()
	})
	return d
}

func TestQueryMetadataAndDDL(t *testing.T) {
	d := openTestDB(t)

	// DDL succeeds cleanly (DuckDB returns a Count metadata column with 0 rows).
	res, err := d.Query(QueryParams{
		Id:  "tab-1",
		SQL: "CREATE SCHEMA app; CREATE TABLE app.users (id INT, name VARCHAR, active BOOLEAN);",
	})
	if err != nil {
		t.Fatalf("DDL query failed: %v", err)
	}
	if len(res.Data) != 0 {
		t.Fatalf("expected 0 data rows for DDL, got %d", len(res.Data))
	}

	if _, err := d.Query(QueryParams{
		Id:       "tab-1",
		Database: "memory",
		Schema:   "app",
		SQL:      "INSERT INTO users VALUES (1, 'Ada', true), (2, 'Bob', false); CREATE VIEW v_users AS SELECT id, name FROM users;",
	}); err != nil {
		t.Fatalf("INSERT/VIEW failed: %v", err)
	}

	dbs, err := d.GetDatabases()
	if err != nil || len(dbs) == 0 {
		t.Fatalf("GetDatabases failed: %v, len=%d", err, len(dbs))
	}

	schemas, err := d.GetSchemas("memory")
	if err != nil {
		t.Fatalf("GetSchemas failed: %v", err)
	}
	foundApp := false
	for _, s := range schemas {
		if s.Name == "app" {
			foundApp = true
		}
	}
	if !foundApp {
		t.Fatalf("expected schema app in %+v", schemas)
	}

	tables, err := d.GetTables("memory", "app")
	if err != nil || len(tables) != 1 || tables[0].Name != "users" {
		t.Fatalf("GetTables failed: %v, tables=%+v", err, tables)
	}

	views, err := d.GetViews("memory", "app")
	if err != nil || len(views) != 1 || views[0].Name != "v_users" {
		t.Fatalf("GetViews failed: %v, views=%+v", err, views)
	}

	cols, err := d.GetColumns("memory", "app", "users")
	if err != nil || len(cols) != 3 {
		t.Fatalf("GetColumns failed: %v, cols=%+v", err, cols)
	}
	if cols[0].Name != "id" || cols[1].Name != "name" || cols[2].Name != "active" {
		t.Fatalf("unexpected columns: %+v", cols)
	}

	ddl, err := d.GetTableDDL("memory", "app", "users", false)
	if err != nil || !strings.Contains(ddl, "CREATE TABLE") {
		t.Fatalf("GetTableDDL table failed: %v, ddl=%q", err, ddl)
	}
	vddl, err := d.GetTableDDL("memory", "app", "v_users", true)
	if err != nil || !strings.Contains(vddl, "CREATE VIEW") {
		t.Fatalf("GetTableDDL view failed: %v, vddl=%q", err, vddl)
	}

	// SELECT with MaxRowsQuery truncation check.
	qres, err := d.Query(QueryParams{
		Id:           "tab-1",
		Database:     "memory",
		Schema:       "app",
		SQL:          "SELECT * FROM users ORDER BY id;",
		MaxRowsQuery: 1,
	})
	if err != nil {
		t.Fatalf("SELECT failed: %v", err)
	}
	if !qres.HasMore || len(qres.Data) != 1 {
		t.Fatalf("expected HasMore=true and 1 row, got hasMore=%v len=%d", qres.HasMore, len(qres.Data))
	}

	if err := d.ReleaseQuery("tab-1"); err != nil {
		t.Fatalf("ReleaseQuery failed: %v", err)
	}
}

func TestAttachDetachAndCatalog(t *testing.T) {
	d := openTestDB(t)
	dbPath := filepath.Join(t.TempDir(), "ext.duckdb")

	att := Attach{
		Id:    10,
		Title: "TempDB",
		Type:  "duckdb",
		Path:  dbPath,
		Alias: "ext_alias",
	}
	if alias := ResolveAttachAlias(att); alias != "ext_alias" {
		t.Fatalf("unexpected alias %q", alias)
	}
	if alias := ResolveAttachAlias(Attach{Type: "duckdb", Path: "/tmp/local_file.db"}); alias != "local_file" {
		t.Fatalf("unexpected stem alias %q", alias)
	}

	if err := d.Attach(att); err != nil {
		t.Fatalf("Attach failed: %v", err)
	}

	dbs, err := d.GetDatabases()
	if err != nil {
		t.Fatalf("GetDatabases: %v", err)
	}
	found := false
	for _, dbItem := range dbs {
		if dbItem.Name == "ext_alias" {
			found = true
		}
	}
	if !found {
		t.Fatalf("attached database ext_alias not found in %+v", dbs)
	}

	if err := d.Detach("ext_alias"); err != nil {
		t.Fatalf("Detach failed: %v", err)
	}

	kws, err := d.GetKeywords()
	if err != nil || len(kws) == 0 {
		t.Fatalf("GetKeywords failed: %v, len=%d", err, len(kws))
	}
	fns, err := d.GetFunctions()
	if err != nil || len(fns) == 0 {
		t.Fatalf("GetFunctions failed: %v, len=%d", err, len(fns))
	}
	exts, err := d.GetExtensions()
	if err != nil || len(exts) == 0 {
		t.Fatalf("GetExtensions failed: %v, len=%d", err, len(exts))
	}
}

func TestInterruptQuery(t *testing.T) {
	d := openTestDB(t)
	errCh := make(chan error, 1)
	go func() {
		_, err := d.Query(QueryParams{
			Id:  "cancel-tab",
			SQL: "SELECT count(*) FROM range(100000000) t1, range(100000000) t2;",
		})
		errCh <- err
	}()

	time.Sleep(80 * time.Millisecond)
	d.InterruptQuery("cancel-tab")

	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("expected canceled query to return error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for interrupted query")
	}
}

func TestDuckDBAllTypesAndExports(t *testing.T) {
	d := openTestDB(t)
	sql := `
	SELECT
	  42::INTEGER AS integer_value,
	  3.14159::DOUBLE AS floating_point_value,
	  1234.56::DECIMAL(12, 2) AS decimal_value,
	  'Hello'::VARCHAR AS varchar_value,
	  true::BOOLEAN AS boolean_value,
	  false::BOOLEAN AS boolean_value,
	  '\xDE\xAD\xBE\xEF'::BLOB AS blob_value,
	  DATE '2026-09-21' AS date_value,
	  TIME '12:34:56' AS time_value,
	  TIMESTAMP '2026-09-21 12:34:56.123456' AS timestamp_value,
	  INTERVAL '1 day 2 hours 3 minutes' AS interval_value,
	  'active'::ENUM ('pending', 'active', 'closed') AS enum_value,
	  [1, 2, 3]::INTEGER[3] AS array_value,
	  [1, 2, 3]::INTEGER[] AS list_value,
	  MAP {'duck': 1, 'goose': 2} AS map_value,
	  {'name': 'Ada', 'age': 37} AS struct_value,
	  union_value(text_value := 'DuckDB') AS union_value,
	  '550e8400-e29b-41d4-a716-446655440000'::UUID AS uuid_value,
	  '{"engine":"DuckDB","ok":true}'::JSON AS json_value,
	  9223372036854775807::BIGINT AS bigint_val,
	  123456789012345678901234567890::HUGEINT AS huge_val,
	  'Infinity'::DOUBLE AS inf_val,
	  'NaN'::DOUBLE AS nan_val,
	  NULL::VARCHAR AS null_val
	`
	res, err := d.Query(QueryParams{Id: "types-tab", SQL: sql})
	if err != nil {
		t.Fatalf("all-types query failed: %v", err)
	}
	if len(res.Data) != 1 || len(res.Fields) < 20 {
		t.Fatalf("unexpected shape: rows=%d fields=%d", len(res.Data), len(res.Fields))
	}

	row := res.Data[0]
	for i, f := range res.Fields {
		cell := FormatCell(row[i], f.Type)
		if f.Name == "uuid_value" && cell != "550e8400-e29b-41d4-a716-446655440000" {
			t.Fatalf("unexpected uuid formatting: %q", cell)
		}
		if f.Name == "null_val" && cell != "(NULL)" {
			t.Fatalf("unexpected null formatting: %q", cell)
		}
		if f.Name == "decimal_value" && cell != "1234.56" {
			t.Fatalf("unexpected decimal formatting: %q", cell)
		}
		if f.Name == "blob_value" && cell != "(BLOB)4 bytes" {
			t.Fatalf("unexpected blob formatting: %q", cell)
		}
	}

	var jsonBuf bytes.Buffer
	trunc, written, err := ExportJSON(&jsonBuf, res.Fields, res.Data, nil, 100)
	if err != nil || trunc || written != 1 {
		t.Fatalf("ExportJSON failed: err=%v trunc=%v written=%d", err, trunc, written)
	}
	if !strings.Contains(jsonBuf.String(), `"Infinity"`) || !strings.Contains(jsonBuf.String(), `"NaN"`) {
		t.Fatalf("expected Infinity/NaN normalized in JSON: %s", jsonBuf.String())
	}

	var csvBuf bytes.Buffer
	if err := ExportCSV(&csvBuf, res.Fields, res.Data, nil); err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}
	if !strings.Contains(csvBuf.String(), "550e8400-e29b-41d4-a716-446655440000") {
		t.Fatalf("unexpected CSV output: %s", csvBuf.String())
	}

	var mdBuf bytes.Buffer
	if err := ExportMarkdown(&mdBuf, res.Fields, res.Data, nil); err != nil {
		t.Fatalf("ExportMarkdown failed: %v", err)
	}

	var sqlBuf bytes.Buffer
	if err := ExportSQLInserts(&sqlBuf, "test_tbl", res.Fields, res.Data, nil); err != nil {
		t.Fatalf("ExportSQLInserts failed: %v", err)
	}
	if !strings.Contains(sqlBuf.String(), `INSERT INTO "test_tbl"`) {
		t.Fatalf("unexpected SQL export: %s", sqlBuf.String())
	}

	var xlsxBuf bytes.Buffer
	if err := ExportXLSX(&xlsxBuf, "test_tbl", res.Fields, res.Data, nil); err != nil {
		t.Fatalf("ExportXLSX failed: %v", err)
	}
	xf, err := excelize.OpenReader(bytes.NewReader(xlsxBuf.Bytes()))
	if err != nil {
		t.Fatalf("excelize.OpenReader failed: %v", err)
	}
	_ = xf.Close()
}

func TestCompareValuesNullLast(t *testing.T) {
	if got := CompareValues(nil, int64(1), "INTEGER", false); got <= 0 {
		t.Fatalf("expected NULL after 1 asc, got %d", got)
	}
	if got := CompareValues(nil, int64(1), "INTEGER", true); got <= 0 {
		t.Fatalf("expected NULL after 1 desc, got %d", got)
	}
	if got := CompareValues(int64(2), int64(10), "INTEGER", false); got >= 0 {
		t.Fatalf("expected 2 < 10 numerically, got %d", got)
	}
	if got := CompareValues(math.Inf(1), float64(100), "DOUBLE", false); got == 0 {
		t.Fatal("expected non-zero compare")
	}
	if got := CompareValues("item2", "item10", "VARCHAR", false); got >= 0 {
		t.Fatalf("expected natural collator item2 < item10, got %d", got)
	}
}

func TestGeometryAndExactDecimalFormatting(t *testing.T) {
	// Little-endian WKB POINT(116.4074 39.9042)
	var buf bytes.Buffer
	_ = buf.WriteByte(1)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(1))
	_ = binary.Write(&buf, binary.LittleEndian, float64(116.4074))
	_ = binary.Write(&buf, binary.LittleEndian, float64(39.9042))

	wkt, ok := FormatGeometry(buf.Bytes())
	if !ok || wkt != "POINT(116.4074 39.9042)" {
		t.Fatalf("unexpected WKT: ok=%v wkt=%q", ok, wkt)
	}
	if got := FormatDisplayCell(buf.Bytes(), "GEOMETRY"); got != "POINT(116.4074 39.9042)" {
		t.Fatalf("unexpected geometry cell display: %q", got)
	}

	dec := duckdb.Decimal{Width: 10, Scale: 2, Value: big.NewInt(123450)}
	if got := FormatDisplayCell(dec, "DECIMAL(10,2)"); got != "1234.50" {
		t.Fatalf("expected trailing zero preserved '1234.50', got %q", got)
	}
	if got := FormatSize(1536); got != "1.50 KB" {
		t.Fatalf("unexpected FormatSize: %q", got)
	}
}

func TestSplitStatementsAndCursor(t *testing.T) {
	sql := `show databases;
show tables;

select * from read_json('~/.duckcat/*.log')
where msg = 'querylog'
order by ts desc
select version()
WITH cte AS (
  SELECT 1 AS x
)
SELECT * FROM cte
-- trailing comment
CALL start_ui();
SELECT 'a;b' AS s, $tag$hello;world$tag$ AS d;
`
	stmts := SplitStatements(sql)
	if len(stmts) != 7 {
		for i, st := range stmts {
			t.Logf("stmt[%d] lines %d..%d: %q", i, st.StartLine, st.EndLine, st.SQL)
		}
		t.Fatalf("expected 7 statements, got %d", len(stmts))
	}
	if !strings.HasPrefix(stmts[2].SQL, "select * from read_json") || !strings.Contains(stmts[2].SQL, "order by ts desc") {
		t.Fatalf("unexpected multiline statement: %q", stmts[2].SQL)
	}
	if !strings.HasPrefix(stmts[4].SQL, "WITH cte AS") || !strings.Contains(stmts[4].SQL, "SELECT * FROM cte") {
		t.Fatalf("expected CTE to stay together, got %q", stmts[4].SQL)
	}

	idx := strings.Index(sql, "where msg")
	picked, ok := StatementAtCursor(sql, idx)
	if !ok || !strings.Contains(picked.SQL, "order by ts desc") {
		t.Fatalf("StatementAtCursor failed: ok=%v picked=%+v", ok, picked)
	}

	if !LooksLikeDDLOrCatalogChange("CREATE TABLE foo (id INT)") {
		t.Fatal("expected CREATE TABLE to look like DDL")
	}
	if LooksLikeDDLOrCatalogChange("SELECT 1") {
		t.Fatal("did not expect SELECT 1 to look like DDL")
	}
}

func TestCategorizeTypeComplexAndParameterized(t *testing.T) {
	cases := []struct {
		dbType string
		want   TypeCategory
	}{
		{"STRUCT(env VARCHAR, replicas INTEGER)", TypeComplex},
		{"MAP(VARCHAR, TIMESTAMP)", TypeComplex},
		{"INTEGER[]", TypeComplex},
		{"JSON[3]", TypeComplex},
		{"UNION(a INT, b BOOL)", TypeComplex},
		{"ENUM('int', 'bool')", TypeText},
		{"JSON", TypeJSON},
		{"DECIMAL(12, 2)", TypeNumber},
		{"BIGINT", TypeNumber},
		{"TIMESTAMP WITH TIME ZONE", TypeTime},
	}
	for _, tc := range cases {
		if got := CategorizeType(tc.dbType); got != tc.want {
			t.Fatalf("CategorizeType(%q) = %v, want %v", tc.dbType, got, tc.want)
		}
	}
}

func TestGetQueryLogs(t *testing.T) {
	d := openTestDB(t)
	dir := t.TempDir()

	// Missing log file returns empty slice without error.
	d.SetLogFile(filepath.Join(dir, "missing.log"))
	logs, err := d.GetQueryLogs(QueryLogParams{})
	if err != nil || len(logs) != 0 {
		t.Fatalf("expected empty logs for missing file, got len=%d err=%v", len(logs), err)
	}

	// Empty 0-byte log file returns empty slice without error.
	emptyLog := filepath.Join(dir, "empty.log")
	if err := os.WriteFile(emptyLog, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	d.SetLogFile(emptyLog)
	logs, err = d.GetQueryLogs(QueryLogParams{})
	if err != nil || len(logs) != 0 {
		t.Fatalf("expected empty logs for 0-byte file, got len=%d err=%v", len(logs), err)
	}

	// Populate NDJSON log file with non-querylog, corrupt line, database & dbname variants, and error logs.
	logPath := filepath.Join(dir, "app.log")
	lines := strings.Join([]string{
		`{"level":"info","msg":"Start...","ts":"2026-12-03T18:00:00+08:00"}`,
		`{not valid json`,
		`{"database":"duckcat","fields":2,"level":"info","msg":"querylog","panel":"tab-1","rows":10,"schema":"main","sql":"SELECT 1 AS a;","ts":"2026-12-03T18:01:00+08:00","used":12}`,
		`{"dbname":"analytics","err":"Catalog Error: Table missing_tbl does not exist!","level":"error","msg":"querylog","panel":"tab-2","schema":"public","sql":"SELECT * FROM missing_tbl;","ts":"2026-12-03T18:02:00+08:00","used":4}`,
		`{"database":"crmtest","fields":5,"level":"info","msg":"querylog","panel":"tab-1","rows":42,"schema":"main","sql":"SELECT * FROM users LIMIT 42;","ts":"2026-12-03T18:03:00+08:00","used":25}`,
		`{"database":"crmtest","fields":1,"level":"info","msg":"querylog","panel":"tab-1","rows":1,"schema":"main","sql":"SELECT 2 AS same_sec;","ts":"2026-12-03T18:03:00+08:00","used":1}`,
	}, "\n") + "\n"
	if err := os.WriteFile(logPath, []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}
	d.SetLogFile(logPath)

	// Default fetch returns newest-first querylogs only (and breaks same-timestamp ties by later line).
	logs, err = d.GetQueryLogs(QueryLogParams{})
	if err != nil {
		t.Fatalf("GetQueryLogs failed: %v", err)
	}
	if len(logs) != 4 {
		t.Fatalf("expected 4 querylogs, got %d: %+v", len(logs), logs)
	}
	if logs[0].SQL != "SELECT 2 AS same_sec;" {
		t.Fatalf("expected later same-second line first, got %+v", logs[0])
	}
	if logs[1].Database != "crmtest" || logs[1].Rows != 42 || logs[1].Fields != 5 || logs[1].Used != 25 || logs[1].Panel != "tab-1" {
		t.Fatalf("unexpected log[1]: %+v", logs[1])
	}
	if logs[2].Level != "error" || logs[2].Database != "analytics" || logs[2].Rows != -1 || logs[2].Fields != -1 || !strings.Contains(logs[2].Err, "missing_tbl") {
		t.Fatalf("unexpected error log[2]: %+v", logs[2])
	}
	if logs[3].Database != "duckcat" || logs[3].SQL != "SELECT 1 AS a;" {
		t.Fatalf("unexpected oldest log[3]: %+v", logs[3])
	}

	// Level filter.
	errLogs, err := d.GetQueryLogs(QueryLogParams{Level: "error"})
	if err != nil || len(errLogs) != 1 || errLogs[0].Level != "error" {
		t.Fatalf("expected 1 error log, got len=%d err=%v logs=%+v", len(errLogs), err, errLogs)
	}

	// Keyword filter matching SQL, Err, and Database case-insensitively.
	for _, kw := range []string{"USERS", "catalog error", "ANALYTICS"} {
		matched, err := d.GetQueryLogs(QueryLogParams{Keyword: kw})
		if err != nil || len(matched) != 1 {
			t.Fatalf("keyword %q: expected 1 match, got len=%d err=%v", kw, len(matched), err)
		}
	}

	// Limit clamping.
	limited, err := d.GetQueryLogs(QueryLogParams{Limit: 1})
	if err != nil || len(limited) != 1 || limited[0].SQL != "SELECT 2 AS same_sec;" {
		t.Fatalf("limit=1: expected newest 1 log, got len=%d err=%v logs=%+v", len(limited), err, limited)
	}
}

func TestFormatDisplayCellPreview(t *testing.T) {
	// Short values match FormatDisplayCell exactly.
	shortCases := []struct {
		val    any
		dbType string
	}{
		{nil, "VARCHAR"},
		{true, "BOOLEAN"},
		{int64(42), "BIGINT"},
		{"hello\nworld\t!", "VARCHAR"},
		{[]any{1, "two", map[string]any{"k": "v"}}, "STRUCT"},
	}
	for _, tc := range shortCases {
		want := FormatDisplayCell(tc.val, tc.dbType)
		got := FormatDisplayCellPreview(tc.val, tc.dbType, 256)
		if got != want {
			t.Fatalf("short preview mismatch for %#v: got %q want %q", tc.val, got, want)
		}
		prefix, truncated := FormatDisplayCellPrefix(tc.val, tc.dbType, 256)
		if truncated || prefix != want {
			t.Fatalf("short prefix mismatch for %#v: prefix=%q truncated=%v want=%q", tc.val, prefix, truncated, want)
		}
	}

	// Multi-byte UTF-8 truncation preserves valid UTF-8 and collapses whitespace.
	longCN := strings.Repeat("双色球\n开奖\t", 200)
	previewCN := FormatDisplayCellPreview(longCN, "VARCHAR", 30)
	if !utf8.ValidString(previewCN) || !strings.HasSuffix(previewCN, "…") {
		t.Fatalf("expected valid UTF-8 preview with ellipsis, got %q", previewCN)
	}
	if strings.ContainsAny(previewCN, "\r\n\t") {
		t.Fatalf("expected single-line preview, got %q", previewCN)
	}
	if gotRunes := utf8.RuneCountInString(previewCN); gotRunes != 31 {
		t.Fatalf("expected 30 runes + ellipsis (31), got %d (%q)", gotRunes, previewCN)
	}

	// Huge 2 MB string and huge nested array of 20,000 maps stay bounded and preserve FormatExportValue.
	hugeStr := strings.Repeat("a", 2<<20)
	if got := FormatDisplayCellPreview(hugeStr, "VARCHAR", 256); utf8.RuneCountInString(got) != 257 || !strings.HasSuffix(got, "…") {
		t.Fatalf("unexpected huge string preview len=%d", utf8.RuneCountInString(got))
	}
	if got := FormatExportValue(hugeStr, "VARCHAR"); len(got) != 2<<20 {
		t.Fatalf("FormatExportValue truncated huge string: len=%d", len(got))
	}

	hugeList := make([]any, 20000)
	for i := range hugeList {
		hugeList[i] = map[string]any{"issue": i, "red": []any{"01", "02", "03", "04", "05", "06"}, "blue": "16"}
	}
	listPreview := FormatDisplayCellPreview(hugeList, "JSON[]", 256)
	if !strings.HasPrefix(listPreview, `[{"blue":"16","issue":0`) || !strings.HasSuffix(listPreview, "…") {
		t.Fatalf("unexpected huge list preview: %q", listPreview)
	}
	if utf8.RuneCountInString(listPreview) > 257 {
		t.Fatalf("huge list preview exceeded rune bound: %d", utf8.RuneCountInString(listPreview))
	}

	// Huge []byte inside a struct only hex-encodes bounded prefix.
	hugeBlob := bytes.Repeat([]byte{0xab}, 1<<20)
	blobPreview := FormatDisplayCellPreview(map[string]any{"blob": hugeBlob}, "STRUCT(blob BLOB)", 64)
	if !strings.HasPrefix(blobPreview, `{"blob":"0xabab`) || !strings.HasSuffix(blobPreview, "…") {
		t.Fatalf("unexpected huge blob preview: %q", blobPreview)
	}
}
