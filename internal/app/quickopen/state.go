package quickopen

import (
	"duckcat/internal/app/host"
	"duckcat/internal/app/savedquery"
	"time"
)

type ItemKind uint8

const (
	Saved ItemKind = iota
	Scratchpad
)

type Item struct {
	Key      string
	Kind     ItemKind
	Title    string
	Subtitle string
	Panel    savedquery.Panel
	TabID    string
	Open     bool
	Active   bool
}

type Match struct {
	Item      Item
	Score     int
	Positions []int
}

type State struct {
	Open     bool
	keyed    bool
	Query    string
	shown    string
	shownSig string
	stale    bool
	Sel      int
	moved    bool
	Results  []Match
	shook    time.Time
}

// Module searches the items supplied by the shell. It owns keyboard selection
// and recent history without reaching into tabs or saved-query state.
type Module struct {
	*host.Host
	State      State
	recent     []string
	Items      func() []Item
	ActiveKey  func() string
	Loading    func() bool
	BeforeOpen func()
	OnSelect   func(Item)
}
