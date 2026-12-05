package host

import (
	"duckcat/internal/config"
	"duckcat/internal/theme"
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
