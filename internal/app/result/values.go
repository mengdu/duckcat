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
		return &lazyViewerOrderedMap{m: v}

	case duckdb.OrderedMap:
		cp := v
		return &lazyViewerOrderedMap{m: &cp}

	case map[string]any:
		if v == nil {
			return nil
		}
		return &lazyViewerMap{m: v}

	case []any:
		if v == nil {
			return nil
		}
		return lazyViewerArray{items: v, elemType: sliceElementType(dbType)}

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

type lazyViewerArray struct {
	items    []any
	elemType string
}

func (a lazyViewerArray) ArrayLen() int {
	return len(a.items)
}

func (a lazyViewerArray) ArrayItem(index int) any {
	return valueForObjectViewer(a.items[index], a.elemType)
}

func (a lazyViewerArray) MarshalJSON() ([]byte, error) {
	out := make([]any, len(a.items))
	for i, item := range a.items {
		out[i] = db.NormalizeForJSON(item, a.elemType)
	}
	return objectviewer.MarshalValueJSON(out)
}

type lazyViewerMap struct {
	m    map[string]any
	keys []string
}

func (m *lazyViewerMap) ObjectLen() int {
	if m == nil {
		return 0
	}
	return len(m.m)
}

func (m *lazyViewerMap) ObjectEntry(index int) objectviewer.Entry {
	if m.keys == nil {
		keys := make([]string, 0, len(m.m))
		for k := range m.m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		m.keys = keys
	}
	k := m.keys[index]
	return objectviewer.Entry{
		Key:   k,
		Value: valueForObjectViewer(m.m[k], ""),
	}
}

func (m *lazyViewerMap) MarshalJSON() ([]byte, error) {
	if m == nil {
		return []byte("null"), nil
	}
	return objectviewer.MarshalValueJSON(db.NormalizeForJSON(m.m, ""))
}

type lazyViewerOrderedMap struct {
	m    *duckdb.OrderedMap
	keys []any
	vals []any
}

func (m *lazyViewerOrderedMap) ensureEntries() {
	if m.keys == nil && m.m != nil {
		m.keys, m.vals = m.m.Keys(), m.m.Values()
	}
}

func (m *lazyViewerOrderedMap) ObjectLen() int {
	if m == nil || m.m == nil {
		return 0
	}
	m.ensureEntries()
	return len(m.keys)
}

func (m *lazyViewerOrderedMap) ObjectEntry(index int) objectviewer.Entry {
	m.ensureEntries()
	var val any
	if index < len(m.vals) {
		val = m.vals[index]
	}
	return objectviewer.Entry{
		Key:   db.FormatDisplayCell(m.keys[index], ""),
		Value: valueForObjectViewer(val, ""),
	}
}

func (m *lazyViewerOrderedMap) MarshalJSON() ([]byte, error) {
	if m == nil || m.m == nil {
		return []byte("null"), nil
	}
	return objectviewer.MarshalValueJSON(db.NormalizeForJSON(m.m, ""))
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
