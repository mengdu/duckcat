package theme

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
)

const customIDPrefix = "custom:"

// ThemeInfoFile defines the required metadata file <homeDir>/themes/<folder>/info.json.
type ThemeInfoFile struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ThemeFile mirrors Mayoi's theme JSON format (plus VS Code color themes)
// stored in <homeDir>/themes/<folder>/theme-dark.json and theme-light.json.
type ThemeFile struct {
	Name        string            `json:"name"`
	Label       string            `json:"label"`
	Description string            `json:"description"`
	Base        string            `json:"base"`
	Dark        *bool             `json:"dark"`
	Mono        bool              `json:"mono"`
	Colors      map[string]string `json:"colors"`
	Syntax      map[string]string `json:"syntax"`
	Ansi        []string          `json:"ansi"`

	Type        string           `json:"type"`
	TokenColors []tokenColorRule `json:"tokenColors"`
}

type tokenColorRule struct {
	Scope    json.RawMessage `json:"scope"`
	Settings struct {
		Foreground string `json:"foreground"`
	} `json:"settings"`
}

type customTheme struct {
	info     Info
	darkPal  *Palette
	lightPal *Palette
}

func scanThemesDir(dir string) ([]customTheme, []LoadError) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, []LoadError{{Folder: filepath.Base(dir), Path: dir, Err: err.Error()}}
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	var themes []customTheme
	var loadErrs []LoadError
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		folderPath := filepath.Join(dir, name)
		stat, err := os.Stat(folderPath)
		if err != nil || !stat.IsDir() {
			continue
		}

		infoPath := filepath.Join(folderPath, "info.json")
		infoData, err := os.ReadFile(infoPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			loadErrs = append(loadErrs, LoadError{Folder: name, Path: infoPath, Err: err.Error()})
			continue
		}

		var infoFile ThemeInfoFile
		if err := json.Unmarshal(stripJSONC(infoData), &infoFile); err != nil {
			loadErrs = append(loadErrs, LoadError{Folder: name, Path: infoPath, Err: err.Error()})
			continue
		}

		darkPal, darkErr := loadVariantPalette(name, filepath.Join(folderPath, "theme-dark.json"), true, defaultDarkPal)
		if darkErr != nil {
			loadErrs = append(loadErrs, *darkErr)
			continue
		}

		lightPal, lightErr := loadVariantPalette(name, filepath.Join(folderPath, "theme-light.json"), false, defaultLightPal)
		if lightErr != nil {
			loadErrs = append(loadErrs, *lightErr)
			continue
		}

		displayName := firstNonEmpty(infoFile.Name, prettifyFolderName(name))
		desc := firstNonEmpty(infoFile.Description, "Custom theme ("+name+")")

		themes = append(themes, customTheme{
			info: Info{
				ID:          customIDPrefix + name,
				Name:        displayName,
				Description: desc,
				Custom:      true,
				Folder:      name,
				Path:        infoPath,
			},
			darkPal:  darkPal,
			lightPal: lightPal,
		})
	}
	return themes, loadErrs
}

func loadVariantPalette(folder, path string, targetDark bool, fallback *Palette) (*Palette, *LoadError) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fallback, nil
		}
		return nil, &LoadError{Folder: folder, Path: path, Err: err.Error()}
	}

	var tf ThemeFile
	if err := json.Unmarshal(stripJSONC(data), &tf); err != nil {
		return nil, &LoadError{Folder: folder, Path: path, Err: err.Error()}
	}
	return buildPalette(&tf, targetDark), nil
}

