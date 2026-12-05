package utils

import (
	"database/sql"
)

type Field struct {
	Type     string
	Name     string
	Nullable bool
	Length   int64
	Decimal  [2]int64
}

// BinaryValue is the lightweight representation sent to the UI for binary
// columns. Keeping the bytes in the database process avoids encoding large
// BLOBs as Base64 just to render a result grid cell.
type BinaryValue struct {
	Type string
	Size int64
}

func ScanAll(rows *sql.Rows, scanMax int) ([]Field, [][]any, bool, error) {
	columns, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, false, err
	}

	fields := make([]Field, len(columns))
	data := make([][]any, 0)
	hasMore := false

	for i, c := range columns {
		nullbale, _ := c.Nullable()
		length, _ := c.Length()
		precision, scale, _ := c.DecimalSize()
		fields[i] = Field{
			Type:     c.DatabaseTypeName(),
			Name:     c.Name(),
			Nullable: nullbale,
			Length:   length,
			Decimal:  [2]int64{precision, scale},
		}
	}

	for rows.Next() {
		values := make([]any, len(columns))
		dest := make([]any, len(columns))
		for i := range values {
			dest[i] = &values[i]
		}

		if err := rows.Scan(dest...); err != nil {
			return fields, data, hasMore, err
		}

		if scanMax > 0 && len(data) >= scanMax {
			hasMore = true
			break
		}

		data = append(data, values)
	}
	if err := rows.Err(); err != nil {
		return fields, data, hasMore, err
	}
	return fields, data, hasMore, nil
}

func ScanRows[T any](rows *sql.Rows, scan func(v *T) []any) ([]T, error) {
	var arr = make([]T, 0)
	defer rows.Close()
	for rows.Next() {
		item := new(T)
		cols := scan(item)
		if err := rows.Scan(cols...); err != nil {
			return nil, err
		}
		arr = append(arr, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return arr, nil
}
