package db

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestExportXLSXAllDuckDBTypes(t *testing.T) {
	d := openTestDB(t)
	sql := `
	SELECT
	  42::INTEGER AS integer_value,
	  3.14159::DOUBLE AS floating_point_value,
	  1234.56::DECIMAL(12, 2) AS decimal_value,
	  12345678901234567890.1234567890::DECIMAL(30, 10) AS wide_decimal_value,
	  9223372036854775807::BIGINT AS bigint_val,
	  123456789012345678901234567890::HUGEINT AS huge_val,
	  true::BOOLEAN AS bool_true,
	  false::BOOLEAN AS bool_false,
	  ('line1 <tag> & "q"' || chr(10) || '中文第二行')::VARCHAR AS multiline_value,
	  '=SUM(A1:A2)'::VARCHAR AS formula_like_value,
	  '\xDE\xAD\xBE\xEF'::BLOB AS blob_value,
	  DATE '2026-09-21' AS date_value,
	  DATE '1850-05-01' AS pre1900_date_value,
	  TIME '12:34:56' AS time_value,
	  TIME '12:34:56.789' AS time_ms_value,
	  TIMESTAMP '2026-09-21 12:34:56.789' AS timestamp_ms_value,
	  TIMESTAMPTZ '2026-09-21 12:34:56+00' AS timestamptz_value,
	  INTERVAL '1 day 2 hours 3 minutes' AS interval_value,
	  'active'::ENUM ('pending', 'active', 'closed') AS enum_value,
	  [1, 2, 3]::INTEGER[3] AS array_value,
	  [1, 2, 3]::INTEGER[] AS list_value,
	  MAP {'duck': 1, 'goose': 2} AS map_value,
	  {'name': 'Ada', 'age': 37} AS struct_value,
	  union_value(text_value := 'DuckDB') AS union_value,
	  '550e8400-e29b-41d4-a716-446655440000'::UUID AS uuid_value,
	  '{"engine":"DuckDB","ok":true}'::JSON AS json_value,
	  'Infinity'::DOUBLE AS inf_val,
	  '-Infinity'::DOUBLE AS ninf_val,
	  'NaN'::DOUBLE AS nan_val,
	  NULL::VARCHAR AS null_val
	`
	res, err := d.Query(QueryParams{Id: "xlsx-types", SQL: sql})
	if err != nil {
		t.Fatalf("all-types query failed: %v", err)
	}

	var buf bytes.Buffer
	if err := ExportXLSX(&buf, "All Types", res.Fields, res.Data, nil); err != nil {
		t.Fatalf("ExportXLSX failed: %v", err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer func() { _ = f.Close() }()

	const sheet = "All Types"
	if got := f.GetSheetList(); !slices.Equal(got, []string{sheet}) {
		t.Fatalf("sheets = %v, want [%s]", got, sheet)
	}

	panes, err := f.GetPanes(sheet)
	if err != nil {
		t.Fatalf("GetPanes failed: %v", err)
	}
	if !panes.Freeze || panes.YSplit != 1 || panes.TopLeftCell != "A2" {
		t.Fatalf("unexpected frozen panes: %+v", panes)
	}

	colIndex := make(map[string]int, len(res.Fields))
	for i, field := range res.Fields {
		colIndex[field.Name] = i + 1
		colName, err := excelize.ColumnNumberToName(i + 1)
		if err != nil {
			t.Fatal(err)
		}
		w, err := f.GetColWidth(sheet, colName)
		if err != nil {
			t.Fatal(err)
		}
		if w < 10 || w > 50 {
			t.Fatalf("col %s (%s) width = %v, want within [10, 50]", colName, field.Name, w)
		}
	}

	// Verify header style (bold, fill, borders).
	headerStyleID, err := f.GetCellStyle(sheet, "A1")
	if err != nil {
		t.Fatal(err)
	}
	headerStyle, err := f.GetStyle(headerStyleID)
	if err != nil {
		t.Fatal(err)
	}
	if headerStyle.Font == nil || !headerStyle.Font.Bold {
		t.Fatalf("expected bold header font, got %+v", headerStyle.Font)
	}
	if headerStyle.Fill.Type != "pattern" || len(headerStyle.Fill.Color) == 0 {
		t.Fatalf("expected header pattern fill, got %+v", headerStyle.Fill)
	}
	if len(headerStyle.Border) != 4 {
		t.Fatalf("expected 4 header borders, got %+v", headerStyle.Border)
	}

	// Verify data cell style (including NULL cell!) preserves 4 borders.
	for _, fieldName := range []string{"integer_value", "multiline_value", "date_value", "null_val"} {
		col := colIndex[fieldName]
		ref, err := excelize.CoordinatesToCellName(col, 2)
		if err != nil {
			t.Fatal(err)
		}
		sid, err := f.GetCellStyle(sheet, ref)
		if err != nil {
			t.Fatal(err)
		}
		st, err := f.GetStyle(sid)
		if err != nil {
			t.Fatal(err)
		}
		if len(st.Border) != 4 {
			t.Fatalf("expected 4 borders on %s (%s), got %+v", fieldName, ref, st.Border)
		}
	}

	assertCell := func(fieldName, wantVal string, wantType excelize.CellType) {
		t.Helper()
		col, ok := colIndex[fieldName]
		if !ok {
			t.Fatalf("missing field %q", fieldName)
		}
		ref, err := excelize.CoordinatesToCellName(col, 2)
		if err != nil {
			t.Fatal(err)
		}
		gotVal, err := f.GetCellValue(sheet, ref)
		if err != nil {
			t.Fatal(err)
		}
		if gotVal != wantVal {
			t.Fatalf("%s (%s) value = %q, want %q", fieldName, ref, gotVal, wantVal)
		}
		gotType, err := f.GetCellType(sheet, ref)
		if err != nil {
			t.Fatal(err)
		}
		if gotType != wantType {
			t.Fatalf("%s (%s) type = %v, want %v", fieldName, ref, gotType, wantType)
		}
	}

	assertCell("integer_value", "42", excelize.CellTypeUnset)
	assertCell("floating_point_value", "3.14159", excelize.CellTypeUnset)
	assertCell("decimal_value", "1234.56", excelize.CellTypeUnset)
	assertCell("wide_decimal_value", "12345678901234567890.1234567890", excelize.CellTypeInlineString)
	assertCell("bigint_val", "9223372036854775807", excelize.CellTypeInlineString)
	assertCell("huge_val", "123456789012345678901234567890", excelize.CellTypeInlineString)
	assertCell("bool_true", "TRUE", excelize.CellTypeBool)
	assertCell("bool_false", "FALSE", excelize.CellTypeBool)
	assertCell("multiline_value", "line1 <tag> & \"q\"\n中文第二行", excelize.CellTypeInlineString)
	assertCell("formula_like_value", "=SUM(A1:A2)", excelize.CellTypeInlineString)
	assertCell("blob_value", "(BLOB)4 bytes", excelize.CellTypeInlineString)
	assertCell("date_value", "2026-09-21", excelize.CellTypeUnset)
	assertCell("pre1900_date_value", "1850-05-01", excelize.CellTypeInlineString)
	assertCell("time_value", "12:34:56", excelize.CellTypeUnset)
	assertCell("time_ms_value", "12:34:56.789", excelize.CellTypeUnset)
	// excelize.GetCellValue rounds post-1900-03-01 timestamps to whole seconds on readback,
	// so verify the stored serial fractional day below preserves millisecond precision.
	assertCell("timestamp_ms_value", "2026-09-21 12:34:57.000", excelize.CellTypeUnset)
	assertCell("enum_value", "active", excelize.CellTypeInlineString)
	assertCell("uuid_value", "550e8400-e29b-41d4-a716-446655440000", excelize.CellTypeInlineString)
	assertCell("inf_val", "Infinity", excelize.CellTypeInlineString)
	assertCell("ninf_val", "-Infinity", excelize.CellTypeInlineString)
	assertCell("nan_val", "NaN", excelize.CellTypeInlineString)
	assertCell("null_val", "", excelize.CellTypeUnset)

	// Verify date/time/timestamp cells are stored as numeric Excel serial values.
	for _, fieldName := range []string{"date_value", "time_value", "time_ms_value", "timestamp_ms_value"} {
		ref, _ := excelize.CoordinatesToCellName(colIndex[fieldName], 2)
		rawVal, err := f.GetCellValue(sheet, ref, excelize.Options{RawCellValue: true})
		if err != nil {
			t.Fatal(err)
		}
		serial, err := strconv.ParseFloat(rawVal, 64)
		if err != nil {
			t.Fatalf("%s (%s) expected numeric serial raw value, got %q (%v)", fieldName, ref, rawVal, err)
		}
		if fieldName == "timestamp_ms_value" {
			wantFrac := (12*3600 + 34*60 + 56.789) / 86400.0
			gotFrac := serial - math.Floor(serial)
			if math.Abs(gotFrac-wantFrac) > 1e-9 {
				t.Fatalf("timestamp_ms_value fractional day = %.12f, want %.12f", gotFrac, wantFrac)
			}
		}
	}

	// Verify multiline cell has WrapText enabled.
	multiRef, _ := excelize.CoordinatesToCellName(colIndex["multiline_value"], 2)
	multiStyleID, _ := f.GetCellStyle(sheet, multiRef)
	multiStyle, _ := f.GetStyle(multiStyleID)
	if multiStyle.Alignment == nil || !multiStyle.Alignment.WrapText {
		t.Fatalf("expected WrapText on multiline cell, got %+v", multiStyle.Alignment)
	}

	// Verify TIMESTAMPTZ is formatted cleanly as string preserving timezone.
	tzRef, _ := excelize.CoordinatesToCellName(colIndex["timestamptz_value"], 2)
	tzVal, err := f.GetCellValue(sheet, tzRef)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(tzVal, "2026-09-21") {
		t.Fatalf("unexpected timestamptz value: %q", tzVal)
	}
}

func TestExportXLSXIndicesAndEdgeCases(t *testing.T) {
	t.Run("custom indices and out-of-bounds skipped", func(t *testing.T) {
		fields := []Field{
			{Name: "id", Type: "INTEGER"},
			{Name: "name", Type: "VARCHAR"},
		}
		rows := [][]any{
			{1, "first"},
			{2, "second"},
			{3, "third"},
		}
		var buf bytes.Buffer
		if err := ExportXLSX(&buf, "Sorted", fields, rows, []int{2, -1, 0, 99}); err != nil {
			t.Fatal(err)
		}
		f, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()

		gotRows, err := f.GetRows("Sorted")
		if err != nil {
			t.Fatal(err)
		}
		want := [][]string{
			{"id", "name"},
			{"3", "third"},
			{"1", "first"},
		}
		if !slices.EqualFunc(gotRows, want, slices.Equal) {
			t.Fatalf("GetRows = %v, want %v", gotRows, want)
		}
	})

	t.Run("empty rows produces styled header only", func(t *testing.T) {
		fields := []Field{{Name: "col_a", Type: "VARCHAR"}}
		var buf bytes.Buffer
		if err := ExportXLSX(&buf, "EmptyRows", fields, nil, nil); err != nil {
			t.Fatal(err)
		}
		f, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()

		gotRows, err := f.GetRows("EmptyRows")
		if err != nil {
			t.Fatal(err)
		}
		if len(gotRows) != 1 || !slices.Equal(gotRows[0], []string{"col_a"}) {
			t.Fatalf("unexpected rows: %v", gotRows)
		}
	})

	t.Run("empty fields produces valid empty workbook", func(t *testing.T) {
		var buf bytes.Buffer
		if err := ExportXLSX(&buf, "NoFields", nil, nil, nil); err != nil {
			t.Fatal(err)
		}
		f, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		if got := f.GetSheetList(); !slices.Equal(got, []string{"NoFields"}) {
			t.Fatalf("sheets = %v, want [NoFields]", got)
		}
	})

	t.Run("too many columns returns error", func(t *testing.T) {
		fields := make([]Field, excelize.MaxColumns+1)
		var buf bytes.Buffer
		err := ExportXLSX(&buf, "TooWide", fields, nil, nil)
		if err == nil {
			t.Fatal("expected error for exceeding max columns")
		}
	})

	t.Run("sheet name sanitization", func(t *testing.T) {
		cases := []struct {
			in   string
			want string
		}{
			{"", "Results"},
			{"   ", "Results"},
			{"History", "Results"},
			{"history", "Results"},
			{"'a:b\\c/d?e*f[g]'", "a_b_c_d_e_f_g_"},
			{strings.Repeat("a", 40), strings.Repeat("a", 31)},
			{strings.Repeat("😀", 20), strings.Repeat("😀", 15)},
			{strings.Repeat("x", 30) + "'", strings.Repeat("x", 30)},
		}
		for _, tc := range cases {
			if got := sanitizeXLSXSheetName(tc.in); got != tc.want {
				t.Errorf("sanitizeXLSXSheetName(%q) = %q, want %q", tc.in, got, tc.want)
			}
		}
	})

	t.Run("multi-sheet split repeats headers", func(t *testing.T) {
		origMax := xlsxMaxDataRowsPerSheet
		xlsxMaxDataRowsPerSheet = 2
		t.Cleanup(func() { xlsxMaxDataRowsPerSheet = origMax })

		fields := []Field{{Name: "n", Type: "INTEGER"}}
		rows := make([][]any, 5)
		for i := range rows {
			rows[i] = []any{i + 1}
		}

		longTitle := strings.Repeat("S", 31)
		var buf bytes.Buffer
		if err := ExportXLSX(&buf, longTitle, fields, rows, nil); err != nil {
			t.Fatal(err)
		}

		f, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()

		sheets := f.GetSheetList()
		if len(sheets) != 3 {
			t.Fatalf("expected 3 sheets, got %v", sheets)
		}
		for i, s := range sheets {
			if utf16Len(s) > excelize.MaxSheetNameLength {
				t.Fatalf("sheet %d name %q exceeds 31 UTF-16 units", i, s)
			}
		}

		wantCounts := []int{3, 3, 2} // header + 2, 2, 1 rows
		rowNum := 1
		for i, s := range sheets {
			gotRows, err := f.GetRows(s)
			if err != nil {
				t.Fatal(err)
			}
			if len(gotRows) != wantCounts[i] {
				t.Fatalf("sheet %s rows = %d, want %d", s, len(gotRows), wantCounts[i])
			}
			if gotRows[0][0] != "n" {
				t.Fatalf("sheet %s missing header 'n': %v", s, gotRows[0])
			}
			for r := 1; r < len(gotRows); r++ {
				if gotRows[r][0] != fmt.Sprintf("%d", rowNum) {
					t.Fatalf("sheet %s row %d = %q, want %d", s, r, gotRows[r][0], rowNum)
				}
				rowNum++
			}
		}
	})
}

func TestExportProgressCallbacks(t *testing.T) {
	fields := []Field{
		{Name: "id", Type: "INTEGER"},
		{Name: "label", Type: "VARCHAR"},
	}
	const total = 600
	rows := make([][]any, total)
	for i := range rows {
		rows[i] = []any{i + 1, fmt.Sprintf("row-%d", i+1)}
	}

	type update struct{ written, total int }
	runCheck := func(name string, fn func(cb ExportProgressFunc) error) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			var updates []update
			err := fn(func(written, tot int) {
				updates = append(updates, update{written, tot})
			})
			if err != nil {
				t.Fatalf("%s failed: %v", name, err)
			}
			if len(updates) < 2 {
				t.Fatalf("%s expected multiple progress updates, got %v", name, updates)
			}
			prev := 0
			for _, u := range updates {
				if u.total != total {
					t.Fatalf("%s total = %d, want %d", name, u.total, total)
				}
				if u.written <= prev || u.written > total {
					t.Fatalf("%s non-monotonic progress: prev=%d cur=%d", name, prev, u.written)
				}
				prev = u.written
			}
			last := updates[len(updates)-1]
			if last.written != total || last.total != total {
				t.Fatalf("%s final update = %+v, want {%d %d}", name, last, total, total)
			}
		})
	}

	runCheck("XLSX", func(cb ExportProgressFunc) error {
		var buf bytes.Buffer
		return ExportXLSXWithProgress(&buf, "Progress", fields, rows, nil, cb)
	})
	runCheck("CSV", func(cb ExportProgressFunc) error {
		var buf bytes.Buffer
		return ExportCSVWithProgress(&buf, fields, rows, nil, cb)
	})
	runCheck("JSON", func(cb ExportProgressFunc) error {
		var buf bytes.Buffer
		_, _, err := ExportJSONWithProgress(&buf, fields, rows, nil, 0, cb)
		return err
	})
	runCheck("NDJSON", func(cb ExportProgressFunc) error {
		var buf bytes.Buffer
		return ExportNDJSONWithProgress(&buf, fields, rows, nil, cb)
	})
	runCheck("SQL", func(cb ExportProgressFunc) error {
		var buf bytes.Buffer
		return ExportSQLInsertsWithProgress(&buf, "tbl", fields, rows, nil, cb)
	})
}
