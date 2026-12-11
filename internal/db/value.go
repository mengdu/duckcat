package db

import (
	"cmp"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/duckdb/duckdb-go/v2"
)

// TypeCategory groups DuckDB column types into UI display categories.
type TypeCategory uint8

const (
	TypeOther TypeCategory = iota
	TypeNumber
	TypeText
	TypeBool
	TypeTime
	TypeJSON
	TypeComplex
	TypeBinary
)

// BaseType returns the uppercase DuckDB base type name without parameters.
func BaseType(dbType string) string {
	trimmed := strings.TrimSpace(dbType)
	if idx := strings.IndexByte(trimmed, '('); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	return strings.ToUpper(strings.TrimSpace(trimmed))
}

// CategorizeType maps a DuckDB database type name to a TypeCategory.
func CategorizeType(dbType string) TypeCategory {
	t := strings.ToUpper(strings.TrimSpace(dbType))
	if t == "" {
		return TypeOther
	}
	base := BaseType(t)
	switch {
	case strings.HasSuffix(t, "]"),
		base == "STRUCT",
		base == "ROW",
		base == "MAP",
		base == "UNION",
		base == "LIST",
		base == "ARRAY":
		return TypeComplex
	case strings.Contains(base, "BOOL"):
		return TypeBool
	case base == "JSON" || base == "JSONB":
		return TypeJSON
	case strings.Contains(base, "INT"),
		strings.Contains(base, "DECIMAL"),
		strings.Contains(base, "NUMERIC"),
		strings.Contains(base, "FLOAT"),
		strings.Contains(base, "DOUBLE"),
		strings.Contains(base, "REAL"),
		base == "BIGNUM",
		base == "VARINT":
		return TypeNumber
	case strings.Contains(base, "DATE"),
		strings.Contains(base, "TIME"),
		strings.Contains(base, "INTERVAL"):
		return TypeTime
	case strings.Contains(base, "BLOB"),
		strings.Contains(base, "BYTEA"),
		strings.Contains(base, "BINARY"),
		strings.Contains(base, "GEOMETRY"):
		return TypeBinary
	case strings.Contains(base, "CHAR"),
		strings.Contains(base, "TEXT"),
		strings.Contains(base, "STRING"),
		strings.Contains(base, "ENUM"),
		strings.Contains(base, "UUID"),
		strings.Contains(base, "GUID"),
		strings.Contains(base, "BIT"):
		return TypeText
	default:
		return TypeOther
	}
}

// TypeBadge returns a short symbol used when no icon is displayed.
func TypeBadge(dbType string) string {
	switch CategorizeType(dbType) {
	case TypeNumber:
		return "#"
	case TypeText:
		return "T"
	case TypeBool:
		return "◉"
	case TypeTime:
		return "⏱"
	case TypeJSON:
		return "{}"
	case TypeComplex:
		return "[]"
	case TypeBinary:
		return "01"
	default:
		return "·"
	}
}

// IsNumericType reports whether a column type should be right-aligned as numeric.
func IsNumericType(dbType string) bool {
	return CategorizeType(dbType) == TypeNumber
}

// FormatSize formats byte sizes to match QueryResultDataGridView.tsx.
func FormatSize(size int64) string {
	if size < 0 {
		return "unknown size"
	}
	if size < 1024 {
		return fmt.Sprintf("%d bytes", size)
	}
	units := []string{"KB", "MB", "GB", "TB"}
	val := float64(size)
	unit := units[0]
	for i := 0; i < len(units) && val >= 1024; i++ {
		val /= 1024
		unit = units[i]
	}
	return fmt.Sprintf("%.2f %s", val, unit)
}

func formatDecimalExact(d duckdb.Decimal) string {
	if d.Value == nil {
		return "0"
	}
	negative := d.Value.Sign() < 0
	absVal := new(big.Int).Abs(d.Value)
	digits := absVal.String()
	scale := int(d.Scale)
	if scale > 0 {
		if len(digits) <= scale {
			digits = strings.Repeat("0", scale+1-len(digits)) + digits
		}
		split := len(digits) - scale
		digits = digits[:split] + "." + digits[split:]
	}
	if negative {
		return "-" + digits
	}
	return digits
}

// FormatDisplayCell renders a value compactly for a single-line grid cell,
// matching QueryResultDataGridView.tsx.
func FormatDisplayCell(val any, dbType string) string {
	if val == nil {
		return "(NULL)"
	}
	if s, ok := val.(string); ok {
		if strings.ContainsAny(s, "\r\n\t") {
			r := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ")
			return r.Replace(s)
		}
		return s
	}
	return formatValueCore(val, dbType, true)
}

