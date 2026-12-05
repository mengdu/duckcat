package theme

import (
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo"
)

// Info describes an available built-in or external folder theme.
type Info struct {
	ID              string
	Name            string
	Description     string
	Custom          bool
	Folder          string
	Path            string
	FixedAppearance string // "", "light", "dark"
}

// LoadError records a malformed or unreadable <themesDir>/<folder>/themes.json file.
type LoadError struct {
	Folder string
	Path   string
	Err    string
}

// Registry manages built-in themes and external folder themes under <homeDir>/themes.
type Registry struct {
	dir string

	mu     sync.RWMutex
	custom []customTheme
	errs   []LoadError
}

// NewRegistry creates a theme registry rooted at themesDir and loads all valid folder themes.
func NewRegistry(themesDir string) *Registry {
	r := &Registry{dir: themesDir}
	r.Reload()
	return r
}

// Dir returns the external themes directory path.
func (r *Registry) Dir() string {
	return r.dir
}

// Reload rescans external themes from disk.
func (r *Registry) Reload() {
	custom, errs := scanThemesDir(r.dir)
	r.mu.Lock()
	r.custom = custom
	r.errs = errs
	r.mu.Unlock()
}

// LoadErrors returns any errors encountered during the last Reload.
func (r *Registry) LoadErrors() []LoadError {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Clone(r.errs)
}

// All returns built-in themes followed by loaded external themes.
func (r *Registry) All() []Info {
	out := builtinInfos()
	r.mu.RLock()
	for _, ct := range r.custom {
		out = append(out, ct.info)
	}
	r.mu.RUnlock()
	return out
}

// NormalizeID normalizes aliases such as "duckcat" or unprefixed custom folder names.
func (r *Registry) NormalizeID(id string) string {
	trimmed := strings.TrimSpace(id)
	switch strings.ToLower(trimmed) {
	case "", "duckcat", "mayoi":
		return IDDefault
	case "one-light":
		return IDOneDarkPro
	case "purplegold":
		return IDPurpleGold
	}
	if _, ok := builtinPalette(strings.ToLower(trimmed), true); ok {
		return strings.ToLower(trimmed)
	}
	if strings.HasPrefix(trimmed, customIDPrefix) {
		return trimmed
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, ct := range r.custom {
		if ct.info.Folder == trimmed || ct.info.ID == trimmed {
			return ct.info.ID
		}
	}
	return trimmed
}

// Find looks up a theme by ID (or unprefixed folder name).
func (r *Registry) Find(id string) (Info, bool) {
	norm := r.NormalizeID(id)
	for _, info := range builtinInfos() {
		if info.ID == norm {
			return info, true
		}
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, ct := range r.custom {
		if ct.info.ID == norm {
			return ct.info, true
		}
	}
	return Info{}, false
}

// FixedAppearance returns "dark" or "light" when the theme forces a fixed mode,
// or "" when it adapts to System/Light/Dark appearance.
func (r *Registry) FixedAppearance(id string) string {
	norm := r.NormalizeID(id)
	if fixed := builtinFixedAppearance(norm); fixed != "" {
		return fixed
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, ct := range r.custom {
		if ct.info.ID == norm {
			return ct.info.FixedAppearance
		}
	}
	return ""
}

// EffectiveDark resolves whether the window should render in dark mode given theme id,
// user appearance preference ("", "system", "light", "dark"), and system/window darkness.
func (r *Registry) EffectiveDark(id, appearance string, windowDark bool) bool {
	switch r.FixedAppearance(id) {
	case "dark":
		return true
	case "light":
		return false
	}
	switch strings.ToLower(strings.TrimSpace(appearance)) {
	case "dark":
		return true
	case "light":
		return false
	}
	return windowDark
}

// ThemeSource resolves the mygo.ThemeSource for the given theme and appearance setting.
func (r *Registry) ThemeSource(id, appearance string) mygo.ThemeSource {
	switch r.FixedAppearance(id) {
	case "dark":
		return mygo.ThemeDark
	case "light":
		return mygo.ThemeLight
	}
	switch strings.ToLower(strings.TrimSpace(appearance)) {
	case "dark":
		return mygo.ThemeDark
	case "light":
		return mygo.ThemeLight
	default:
		return mygo.ThemeSystem
	}
}

// Palette returns the resolved Palette for id and dark mode, falling back to default if missing.
func (r *Registry) Palette(id string, dark bool) *Palette {
	norm := r.NormalizeID(id)
	r.mu.RLock()
	for _, ct := range r.custom {
		if ct.info.ID == norm {
			pal := ct.lightPal
			if dark {
				pal = ct.darkPal
			}
			r.mu.RUnlock()
			if pal != nil {
				return pal
			}
			break
		}
	}
	r.mu.RUnlock()

	if pal, ok := builtinPalette(norm, dark); ok {
		return pal
	}
	if dark {
		return defaultDarkPal
	}
	return defaultLightPal
}
