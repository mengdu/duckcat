package main

import (
	"database/sql"

	_ "github.com/duckdb/duckdb-go/v2"
)

func InitDB(file string) (*sql.DB, error) {
	return sql.Open("duckdb", file)
}