// FormatDisplayCellPreview renders a single-line cell preview capped at maxRunes,
// appending "…" when truncated without allocating or serializing the full value.
func FormatDisplayCellPreview(val any, dbType string, maxRunes int) string {
	prefix, truncated := formatDisplayCellBounded(val, dbType, maxRunes)
	if truncated {
		return prefix + "…"
	}
	return prefix
}

// FormatDisplayCellPrefix renders a single-line cell preview capped at maxRunes
// without appending an ellipsis, reporting whether the value was truncated.
func FormatDisplayCellPrefix(val any, dbType string, maxRunes int) (string, bool) {
	return formatDisplayCellBounded(val, dbType, maxRunes)
}

func formatDisplayCellBounded(val any, dbType string, maxRunes int) (string, bool) {
	if maxRunes <= 0 {
		return FormatDisplayCell(val, dbType), false
	}
	if val == nil {
		return "(NULL)", false
	}
	base := BaseType(dbType)
	switch v := val.(type) {
	case string:
		if len(v) <= maxRunes && !strings.ContainsAny(v, "\r\n\t") {
			return v, false
		}
		pw := previewWriter{remaining: maxRunes}
		pw.writeStringSingleLine(v)
		return pw.b.String(), pw.truncated
	case []any, map[string]any, duckdb.OrderedMap, *duckdb.OrderedMap:
		pw := previewWriter{remaining: maxRunes}
		pw.writeJSONValue(val, dbType, 0)
		return pw.b.String(), pw.truncated
	case duckdb.Union:
		return formatDisplayCellBounded(v.Value, "", maxRunes)
	case []byte:
		if (base == "UUID" || base == "GUID") && len(v) == 16 {
			s := formatUUID(v)
			if utf8.RuneCountInString(s) <= maxRunes {
				return s, false
			}
			pw := previewWriter{remaining: maxRunes}
			pw.writeStringSingleLine(s)
			return pw.b.String(), pw.truncated
		}
		if base == "GEOMETRY" || base == "WKB_BLOB" {
			if wkt, ok := FormatGeometry(v); ok {
				pw := previewWriter{remaining: maxRunes}
				pw.writeStringSingleLine(wkt)
				return pw.b.String(), pw.truncated
			}
		}
		s := "(BLOB)" + FormatSize(int64(len(v)))
		if utf8.RuneCountInString(s) <= maxRunes {
			return s, false
		}
		pw := previewWriter{remaining: maxRunes}
		pw.writeStringSingleLine(s)
		return pw.b.String(), pw.truncated
	default:
		s := formatValueCore(val, dbType, true)
		if len(s) <= maxRunes {
			return s, false
		}
		pw := previewWriter{remaining: maxRunes}
		pw.writeStringSingleLine(s)
		return pw.b.String(), pw.truncated
	}
}

type previewWriter struct {
	b         strings.Builder
	remaining int
	truncated bool
}

func (pw *previewWriter) writeASCII(s string) bool {
	if pw.remaining <= 0 {
		pw.truncated = true
		return false
	}
	if len(s) <= pw.remaining {
		pw.b.WriteString(s)
		pw.remaining -= len(s)
		return true
	}
	pw.b.WriteString(s[:pw.remaining])
	pw.remaining = 0
	pw.truncated = true
	return false
}

func (pw *previewWriter) writeByte(c byte) bool {
	if pw.remaining <= 0 {
		pw.truncated = true
		return false
	}
	pw.b.WriteByte(c)
	pw.remaining--
	return true
}

func (pw *previewWriter) writeRune(r rune) bool {
	if pw.remaining <= 0 {
		pw.truncated = true
		return false
	}
	pw.b.WriteRune(r)
	pw.remaining--
	return true
}

