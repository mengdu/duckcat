package host

import (
	"duckcat/internal/config"
	"duckcat/internal/theme"
	"math"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/mengdu/mo"
)

func (a *Host) EnsureThemes() *theme.Registry {
	if a.Themes == nil {
		dir := ""
		if a.HomeDir != "" {
			dir = filepath.Join(a.HomeDir, "themes")
		}
		a.Themes = theme.NewRegistry(dir)
	}
	return a.Themes
}

func (a *Host) CurrentThemeID() string {
	reg := a.EnsureThemes()
	if a.Config == nil {
		return ""
	}
	return reg.NormalizeID(a.Config.Appearance.Theme)
}

func (a *Host) CurrentAppearance() string {
	if a.Config == nil {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(a.Config.Appearance.Appearance)) {
	case "light":
		return "light"
	case "dark":
		return "dark"
	default:
		return ""
	}
}

// ThemeSource returns the native appearance source derived from current config and theme.
func (a *Host) ThemeSource() mygo.ThemeSource {
	return a.EnsureThemes().ThemeSource(a.CurrentThemeID(), a.CurrentAppearance())
}

func (a *Host) SyncThemeSource() {
	src := a.ThemeSource()
	if a.ThemeSourceOverride != nil {
		a.ThemeSourceOverride(src)
		return
	}
	if a.MainWindow != nil {
		mygo.Theme.SetSource(src)
	}
}

// OnSystemThemeUpdated refreshes open windows when the OS appearance changes.
func (a *Host) OnSystemThemeUpdated() {
	a.Invalidate()
}

func (a *Host) ResolvePalette(windowDark bool) *theme.Palette {
	reg := a.EnsureThemes()
	dark := reg.EffectiveDark(a.CurrentThemeID(), a.CurrentAppearance(), windowDark)
	return reg.Palette(a.CurrentThemeID(), dark)
}

func (a *Host) CurrentPalette() *theme.Palette {
	if a.Palette != nil {
		return a.Palette
	}
	a.Palette = a.ResolvePalette(true)
	return a.Palette
}

func (a *Host) ApplyTheme(c *ui.Context, fade *theme.Fade) *theme.Palette {
	c.SetZoom(a.CurrentZoom())
	target := a.ResolvePalette(c.Theme().Dark)
	var p *theme.Palette
	if fade != nil {
		p = fade.Step(c, target)
	} else {
		p = target
	}
	p.ApplyUI(c)
	return p
}

func (a *Host) SetTheme(id string) {
	if a.Config == nil {
		a.Config = &config.Config{}
	}
	norm := a.EnsureThemes().NormalizeID(id)
	if a.CurrentThemeID() == norm && a.Config.Appearance.Theme == norm {
		return
	}
	a.Config.Appearance.Theme = norm
	if err := a.SaveConfig(); err != nil {
		mo.Errorf("save config fail: %s", err.Error())
		a.ToastPending = "Failed to save settings"
	}
	a.SyncThemeSource()
	a.Invalidate()
}

func (a *Host) SetAppearance(ap string) {
	if a.Config == nil {
		a.Config = &config.Config{}
	}
	norm := ""
	switch strings.ToLower(strings.TrimSpace(ap)) {
	case "light":
		norm = "light"
	case "dark":
		norm = "dark"
	}
	if a.CurrentAppearance() == norm && a.Config.Appearance.Appearance == norm {
		return
	}
	a.Config.Appearance.Appearance = norm
	if err := a.SaveConfig(); err != nil {
		mo.Errorf("save config fail: %s", err.Error())
		a.ToastPending = "Failed to save settings"
	}
	a.SyncThemeSource()
	a.Invalidate()
}

func (a *Host) ReloadThemes() (customCount int, errCount int) {
	reg := a.EnsureThemes()
	reg.Reload()
	for _, item := range reg.All() {
		if item.Custom {
			customCount++
		}
	}
	errs := reg.LoadErrors()
	for _, e := range errs {
		mo.Warnf("load theme %s fail: %s", e.Path, e.Err)
	}
	a.SyncThemeSource()
	a.Invalidate()
	return customCount, len(errs)
}

var zoomSteps = []float32{0.5, 0.67, 0.75, 0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2, 2.5, 3}

// ZoomSteps returns the supported UI zoom presets in ascending order.
func ZoomSteps() []float32 {
	out := make([]float32, len(zoomSteps))
	copy(out, zoomSteps)
	return out
}

const (
	minZoom float32 = 0.5
	maxZoom float32 = 3
)

func normalizeZoom(z float32) float32 {
	if math.IsNaN(float64(z)) || math.IsInf(float64(z), 0) || z <= 0 {
		return 1
	}
	return min(max(z, minZoom), maxZoom)
}

// CurrentZoom returns the persisted UI zoom factor, defaulting to 1.
func (a *Host) CurrentZoom() float32 {
	if a.Config == nil {
		return 1
	}
	return normalizeZoom(a.Config.Appearance.Zoom)
}

// SetZoom updates and persists the UI zoom factor across open windows.
func (a *Host) SetZoom(z float32) {
	if a.Config == nil {
		a.Config = &config.Config{}
	}
	norm := normalizeZoom(z)
	stored := norm
	if math.Abs(float64(norm-1)) < 0.001 {
		norm = 1
		stored = 0
	}
	if a.CurrentZoom() == norm && a.Config.Appearance.Zoom == stored {
		return
	}
	a.Config.Appearance.Zoom = stored
	if err := a.SaveConfig(); err != nil {
		mo.Errorf("save config fail: %s", err.Error())
		a.ToastPending = "Failed to save settings"
	}
	a.Invalidate()
}

// ZoomIn steps to the next larger preset zoom factor.
func (a *Host) ZoomIn() {
	cur := a.CurrentZoom()
	next := zoomSteps[len(zoomSteps)-1]
	for _, s := range zoomSteps {
		if s > cur+0.001 {
			next = s
			break
		}
	}
	a.SetZoom(next)
}

// ZoomOut steps to the next smaller preset zoom factor.
func (a *Host) ZoomOut() {
	cur := a.CurrentZoom()
	next := zoomSteps[0]
	for i := len(zoomSteps) - 1; i >= 0; i-- {
		if zoomSteps[i] < cur-0.001 {
			next = zoomSteps[i]
			break
		}
	}
	a.SetZoom(next)
}

// ResetZoom restores the UI zoom factor to 100%.
func (a *Host) ResetZoom() {
	a.SetZoom(1)
}

// HandleZoomShortcuts registers Cmd/Ctrl+0, +, =, and - zoom shortcuts on c.
func (a *Host) HandleZoomShortcuts(c *ui.Context) {
	c.OnShortcut(ui.Cmd, ui.Key0, a.ResetZoom)
	c.OnShortcut(ui.Cmd, ui.KeyEqual, a.ZoomIn)
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyEqual, a.ZoomIn)
	c.OnShortcut(ui.Cmd, ui.KeyMinus, a.ZoomOut)
}
