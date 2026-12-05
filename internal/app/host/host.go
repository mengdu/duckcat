package host

import (
	"duckcat/internal/config"
	"duckcat/internal/db"
	"duckcat/internal/theme"
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const TitleBarHeight = 38

const (
	TopStripHeight  float32 = 34
	BottomBarHeight float32 = 26
	EditorFontSize  float32 = 13
)

// Host contains application services shared by the feature modules. It does not
// own tabs, dialogs, catalog results, or other feature state. Model writes from
// workers must return through DispatchFor to respect the window lifetime.
type Host struct {
	HomeDir       string
	LogFile       string
	ConfigFile    string
	Config        *config.Config
	DB            *db.DB
	MainWindow    *mygo.Window
	Themes        *theme.Registry
	Palette       *theme.Palette
	ToastPending  string
	SidebarWidth  float32
	SidebarHidden bool

	// Overrides let the headless UI tests supply the same services as a window.
	DispatchOverride    func(func())
	SaveDialogOverride  func(mygo.SaveDialogOptions) (string, error)
	ThemeSourceOverride func(mygo.ThemeSource)
	InvalidateSettings  func()
}

func (a *Host) LoadConfig() error {
	a.ConfigFile = filepath.Join(a.HomeDir, "config.yaml")
	conf, err := config.Load(a.ConfigFile)
	if err != nil {
		return err
	}
	a.Config = conf
	return nil
}

func (a *Host) BorderWidth() float32 {
	if a.Config != nil && a.Config.Appearance.BorderWidth > 0 {
		return a.Config.Appearance.BorderWidth
	}
	return 0.5
}

// InitialBackgroundColor returns the active theme's chrome color as #rrggbb.
func (a *Host) InitialBackgroundColor() string {
	ch := a.CurrentPalette().Chrome
	return fmt.Sprintf("#%02x%02x%02x", ch.R, ch.G, ch.B)
}

func (a *Host) DispatchFor(window *mygo.Window, fn func()) bool {
	if a.DispatchOverride != nil {
		a.DispatchOverride(fn)
		return true
	}
	if window != nil {
		window.Update(func() {
			if a.MainWindow == window {
				fn()
			}
		})
		return true
	}
	return false
}

func (a *Host) Invalidate() {
	if a.MainWindow != nil {
		a.MainWindow.Invalidate()
	}
	if a.InvalidateSettings != nil {
		a.InvalidateSettings()
	}
}

func (a *Host) SaveConfig() error {
	if a.Config == nil || a.ConfigFile == "" {
		return nil
	}
	return config.Save(a.ConfigFile, a.Config)
}

func (a *Host) PlaceholderTheme(c *ui.Context) *ui.Theme {
	th := *c.Theme()
	th.TextMuted = a.CurrentPalette().Placeholder
	return &th
}
