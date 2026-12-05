package querylogs

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/objectviewer"
	"duckcat/internal/db"
)

type State struct {
	Open    bool
	Level   string
	Keyword string
	Logs    []db.QueryLog
	Loading bool
	err     string
	seq     uint64
	viewer  objectviewer.State
}

type Module struct {
	*host.Host
	State     State
	InsertSQL func(string)
	OpenQuery func(database, schema, sql string, run bool)
}