func (pw *previewWriter) writeStringSingleLine(s string) {
	for i := 0; i < len(s); {
		if pw.remaining <= 0 {
			pw.truncated = true
			return
		}
		if s[i] == '\r' {
			if !pw.writeByte(' ') {
				return
			}
			i++
			if i < len(s) && s[i] == '\n' {
				i++
			}
			continue
		}
		if s[i] == '\n' || s[i] == '\t' {
			if !pw.writeByte(' ') {
				return
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if !pw.writeRune(r) {
			return
		}
		i += size
	}
}

func (pw *previewWriter) writeJSONString(s string) {
	if !pw.writeByte('"') {
		return
	}
	const hexDigits = "0123456789abcdef"
	for i := 0; i < len(s); {
		if pw.remaining <= 0 {
			pw.truncated = true
			return
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		switch r {
		case '"':
			if !pw.writeASCII(`\"`) {
				return
			}
		case '\\':
			if !pw.writeASCII(`\\`) {
				return
			}
		case '\b':
			if !pw.writeASCII(`\b`) {
				return
			}
		case '\f':
			if !pw.writeASCII(`\f`) {
				return
			}
		case '\n':
			if !pw.writeASCII(`\n`) {
				return
			}
		case '\r':
			if !pw.writeASCII(`\r`) {
				return
			}
		case '\t':
			if !pw.writeASCII(`\t`) {
				return
			}
		default:
			if r < 0x20 {
				var esc [6]byte
				esc[0] = '\\'
				esc[1] = 'u'
				esc[2] = '0'
				esc[3] = '0'
				esc[4] = hexDigits[r>>4]
				esc[5] = hexDigits[r&0x0f]
				if !pw.writeASCII(string(esc[:])) {
					return
				}
			} else if !pw.writeRune(r) {
				return
			}
		}
	}
	pw.writeByte('"')
}

func (pw *previewWriter) writeJSONValue(val any, dbType string, depth int) {
	if pw.remaining <= 0 {
		pw.truncated = true
		return
	}
	if depth > 32 {
		pw.writeASCII(`"…"`)
		return
	}
	if val == nil {
		pw.writeASCII("null")
		return
	}
	base := BaseType(dbType)
	switch v := val.(type) {
	case bool:
		if v {
			pw.writeASCII("true")
		} else {
			pw.writeASCII("false")
		}
	case int:
		pw.writeASCII(strconv.FormatInt(int64(v), 10))
	case int8:
		pw.writeASCII(strconv.FormatInt(int64(v), 10))
	case int16:
		pw.writeASCII(strconv.FormatInt(int64(v), 10))
	case int32:
		pw.writeASCII(strconv.FormatInt(int64(v), 10))
	case int64:
		pw.writeASCII(strconv.FormatInt(v, 10))
	case uint:
		pw.writeASCII(strconv.FormatUint(uint64(v), 10))
	case uint8:
		pw.writeASCII(strconv.FormatUint(uint64(v), 10))
	case uint16:
		pw.writeASCII(strconv.FormatUint(uint64(v), 10))
	case uint32:
		pw.writeASCII(strconv.FormatUint(uint64(v), 10))
	case uint64:
		pw.writeASCII(strconv.FormatUint(v, 10))
	case float32:
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			pw.writeJSONString(formatFloat(f, 32))
		} else {
			pw.writeASCII(strconv.FormatFloat(f, 'g', -1, 32))
		}
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			pw.writeJSONString(formatFloat(v, 64))
		} else {
			pw.writeASCII(strconv.FormatFloat(v, 'g', -1, 64))
		}
	case *big.Int:
		if v == nil {
			pw.writeASCII("null")
			return
		}
		if v.IsInt64() {
			i := v.Int64()
			if i >= -(1<<53) && i <= (1<<53) {
				pw.writeASCII(strconv.FormatInt(i, 10))
				return
			}
		}
		pw.writeJSONString(v.String())
	case duckdb.Decimal:
		pw.writeJSONString(formatDecimalExact(v))
	case duckdb.Interval:
		pw.writeJSONString(formatInterval(v))
	case time.Time:
		pw.writeJSONString(formatTime(v, dbType))
	case []byte:
		if (base == "UUID" || base == "GUID") && len(v) == 16 {
			pw.writeJSONString(formatUUID(v))
			return
		}
		if base == "GEOMETRY" || base == "WKB_BLOB" {
			if wkt, ok := FormatGeometry(v); ok {
				pw.writeJSONString(wkt)
				return
			}
		}
		if !pw.writeASCII(`"0x`) {
			return
		}
		maxBytes := (pw.remaining + 1) / 2
		if len(v) > maxBytes {
			pw.writeASCII(hex.EncodeToString(v[:maxBytes]))
			pw.truncated = true
			return
		}
		pw.writeASCII(hex.EncodeToString(v))
		pw.writeByte('"')
	case string:
		pw.writeJSONString(v)
	case []any:
		if !pw.writeByte('[') {
			return
		}
		for i, item := range v {
			if pw.remaining <= 0 {
				pw.truncated = true
				return
			}
			if i > 0 && !pw.writeByte(',') {
				return
			}
			pw.writeJSONValue(item, "", depth+1)
			if pw.truncated {
				return
			}
		}
		pw.writeByte(']')
	case map[string]any:
		if !pw.writeByte('{') {
			return
		}
		if len(v) <= 256 {
			keys := make([]string, 0, len(v))
			for k := range v {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for i, k := range keys {
				if pw.remaining <= 0 {
					pw.truncated = true
					return
				}
				if i > 0 && !pw.writeByte(',') {
					return
				}
				pw.writeJSONString(k)
				if pw.truncated || !pw.writeByte(':') {
					return
				}
				pw.writeJSONValue(v[k], "", depth+1)
				if pw.truncated {
					return
				}
			}
		} else {
			first := true
			for k, item := range v {
				if pw.remaining <= 0 {
					pw.truncated = true
					return
				}
				if !first && !pw.writeByte(',') {
					return
				}
				first = false
				pw.writeJSONString(k)
				if pw.truncated || !pw.writeByte(':') {
					return
				}
				pw.writeJSONValue(item, "", depth+1)
				if pw.truncated {
					return
				}
			}
		}
		pw.writeByte('}')
	case duckdb.OrderedMap:
		pw.writeOrderedMap(&v, depth)
	case *duckdb.OrderedMap:
		if v == nil {
			pw.writeASCII("null")
			return
		}
		pw.writeOrderedMap(v, depth)
	case duckdb.Union:
		if !pw.writeASCII(`{"tag":`) {
			return
		}
		pw.writeJSONString(v.Tag)
		if pw.truncated || !pw.writeASCII(`,"value":`) {
			return
		}
		pw.writeJSONValue(v.Value, "", depth+1)
		if !pw.truncated {
			pw.writeByte('}')
		}
	default:
		pw.writeJSONString(fmt.Sprint(val))
	}
}

func (pw *previewWriter) writeOrderedMap(m *duckdb.OrderedMap, depth int) {
	if !pw.writeByte('{') {
		return
	}
	keys := m.Keys()
	vals := m.Values()
	for i := range keys {
		if pw.remaining <= 0 {
			pw.truncated = true
			return
		}
		if i > 0 && !pw.writeByte(',') {
			return
		}
		keyStr, _ := formatDisplayCellBounded(keys[i], "", pw.remaining)
		pw.writeJSONString(keyStr)
		if pw.truncated || !pw.writeByte(':') {
			return
		}
		var item any
		if i < len(vals) {
			item = vals[i]
		}
		pw.writeJSONValue(item, "", depth+1)
		if pw.truncated {
			return
		}
	}
	pw.writeByte('}')
}

// FormatExportValue renders a value for clipboard copy, CSV, or TSV export.
func FormatExportValue(val any, dbType string) string {
	if val == nil {
		return "null"
	}
	return formatValueCore(val, dbType, false)
}

func formatValueCore(val any, dbType string, singleLine bool) string {
	base := BaseType(dbType)
	switch v := val.(type) {
	case bool:
		if v {
			return "true"
		}
		return "false"
	case []byte:
		if base == "UUID" || base == "GUID" {
			if len(v) == 16 {
				return formatUUID(v)
			}
		}
		if base == "GEOMETRY" || base == "WKB_BLOB" {
			if wkt, ok := FormatGeometry(v); ok {
				return wkt
			}
		}
		return "(BLOB)" + FormatSize(int64(len(v)))
	case time.Time:
		return formatTime(v, dbType)
	case duckdb.Decimal:
		return formatDecimalExact(v)
	case duckdb.Interval:
		return formatInterval(v)
	case *big.Int:
		if v == nil {
			return "null"
		}
		return v.String()
	case float32:
		return formatFloat(float64(v), 32)
	case float64:
		return formatFloat(v, 64)
	case duckdb.Union:
		return formatValueCore(v.Value, "", singleLine)
	case string:
		if singleLine && strings.ContainsAny(v, "\r\n\t") {
			r := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ")
			return r.Replace(v)
		}
		return v
	case []any, map[string]any, duckdb.OrderedMap, *duckdb.OrderedMap:
		buf, err := json.Marshal(NormalizeForJSON(v, dbType))
		if err == nil {
			return string(buf)
		}
		return fmt.Sprint(v)
	default:
		return fmt.Sprint(v)
	}
}

// FormatCell renders a value compactly for a single-line grid cell.
func FormatCell(val any, dbType string) string {
	return FormatDisplayCell(val, dbType)
}

// FormatCopy renders the full value for clipboard copy.
func FormatCopy(val any, dbType string) string {
	return FormatExportValue(val, dbType)
}

// FormatInspect renders the full representation of a cell for the Cell Value dialog.
func FormatInspect(val any, dbType string) (string, bool) {
	if val == nil {
		return "(NULL)", false
	}
	base := BaseType(dbType)
	switch v := val.(type) {
	case []byte:
		if (base == "UUID" || base == "GUID") && len(v) == 16 {
			return formatUUID(v), false
		}
		if base == "GEOMETRY" || base == "WKB_BLOB" {
			if wkt, ok := FormatGeometry(v); ok {
				return wkt, false
			}
		}
		return fmt.Sprintf("(BLOB)%s\n\nHex:\n%s", FormatSize(int64(len(v))), hex.EncodeToString(v)), false
	case string:
		trimmed := strings.TrimSpace(v)
		if (base == "JSON" || base == "JSONB" || strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[")) && json.Valid([]byte(trimmed)) {
			var parsed any
			if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
				if pretty, err := json.MarshalIndent(parsed, "", "  "); err == nil {
					return string(pretty), true
				}
			}
		}
		return v, false
	case []any, map[string]any, duckdb.OrderedMap, *duckdb.OrderedMap, duckdb.Union:
		if pretty, err := json.MarshalIndent(NormalizeForJSON(v, dbType), "", "  "); err == nil {
			return string(pretty), true
		}
		return fmt.Sprint(v), false
	default:
		return FormatExportValue(val, dbType), false
	}
}

// NormalizeForJSON converts DuckDB driver values into values guaranteed to marshal cleanly as JSON.
func NormalizeForJSON(val any, dbType string) any {
	if val == nil {
		return nil
	}
	base := BaseType(dbType)
	switch v := val.(type) {
	case bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return v
	case float32:
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return formatFloat(f, 32)
		}
		return f
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return formatFloat(v, 64)
		}
		return v
	case *big.Int:
		if v == nil {
			return nil
		}
		if v.IsInt64() {
			i := v.Int64()
			if i >= -(1<<53) && i <= (1<<53) {
				return i
			}
		}
		return v.String()
	case duckdb.Decimal:
		return formatDecimalExact(v)
	case duckdb.Interval:
		return formatInterval(v)
	case time.Time:
		return formatTime(v, dbType)
	case []byte:
		if (base == "UUID" || base == "GUID") && len(v) == 16 {
			return formatUUID(v)
		}
		if base == "GEOMETRY" || base == "WKB_BLOB" {
			if wkt, ok := FormatGeometry(v); ok {
				return wkt
			}
		}
		return "0x" + hex.EncodeToString(v)
	case string:
		if (base == "JSON" || base == "JSONB") && json.Valid([]byte(v)) {
			var decoded any
			if err := json.Unmarshal([]byte(v), &decoded); err == nil {
				return decoded
			}
		}
		return v
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = NormalizeForJSON(item, "")
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = NormalizeForJSON(item, "")
		}
		return out
	case duckdb.OrderedMap:
		return normalizeOrderedMap(&v)
	case *duckdb.OrderedMap:
		if v == nil {
			return nil
		}
		return normalizeOrderedMap(v)
	case duckdb.Union:
		return map[string]any{
			"tag":   v.Tag,
			"value": NormalizeForJSON(v.Value, ""),
		}
	default:
		return fmt.Sprint(v)
	}
}

