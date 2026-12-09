package db

import (
	"fmt"
	"io"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/duckdb/duckdb-go/v2"
	"github.com/xuri/excelize/v2"
)

const xlsxMaxSafeInt = 999_999_999_999_999

var (
	xlsxMaxDataRowsPerSheet = excelize.TotalRows - 1
	xlsxMinExcelDate        = time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
)

type xlsxStyles struct {
	header     int
	text       int
	textWrap   int
	number     int
	bool       int
	date       int
	datetime   int
	datetimeMs int
	time       int
	timeMs     int
}

// ExportXLSX writes the specified row indices (or all rows when indices is nil) as an XLSX workbook.
func ExportXLSX(w io.Writer, sheetName string, fields []Field, rows [][]any, indices []int) error {
	return ExportXLSXWithProgress(w, sheetName, fields, rows, indices, nil)
}

// ExportXLSXWithProgress writes an XLSX workbook while periodically invoking onProgress.
func ExportXLSXWithProgress(w io.Writer, sheetName string, fields []Field, rows [][]any, indices []int, onProgress ExportProgressFunc) error {
	if len(fields) > excelize.MaxColumns {
		return fmt.Errorf("xlsx export supports at most %d columns, got %d", excelize.MaxColumns, len(fields))
	}

	resolved := resolveExportRowIndices(rows, indices)
	totalRows := len(resolved)
	writtenRows := 0

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	baseName := sanitizeXLSXSheetName(sheetName)
	if len(fields) == 0 {
		if baseName != "Sheet1" {
			if err := f.SetSheetName("Sheet1", baseName); err != nil {
				return err
			}
		}
		sw, err := f.NewStreamWriter(baseName)
		if err != nil {
			return err
		}
		if err := sw.Flush(); err != nil {
			return err
		}
		return f.Write(w)
	}

	styles, err := createXLSXStyles(f)
	if err != nil {
		return err
	}

	maxPerSheet := xlsxMaxDataRowsPerSheet
	if maxPerSheet <= 0 {
		maxPerSheet = excelize.TotalRows - 1
	}

	chunks := chunkXLSXRowIndices(resolved, maxPerSheet)
	headerRow := make([]any, len(fields))
	for i, field := range fields {
		headerRow[i] = excelize.Cell{StyleID: styles.header, Value: field.Name}
	}
	rowBuf := make([]any, len(fields))

	for sheetIdx, chunk := range chunks {
		name := baseName
		if sheetIdx > 0 {
			name = numberedXLSXSheetName(baseName, sheetIdx+1)
		}
		if sheetIdx == 0 {
			if name != "Sheet1" {
				if err := f.SetSheetName("Sheet1", name); err != nil {
					return err
				}
			}
		} else {
			if _, err := f.NewSheet(name); err != nil {
				return err
			}
		}

		sw, err := f.NewStreamWriter(name)
		if err != nil {
			return err
		}

		if err := sw.SetPanes(&excelize.Panes{
			Freeze:      true,
			Split:       false,
			XSplit:      0,
			YSplit:      1,
			TopLeftCell: "A2",
			ActivePane:  "bottomLeft",
		}); err != nil {
			return err
		}

		for colIdx, field := range fields {
			width := estimateXLSXColWidth(colIdx, field, rows, chunk)
			if err := sw.SetColWidth(colIdx+1, colIdx+1, width); err != nil {
				return err
			}
		}

		if err := sw.SetRow("A1", headerRow, excelize.RowOpts{Height: 22}); err != nil {
			return err
		}

		for offset, rowIdx := range chunk {
			src := rows[rowIdx]
			for colIdx, field := range fields {
				var val any
				if colIdx < len(src) {
					val = src[colIdx]
				}
				rowBuf[colIdx] = xlsxCellForValue(val, field.Type, styles)
			}
			cellRef, err := excelize.CoordinatesToCellName(1, offset+2)
			if err != nil {
				return err
			}
			if err := sw.SetRow(cellRef, rowBuf); err != nil {
				return err
			}
			writtenRows++
			reportExportProgress(onProgress, writtenRows, totalRows)
		}

		if err := sw.Flush(); err != nil {
			return err
		}
	}

	f.SetActiveSheet(0)
	return f.Write(w)
}