func buildPalette(f *ThemeFile, targetDark bool) *Palette {
	dark := targetDark
	switch {
	case f.Dark != nil:
		dark = *f.Dark
	case f.Type != "":
		dark = f.Type != "light" && f.Type != "hcLight"
	case strings.EqualFold(f.Base, "dark"):
		dark = true
	case strings.EqualFold(f.Base, "light"):
		dark = false
	}

	var base *Palette
	if pal, ok := builtinPalette(strings.ToLower(strings.TrimSpace(f.Base)), dark); ok {
		base = pal
	} else if dark {
		base = defaultDarkPal
	} else {
		base = defaultLightPal
	}

	p := *base
	p.Dark = dark
	if f.Mono {
		p.Mono = true
	}

	var setFields map[string]bool
	if len(f.Colors) > 0 {
		setFields = make(map[string]bool, len(f.Colors))
		assignField := func(name string, col ui.Color) {
			if field := themeField(&p, name); field != nil {
				*field = col
				setFields[name] = true
			}
		}
		for k, v := range f.Colors {
			col, ok := parseHexColor(v)
			if !ok {
				continue
			}
			if themeField(&p, k) != nil {
				assignField(k, col)
			} else if mapped := vscodeColors[k]; mapped != nil {
				for _, name := range mapped {
					assignField(name, col)
				}
			}
		}
	}

	if setFields["fill"] {
		if !setFields["fillHover"] {
			p.FillHover = ui.Color{}
		}
		if !setFields["fillPressed"] {
			p.FillPressed = ui.Color{}
		}
	}
	if setFields["dangerFill"] {
		p.DangerHover = ui.Color{}
		p.DangerPressed = ui.Color{}
	}
	if setFields["accent"] && !setFields["accentDim"] {
		p.AccentDim = ui.Color{}
	}
	if setFields["chrome"] {
		if !setFields["strip"] {
			p.Strip = ui.Color{}
		}
		if !setFields["panel"] {
			p.Panel = ui.Color{}
		}
		if !setFields["status"] {
			p.Status = ui.Color{}
		}
	}
	if setFields["surface"] {
		if !setFields["surfaceHover"] {
			p.SurfaceHover = ui.Color{}
		}
		if !setFields["surfacePressed"] {
			p.SurfacePressed = ui.Color{}
		}
	}

	if f.Mono || setFields["text"] {
		p.Syntax[SyntaxPlain] = p.Text
	}
	for k, v := range f.Syntax {
		if kind, ok := syntaxKinds[strings.ToLower(k)]; ok {
			if col, ok := parseHexColor(v); ok {
				p.Syntax[kind] = col
			}
		}
	}
	for _, tc := range f.TokenColors {
		col, ok := parseHexColor(tc.Settings.Foreground)
		if !ok {
			continue
		}
		for _, scope := range scopesOf(tc.Scope) {
			if kind, ok := scopeKind(scope); ok {
				p.Syntax[kind] = col
			}
		}
	}
	vscodeAnsi(&p, f.Colors)
	for i, v := range f.Ansi {
		if i < len(p.Ansi) {
			if col, ok := parseHexColor(v); ok {
				p.Ansi[i] = col
			}
		}
	}
	if fg, ok := f.Colors["editor.foreground"]; ok {
		if col, ok := parseHexColor(fg); ok {
			p.Syntax[SyntaxPlain] = col
		}
	}

	if !setFields["placeholder"] {
		p.Placeholder = ui.Color{}
	}

	return p.derive()
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" {
			return v
		}
	}
	return ""
}

func prettifyFolderName(folder string) string {
	parts := strings.FieldsFunc(folder, func(r rune) bool {
		return r == '-' || r == '_' || unicode.IsSpace(r)
	})
	for i, part := range parts {
		runes := []rune(part)
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
			parts[i] = string(runes)
		}
	}
	if len(parts) == 0 {
		return folder
	}
	return strings.Join(parts, " ")
}

func stripJSONC(data []byte) []byte {
	noComments := stripJSONComments(data)
	return stripTrailingCommas(noComments)
}

func stripJSONComments(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	escaped := false
	for i := 0; i < len(data); i++ {
		b := data[i]
		if inString {
			out = append(out, b)
			if escaped {
				escaped = false
			} else if b == '\\' {
				escaped = true
			} else if b == '"' {
				inString = false
			}
			continue
		}
		if b == '"' {
			inString = true
			out = append(out, b)
			continue
		}
		if b == '/' && i+1 < len(data) {
			if data[i+1] == '/' {
				i += 2
				for i < len(data) && data[i] != '\n' {
					i++
				}
				if i < len(data) && data[i] == '\n' {
					out = append(out, '\n')
				}
				continue
			}
			if data[i+1] == '*' {
				i += 2
				for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
					if data[i] == '\n' {
						out = append(out, '\n')
					}
					i++
				}
				if i+1 < len(data) {
					i++
				}
				continue
			}
		}
		out = append(out, b)
	}
	return out
}

func stripTrailingCommas(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	escaped := false
	for i := 0; i < len(data); i++ {
		b := data[i]
		if inString {
			out = append(out, b)
			if escaped {
				escaped = false
			} else if b == '\\' {
				escaped = true
			} else if b == '"' {
				inString = false
			}
			continue
		}
		if b == '"' {
			inString = true
			out = append(out, b)
			continue
		}
		if b == ',' {
			j := i + 1
			for j < len(data) && (data[j] == ' ' || data[j] == '\t' || data[j] == '\r' || data[j] == '\n') {
				j++
			}
			if j < len(data) && (data[j] == '}' || data[j] == ']') {
				continue
			}
		}
		out = append(out, b)
	}
	return out
}