func normalizeOrderedMap(m *duckdb.OrderedMap) map[string]any {
	keys := m.Keys()
	vals := m.Values()
	out := make(map[string]any, len(keys))
	for i := range keys {
		out[FormatDisplayCell(keys[i], "")] = NormalizeForJSON(vals[i], "")
	}
	return out
}

func formatUUID(b []byte) string {
	var buf [36]byte
	hex.Encode(buf[0:8], b[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], b[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], b[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], b[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], b[10:16])
	return string(buf[:])
}

func formatTime(t time.Time, dbType string) string {
	upper := strings.ToUpper(strings.TrimSpace(dbType))
	switch {
	case upper == "DATE":
		return t.Format("2006-01-02")
	case upper == "TIME":
		if t.Nanosecond() > 0 {
			return t.Format("15:04:05.999999")
		}
		return t.Format("15:04:05")
	case strings.HasPrefix(upper, "TIME WITH TIME ZONE") || upper == "TIMETZ":
		return t.Format("15:04:05-07:00")
	case strings.Contains(upper, "WITH TIME ZONE") || upper == "TIMESTAMPTZ":
		return t.Format(time.RFC3339Nano)
	default:
		if t.Nanosecond() > 0 {
			return t.Format("2006-01-02 15:04:05.999999")
		}
		return t.Format("2006-01-02 15:04:05")
	}
}

