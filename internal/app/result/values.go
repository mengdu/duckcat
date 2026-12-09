package result

import (
	"duckcat/internal/components/objectviewer"
	"duckcat/internal/db"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"

	"github.com/duckdb/duckdb-go/v2"
)

func valueForObjectViewer(val any, dbType string) any {
	if val == nil {
		return nil
	}
	cat := db.CategorizeType(dbType)

	switch v := val.(type) {
	case string:
		if cat == db.TypeJSON {
			if parsed, err := objectviewer.ParseJSON(v); err == nil {
				return parsed
			}
		}
		return v

	case *duckdb.OrderedMap:
		if v == nil {
			return nil
		}
		return orderedMapForViewer(v)

	case duckdb.OrderedMap:
		return orderedMapForViewer(&v)

	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		entries := make([]objectviewer.Entry, len(keys))
		for i, k := range keys {
			entries[i] = objectviewer.Entry{
				Key:   k,
				Value: valueForObjectViewer(v[k], ""),
			}
		}
		return objectviewer.OrderedObject{Entries: entries}

	case []any:
		elemType := sliceElementType(dbType)
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = valueForObjectViewer(item, elemType)
		}
		return out

	case duckdb.Union:
		return objectviewer.OrderedObject{
			Entries: []objectviewer.Entry{
				{Key: "tag", Value: v.Tag},
				{Key: "value", Value: valueForObjectViewer(v.Value, "")},
			},
		}

	case duckdb.Decimal:
		return json.Number(db.FormatExportValue(v, dbType))

	case *big.Int:
		if v == nil {
			return nil
		}
		return json.Number(v.String())

	case float32:
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return db.FormatExportValue(v, dbType)
		}
		return f

	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return db.FormatExportValue(v, dbType)
		}
		return v

	case bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, json.Number:
		return v

	default:
		return db.NormalizeForJSON(val, dbType)
	}
}

func orderedMapForViewer(m *duckdb.OrderedMap) objectviewer.OrderedObject {
	keys, vals := m.Keys(), m.Values()
	entries := make([]objectviewer.Entry, len(keys))
	for i := range keys {
		entries[i] = objectviewer.Entry{
			Key:   db.FormatDisplayCell(keys[i], ""),
			Value: valueForObjectViewer(vals[i], ""),
		}
	}
	return objectviewer.OrderedObject{Entries: entries}
}

func sliceElementType(dbType string) string {
	trimmed := strings.TrimSpace(dbType)
	if idx := strings.LastIndexByte(trimmed, '['); idx > 0 && strings.HasSuffix(trimmed, "]") {
		return strings.TrimSpace(trimmed[:idx])
	}
	return ""
}

func buildRowObjectForViewer(fields []db.Field, row []any, visibleCols []int) objectviewer.OrderedObject {
	entries := make([]objectviewer.Entry, 0, len(visibleCols))
	seen := make(map[string]bool, len(visibleCols))
	for _, origCol := range visibleCols {
		if origCol < 0 || origCol >= len(fields) {
			continue
		}
		f := fields[origCol]
		key := f.Name
		if seen[key] {
			key = fmt.Sprintf("%s_%d", f.Name, origCol+1)
		}
		seen[key] = true
		var v any
		if origCol < len(row) {
			v = row[origCol]
		}
		entries = append(entries, objectviewer.Entry{
			Key:   key,
			Value: valueForObjectViewer(v, f.Type),
		})
	}
	return objectviewer.OrderedObject{Entries: entries}
}
