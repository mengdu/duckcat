package extensions

import (
	"duckcat/internal/app/host"
	"duckcat/internal/db"
)

type DialogState struct {
	Open    bool
	Name    string
	LoadNow bool
	Err     error
}

type Module struct {
	*host.Host
	Items    []db.Extension
	Loading  bool
	Err      error
	Filter   string
	busyName string
	Dialog   DialogState
}
