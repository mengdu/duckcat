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

	defaultBorderWidth float32 = 0.5
	minLowDPIBorder    float32 = 1
	hiDPIScaleMin      float32 = 2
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
	DisplayScale  float32

	// Overrides let the headless UI tests supply the same services as a window.
	DispatchOverride    func(func())
	SaveDialogOverride  func(mygo.SaveDialogOptions) (string, error)
	OpenPathOverride    func(string) error
	RevealPathOverride  func(string)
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

// BorderWidth returns the hairline border width for the main window's current
// display scale, clamped to at least 1px on non-HiDPI displays.
func (a *Host) BorderWidth() float32 {
	return a.BorderWidthForScale(a.DisplayScale)
}

// BorderWidthForScale returns the border width for a given display scale
// factor, enforcing at least 1px when scale is below 2x.
func (a *Host) BorderWidthForScale(scale float32) float32 {
	bw := defaultBorderWidth
	if a.Config != nil && a.Config.Appearance.BorderWidth > 0 {
		bw = a.Config.Appearance.BorderWidth
	}
	if scale < hiDPIScaleMin && bw < minLowDPIBorder {
		return minLowDPIBorder
	}
	return bw
}

// WindowDisplayScale returns the scale factor of the display hosting w, falling
// back to the primary display or 1 when unavailable.
func WindowDisplayScale(w *mygo.Window) float32 {
	if w == nil {
		return 1
	}
	d := mygo.Screen.DisplayMatching(w.Bounds())
	if d.ScaleFactor <= 0 {
		d = mygo.Screen.PrimaryDisplay()
	}
	if d.ScaleFactor <= 0 {
		return 1
	}
	return float32(d.ScaleFactor)
}

// WatchDisplayScale immediately reports w's current display scale and notifies
// onChange whenever the window moves, resizes, or display settings change.
func WatchDisplayScale(w *mygo.Window, onChange func(scale float32)) func() {
	if w == nil {
		return func() {}
	}
	var last float32
	sync := func() {
		scale := WindowDisplayScale(w)
		if scale == last {
			return
		}
		last = scale
		if onChange != nil {
			onChange(scale)
		}
	}
	sync()
	offMove := w.OnMove(sync)
	offResize := w.OnResize(sync)
	offDisplays := mygo.Screen.OnDisplaysChanged(sync)
	return func() {
		offMove()
		offResize()
		offDisplays()
	}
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
