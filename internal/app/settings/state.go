package settings

import (
	"duckcat/internal/app/host"
	"duckcat/internal/theme"

	"github.com/egoist/mygo"
)

type settingsThemeRing struct{}

const (
	WindowWidth  = 720
	WindowHeight = 700
	showSidebar  = false
)

// Module owns the separate settings window; appearance is shared through Host.
type Module struct {
	*host.Host
	window       *mygo.Window
	displayScale float32
	fade         theme.Fade
	section      string
	OpenOverride func()
}