func formatInterval(iv duckdb.Interval) string {
	var parts []string
	if iv.Months != 0 {
		unit := "month"
		if iv.Months != 1 && iv.Months != -1 {
			unit = "months"
		}
		parts = append(parts, fmt.Sprintf("%d %s", iv.Months, unit))
	}
	if iv.Days != 0 {
		unit := "day"
		if iv.Days != 1 && iv.Days != -1 {
			unit = "days"
		}
		parts = append(parts, fmt.Sprintf("%d %s", iv.Days, unit))
	}
	if iv.Micros != 0 || len(parts) == 0 {
		sign := ""
		micros := iv.Micros
		if micros < 0 {
			sign = "-"
			micros = -micros
		}
		hours := micros / 3_600_000_000
		minutes := (micros / 60_000_000) % 60
		seconds := (micros / 1_000_000) % 60
		frac := micros % 1_000_000
		if frac != 0 {
			fracStr := strings.TrimRight(fmt.Sprintf("%06d", frac), "0")
			parts = append(parts, fmt.Sprintf("%s%02d:%02d:%02d.%s", sign, hours, minutes, seconds, fracStr))
		} else {
			parts = append(parts, fmt.Sprintf("%s%02d:%02d:%02d", sign, hours, minutes, seconds))
		}
	}
	return strings.Join(parts, " ")
}

