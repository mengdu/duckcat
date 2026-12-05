package theme

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestBuiltinThemesAndDerivedPalettes(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "missing-themes"))
	infos := reg.All()
	if len(infos) != 12 {
		t.Fatalf("expected 12 builtin themes, got %d", len(infos))
	}

	for _, info := range infos {
		for _, dark := range []bool{false, true} {
			p := reg.Palette(info.ID, dark)
			if p == nil {
				t.Fatalf("Palette(%q, %v) returned nil", info.ID, dark)
			}
			if p.Editor == (ui.Color{}) || p.Text == (ui.Color{}) || p.Border == (ui.Color{}) {
				t.Fatalf("Palette(%q, %v) has empty core colors: %+v", info.ID, dark, p)
			}
			if info.FixedAppearance == "dark" && !p.Dark {
				t.Fatalf("expected fixed dark theme %q to stay dark", info.ID)
			}
			if info.FixedAppearance == "light" && p.Dark {
				t.Fatalf("expected fixed light theme %q to stay light", info.ID)
			}
			et := p.EditorTheme()
			if et == nil || et.Background != p.Editor {
				t.Fatalf("EditorTheme(%q, %v) mismatch", info.ID, dark)
			}
			gp := p.GridPalette()
			if gp.CellBg != p.Editor || gp.Border != p.Border {
				t.Fatalf("GridPalette(%q, %v) mismatch", info.ID, dark)
			}
			if gp.MatchBg == (ui.Color{}) || gp.CurrentMatchBg == (ui.Color{}) || gp.CurrentMatchBorder == (ui.Color{}) {
				t.Fatalf("GridPalette(%q, %v) missing match highlight colors: %+v", info.ID, dark, gp)
			}
			if gp.CurrentMatchBg.A <= gp.MatchBg.A {
				t.Fatalf("GridPalette(%q, %v) CurrentMatchBg alpha (%d) must exceed MatchBg alpha (%d)", info.ID, dark, gp.CurrentMatchBg.A, gp.MatchBg.A)
			}

			tester := ui.NewTester(func(c *ui.Context) {
				p.ApplyUI(c)
				ui.Box(c).Size(SwatchW, SwatchH).Draw(func(pt *ui.Painter, r ui.Rect) {
					PaintSwatch(pt, r, p)
				})
			}, 200, 120)
			tester.Frame()

			if p.Placeholder == (ui.Color{}) {
				t.Fatalf("Palette(%q, %v) has empty Placeholder", info.ID, dark)
			}
			if sep := contrast(p.Placeholder, p.Text); sep < 1.8 {
				t.Fatalf("Palette(%q, %v) Placeholder %v too close to Text %v (contrast=%.2f)", info.ID, dark, p.Placeholder, p.Text, sep)
			}
			if bgC := contrast(p.Placeholder, p.Surface); bgC < 2.5 {
				t.Fatalf("Palette(%q, %v) Placeholder %v too faint on Surface %v (contrast=%.2f)", info.ID, dark, p.Placeholder, p.Surface, bgC)
			}
		}
	}

	oneDark := reg.Palette(IDOneDarkPro, true)
	if sep := contrast(oneDark.Muted, oneDark.Text); sep < 1.7 {
		t.Fatalf("One Dark Pro Muted %v too close to Text %v (contrast=%.2f)", oneDark.Muted, oneDark.Text, sep)
	}
	if oneDark.Placeholder != oneDark.Faint {
		t.Fatalf("expected One Dark Pro Placeholder %v == Faint %v", oneDark.Placeholder, oneDark.Faint)
	}

	// Merged One Dark Pro adapts to System / Light / Dark and legacy one-light normalizes to it.
	if info, ok := reg.Find(IDOneDarkPro); !ok || info.FixedAppearance != "" {
		t.Fatalf("expected One Dark Pro to support dark and light, got %+v ok=%v", info, ok)
	}
	if reg.Palette(IDOneDarkPro, true).Editor != ui.Hex("#282c34") {
		t.Fatal("expected One Dark Pro dark editor #282c34")
	}
	if reg.Palette(IDOneDarkPro, false).Editor != ui.Hex("#fafafa") {
		t.Fatal("expected One Dark Pro light editor #fafafa")
	}
	if reg.NormalizeID("one-light") != IDOneDarkPro {
		t.Fatalf("expected one-light alias to normalize to %q", IDOneDarkPro)
	}
	if reg.NormalizeID("purplegold") != IDPurpleGold {
		t.Fatalf("expected purplegold alias to normalize to %q", IDPurpleGold)
	}
	if src := reg.ThemeSource(IDOneDarkPro, "light"); src != mygo.ThemeLight {
		t.Fatalf("expected One Dark Pro with light appearance to use ThemeLight, got %v", src)
	}
	if src := reg.ThemeSource(IDOneDarkPro, "dark"); src != mygo.ThemeDark {
		t.Fatalf("expected One Dark Pro with dark appearance to use ThemeDark, got %v", src)
	}
	if src := reg.ThemeSource(IDOneDarkPro, ""); src != mygo.ThemeSystem {
		t.Fatalf("expected One Dark Pro with system appearance to use ThemeSystem, got %v", src)
	}

	// Always-dark Mayoi themes lock ThemeDark.
	for _, fixedDarkID := range []string{IDMatrix, IDPurpleGold, IDPumpkin, IDWitchsBrew, IDBloodMoon, IDGTAVI} {
		if info, ok := reg.Find(fixedDarkID); !ok || info.FixedAppearance != "dark" {
			t.Fatalf("expected %q to be fixed dark, got %+v ok=%v", fixedDarkID, info, ok)
		}
		if src := reg.ThemeSource(fixedDarkID, "light"); src != mygo.ThemeDark {
			t.Fatalf("expected %q to lock ThemeDark, got %v", fixedDarkID, src)
		}
	}

	// Dual-mode Grok Bot supports dark and light.
	if !reg.Palette(IDGrokBot, true).Dark || reg.Palette(IDGrokBot, false).Dark {
		t.Fatal("expected Grok Bot to adapt to both dark and light modes")
	}
}