func parseHexColor(s string) (ui.Color, bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "#") {
		return ui.Color{}, false
	}
	h := s[1:]
	switch len(h) {
	case 3:
		r, ok1 := hexNibble(h[0])
		g, ok2 := hexNibble(h[1])
		b, ok3 := hexNibble(h[2])
		if !ok1 || !ok2 || !ok3 {
			return ui.Color{}, false
		}
		return ui.RGB(r*17, g*17, b*17), true
	case 4:
		r, ok1 := hexNibble(h[0])
		g, ok2 := hexNibble(h[1])
		b, ok3 := hexNibble(h[2])
		a, ok4 := hexNibble(h[3])
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return ui.Color{}, false
		}
		return ui.RGB(r*17, g*17, b*17).Alpha(float32(a*17) / 255), true
	case 6:
		if !isHex(h) {
			return ui.Color{}, false
		}
		return ui.Hex(s), true
	case 8:
		if !isHex(h) {
			return ui.Color{}, false
		}
		hi, _ := hexNibble(h[6])
		lo, _ := hexNibble(h[7])
		a := hi*16 + lo
		return ui.Hex("#" + h[:6]).Alpha(float32(a) / 255), true
	}
	return ui.Color{}, false
}

func hexNibble(b byte) (uint8, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	default:
		return 0, false
	}
}

func isHex(s string) bool {
	for i := 0; i < len(s); i++ {
		if _, ok := hexNibble(s[i]); !ok {
			return false
		}
	}
	return true
}

func themeField(p *Palette, name string) *ui.Color {
	switch name {
	case "editor":
		return &p.Editor
	case "chrome":
		return &p.Chrome
	case "panel":
		return &p.Panel
	case "strip":
		return &p.Strip
	case "border":
		return &p.Border
	case "hover":
		return &p.Hover
	case "active":
		return &p.Active
	case "text":
		return &p.Text
	case "muted":
		return &p.Muted
	case "faint":
		return &p.Faint
	case "placeholder":
		return &p.Placeholder
	case "accent":
		return &p.Accent
	case "accentDim":
		return &p.AccentDim
	case "fill":
		return &p.Fill
	case "fillHover":
		return &p.FillHover
	case "fillPressed":
		return &p.FillPressed
	case "fillText":
		return &p.FillText
	case "dangerFill":
		return &p.DangerFill
	case "dangerText":
		return &p.DangerText
	case "surface":
		return &p.Surface
	case "surfaceHover":
		return &p.SurfaceHover
	case "surfacePressed":
		return &p.SurfacePressed
	case "scrollbar":
		return &p.Scrollbar
	case "inverse":
		return &p.Inverse
	case "inverseText":
		return &p.InverseText
	case "line":
		return &p.Line
	case "selection":
		return &p.Selection
	case "gutter":
		return &p.Gutter
	case "gutterNow":
		return &p.GutterNow
	case "status":
		return &p.Status
	case "statusFg":
		return &p.StatusFg
	case "modified":
		return &p.Modified
	case "danger":
		return &p.Danger
	case "match":
		return &p.Match
	case "matchNow":
		return &p.MatchNow
	case "matchRing":
		return &p.MatchRing
	case "guide":
		return &p.Guide
	case "guideNow":
		return &p.GuideNow
	case "bracket":
		return &p.Bracket
	case "word":
		return &p.Word
	case "shadow":
		return &p.Shadow
	case "added":
		return &p.Added
	case "changed":
		return &p.Changed
	case "removed":
		return &p.Removed
	}
	return nil
}

