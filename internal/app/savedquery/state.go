package savedquery

import (
	"duckcat/internal/app/host"
)

type Panel struct {
	Title             string
	Database          string
	Schema            string
	Content           string
	UppercaseKeywords bool `json:",omitempty"`
	CreatedAt         string
	UpdatedAt         string
}

type Item struct {
	Panel  Panel
	Active bool
}

// Dialog data survives rebuilds; no elements are retained across frames.
type DialogState struct {
	Open     bool
	Removing bool
	name     string
	Panel    Panel
	Busy     bool
	Err      error
}

// Module owns the saved-query list. The shell connects its UI requests to the
// editor workspace, so this package never imports the query module.
type Module struct {
	*host.Host
	Store    Store
	Items    []Item
	Loading  bool
	Err      error
	Dialog   DialogState
	OnOpen   func(Panel, bool)
	OnDelete func(string)
	OnRename func(Panel)
	OnLoaded func([]Item)
	IsActive func(string) bool
}