func formatFloat(v float64, bits int) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "Infinity"
	case math.IsInf(v, -1):
		return "-Infinity"
	default:
		return strconv.FormatFloat(v, 'g', -1, bits)
	}
}

// NumericValue extracts a float64 representation from numeric cell values for selection stats.
func NumericValue(val any) (float64, bool) {
	switch v := val.(type) {
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float32:
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return v, true
	case *big.Int:
		if v == nil {
			return 0, false
		}
		f, _ := new(big.Float).SetInt(v).Float64()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	case duckdb.Decimal:
		f := v.Float64()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	default:
		return 0, false
	}
}

// CompareValues compares two query result values for sorting, placing NULLs last.
func CompareValues(a, b any, dbType string, descending bool) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1 // NULLs always sort last
	}
	if b == nil {
		return -1
	}

	c := compareNonNull(a, b, dbType)
	if descending {
		return -c
	}
	return c
}

func compareNonNull(a, b any, dbType string) int {
	if ta, okA := a.(time.Time); okA {
		if tb, okB := b.(time.Time); okB {
			return ta.Compare(tb)
		}
	}
	if ba, okA := a.(bool); okA {
		if bb, okB := b.(bool); okB {
			if ba == bb {
				return 0
			}
			if !ba {
				return -1
			}
			return 1
		}
	}
	if da, okA := toBigFloat(a); okA {
		if db, okB := toBigFloat(b); okB {
			return da.Cmp(db)
		}
	}
	if fa, okA := NumericValue(a); okA {
		if fb, okB := NumericValue(b); okB {
			return cmp.Compare(fa, fb)
		}
	}

	sa := FormatDisplayCell(a, dbType)
	sb := FormatDisplayCell(b, dbType)
	return compareNaturalStrings(sa, sb)
}

// compareNaturalStrings matches Intl.Collator(..., { numeric: true, sensitivity: 'base' }).
func compareNaturalStrings(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	ia, ib := 0, 0
	for ia < len(ra) && ib < len(rb) {
		ca, cb := ra[ia], rb[ib]
		if unicode.IsDigit(ca) && unicode.IsDigit(cb) {
			za, zb := ia, ib
			for ia < len(ra) && unicode.IsDigit(ra[ia]) {
				ia++
			}
			for ib < len(rb) && unicode.IsDigit(rb[ib]) {
				ib++
			}
			na := strings.TrimLeft(string(ra[za:ia]), "0")
			nb := strings.TrimLeft(string(rb[zb:ib]), "0")
			if len(na) != len(nb) {
				return cmp.Compare(len(na), len(nb))
			}
			if na != nb {
				return strings.Compare(na, nb)
			}
			// Shorter leading-zero count comes first on tie.
			if (ia - za) != (ib - zb) {
				return cmp.Compare(ia-za, ib-zb)
			}
			continue
		}
		la, lb := unicode.ToLower(ca), unicode.ToLower(cb)
		if la != lb {
			return cmp.Compare(la, lb)
		}
		ia++
		ib++
	}
	return cmp.Compare(len(ra), len(rb))
}

func toBigFloat(val any) (*big.Float, bool) {
	switch v := val.(type) {
	case *big.Int:
		if v == nil {
			return nil, false
		}
		return new(big.Float).SetInt(v), true
	case duckdb.Decimal:
		if v.Value == nil {
			return nil, false
		}
		scale := big.NewInt(int64(v.Scale))
		factor := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), scale, nil))
		num := new(big.Float).SetInt(v.Value)
		return num.Quo(num, factor), true
	default:
		return nil, false
	}
}

// BuildRowMap converts a single row into a JSON-ready object.
func BuildRowMap(fields []Field, row []any) map[string]any {
	obj := make(map[string]any, len(fields))
	for i, f := range fields {
		key := f.Name
		if _, exists := obj[key]; exists {
			key = fmt.Sprintf("%s_%d", f.Name, i+1)
		}
		var v any
		if i < len(row) {
			v = row[i]
		}
		obj[key] = NormalizeForJSON(v, f.Type)
	}
	return obj
}