var vscodeColors = map[string][]string{
	"editor.background":                       {"editor"},
	"sideBar.background":                      {"chrome", "strip"},
	"editorGroupHeader.tabsBackground":        {"strip"},
	"panel.background":                        {"panel"},
	"editorGroup.border":                      {"border"},
	"panel.border":                            {"border"},
	"sideBar.border":                          {"border"},
	"list.hoverBackground":                    {"hover"},
	"list.activeSelectionBackground":          {"active"},
	"list.inactiveSelectionBackground":        {"active"},
	"foreground":                              {"text"},
	"editor.foreground":                       {"text"},
	"descriptionForeground":                   {"muted"},
	"disabledForeground":                      {"faint"},
	"input.placeholderForeground":             {"placeholder"},
	"focusBorder":                             {"accent"},
	"textLink.foreground":                     {"accent"},
	"button.background":                       {"fill"},
	"button.foreground":                       {"fillText"},
	"input.background":                        {"surface"},
	"dropdown.background":                     {"surface"},
	"scrollbarSlider.background":              {"scrollbar"},
	"editorWidget.background":                 {"inverse"},
	"editorWidget.foreground":                 {"inverseText"},
	"editor.lineHighlightBackground":          {"line"},
	"editor.selectionBackground":              {"selection"},
	"editorLineNumber.foreground":             {"gutter"},
	"editorLineNumber.activeForeground":       {"gutterNow"},
	"statusBar.background":                    {"status"},
	"statusBar.foreground":                    {"statusFg"},
	"editorWarning.foreground":                {"modified"},
	"errorForeground":                         {"danger"},
	"editorError.foreground":                  {"danger"},
	"editor.findMatchHighlightBackground":     {"match"},
	"editor.findMatchBackground":              {"matchNow"},
	"editor.findMatchBorder":                  {"matchRing"},
	"editorIndentGuide.background":            {"guide"},
	"editorIndentGuide.background1":           {"guide"},
	"editorIndentGuide.activeBackground":      {"guideNow"},
	"editorIndentGuide.activeBackground1":     {"guideNow"},
	"editorBracketMatch.border":               {"bracket"},
	"editor.wordHighlightBackground":          {"word"},
	"widget.shadow":                           {"shadow"},
	"editorGutter.addedBackground":            {"added"},
	"editorGutter.modifiedBackground":         {"changed"},
	"editorGutter.deletedBackground":          {"removed"},
	"gitDecoration.addedResourceForeground":   {"added"},
	"gitDecoration.deletedResourceForeground": {"removed"},
}

var syntaxKinds = map[string]SyntaxKind{
	"plain":       SyntaxPlain,
	"keyword":     SyntaxKeyword,
	"type":        SyntaxType,
	"function":    SyntaxFunction,
	"string":      SyntaxString,
	"number":      SyntaxNumber,
	"comment":     SyntaxComment,
	"operator":    SyntaxOperator,
	"punctuation": SyntaxPunctuation,
	"constant":    SyntaxConstant,
	"builtin":     SyntaxBuiltin,
	"tag":         SyntaxTag,
	"attribute":   SyntaxAttribute,
	"variable":    SyntaxVariable,
	"heading":     SyntaxHeading,
	"deleted":     SyntaxDeleted,
	"inserted":    SyntaxInserted,
}

func scopesOf(raw json.RawMessage) []string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.Split(s, ",")
	}
	var list []string
	_ = json.Unmarshal(raw, &list)
	return list
}

func scopeKind(scope string) (SyntaxKind, bool) {
	scope = strings.TrimSpace(scope)
	if strings.Contains(scope, " ") {
		return 0, false
	}
	for _, m := range []struct {
		prefix string
		kind   SyntaxKind
	}{
		{"comment", SyntaxComment},
		{"string", SyntaxString},
		{"constant.numeric", SyntaxNumber},
		{"constant.language", SyntaxConstant},
		{"constant.character", SyntaxString},
		{"constant", SyntaxConstant},
		{"keyword.operator", SyntaxOperator},
		{"keyword", SyntaxKeyword},
		{"storage.type", SyntaxType},
		{"storage", SyntaxKeyword},
		{"entity.name.function", SyntaxFunction},
		{"support.function", SyntaxBuiltin},
		{"meta.function-call", SyntaxFunction},
		{"entity.name.type", SyntaxType},
		{"entity.name.class", SyntaxType},
		{"support.type", SyntaxType},
		{"support.class", SyntaxType},
		{"entity.name.tag", SyntaxTag},
		{"entity.other.attribute-name", SyntaxAttribute},
		{"variable.language", SyntaxBuiltin},
		{"variable", SyntaxVariable},
		{"support.constant", SyntaxBuiltin},
		{"punctuation", SyntaxPunctuation},
		{"markup.heading", SyntaxHeading},
		{"markup.deleted", SyntaxDeleted},
		{"markup.inserted", SyntaxInserted},
	} {
		if scope == m.prefix || strings.HasPrefix(scope, m.prefix+".") {
			return m.kind, true
		}
	}
	return 0, false
}

var ansiNames = []string{
	"terminal.ansiBlack", "terminal.ansiRed", "terminal.ansiGreen", "terminal.ansiYellow",
	"terminal.ansiBlue", "terminal.ansiMagenta", "terminal.ansiCyan", "terminal.ansiWhite",
	"terminal.ansiBrightBlack", "terminal.ansiBrightRed", "terminal.ansiBrightGreen", "terminal.ansiBrightYellow",
	"terminal.ansiBrightBlue", "terminal.ansiBrightMagenta", "terminal.ansiBrightCyan", "terminal.ansiBrightWhite",
}

func vscodeAnsi(p *Palette, colors map[string]string) {
	for i, name := range ansiNames {
		if col, ok := parseHexColor(colors[name]); ok {
			p.Ansi[i] = col
		}
	}
}
