package db

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestCompletionEntriesAcrossDatabases(t *testing.T) {
	d := openTestDB(t)
	for _, sql := range []string{
		`ATTACH ':memory:' AS "other db"`,
		`CREATE SCHEMA memory.empty_schema`,
		`CREATE TABLE memory.main.orders (local_id INTEGER)`,
		`CREATE SCHEMA "other db".sales`,
		`CREATE TABLE "other db".sales.orders ("customer code" VARCHAR, amount DECIMAL(10, 2))`,
		`CREATE VIEW "other db".sales.order_view AS SELECT "customer code" FROM "other db".sales.orders`,
	} {
		if _, err := d.DB.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := d.GetCompletionEntries(context.Background(), []string{"memory", "other db"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []CompletionEntry{
		{Database: "memory", Schema: "empty_schema"},
		{Database: "memory", Schema: "main", Table: "orders", Kind: "table", Column: "local_id", DataType: "INTEGER"},
		{Database: "other db", Schema: "sales", Table: "orders", Kind: "table", Column: "customer code", DataType: "VARCHAR"},
		{Database: "other db", Schema: "sales", Table: "order_view", Kind: "view", Column: "customer code", DataType: "VARCHAR"},
	} {
		if !slices.Contains(entries, want) {
			t.Fatalf("missing completion metadata %+v in %+v", want, entries)
		}
	}
	filtered, err := d.GetCompletionEntries(context.Background(), []string{"other db"})
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range filtered {
		if entry.Database != "other db" {
			t.Fatalf("metadata included a database outside the sidebar list: %+v", entry)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := d.GetCompletionEntries(ctx, []string{"memory"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled metadata load returned %v", err)
	}
}
