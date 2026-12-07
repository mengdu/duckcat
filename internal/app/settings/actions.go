package settings

import (
	"duckcat/internal/app/host"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/mengdu/mo"
)

func (a *Module) WindowOptions() mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:             "Settings",
		Width:             WindowWidth,
		Height:            WindowHeight,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		Content:           ui.View(a.View),
	}
}

// SettingsMenuItem returns the application menu item that opens the Settings window.
func (a *Module) SettingsMenuItem() *mygo.MenuItem {
	return &mygo.MenuItem{
		ID:          "settings",
		Label:       "Settings…",
		Accelerator: "CmdOrCtrl+,",
		Click: func(*mygo.MenuItem, *mygo.Window) {
			a.Open()
		},
	}
}

// Open opens or focuses the Settings window.
func (a *Module) Open() {
	if a.OpenOverride != nil {
		a.OpenOverride()
		return
	}
	a.EnsureThemes().Reload()
	if a.section == "" {
		a.section = "appearance"
	}
	if a.window != nil {
		if a.window.IsMinimized() {
			a.window.Restore()
		}
		a.window.Show()
		a.window.Focus()
		a.window.Invalidate()
		return
	}
	if a.MainWindow == nil {
		return
	}
	win := mygo.NewWindow(a.WindowOptions())
	a.window = win
	stopScaleWatch := host.WatchDisplayScale(win, func(scale float32) {
		if a.window != win || a.displayScale == scale {
			return
		}
		a.displayScale = scale
		win.Invalidate()
	})
	win.OnClosed(func() {
		stopScaleWatch()
		if a.window == win {
			a.window = nil
			a.displayScale = 0
		}
	})
}

func (a *Module) openThemesDir() {
	dir := a.EnsureThemes().Dir()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		mo.Errorf("create themes dir fail: %s", err.Error())
		return
	}
	if a.MainWindow != nil || a.window != nil {
		if err := mygo.Shell.OpenPath(dir); err != nil {
			mo.Errorf("open themes dir fail: %s", err.Error())
		}
	}
}

func (a *Module) revealConfigFile() {
	if a.ConfigFile == "" {
		return
	}
	if _, err := os.Stat(a.ConfigFile); os.IsNotExist(err) {
		_ = a.SaveConfig()
	}
	if a.MainWindow != nil || a.window != nil {
		mygo.Shell.ShowItemInFolder(a.ConfigFile)
	}
}

func (a *Module) InvalidateWindow() {
	if a.window != nil {
		a.window.Invalidate()
	}
}

func (a *Module) Close() {
	if a.window != nil {
		window := a.window
		a.window = nil
		window.Close()
	}
}
