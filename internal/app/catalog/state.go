package catalog

import (
	"duckcat/internal/app/host"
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
	Databases      []Node
	Loading        bool
	Err            error
	SchemasByDB    map[string][]string
	schemasLoading map[string]bool
	Keywords       []string
	Functions      []string
	Loaded         bool
	ActiveDatabase func() string
	Busy           bool
	DropDialog     dropDialog
	schemaEpoch    uint64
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
