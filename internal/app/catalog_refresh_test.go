package app

import (
	"duckcat/internal/app/catalog"
	"duckcat/internal/db"
	"testing"
	"time"
)

func TestCatalogRefreshKeepsVisibleRowsWhileLoading(t *testing.T) {
	h := newTestHarness(t)
	for _, sql := range []string{`CREATE SCHEMA duckcat.visible`, `CREATE TABLE duckcat.visible.keep_me(id INTEGER)`} {
		if _, err := h.app.DB.DB.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	h.app.Catalog.Databases[0].Open = true
	h.waitUntil(t, 3*time.Second, func() bool { return h.app.Catalog.Databases[0].Loaded })
	for i := range h.app.Catalog.Databases[0].Children {
		node := &h.app.Catalog.Databases[0].Children[i]
		if node.Label == "visible" {
			node.Open = true
		}
	}
	h.waitUntil(t, 3*time.Second, func() bool { _, ok := h.tester.Find("keep_me"); return ok })
	before, _ := h.tester.Find("keep_me")
	h.app.Catalog.Refresh()
	steps := 0
	deadline := time.Now().Add(3 * time.Second)
	for {
		// Publish one metadata response per frame to expose each intermediate
		// state, instead of draining all queued refresh responses together.
		h.tester.Frame()
		after, ok := h.tester.Find("keep_me")
		if !ok || after != before {
			t.Fatalf("refresh hid or moved existing row: before=%+v after=%+v found=%v", before, after, ok)
		}
		progress, pending := h.tester.Find("Refreshing databases")
		if !pending {
			if steps < 3 {
				t.Fatalf("progress disappeared before branch refreshes completed (%d responses)", steps)
			}
			break
		}
		tree, _ := h.tester.Find("Database tree")
		if progress.Y != tree.Y || progress.H != 2 || progress.W != tree.W {
			t.Fatalf("progress should overlay tree top: tree=%+v progress=%+v", tree, progress)
		}
		h.mu.Lock()
		var next func()
		if len(h.queue) > 0 {
			next, h.queue = h.queue[0], h.queue[1:]
		}
		h.mu.Unlock()
		if next != nil {
			next()
			steps++
		} else {
			if time.Now().After(deadline) {
				t.Fatal("refresh did not finish")
			}
			time.Sleep(time.Millisecond)
		}
	}
}

func TestCatalogRefreshPreservesExpansionAndReloadsChildren(t *testing.T) {
	h := newTestHarness(t)
	for _, sql := range []string{
		`CREATE SCHEMA duckcat.expanded`, `CREATE SCHEMA duckcat.collapsed`,
		`CREATE SCHEMA duckcat.removed`, `CREATE TABLE duckcat.expanded.old_table(id INTEGER)`,
	} {
		if _, err := h.app.DB.DB.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	root := &h.app.Catalog.Databases[0]
	root.Open = true
	h.waitUntil(t, 3*time.Second, func() bool { return root.Loaded })
	for i := range root.Children {
		child := &root.Children[i]
		if child.Label == "expanded" || child.Label == "removed" {
			child.Open = true
		}
	}
	h.waitUntil(t, 3*time.Second, func() bool { _, ok := h.tester.Find("old_table"); return ok })
	for _, sql := range []string{
		`DROP TABLE duckcat.expanded.old_table`, `CREATE TABLE duckcat.expanded.new_table(id INTEGER)`,
		`DROP SCHEMA duckcat.removed`, `CREATE SCHEMA duckcat.added`,
	} {
		if _, err := h.app.DB.DB.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	h.app.Catalog.Refresh()
	h.waitUntil(t, 3*time.Second, func() bool { _, ok := h.tester.Find("new_table"); return !h.app.Catalog.Loading && ok })
	root = &h.app.Catalog.Databases[0]
	if !root.Open {
		t.Fatal("refresh collapsed database")
	}
	for _, child := range root.Children {
		switch child.Label {
		case "expanded":
			if !child.Open || !child.Loaded {
				t.Fatal("refresh did not reload expanded schema")
			}
		case "collapsed", "added":
			if child.Open {
				t.Fatal("refresh expanded a collapsed or new schema")
			}
		case "removed":
			t.Fatal("refresh retained removed schema")
		}
	}
	if _, ok := h.tester.Find("old_table"); ok {
		t.Fatal("refresh retained dropped table")
	}
	// A collapsed parent still remembers a child's expansion until reopened.
	root.Open = false
	h.app.Catalog.Refresh()
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Loading })
	root = &h.app.Catalog.Databases[0]
	if root.Open {
		t.Fatal("refresh reopened collapsed database")
	}
	root.Open = true
	h.waitUntil(t, 3*time.Second, func() bool { _, ok := h.tester.Find("new_table"); return ok })
	// Nodes removed by DETACH must disappear rather than retain old state.
	h.app.Catalog.Databases = append(h.app.Catalog.Databases, catalog.Node{Type: "database", Label: "gone", Value: db.Database{Name: "gone"}, Open: true})
	h.app.Catalog.Refresh()
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Loading })
	for _, node := range h.app.Catalog.Databases {
		if node.Label == "gone" {
			t.Fatal("refresh retained missing database")
		}
	}
}
