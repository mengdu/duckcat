package catalog

import (
	"context"
	"duckcat/internal/app/host"
	"duckcat/internal/db"
	"time"
)

// Each branch keeps its loaded children across collapse/expand cycles.
type Node struct {
	Type     string // database, schema, table, view, function
	Label    string
	Value    any
	HasChild bool
	Open     bool
	Loading  bool
	ErrMsg   string
	Children []Node
	Loaded   bool
	stale    bool
}

// Module owns the database tree and the metadata used by SQL completion.
type Module struct {
	*host.Host
	Databases   []Node
	Loading     bool
	Err         error
	SchemasByDB map[string][]string
	Keywords    []string
	Functions   []string
	Loaded      bool
	Busy        bool
	DropDialog  dropDialog
	schemaEpoch uint64

	CompletionEntries   []db.CompletionEntry
	CompletionLoading   bool
	CompletionErr       error
	completionSeq       uint64
	completionCancel    context.CancelFunc
	completionStartedAt time.Time
}

type dropTarget struct {
	Kind     string
	Database string
	Schema   string
	Name     string
}

type dropDialog struct {
	Open   bool
	Busy   bool
	Target dropTarget
	Err    error
}
