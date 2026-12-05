package duckdbtypesicon

import "testing"

func TestForTypes(t *testing.T) {
	cases := []struct {
		sqlType string
		want    any
	}{
		{"INTEGER", IconTypeInteger},
		{"DOUBLE", IconTypeFloatingPoint},
		{"DECIMAL(12, 2)", IconTypeDecimal},
		{"VARCHAR", IconTypeVarChar},
		{"BOOLEAN", IconTypeBoolean},
		{"BLOB", IconTypeBlob},
		{"DATE", IconTypeDate},
		{"TIME", IconTypeTime},
		{"TIME WITH TIME ZONE", IconTypeTimeTz},
		{"TIMESTAMP", IconTypeTimestamp},
		{"TIMESTAMP WITH TIME ZONE", IconTypeTimestampTz},
		{"INTERVAL", IconTypeInterval},
		{"ENUM('a','b')", IconTypeEnum},
		{"INTEGER[3]", IconTypeArray},
		{"INTEGER[]", IconTypeList},
		{"MAP(VARCHAR, INTEGER)", IconTypeMap},
		{"STRUCT(name VARCHAR)", IconTypeStruct},
		{"UNION(a INT, b VARCHAR)", IconTypeUnion},
		{"UUID", IconTypeUuid},
		{"JSON", IconTypeJson},
		{"GEOMETRY", IconTypeGeometry},
		{"CUSTOM_THING", IconTypeUnknown},
	}

	for _, tc := range cases {
		if got := ForType(tc.sqlType); got != tc.want {
			t.Fatalf("ForType(%q) mismatch", tc.sqlType)
		}
	}
}
