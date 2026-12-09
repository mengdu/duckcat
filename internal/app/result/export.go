package result

import (
	"bytes"
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/iconbutton"
	"duckcat/internal/components/lucide"
	"duckcat/internal/db"
	"encoding/csv"
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type exportFormat uint8

const (
	exportFormatCSV exportFormat = iota
	exportFormatJSON
	exportFormatNDJSON
	exportFormatSQL
)

func (a *Module) exportMenuButton(c *ui.Context, tab *Document) {
	more := iconbutton.View(c, "Export & Copy", lucide.IconDownload)
	more.PopoverMenuButton(func(m *ui.Menu) {
		if m.Item("Copy Selection (TSV)").Shortcut(ui.Cmd, ui.KeyC).Chosen() {
			a.copyGridSelectionTSV(c, tab)
		}
		if m.Item("Copy Selection with Headers (TSV)").Disabled(!tab.Grid.HasSelection).Chosen() {
			a.copyGridSelectionDelimited(c, tab, '\t')
		}
		if m.Item("Copy Selection (CSV)").Disabled(!tab.Grid.HasSelection).Chosen() {
			a.copyGridSelectionDelimited(c, tab, ',')
		}
		if m.Item("Copy All as CSV").Chosen() {
			a.copyRowsCSV(c, tab, tab.Rows)
		}
		if m.Item("Copy All as JSON").Chosen() {
			a.copyRowsJSON(c, tab)
		}
		if m.Item("Copy All as Markdown").Chosen() {
			a.copyRowsMarkdown(c, tab)
		}
		if m.Item("Copy All as SQL INSERT").Chosen() {
			a.copyRowsSQL(c, tab, tab.Rows)
		}
		m.Separator()
		if m.Item("Export CSV…").Chosen() {
			a.exportResultsToFile(c, tab, exportFormatCSV)
		}
		if m.Item("Export JSON…").Chosen() {
			a.exportResultsToFile(c, tab, exportFormatJSON)
		}
		if m.Item("Export NDJSON…").Chosen() {
			a.exportResultsToFile(c, tab, exportFormatNDJSON)
		}
		if m.Item("Export SQL INSERT…").Chosen() {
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

func (a *Module) copyRowsCSV(c *ui.Context, tab *Document, indices []int) {
	res := tab.QueryResult
	if res == nil {
		return
	}
	var buf bytes.Buffer
	if err := db.ExportCSV(&buf, res.Fields, res.Data, indices); err != nil {
		c.Toast("CSV copy failed: " + err.Error())
		return
	}
	c.Services().WriteClipboard(buf.String())
	c.Toast("Copied as CSV")
}

func (a *Module) copyRowsJSON(c *ui.Context, tab *Document) {
	tab.ensureResultRows()
	res := tab.QueryResult
	if res == nil {
		return
	}
	var buf bytes.Buffer
	if _, _, err := db.ExportJSON(&buf, res.Fields, res.Data, tab.Rows, 0); err != nil {
		c.Toast("JSON copy failed: " + err.Error())
		return
	}
	c.Services().WriteClipboard(buf.String())
	c.Toast("Copied as JSON")
}

func (a *Module) copyRowsMarkdown(c *ui.Context, tab *Document) {
	tab.ensureResultRows()
	res := tab.QueryResult
	if res == nil {
		return
	}
	var buf bytes.Buffer
	if err := db.ExportMarkdown(&buf, res.Fields, res.Data, tab.Rows); err != nil {
		c.Toast("Markdown copy failed: " + err.Error())
		return
	}
	c.Services().WriteClipboard(buf.String())
	c.Toast("Copied as Markdown")
}

func (a *Module) copyRowsSQL(c *ui.Context, tab *Document, indices []int) {
	res := tab.QueryResult
	if res == nil {
		return
	}
	var buf bytes.Buffer
	if err := db.ExportSQLInserts(&buf, tab.Title, res.Fields, res.Data, indices); err != nil {
		c.Toast("SQL copy failed: " + err.Error())
		return
	}
	c.Services().WriteClipboard(buf.String())
	c.Toast("Copied as SQL INSERT")
}

func (a *Module) exportResultsToFile(c *ui.Context, tab *Document, format exportFormat) {
	tab.ensureResultRows()
	res := tab.QueryResult
	if res == nil {
		return
	}

	var defaultName, filterName string
	var exts []string
	switch format {
	case exportFormatCSV:
		defaultName, filterName, exts = tab.Title+".csv", "CSV Files", []string{"csv"}
	case exportFormatJSON:
		defaultName, filterName, exts = tab.Title+".json", "JSON Files", []string{"json"}
	case exportFormatNDJSON:
		defaultName, filterName, exts = tab.Title+".jsonl", "NDJSON Files", []string{"jsonl", "ndjson"}
	case exportFormatSQL:
		defaultName, filterName, exts = tab.Title+".sql", "SQL Files", []string{"sql"}
	}

	fields := res.Fields
	data := res.Data
	indices := append([]int(nil), tab.Rows...)
	tableName := tab.Title
	window := a.MainWindow
	options := mygo.SaveDialogOptions{
		Parent:      window,
		Title:       "Export Results",
		DefaultPath: defaultName,
		Filters:     []mygo.FileFilter{{Name: filterName, Extensions: exts}},
	}
	saveDialog := mygo.Dialog.Save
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

		f, err := os.Create(path)
		if err == nil {
			switch format {
			case exportFormatCSV:
				err = db.ExportCSV(f, fields, data, indices)
			case exportFormatJSON:
				_, _, err = db.ExportJSON(f, fields, data, indices, 0)
			case exportFormatNDJSON:
				err = db.ExportNDJSON(f, fields, data, indices)
			case exportFormatSQL:
				err = db.ExportSQLInserts(f, tableName, fields, data, indices)
			}
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}

		a.DispatchFor(window, func() {
			if err != nil {
				a.ToastPending = "Export failed: " + err.Error()
			} else {
				a.ToastPending = "Exported to " + path
			}
		})
	}()
}