func resolveExportRowIndices(rows [][]any, indices []int) []int {
	if indices == nil {
		out := make([]int, len(rows))
		for i := range out {
			out[i] = i
		}
		return out
	}
	out := make([]int, 0, len(indices))
	for _, idx := range indices {
		if idx >= 0 && idx < len(rows) {
			out = append(out, idx)
		}
	}
	return out
}

func chunkXLSXRowIndices(indices []int, maxPerSheet int) [][]int {
	if len(indices) == 0 {
		return [][]int{nil}
	}
	chunks := make([][]int, 0, (len(indices)+maxPerSheet-1)/maxPerSheet)
	for start := 0; start < len(indices); start += maxPerSheet {
		end := min(start+maxPerSheet, len(indices))
		chunks = append(chunks, indices[start:end])
	}
	return chunks
}

func createXLSXStyles(f *excelize.File) (xlsxStyles, error) {
	dataBorders := []excelize.Border{
		{Type: "left", Color: "D9D9D9", Style: 1},
		{Type: "right", Color: "D9D9D9", Style: 1},
		{Type: "top", Color: "D9D9D9", Style: 1},
		{Type: "bottom", Color: "D9D9D9", Style: 1},
	}
	headerBorders := []excelize.Border{
		{Type: "left", Color: "D9D9D9", Style: 1},
		{Type: "right", Color: "D9D9D9", Style: 1},
		{Type: "top", Color: "D9D9D9", Style: 1},
		{Type: "bottom", Color: "BFBFBF", Style: 1},
	}

	dateFmt := "yyyy-mm-dd"
	datetimeFmt := "yyyy-mm-dd hh:mm:ss"
	datetimeMsFmt := "yyyy-mm-dd hh:mm:ss.000"
	timeFmt := "hh:mm:ss"
	timeMsFmt := "hh:mm:ss.000"

	var s xlsxStyles
	var err error
	if s.header, err = f.NewStyle(&excelize.Style{
		Border: headerBorders,
		Fill: excelize.Fill{
			Type:    "pattern",
			Pattern: 1,
			Color:   []string{"F3F4F6"},
		},
		Font: &excelize.Font{
			Bold:  true,
			Size:  11,
			Color: "1F2937",
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
	}); err != nil {
		return s, err
	}

	makeDataStyle := func(align string, wrap bool, customFmt *string) (int, error) {
		return f.NewStyle(&excelize.Style{
			Border:       dataBorders,
			Font:         &excelize.Font{Size: 11},
			CustomNumFmt: customFmt,
			Alignment: &excelize.Alignment{
				Horizontal: align,
				Vertical:   "center",
				WrapText:   wrap,
			},
		})
	}

	if s.text, err = makeDataStyle("left", false, nil); err != nil {
		return s, err
	}
	if s.textWrap, err = makeDataStyle("left", true, nil); err != nil {
		return s, err
	}
	if s.number, err = makeDataStyle("right", false, nil); err != nil {
		return s, err
	}
	if s.bool, err = makeDataStyle("center", false, nil); err != nil {
		return s, err
	}
	if s.date, err = makeDataStyle("right", false, &dateFmt); err != nil {
		return s, err
	}
	if s.datetime, err = makeDataStyle("right", false, &datetimeFmt); err != nil {
		return s, err
	}
	if s.datetimeMs, err = makeDataStyle("right", false, &datetimeMsFmt); err != nil {
		return s, err
	}
	if s.time, err = makeDataStyle("right", false, &timeFmt); err != nil {
		return s, err
	}
	if s.timeMs, err = makeDataStyle("right", false, &timeMsFmt); err != nil {
		return s, err
	}
	return s, nil
}

func xlsxCellForValue(val any, dbType string, styles xlsxStyles) excelize.Cell {
	if val == nil {
		return excelize.Cell{StyleID: styles.text, Value: nil}
	}

	switch v := val.(type) {
	case bool:
		return excelize.Cell{StyleID: styles.bool, Value: v}
	case int:
		return xlsxSignedIntCell(int64(v), styles)
	case int8:
		return xlsxSignedIntCell(int64(v), styles)
	case int16:
		return xlsxSignedIntCell(int64(v), styles)
	case int32:
		return xlsxSignedIntCell(int64(v), styles)
	case int64:
		return xlsxSignedIntCell(v, styles)
	case uint:
		return xlsxUnsignedIntCell(uint64(v), styles)
	case uint8:
		return xlsxUnsignedIntCell(uint64(v), styles)
	case uint16:
		return xlsxUnsignedIntCell(uint64(v), styles)
	case uint32:
		return xlsxUnsignedIntCell(uint64(v), styles)
	case uint64:
		return xlsxUnsignedIntCell(v, styles)
	case *big.Int:
		if v == nil {
			return excelize.Cell{StyleID: styles.text, Value: nil}
		}
		if v.IsInt64() {
			n := v.Int64()
			if n >= -xlsxMaxSafeInt && n <= xlsxMaxSafeInt {
				return excelize.Cell{StyleID: styles.number, Value: n}
			}
		}
		return excelize.Cell{StyleID: styles.text, Value: v.String()}
	case duckdb.Decimal:
		s := formatDecimalExact(v)
		if significantDecimalDigits(s) <= 15 {
			if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
				return excelize.Cell{StyleID: styles.number, Value: f}
			}
		}
		return excelize.Cell{StyleID: styles.text, Value: s}
	case float32:
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return excelize.Cell{StyleID: styles.text, Value: formatFloat(f, 32)}
		}
		return excelize.Cell{StyleID: styles.number, Value: v}
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return excelize.Cell{StyleID: styles.text, Value: formatFloat(v, 64)}
		}
		return excelize.Cell{StyleID: styles.number, Value: v}
	case time.Time:
		return xlsxTimeCell(v, dbType, styles)
	default:
		text := FormatExportValue(val, dbType)
		styleID := styles.text
		if strings.Contains(text, "\n") {
			styleID = styles.textWrap
		}
		return excelize.Cell{StyleID: styleID, Value: text}
	}
}

