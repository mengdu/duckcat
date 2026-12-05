package attach

import (
	"duckcat/internal/app/catalog"
	"duckcat/internal/app/host"
)

var attachTypes = []string{"duckdb", "sqlite", "postgres", "mysql"}

type DialogState struct {
	Open     bool
	Editing  bool
	Removing bool
	id       int64
	Title    string
	dbType   string
	Path     string
	Alias    string
	Manual   bool
	readonly bool
	busy     bool
	Err      error
}

// Module owns the saved attach dialog and connection actions. Catalog is read
// for connection status; OnCatalogChanged asks the shell to refresh metadata.
type Module struct {
	*host.Host
	Catalog          *catalog.Module
	Dialog           DialogState
	BusyID           int64
	OnCatalogChanged func()
}