// FormatRowJSON renders a single row as indented JSON.
func FormatRowJSON(fields []Field, row []any) string {
	buf, err := json.MarshalIndent(BuildRowMap(fields, row), "", "  ")
	if err != nil {
		return "{}"
	}
	return string(buf)
}

// ExportProgressFunc receives periodic row progress updates during export.
type ExportProgressFunc func(written, total int)

func countValidExportRows(rows [][]any, indices []int) int {
	if indices == nil {
		return len(rows)
	}
	n := 0
	for _, idx := range indices {
		if idx >= 0 && idx < len(rows) {
			n++
		}
	}
	return n
}

func reportExportProgress(onProgress ExportProgressFunc, written, total int) {
	if onProgress == nil || total <= 0 {
		return
	}
	if written == total || (written > 0 && written&255 == 0) {
		onProgress(written, total)
	}
}

// ExportCSV writes the specified row indices (or all rows when indices is nil) as CSV.
func ExportCSV(w io.Writer, fields []Field, rows [][]any, indices []int) error {
	return ExportCSVWithProgress(w, fields, rows, indices, nil)
}

// ExportCSVWithProgress writes rows as CSV while periodically invoking onProgress.
func ExportCSVWithProgress(w io.Writer, fields []Field, rows [][]any, indices []int, onProgress ExportProgressFunc) error {
	return exportDelimited(w, ',', fields, rows, indices, onProgress)
}

// ExportTSV writes the specified row indices as TSV.
func ExportTSV(w io.Writer, fields []Field, rows [][]any, indices []int) error {
	return exportDelimited(w, '\t', fields, rows, indices, nil)
}

func exportDelimited(w io.Writer, comma rune, fields []Field, rows [][]any, indices []int, onProgress ExportProgressFunc) error {
	cw := csv.NewWriter(w)
	cw.Comma = comma

	header := make([]string, len(fields))
	for i, f := range fields {
		header[i] = f.Name
	}
	if err := cw.Write(header); err != nil {
		return err
	}

	writeRow := func(row []any) error {
		rec := make([]string, len(fields))
		for i, f := range fields {
			if i < len(row) && row[i] != nil {
				rec[i] = FormatExportValue(row[i], f.Type)
			}
		}
		return cw.Write(rec)
	}

	total := countValidExportRows(rows, indices)
	written := 0
	if indices == nil {
		for _, row := range rows {
			if err := writeRow(row); err != nil {
				return err
			}
			written++
			reportExportProgress(onProgress, written, total)
		}
	} else {
		for _, idx := range indices {
			if idx >= 0 && idx < len(rows) {
				if err := writeRow(rows[idx]); err != nil {
					return err
				}
				written++
				reportExportProgress(onProgress, written, total)
			}
		}
	}

	cw.Flush()
	return cw.Error()
}

// ExportJSON writes the selected rows as a pretty-printed JSON array.
func ExportJSON(w io.Writer, fields []Field, rows [][]any, indices []int, limit int) (truncated bool, written int, err error) {
	return ExportJSONWithProgress(w, fields, rows, indices, limit, nil)
}

// ExportJSONWithProgress writes rows as a pretty-printed JSON array while periodically invoking onProgress.
func ExportJSONWithProgress(w io.Writer, fields []Field, rows [][]any, indices []int, limit int, onProgress ExportProgressFunc) (truncated bool, written int, err error) {
	items := collectRowMaps(fields, rows, indices, limit, &truncated, onProgress)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(items); err != nil {
		return truncated, 0, err
	}
	return truncated, len(items), nil
}

// ExportNDJSON writes the selected rows as newline-delimited JSON objects.
func ExportNDJSON(w io.Writer, fields []Field, rows [][]any, indices []int) error {
	return ExportNDJSONWithProgress(w, fields, rows, indices, nil)
}

// ExportNDJSONWithProgress writes rows as NDJSON while periodically invoking onProgress.
func ExportNDJSONWithProgress(w io.Writer, fields []Field, rows [][]any, indices []int, onProgress ExportProgressFunc) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	total := countValidExportRows(rows, indices)
	written := 0
	if indices == nil {
		for _, row := range rows {
			if err := enc.Encode(BuildRowMap(fields, row)); err != nil {
				return err
			}
			written++
			reportExportProgress(onProgress, written, total)
		}
		return nil
	}
	for _, idx := range indices {
		if idx >= 0 && idx < len(rows) {
			if err := enc.Encode(BuildRowMap(fields, rows[idx])); err != nil {
				return err
			}
			written++
			reportExportProgress(onProgress, written, total)
		}
	}
	return nil
}