func xlsxSignedIntCell(n int64, styles xlsxStyles) excelize.Cell {
	if n >= -xlsxMaxSafeInt && n <= xlsxMaxSafeInt {
		return excelize.Cell{StyleID: styles.number, Value: n}
	}
	return excelize.Cell{StyleID: styles.text, Value: strconv.FormatInt(n, 10)}
}

func xlsxUnsignedIntCell(n uint64, styles xlsxStyles) excelize.Cell {
	if n <= xlsxMaxSafeInt {
		return excelize.Cell{StyleID: styles.number, Value: n}
	}
	return excelize.Cell{StyleID: styles.text, Value: strconv.FormatUint(n, 10)}
}

func xlsxTimeCell(v time.Time, dbType string, styles xlsxStyles) excelize.Cell {
	upper := strings.ToUpper(strings.TrimSpace(dbType))
	switch {
	case upper == "DATE":
		utc := time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC)
		if !utc.Before(xlsxMinExcelDate) {
			return excelize.Cell{StyleID: styles.date, Value: utc}
		}
		return excelize.Cell{StyleID: styles.text, Value: formatTime(v, dbType)}
	case upper == "TIME":
		frac := (float64(v.Hour()*3600+v.Minute()*60+v.Second()) + float64(v.Nanosecond())/1e9) / 86400.0
		if v.Nanosecond() > 0 {
			return excelize.Cell{StyleID: styles.timeMs, Value: frac}
		}
		return excelize.Cell{StyleID: styles.time, Value: frac}
	case strings.HasPrefix(upper, "TIME WITH TIME ZONE") || upper == "TIMETZ" ||
		strings.Contains(upper, "WITH TIME ZONE") || upper == "TIMESTAMPTZ":
		return excelize.Cell{StyleID: styles.text, Value: formatTime(v, dbType)}
	default:
		utc := time.Date(v.Year(), v.Month(), v.Day(), v.Hour(), v.Minute(), v.Second(), v.Nanosecond(), time.UTC)
		if !utc.Before(xlsxMinExcelDate) {
			if v.Nanosecond() > 0 {
				return excelize.Cell{StyleID: styles.datetimeMs, Value: utc}
			}
			return excelize.Cell{StyleID: styles.datetime, Value: utc}
		}
		return excelize.Cell{StyleID: styles.text, Value: formatTime(v, dbType)}
	}
}

