package result

import (
	"bytes"
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"
	"duckcat/internal/db"
	"duckcat/internal/savedialog"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type exportFormat uint8

const (
	exportFormatCSV exportFormat = iota
	exportFormatXLSX
	exportFormatJSON
	exportFormatNDJSON
	exportFormatSQL
)

func (f exportFormat) slug() string {
	switch f {
	case exportFormatCSV:
		return "csv"
	case exportFormatXLSX:
		return "xlsx"
	case exportFormatJSON:
		return "json"
	case exportFormatNDJSON:
		return "ndjson"
	case exportFormatSQL:
		return "sql"
	default:
		return "file"
	}
}

func (a *Module) exportMenuButton(c *ui.Context, tab *Document) {
	more := iconbutton.View(c, "Export & Copy", lucide.IconDownload)
	more.PopoverMenuButton(func(m *ui.Menu) {
		noVisibleCols := tab.VisibleColumnCount() == 0
		if m.Item("Copy Selection (TSV)").Shortcut(ui.Cmd, ui.KeyC).Chosen() {
			a.copyGridSelectionTSV(c, tab)
		}
		if m.Item("Copy Selection with Headers (TSV)").Disabled(!tab.Grid.HasSelection).Chosen() {
			a.copyGridSelectionDelimited(c, tab, '\t')
		}
		if m.Item("Copy Selection (CSV)").Disabled(!tab.Grid.HasSelection).Chosen() {
			a.copyGridSelectionDelimited(c, tab, ',')
		}
		if m.Item("Copy All as CSV").Disabled(noVisibleCols).Chosen() {
			a.copyRowsCSV(c, tab, tab.Rows)
		}
		if m.Item("Copy All as JSON").Disabled(noVisibleCols).Chosen() {
			a.copyRowsJSON(c, tab)
		}
		if m.Item("Copy All as Markdown").Disabled(noVisibleCols).Chosen() {
			a.copyRowsMarkdown(c, tab)
		}
		if m.Item("Copy All as SQL INSERT").Disabled(noVisibleCols).Chosen() {
			a.copyRowsSQL(c, tab, tab.Rows)
		}
		m.Separator()
		if m.Item("Export CSV…").Disabled(noVisibleCols).Chosen() {
			a.exportResultsToFile(c, tab, exportFormatCSV)
		}
		if m.Item("Export XLSX…").Disabled(noVisibleCols).Chosen() {
			a.exportResultsToFile(c, tab, exportFormatXLSX)
		}
		if m.Item("Export JSON…").Disabled(noVisibleCols).Chosen() {
			a.exportResultsToFile(c, tab, exportFormatJSON)
		}
		if m.Item("Export NDJSON…").Disabled(noVisibleCols).Chosen() {
			a.exportResultsToFile(c, tab, exportFormatNDJSON)
		}
		if m.Item("Export SQL INSERT…").Disabled(noVisibleCols).Chosen() {
			a.exportResultsToFile(c, tab, exportFormatSQL)
		}
	}, frosted.MenuButtonOptions(ui.AnchorBottomEnd, ui.AnchorTopEnd))
}

func (a *Module) copyGridSelectionTSV(c *ui.Context, tab *Document) {
	tab.ensureResultRows()
	tab.ensureVisibleColumns()
	res := tab.QueryResult
	if res == nil || len(res.Fields) == 0 || !tab.Grid.HasSelection {
		return
	}
	sel := tab.Grid.Selection
	if sel.TY < 0 || sel.BY >= len(tab.Rows) || sel.TX < 0 || sel.BX >= len(tab.visibleCols) {
		return
	}
	services := c.Services()
	numRows := sel.BY - sel.TY + 1
	numCols := sel.BX - sel.TX + 1
	if numRows == 1 && numCols == 1 {
		origRow := tab.Rows[sel.TY]
		colIdx := tab.visibleCols[sel.TX]
		var val any
		if origRow < len(res.Data) && colIdx < len(res.Data[origRow]) {
			val = res.Data[origRow][colIdx]
		}
		services.WriteClipboard(db.FormatExportValue(val, res.Fields[colIdx].Type))
		c.Toast("Cell copied")
		return
	}

	var lines []string
	for r := sel.TY; r <= sel.BY; r++ {
		origRow := tab.Rows[r]
		cells := make([]string, numCols)
		for i := range numCols {
			colIdx := tab.visibleCols[sel.TX+i]
			if origRow < len(res.Data) && colIdx < len(res.Data[origRow]) {
				cells[i] = db.FormatExportValue(res.Data[origRow][colIdx], res.Fields[colIdx].Type)
			} else {
				cells[i] = "null"
			}
		}
		lines = append(lines, strings.Join(cells, "\t"))
	}
	services.WriteClipboard(strings.Join(lines, "\n"))
	c.Toast(fmt.Sprintf("Copied %d rows × %d columns", numRows, numCols))
}

// Like the existing CSV exports, both formats include raw field names and
// represent NULL as an empty field. The writer quotes delimiters and newlines.
func (a *Module) copyGridSelectionDelimited(c *ui.Context, tab *Document, delimiter rune) {
	tab.ensureResultRows()
	tab.ensureVisibleColumns()
	result := tab.QueryResult
	if result == nil || !tab.Grid.HasSelection {
		return
	}
	selection := tab.Grid.Selection
	if selection.TX < 0 || selection.BX >= len(tab.visibleCols) || selection.TX > selection.BX || selection.TY < 0 || selection.BY >= len(tab.Rows) || selection.TY > selection.BY {
		return
	}
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	writer.Comma = delimiter
	header := make([]string, selection.BX-selection.TX+1)
	for i := range header {
		col := tab.visibleCols[selection.TX+i]
		header[i] = result.Fields[col].Name
	}
	if err := writer.Write(header); err != nil {
		c.Toast("Selection copy failed: " + err.Error())
		return
	}
	for row := selection.TY; row <= selection.BY; row++ {
		original := tab.Rows[row]
		record := make([]string, len(header))
		for i := range record {
			col := tab.visibleCols[selection.TX+i]
			if original >= 0 && original < len(result.Data) && col < len(result.Data[original]) && result.Data[original][col] != nil {
				record[i] = db.FormatExportValue(result.Data[original][col], result.Fields[col].Type)
			}
		}
		if err := writer.Write(record); err != nil {
			c.Toast("Selection copy failed: " + err.Error())
			return
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		c.Toast("Selection copy failed: " + err.Error())
		return
	}
	c.Services().WriteClipboard(buffer.String())
	c.Toast(fmt.Sprintf("Copied %d rows × %d columns with headers", selection.BY-selection.TY+1, len(header)))
}

func projectVisibleExport(fields []db.Field, data [][]any, rowIndices, visibleCols []int) ([]db.Field, [][]any, []int) {
	projFields := make([]db.Field, 0, len(visibleCols))
	validCols := make([]int, 0, len(visibleCols))
	for _, col := range visibleCols {
		if col >= 0 && col < len(fields) {
			projFields = append(projFields, fields[col])
			validCols = append(validCols, col)
		}
	}
	if len(projFields) == 0 {
		return nil, nil, nil
	}

	projectRow := func(row []any) []any {
		out := make([]any, len(validCols))
		for i, col := range validCols {
			if col < len(row) {
				out[i] = row[col]
			}
		}
		return out
	}

	var projRows [][]any
	if rowIndices == nil {
		projRows = make([][]any, len(data))
		for i, row := range data {
			projRows[i] = projectRow(row)
		}
	} else {
		projRows = make([][]any, 0, len(rowIndices))
		for _, idx := range rowIndices {
			if idx >= 0 && idx < len(data) {
				projRows = append(projRows, projectRow(data[idx]))
			}
		}
	}
	return projFields, projRows, nil
}

func (s *State) visibleExportData(indices []int) ([]db.Field, [][]any, []int) {
	s.ensureVisibleColumns()
	if s.QueryResult == nil || len(s.visibleCols) == 0 {
		return nil, nil, nil
	}
	if len(s.hiddenCols) == 0 && len(s.colOrder) == 0 {
		return s.QueryResult.Fields, s.QueryResult.Data, indices
	}
	return projectVisibleExport(s.QueryResult.Fields, s.QueryResult.Data, indices, s.visibleCols)
}

func (s *State) visibleRowForExport(origRow int) ([]db.Field, []any) {
	s.ensureVisibleColumns()
	res := s.QueryResult
	if res == nil || len(s.visibleCols) == 0 || origRow < 0 || origRow >= len(res.Data) {
		return nil, nil
	}
	if len(s.hiddenCols) == 0 && len(s.colOrder) == 0 {
		return res.Fields, res.Data[origRow]
	}
	fields := make([]db.Field, 0, len(s.visibleCols))
	row := make([]any, 0, len(s.visibleCols))
	src := res.Data[origRow]
	for _, col := range s.visibleCols {
		if col < 0 || col >= len(res.Fields) {
			continue
		}
		fields = append(fields, res.Fields[col])
		var v any
		if col < len(src) {
			v = src[col]
		}
		row = append(row, v)
	}
	return fields, row
}

func (a *Module) copyRowJSON(c *ui.Context, tab *Document, origRow int) {
	fields, row := tab.visibleRowForExport(origRow)
	if len(fields) == 0 {
		return
	}
	c.Services().WriteClipboard(db.FormatRowJSON(fields, row))
	c.Toast("Row copied as JSON")
}

func (a *Module) copyRowsCSV(c *ui.Context, tab *Document, indices []int) {
	fields, data, rows := tab.visibleExportData(indices)
	if len(fields) == 0 {
		return
	}
	var buf bytes.Buffer
	if err := db.ExportCSV(&buf, fields, data, rows); err != nil {
		c.Toast("CSV copy failed: " + err.Error())
		return
	}
	c.Services().WriteClipboard(buf.String())
	c.Toast("Copied as CSV")
}

func (a *Module) copyRowsJSON(c *ui.Context, tab *Document) {
	tab.ensureResultRows()
	fields, data, rows := tab.visibleExportData(tab.Rows)
	if len(fields) == 0 {
		return
	}
	var buf bytes.Buffer
	if _, _, err := db.ExportJSON(&buf, fields, data, rows, 0); err != nil {
		c.Toast("JSON copy failed: " + err.Error())
		return
	}
	c.Services().WriteClipboard(buf.String())
	c.Toast("Copied as JSON")
}

func (a *Module) copyRowsMarkdown(c *ui.Context, tab *Document) {
	tab.ensureResultRows()
	fields, data, rows := tab.visibleExportData(tab.Rows)
	if len(fields) == 0 {
		return
	}
	var buf bytes.Buffer
	if err := db.ExportMarkdown(&buf, fields, data, rows); err != nil {
		c.Toast("Markdown copy failed: " + err.Error())
		return
	}
	c.Services().WriteClipboard(buf.String())
	c.Toast("Copied as Markdown")
}

func (a *Module) copyRowsSQL(c *ui.Context, tab *Document, indices []int) {
	fields, data, rows := tab.visibleExportData(indices)
	if len(fields) == 0 {
		return
	}
	var buf bytes.Buffer
	if err := db.ExportSQLInserts(&buf, tab.Title, fields, data, rows); err != nil {
		c.Toast("SQL copy failed: " + err.Error())
		return
	}
	c.Services().WriteClipboard(buf.String())
	c.Toast("Copied as SQL INSERT")
}

func (a *Module) exportResultsToFile(c *ui.Context, tab *Document, format exportFormat) {
	tab.ensureResultRows()
	tab.ensureVisibleColumns()
	res := tab.QueryResult
	if res == nil || len(tab.visibleCols) == 0 {
		return
	}

	var defaultExt, filterName string
	var exts []string
	switch format {
	case exportFormatCSV:
		defaultExt, filterName, exts = ".csv", "CSV Files", []string{"csv"}
	case exportFormatXLSX:
		defaultExt, filterName, exts = ".xlsx", "Excel Files", []string{"xlsx"}
	case exportFormatJSON:
		defaultExt, filterName, exts = ".json", "JSON Files", []string{"json"}
	case exportFormatNDJSON:
		defaultExt, filterName, exts = ".jsonl", "NDJSON Files", []string{"jsonl", "ndjson"}
	case exportFormatSQL:
		defaultExt, filterName, exts = ".sql", "SQL Files", []string{"sql"}
	}

	fields := slices.Clone(res.Fields)
	data := res.Data
	indices := slices.Clone(tab.Rows)
	visibleCols := slices.Clone(tab.visibleCols)
	hasProjection := len(tab.hiddenCols) > 0 || len(tab.colOrder) > 0
	tableName := tab.Title
	executedSQL := strings.TrimSpace(res.SQL)
	defaultName := defaultExportFileName(tab.Title, defaultExt)
	defaultPath := a.defaultExportPath(defaultName)
	window := a.MainWindow
	options := mygo.SaveDialogOptions{
		Parent:            window,
		Title:             "Export Results",
		DefaultPath:       defaultPath,
		CreateDirectories: true,
		Filters:           []mygo.FileFilter{{Name: filterName, Extensions: exts}},
	}
	saveDialog := savedialog.Show
	if a.SaveDialogOverride != nil {
		saveDialog = a.SaveDialogOverride
	}

	go func() {
		path, err := saveDialog(options)
		if err != nil {
			a.DispatchFor(window, func() {
				a.ToastPending = "Export dialog failed: " + err.Error()
			})
			return
		}
		if path == "" {
			return
		}
		path = ensureExportExtension(path, defaultExt)
		if hasProjection {
			fields, data, indices = projectVisibleExport(fields, data, indices, visibleCols)
		}

		recordID := a.ExportHistory.nextRecordID()
		formatStr := format.slug()
		rowCount := len(indices)
		colCount := len(fields)
		a.DispatchFor(window, func() {
			a.beginExportRecord(recordID, path, formatStr, executedSQL, rowCount, colCount)
		})

		var lastReport time.Time
		reportProgress := func(written, total int) {
			now := time.Now()
			if !lastReport.IsZero() && written < total && now.Sub(lastReport) < 50*time.Millisecond {
				return
			}
			lastReport = now
			a.DispatchFor(window, func() {
				a.updateExportProgress(recordID, written, total)
			})
		}

		f, err := os.Create(path)
		if err == nil {
			switch format {
			case exportFormatCSV:
				err = db.ExportCSVWithProgress(f, fields, data, indices, reportProgress)
			case exportFormatXLSX:
				err = db.ExportXLSXWithProgress(f, tableName, fields, data, indices, reportProgress)
			case exportFormatJSON:
				_, _, err = db.ExportJSONWithProgress(f, fields, data, indices, 0, reportProgress)
			case exportFormatNDJSON:
				err = db.ExportNDJSONWithProgress(f, fields, data, indices, reportProgress)
			case exportFormatSQL:
				err = db.ExportSQLInsertsWithProgress(f, tableName, fields, data, indices, reportProgress)
			}
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}

		var size int64
		if err == nil {
			if info, statErr := os.Stat(path); statErr == nil {
				size = info.Size()
			}
		}

		a.DispatchFor(window, func() {
			a.finishExportRecord(recordID, path, formatStr, executedSQL, rowCount, colCount, size, err)
			if err != nil {
				a.ToastPending = "Export failed: " + err.Error()
			} else {
				a.ToastPending = "Exported to " + path
			}
		})
	}()
}

func defaultExportFileName(title, ext string) string {
	var b strings.Builder
	b.Grow(len(title))
	for _, r := range title {
		switch {
		case r < 0x20 || r == 0x7f:
			b.WriteByte('_')
		case strings.ContainsRune(`/\:*?"<>|`, r):
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	stem := strings.TrimFunc(b.String(), func(r rune) bool {
		return r == '.' || unicode.IsSpace(r)
	})
	if stem == "" {
		stem = "results"
	}
	if ext != "" && strings.EqualFold(filepath.Ext(stem), ext) {
		return stem
	}
	return stem + ext
}

func ensureExportExtension(path, ext string) string {
	if path == "" || ext == "" {
		return path
	}
	if isExistingDir(path) {
		return path
	}
	if filepath.Ext(path) != "" {
		return path
	}
	return path + ext
}
