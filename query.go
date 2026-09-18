package main

import (
	"database/sql"
	"time"
)

type QueryService struct {
	db *sql.DB
}

func NewQueryService(db *sql.DB) *QueryService {
	return &QueryService{
		db: db,
	}
}

type Field struct {
	Type string
	Name string
}

type QueryResult struct {
	SQL    string
	Fields []Field
	Data   [][]any
	Used   int
}

func (a *QueryService) Query(sql string) (*QueryResult, error) {
	start := time.Now()
	rows, err := a.db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}

	result := &QueryResult{
		SQL:    sql,
		Fields: make([]Field, len(columns)),
		Data:   make([][]any, 0),
	}

	for i, column := range columns {
		result.Fields[i] = Field{Type: column.DatabaseTypeName(), Name: column.Name()}
	}

	for rows.Next() {
		values := make([]any, len(columns))
		dest := make([]any, len(columns))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		result.Data = append(result.Data, values)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result.Used = int(time.Since(start).Milliseconds())
	return result, nil
}
