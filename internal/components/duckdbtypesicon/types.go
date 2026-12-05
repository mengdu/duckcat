package duckdbtypesicon

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
)

var (
	arraySuffixRe  = regexp.MustCompile(`\[[1-9][0-9]*\]$`)
	timestampSubRe = regexp.MustCompile(`^TIMESTAMP(?:_(?:S|MS|NS))?$`)
)

// ForType returns the 16x16 SVG icon matching a DuckDB column type.
func ForType(dbType string) *ui.SVG {
	t := strings.TrimSpace(dbType)
	if t == "" {
		return IconTypeUnknown
	}
	base := t
	if idx := strings.IndexByte(base, '('); idx >= 0 {
		base = base[:idx]
	}
	base = strings.ToUpper(strings.TrimSpace(base))
	upperFull := strings.ToUpper(t)

	switch {
	case base == "JSON" || base == "JSONB":
		return IconTypeJson
	case isGeometryType(base):
		return IconTypeGeometry
	case arraySuffixRe.MatchString(t) || base == "ARRAY":
		return IconTypeArray
	case strings.HasSuffix(t, "[]") || base == "LIST":
		return IconTypeList
	case base == "MAP":
		return IconTypeMap
	case base == "STRUCT" || base == "ROW":
		return IconTypeStruct
	case base == "UNION":
		return IconTypeUnion
	case base == "TIMESTAMPTZ" || strings.Contains(upperFull, "TIMESTAMP WITH TIME ZONE"):
		return IconTypeTimestampTz
	case timestampSubRe.MatchString(base):
		return IconTypeTimestamp
	case base == "TIMETZ" || strings.Contains(upperFull, "TIME WITH TIME ZONE"):
		return IconTypeTimeTz
	case base == "TIME":
		return IconTypeTime
	case base == "DATE":
		return IconTypeDate
	case base == "INTERVAL":
		return IconTypeInterval
	case base == "DECIMAL" || base == "NUMERIC":
		return IconTypeDecimal
	case base == "FLOAT" || base == "FLOAT4" || base == "FLOAT8" || base == "REAL" || base == "DOUBLE" || base == "DOUBLE PRECISION":
		return IconTypeFloatingPoint
	case isIntegerType(base):
		return IconTypeInteger
	case base == "BLOB" || base == "BIT" || base == "BINARY" || base == "VARBINARY" || base == "BYTEA":
		return IconTypeBlob
	case base == "BOOLEAN" || base == "BOOL" || base == "LOGICAL":
		return IconTypeBoolean
	case base == "ENUM":
		return IconTypeEnum
	case base == "UUID" || base == "GUID":
		return IconTypeUuid
	case base == "VARCHAR" || base == "CHAR" || base == "BPCHAR" || base == "TEXT" || base == "STRING":
		return IconTypeVarChar
	default:
		return IconTypeUnknown
	}
}

func isIntegerType(base string) bool {
	switch base {
	case "TINYINT", "SMALLINT", "INTEGER", "INT", "BIGINT", "HUGEINT", "BIGNUM",
		"UTINYINT", "USMALLINT", "UINTEGER", "UBIGINT", "UHUGEINT":
		return true
	default:
		return false
	}
}

func isGeometryType(base string) bool {
	switch base {
	case "BOX_2D", "BOX_2DF", "GEOMETRY", "GEOMETRYCOLLECTION",
		"LINESTRING", "LINESTRING_2D", "MULTILINESTRING",
		"MULTIPOINT", "MULTIPOLYGON", "POINT", "POINT_2D",
		"POINT_3D", "POINT_4D", "POLYGON", "POLYGON_2D", "WKB_BLOB":
		return true
	default:
		return false
	}
}