func significantDecimalDigits(s string) int {
	firstNonZero := -1
	lastNonZero := -1
	digitIdx := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			continue
		}
		if c != '0' {
			if firstNonZero == -1 {
				firstNonZero = digitIdx
			}
			lastNonZero = digitIdx
		}
		digitIdx++
	}
	if firstNonZero == -1 {
		return 0
	}
	return lastNonZero - firstNonZero + 1
}

func sanitizeXLSXSheetName(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		switch r {
		case ':', '\\', '/', '?', '*', '[', ']':
			b.WriteByte('_')
		case '\r', '\n', '\t':
			b.WriteByte(' ')
		default:
			if r >= 0x20 && r != 0x7f {
				b.WriteRune(r)
			}
		}
	}
	clean := trimSheetNameEdges(b.String())
	clean = truncateUTF16Units(clean, excelize.MaxSheetNameLength)
	clean = trimSheetNameEdges(clean)
	if clean == "" || strings.EqualFold(clean, "History") {
		return "Results"
	}
	return clean
}

func numberedXLSXSheetName(base string, num int) string {
	suffix := fmt.Sprintf(" (%d)", num)
	maxBaseUnits := excelize.MaxSheetNameLength - utf16Len(suffix)
	trimmedBase := trimSheetNameEdges(truncateUTF16Units(base, maxBaseUnits))
	if trimmedBase == "" {
		trimmedBase = "Results"
		trimmedBase = truncateUTF16Units(trimmedBase, maxBaseUnits)
	}
	return trimmedBase + suffix
}

func trimSheetNameEdges(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return r == '\'' || unicode.IsSpace(r)
	})
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func truncateUTF16Units(s string, maxUnits int) string {
	if maxUnits <= 0 {
		return ""
	}
	units := 0
	for i, r := range s {
		w := 1
		if r > 0xFFFF {
			w = 2
		}
		if units+w > maxUnits {
			return s[:i]
		}
		units += w
	}
	return s
}

func estimateXLSXColWidth(colIdx int, field Field, rows [][]any, chunk []int) float64 {
	maxW := displayWidth(field.Name)
	upperType := strings.ToUpper(strings.TrimSpace(field.Type))
	switch {
	case upperType == "DATE":
		maxW = max(maxW, 10)
	case upperType == "TIME":
		maxW = max(maxW, 10)
	case strings.Contains(upperType, "TIMESTAMP"):
		maxW = max(maxW, 19)
	}

	sampleN := min(200, len(chunk))
	for i := range sampleN {
		src := rows[chunk[i]]
		if colIdx >= len(src) || src[colIdx] == nil {
			continue
		}
		var text string
		if t, ok := src[colIdx].(time.Time); ok {
			text = formatTime(t, field.Type)
		} else {
			text = FormatExportValue(src[colIdx], field.Type)
		}
		if w := displayWidth(text); w > maxW {
			maxW = w
		}
	}

	return float64(min(max(maxW+3, 10), 50))
}

func displayWidth(s string) int {
	maxLine := 0
	cur := 0
	for _, r := range s {
		if r == '\n' {
			if cur > maxLine {
				maxLine = cur
			}
			cur = 0
			continue
		}
		if r == '\r' {
			continue
		}
		if isWideRune(r) {
			cur += 2
		} else {
			cur++
		}
	}
	if cur > maxLine {
		maxLine = cur
	}
	return maxLine
}

func isWideRune(r rune) bool {
	if r < 0x1100 {
		return false
	}
	return unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana) ||
		(r >= 0xFF01 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) ||
		r >= 0x1F300
}
