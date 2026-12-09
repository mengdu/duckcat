package querylogs

import (
	"duckcat/internal/app/host"
	"duckcat/internal/components/objectviewer"
	"duckcat/internal/db"

	"github.com/egoist/mygo/ui"
)

type State struct {
	Open    bool
	Level   string
	Keyword string
	Logs    []db.QueryLog
	Loading bool

	err           string
	seq           uint64
	viewer        objectviewer.State
	triggerHandle ui.Handle
}

type Module struct {
	*host.Host
	State     State
	InsertSQL func(string)
	OpenQuery func(database, schema, sql string, run bool)
}