func TestCustomFolderThemesLoaderAndReload(t *testing.T) {
	themesDir := t.TempDir()

	// 1. Both info.json + theme-dark.json + theme-light.json
	dualDir := filepath.Join(themesDir, "ocean-dual")
	if err := os.MkdirAll(dualDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dualDir, "info.json"), []byte(`{
  "name": "Ocean Dual",
  "description": "Ocean dark and light theme"
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dualDir, "theme-dark.json"), []byte(`{
  "colors": {
    "editor": "#112233",
    "chrome": "#0d1b2a",
    "accent": "#38bdf8",
    "fill": "#0284c7",
    "fillText": "#ffffff",
    "selection": "#38bdf840"
  },
  "syntax": {
    "keyword": "#f472b6",
    "string": "#34d399"
  }
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dualDir, "theme-light.json"), []byte(`{
  "colors": {
    "editor": "#eef6ff",
    "chrome": "#ddebfa",
    "accent": "#0284c7"
  },
  "syntax": {
    "keyword": "#9333ea"
  }
}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. info.json + ONLY theme-dark.json (light must fall back to built-in default light)
	darkOnlyDir := filepath.Join(themesDir, "dark-only")
	if err := os.MkdirAll(darkOnlyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(darkOnlyDir, "info.json"), []byte(`{"name": "Dark Only"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(darkOnlyDir, "theme-dark.json"), []byte(`{
  // JSONC comments + trailing comma + VS Code keys supported
  "type": "dark",
  "colors": {
    "editor.background": "#101820",
    "sideBar.background": "#0b1117",
  },
  "tokenColors": [
    {"scope": ["keyword", "storage.type"], "settings": {"foreground": "#ff7b72"}},
  ],
}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// 3. info.json + ONLY theme-light.json (dark must fall back to built-in default dark)
	lightOnlyDir := filepath.Join(themesDir, "light-only")
	if err := os.MkdirAll(lightOnlyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lightOnlyDir, "info.json"), []byte(`{"name": "Light Only"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lightOnlyDir, "theme-light.json"), []byte(`{
  "colors": {"editor": "#f4fbf7", "accent": "#0f766e"}
}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// 4. ONLY info.json (both dark and light fall back to built-in defaults) + same folder name as built-in "claude"
	metaOnlyDir := filepath.Join(themesDir, "claude")
	if err := os.MkdirAll(metaOnlyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(metaOnlyDir, "info.json"), []byte(`{"description": "Defaults fallback"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// 5. Folder WITHOUT info.json (must be ignored even if theme-dark.json exists)
	noInfoDir := filepath.Join(themesDir, "no-info")
	if err := os.MkdirAll(noInfoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(noInfoDir, "theme-dark.json"), []byte(`{"colors":{"editor":"#000000"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// 6. Malformed info.json and malformed variant file -> recorded in LoadErrors without breaking valid themes
	badInfoDir := filepath.Join(themesDir, "broken-info")
	if err := os.MkdirAll(badInfoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badInfoDir, "info.json"), []byte(`{bad json`), 0o644); err != nil {
		t.Fatal(err)
	}
	badDarkDir := filepath.Join(themesDir, "broken-dark")
	if err := os.MkdirAll(badDarkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDarkDir, "info.json"), []byte(`{"name":"Broken Dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDarkDir, "theme-dark.json"), []byte(`{bad variant`), 0o644); err != nil {
		t.Fatal(err)
	}

	reg := NewRegistry(themesDir)

	errs := reg.LoadErrors()
	if len(errs) != 2 {
		t.Fatalf("expected 2 LoadErrors (broken-dark, broken-info), got %+v", errs)
	}
	if _, ok := reg.Find("custom:no-info"); ok {
		t.Fatal("expected folder without info.json to be skipped")
	}

	// Built-in "claude" stays untouched while custom "claude" gets ID "custom:claude".
	if info, ok := reg.Find("claude"); !ok || info.Custom {
		t.Fatalf("expected built-in claude intact, got %+v ok=%v", info, ok)
	}
	metaInfo, ok := reg.Find("custom:claude")
	if !ok || metaInfo.Name != "Claude" || metaInfo.Description != "Defaults fallback" {
		t.Fatalf("unexpected custom:claude info: %+v ok=%v", metaInfo, ok)
	}
	if reg.Palette("custom:claude", true).Editor != defaultDarkPal.Editor || reg.Palette("custom:claude", false).Editor != defaultLightPal.Editor {
		t.Fatal("expected info-only theme to fall back to built-in default dark and light palettes")
	}

	// Dual theme: custom dark + custom light.
	dualInfo, ok := reg.Find("custom:ocean-dual")
	if !ok || dualInfo.Name != "Ocean Dual" || dualInfo.FixedAppearance != "" {
		t.Fatalf("unexpected ocean-dual info: %+v ok=%v", dualInfo, ok)
	}
	if reg.NormalizeID("ocean-dual") != "custom:ocean-dual" {
		t.Fatalf("expected ocean-dual to normalize to custom:ocean-dual")
	}
	if pal := reg.Palette("custom:ocean-dual", true); pal.Editor != ui.Hex("#112233") || pal.Syntax[SyntaxKeyword] != ui.Hex("#f472b6") || !pal.Dark {
		t.Fatalf("unexpected ocean-dual dark palette: %+v", pal)
	}
	if pal := reg.Palette("custom:ocean-dual", false); pal.Editor != ui.Hex("#eef6ff") || pal.Syntax[SyntaxKeyword] != ui.Hex("#9333ea") || pal.Dark {
		t.Fatalf("unexpected ocean-dual light palette: %+v", pal)
	}

	// Dark-only custom theme falls back to default light.
	if pal := reg.Palette("custom:dark-only", true); pal.Editor != ui.Hex("#101820") || pal.Chrome != ui.Hex("#0b1117") || pal.Syntax[SyntaxKeyword] != ui.Hex("#ff7b72") {
		t.Fatalf("unexpected dark-only dark palette: %+v", pal)
	}
	if pal := reg.Palette("custom:dark-only", false); pal.Editor != defaultLightPal.Editor || pal.Dark {
		t.Fatalf("expected dark-only light fallback to %+v, got %+v", defaultLightPal.Editor, pal)
	}

	// Light-only custom theme falls back to default dark.
	if pal := reg.Palette("custom:light-only", false); pal.Editor != ui.Hex("#f4fbf7") || pal.Dark {
		t.Fatalf("unexpected light-only light palette: %+v", pal)
	}
	if pal := reg.Palette("custom:light-only", true); pal.Editor != defaultDarkPal.Editor || !pal.Dark {
		t.Fatalf("expected light-only dark fallback to %+v, got %+v", defaultDarkPal.Editor, pal)
	}

	// Reload picks up newly added custom theme.
	mintDir := filepath.Join(themesDir, "mint-fresh")
	if err := os.MkdirAll(mintDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mintDir, "info.json"), []byte(`{"name":"Mint Fresh","description":"Fresh mint"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mintDir, "theme-light.json"), []byte(`{"colors":{"editor":"#e6fff7"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	reg.Reload()
	if info, ok := reg.Find("custom:mint-fresh"); !ok || info.Name != "Mint Fresh" {
		t.Fatalf("expected mint-fresh after Reload, got %+v ok=%v", info, ok)
	}
	if reg.Palette("custom:mint-fresh", false).Editor != ui.Hex("#e6fff7") {
		t.Fatal("expected reloaded mint-fresh light editor #e6fff7")
	}
}

func TestPlaceholderColorDerivationForCustomThemes(t *testing.T) {
	themesDir := t.TempDir()

	writeTheme := func(folder, darkJSON string) {
		t.Helper()
		dir := filepath.Join(themesDir, folder)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "info.json"), []byte(`{"name":"`+folder+`"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "theme-dark.json"), []byte(darkJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Tokyo Night-style custom theme keeps its distinct faint color as Placeholder.
	writeTheme("tokyo-custom", `{
  "colors": {
    "editor": "#1a1b26",
    "surface": "#1f2335",
    "text": "#c0caf5",
    "muted": "#a9b1d6",
    "faint": "#565f89"
  }
}`)
	// Custom theme where faint matches text must fall back to a distinct, legible Placeholder.
	writeTheme("flat-faint", `{
  "colors": {
    "editor": "#1a1b26",
    "surface": "#1f2335",
    "text": "#c0caf5",
    "muted": "#c0caf5",
    "faint": "#c0caf5"
  }
}`)
	// Custom theme specifying VS Code input.placeholderForeground overrides derivation.
	writeTheme("explicit-placeholder", `{
  "colors": {
    "editor": "#1a1b26",
    "surface": "#1f2335",
    "text": "#c0caf5",
    "input.placeholderForeground": "#737aa2"
  }
}`)

	reg := NewRegistry(themesDir)

	tokyo := reg.Palette("custom:tokyo-custom", true)
	if tokyo.Placeholder != ui.Hex("#565f89") {
		t.Fatalf("expected tokyo-custom Placeholder #565f89, got %v", tokyo.Placeholder)
	}

	flat := reg.Palette("custom:flat-faint", true)
	if sep := contrast(flat.Placeholder, flat.Text); sep < 1.8 {
		t.Fatalf("expected flat-faint Placeholder %v separated from Text %v (contrast=%.2f)", flat.Placeholder, flat.Text, sep)
	}
	if bgC := contrast(flat.Placeholder, flat.Surface); bgC < 2.5 {
		t.Fatalf("expected flat-faint Placeholder %v legible on Surface %v (contrast=%.2f)", flat.Placeholder, flat.Surface, bgC)
	}

	explicit := reg.Palette("custom:explicit-placeholder", true)
	if explicit.Placeholder != ui.Hex("#737aa2") {
		t.Fatalf("expected explicit-placeholder Placeholder #737aa2, got %v", explicit.Placeholder)
	}
}