func collectRowMaps(fields []Field, rows [][]any, indices []int, limit int, truncated *bool, onProgress ExportProgressFunc) []map[string]any {
	total := countValidExportRows(rows, indices)
	if limit > 0 && total > limit {
		total = limit
		if truncated != nil {
			*truncated = true
		}
	}
	out := make([]map[string]any, 0, total)
	if indices == nil {
		for i := range total {
			out = append(out, BuildRowMap(fields, rows[i]))
			reportExportProgress(onProgress, len(out), total)
		}
		return out
	}
	for _, idx := range indices {
		if len(out) >= total {
			break
		}
		if idx >= 0 && idx < len(rows) {
			out = append(out, BuildRowMap(fields, rows[idx]))
			reportExportProgress(onProgress, len(out), total)
		}
	}
	return out
}

// ExportMarkdown writes rows as a GitHub-flavored Markdown table.
func ExportMarkdown(w io.Writer, fields []Field, rows [][]any, indices []int) error {
	if len(fields) == 0 {
		return nil
	}
	escape := func(s string) string {
		r := strings.NewReplacer("|", `\|`, "\r\n", " ", "\n", " ", "\r", " ")
		return r.Replace(s)
	}

	var b strings.Builder
	b.WriteByte('|')
	for _, f := range fields {
		b.WriteByte(' ')
		b.WriteString(escape(f.Name))
		b.WriteString(" |")
	}
	b.WriteString("\n|")
	for range fields {
		b.WriteString(" --- |")
	}
	b.WriteByte('\n')

	writeRow := func(row []any) {
		b.WriteByte('|')
		for i, f := range fields {
			b.WriteByte(' ')
			if i < len(row) {
				b.WriteString(escape(FormatDisplayCell(row[i], f.Type)))
			}
			b.WriteString(" |")
		}
		b.WriteByte('\n')
	}

	if indices == nil {
		for _, r := range rows {
			writeRow(r)
		}
	} else {
		for _, idx := range indices {
			if idx >= 0 && idx < len(rows) {
				writeRow(rows[idx])
			}
		}
	}

	_, err := io.WriteString(w, b.String())
	return err
}

// ExportSQLInserts writes rows as SQL INSERT statements.
func ExportSQLInserts(w io.Writer, tableName string, fields []Field, rows [][]any, indices []int) error {
	return ExportSQLInsertsWithProgress(w, tableName, fields, rows, indices, nil)
}

// ExportSQLInsertsWithProgress writes rows as SQL INSERT statements while periodically invoking onProgress.
func ExportSQLInsertsWithProgress(w io.Writer, tableName string, fields []Field, rows [][]any, indices []int, onProgress ExportProgressFunc) error {
	if len(fields) == 0 {
		return nil
	}
	if strings.TrimSpace(tableName) == "" {
		tableName = "table_name"
	}

	cols := make([]string, len(fields))
	for i, f := range fields {
		cols[i] = QuoteIdentifier(f.Name)
	}
	prefix := fmt.Sprintf("INSERT INTO %s (%s) VALUES (", QuoteIdentifier(tableName), strings.Join(cols, ", "))

	formatSQLVal := func(val any, dbType string) string {
		if val == nil {
			return "NULL"
		}
		switch v := val.(type) {
		case bool:
			if v {
				return "TRUE"
			}
			return "FALSE"
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, *big.Int, duckdb.Decimal:
			return FormatExportValue(val, dbType)
		case float32:
			f := float64(v)
			if math.IsNaN(f) || math.IsInf(f, 0) {
				return QuoteStringLiteral(formatFloat(f, 32))
			}
			return formatFloat(f, 32)
		case float64:
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return QuoteStringLiteral(formatFloat(v, 64))
			}
			return formatFloat(v, 64)
		default:
			return QuoteStringLiteral(FormatExportValue(val, dbType))
		}
	}

	writeRow := func(row []any) error {
		vals := make([]string, len(fields))
		for i, f := range fields {
			var v any
			if i < len(row) {
				v = row[i]
			}
			vals[i] = formatSQLVal(v, f.Type)
		}
		_, err := fmt.Fprintf(w, "%s%s);\n", prefix, strings.Join(vals, ", "))
		return err
	}

	total := countValidExportRows(rows, indices)
	written := 0
	if indices == nil {
		for _, r := range rows {
			if err := writeRow(r); err != nil {
				return err
			}
			written++
			reportExportProgress(onProgress, written, total)
		}
	} else {
		for _, idx := range indices {
			if idx >= 0 && idx < len(rows) {
				if err := writeRow(rows[idx]); err != nil {
					return err
				}
				written++
				reportExportProgress(onProgress, written, total)
			}
		}
	}
	return nil
}
