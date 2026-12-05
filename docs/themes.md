# Custom Themes

Duckcat supports customizable color themes loaded from folders on disk. Each custom theme lives in its own directory with a required `info.json` metadata file and optional `theme-dark.json` and `theme-light.json` palette definitions.

---

## Where Themes Live

Duckcat scans the `themes` subdirectory inside its home directory:

| Mode | Themes Directory |
| :--- | :--- |
| Production build | `~/.duckcat/themes/` |

---

## Folder Structure

Each custom theme is a subdirectory inside the themes directory:

```text
themes/
└── my-theme/
    ├── info.json         # Required: theme metadata
    ├── theme-dark.json   # Optional: dark mode colors & syntax
    └── theme-light.json  # Optional: light mode colors & syntax
```

### `info.json` (Required)

`info.json` declares the display name and short description shown in **Settings → Appearance**:

```jsonc
{
  "name": "Tokyo Night",
  "description": "Deep indigo dark and crisp daylight Tokyo Night palettes."
}
```

- `name` — Display label in the theme picker. If omitted or empty, Duckcat generates one from the folder name (for example, `tokyo-night` becomes `Tokyo Night` and `my_theme` becomes `My Theme`).
- `description` — Optional summary text. If omitted or empty, it defaults to `Custom theme (<folder>)`.

### `theme-dark.json` and `theme-light.json` (Optional)

- Both files are optional.
- If `theme-dark.json` is omitted, Duckcat falls back to its built-in default dark palette when dark appearance is active.
- If `theme-light.json` is omitted, Duckcat falls back to its built-in default light palette when light appearance is active.
- Because both modes always have a palette (custom or built-in fallback), custom folder themes always support switching between `System`, `Light`, and `Dark` in Settings.

### Discovery Rules

- Folders whose names start with `.` (such as `.git`) are ignored.
- Symlinked directories are followed.
- Folders without `info.json` are silently skipped.
- If a theme has invalid JSON or unreadable files in `info.json`, `theme-dark.json`, or `theme-light.json`, only that broken theme is skipped and a non-fatal diagnostic message is shown beneath the theme grid in Settings.

---

## File Format & Colors

All theme files (`info.json`, `theme-dark.json`, and `theme-light.json`) support **JSONC**:

- Line comments (`// ...`)
- Block comments (`/* ... */`)
- Trailing commas

Hex color strings support four formats:

- `#rgb`
- `#rgba`
- `#rrggbb`
- `#rrggbbaa`

---

## Top-Level Theme Schema

Both `theme-dark.json` and `theme-light.json` accept the following top-level keys:

```jsonc
{
  "base": "dark",
  "dark": true,
  "mono": false,
  "colors": {
    "editor": "#1a1b26",
    "chrome": "#16161e",
    "text": "#c0caf5",
    "accent": "#7aa2f7"
  },
  "syntax": {
    "keyword": "#9d7cd8",
    "string": "#9ece6a"
  },
  "ansi": [
    "#15161e", "#f7768e", "#9ece6a", "#e0af68",
    "#7aa2f7", "#bb9af7", "#7dcfff", "#a9b1d6"
  ]
}
```

| Field | Type | Description |
| :--- | :--- | :--- |
| `base` | `string` | Built-in theme ID to inherit from before applying your overrides. |
| `dark` | `boolean` | Overrides dark/light mode flag. Defaults to `true` in `theme-dark.json` and `false` in `theme-light.json`. |
| `mono` | `boolean` | When `true`, renders the theme without chromatic tinting where applicable. |
| `colors` | `object` | UI, editor, and semantic color overrides (supports both Duckcat keys and VS Code dotted keys). |
| `syntax` | `object` | Syntax highlighting color overrides for SQL, JSON, and code editors. |
| `ansi` | `string[]` | Array of up to 16 hex strings for standard and bright ANSI colors (`0..15`). |
| `type` | `string` | Optional VS Code theme type (`"dark"`, `"light"`, `"hcLight"`). |
| `tokenColors` | `array` | Optional VS Code TextMate scope color rules. |

> **Mode inference:** `theme-dark.json` defaults to dark mode (`dark: true`) and `theme-light.json` defaults to light mode (`dark: false`). Setting `dark`, `type`, or `"base": "dark"` / `"base": "light"` explicitly overrides that default.

---

## Inheriting a Built-In Theme (`base`)

Set `"base"` to start from any built-in theme and override only the tokens you want to change:

| ID | Theme | Mode Support |
| :--- | :--- | :--- |
| `duckcat` (or `""`, alias `mayoi`) | Duckcat default | Light & Dark |
| `dark` | Default dark base | Dark |
| `light` | Default light base | Light |
| `one-dark-pro` (alias `one-light` for light) | One Dark Pro | Light & Dark |
| `claude` | Claude | Light & Dark |
| `qoder` | Qoder | Light & Dark |
| `grokbot` | Grok Bot | Light & Dark |
| `cursor` | Cursor | Light & Dark |
| `matrix` | The Matrix | Dark only |
| `purple-gold` (alias `purplegold`) | Purple Gold | Dark only |
| `pumpkin` | Jack-o'-Lantern | Dark only |
| `witchsbrew` | Witch's Brew | Dark only |
| `bloodmoon` | Blood Moon | Dark only |
| `gtavi` | GTA VI | Dark only |

---

## `colors` Reference

### Surfaces & Chrome

| Key | Role |
| :--- | :--- |
| `editor` | Main SQL editor and query result canvas background |
| `chrome` | Sidebar, toolbar, and window chrome background |
| `panel` | Floating panels, menus, and popovers background |
| `strip` | Tab bar / tab strip background |
| `border` | Primary hairlines, dividers, and control borders |
| `hover` | Hover highlight on list items, tabs, and icon buttons |
| `active` | Active/selected list item or tab background |
| `surface` | Elevated surface background (inputs, cards, pills) |
| `surfaceHover` | Hover state for elevated surfaces |
| `surfacePressed` | Pressed state for elevated surfaces |
| `scrollbar` | Scrollbar thumb color |
| `shadow` | Drop shadow and scroll edge shadow tint |

### Text & Accents

| Key | Role |
| :--- | :--- |
| `text` | Primary foreground text |
| `muted` | Secondary labels, metadata, and inactive tabs |
| `faint` | Tertiary hints, placeholders, and disabled text |
| `placeholder` | Optional input placeholder override (derived from `faint` by default) |
| `accent` | Focus rings, active indicators, and links |
| `accentDim` | Soft accent background/tint |
| `inverse` | High-contrast inverse surface (tooltips, badges) |
| `inverseText` | Text rendered on top of `inverse` |

### Buttons & Destructive Actions

| Key | Role |
| :--- | :--- |
| `fill` | Primary button fill (e.g., Run button) |
| `fillHover` | Primary button hover fill |
| `fillPressed` | Primary button pressed fill |
| `fillText` | Text/icon color inside primary buttons |
| `dangerFill` | Destructive action button fill |
| `dangerText` | Text/icon color inside destructive buttons |

### Editor & Status Bar

| Key | Role |
| :--- | :--- |
| `line` | Current editor line highlight |
| `selection` | Text and cell selection background |
| `gutter` | Line number foreground |
| `gutterNow` | Active line number foreground |
| `status` | Status bar / footer background |
| `statusFg` | Status bar / footer foreground |
| `match` | Search match highlight |
| `matchNow` | Active search match highlight |
| `matchRing` | Border ring around the active search match |
| `guide` | Indent guide lines |
| `guideNow` | Active indent guide line |
| `bracket` | Matching bracket border/highlight |
| `word` | Same-word highlight under cursor |

### Status & Diff / Diagnostic Indicators

| Key | Role |
| :--- | :--- |
| `modified` | Unsaved / modified / warning indicator |
| `danger` | Error and critical status indicator |
| `added` | Added / success indicator |
| `changed` | Changed indicator |
| `removed` | Deleted / removed indicator |

### Automatic Color Derivations

You do not need to define every key manually. When omitted, Duckcat automatically derives related tokens:

- **`fillHover` / `fillPressed`**: Derived from `fill` when `fill` is overridden.
- **`accentDim`**: Derived from `accent` at 55% alpha when `accent` is overridden.
- **`strip` / `panel` / `status`**: Inherited from `chrome` when `chrome` is overridden; `statusFg` falls back to `muted`.
- **`surfaceHover` / `surfacePressed`**: Auto-mixed from `surface` and `text` when `surface` is overridden.
- **Accessible status foregrounds**: Foreground variants for `modified`, `added`, `removed`, and `danger` are automatically contrast-adjusted toward white or black to meet WCAG AA (4.5:1) against `chrome`, `editor`, and `panel`.
- **Query result DataGrid**: Cell backgrounds, sticky header backgrounds, zebra row striping, selection highlights/borders, column resize handles, and scroll shadows are derived automatically from the active palette.

---

## `syntax` Reference

All 17 syntax token keys supported under `"syntax"`:

| Key | Usage |
| :--- | :--- |
| `plain` | Default unstyled identifiers and text |
| `keyword` | Language keywords (`SELECT`, `FROM`, `WHERE`, `JOIN`) |
| `type` | Data types (`INTEGER`, `VARCHAR`, `TIMESTAMP`) |
| `function` | Function calls and aggregates (`COUNT`, `read_json`) |
| `string` | String literals |
| `number` | Numeric literals |
| `comment` | Line and block comments |
| `operator` | Operators (`=`, `<>`, `+`, `::`) |
| `punctuation` | Delimiters, brackets, and commas |
| `constant` | Constants, booleans, and `NULL` |
| `builtin` | Built-in identifiers and pragmas |
| `tag` | Markup tags |
| `attribute` | Markup attributes and JSON keys |
| `variable` | Variables and parameters |
| `heading` | Section headings |
| `deleted` | Diff deleted lines |
| `inserted` | Diff inserted lines |

---

## VS Code Color Theme Compatibility

Duckcat can read VS Code `.json` / `.jsonc` theme properties directly inside `theme-dark.json` or `theme-light.json`, so you can adapt an existing VS Code theme with minimal edits:

- **`type`**: `"dark"`, `"light"`, or `"hcLight"`.
- **Dotted `colors` keys**:
  - Workbench & chrome: `editor.background`, `sideBar.background`, `editorGroupHeader.tabsBackground`, `panel.background`, `editorGroup.border`, `panel.border`, `sideBar.border`, `list.hoverBackground`, `list.activeSelectionBackground`, `list.inactiveSelectionBackground`, `foreground`, `editor.foreground`, `descriptionForeground`, `disabledForeground`, `input.placeholderForeground`, `focusBorder`, `textLink.foreground`, `button.background`, `button.foreground`, `input.background`, `dropdown.background`, `scrollbarSlider.background`, `editorWidget.background`, `editorWidget.foreground`, `statusBar.background`, `statusBar.foreground`, `widget.shadow`
  - Editor: `editor.lineHighlightBackground`, `editor.selectionBackground`, `editorLineNumber.foreground`, `editorLineNumber.activeForeground`, `editorWarning.foreground`, `errorForeground`, `editorError.foreground`, `editor.findMatchHighlightBackground`, `editor.findMatchBackground`, `editor.findMatchBorder`, `editorIndentGuide.background`, `editorIndentGuide.background1`, `editorIndentGuide.activeBackground`, `editorIndentGuide.activeBackground1`, `editorBracketMatch.border`, `editor.wordHighlightBackground`
  - Diff / git: `editorGutter.addedBackground`, `editorGutter.modifiedBackground`, `editorGutter.deletedBackground`, `gitDecoration.addedResourceForeground`, `gitDecoration.deletedResourceForeground`
  - ANSI: `terminal.ansiBlack` through `terminal.ansiBrightWhite`
- **`tokenColors`**: TextMate scope rules are mapped onto Duckcat's 17 `syntax` categories.

When both a native Duckcat key (for example `editor`) and a VS Code dotted key (for example `editor.background`) are present, Duckcat keys work alongside VS Code mappings so you can refine any token explicitly.

---

## Minimal Example (Dark-Only Override)

If you only want a custom dark palette and prefer Duckcat's default light theme when switching to Light mode, create `info.json` and `theme-dark.json` only:

**`~/.duckcat/themes/midnight-blue/info.json`**
```json
{
  "name": "Midnight Blue",
  "description": "Custom dark blue theme using default light fallback."
}
```

**`~/.duckcat/themes/midnight-blue/theme-dark.json`**
```jsonc
{
  "base": "dark",
  "colors": {
    "editor": "#0f172a",
    "chrome": "#0b1120",
    "panel": "#131c31",
    "border": "#1e293b",
    "text": "#e2e8f0",
    "muted": "#94a3b8",
    "accent": "#38bdf8",
    "fill": "#0284c7",
    "fillText": "#f8fafc"
  },
  "syntax": {
    "keyword": "#c084fc",
    "string": "#4ade80",
    "function": "#38bdf8",
    "number": "#fbbf24"
  }
}
```

Because `theme-light.json` is omitted, switching **Appearance** to **Light** automatically uses Duckcat's built-in light theme.

---

## Managing & Reloading Themes in the UI

1. Open **Settings** from the bottom-left sidebar button or press `⌘,`.
2. Under **Appearance**:
   - Click any theme swatch card to apply it immediately with a smooth transition.
   - Use **System | Light | Dark** to pick the appearance mode.
   - Click **Reload** to rescan `<homeDir>/themes/` from disk after editing files without restarting Duckcat.
   - Click **Folder** (or the `themes/` link in the Settings sidebar) to open the themes folder in your file manager.

---

## Configuration in `config.yaml`

Duckcat stores the active theme and appearance mode in `<homeDir>/config.yaml` (`~/.duckcat/config.yaml` in production, `./tmp/.duckcat/config.yaml` in dev mode):

```yaml
appearance:
  theme: custom:tokyo-night
  appearance: dark
```

- **`appearance.theme`**: Set to a built-in theme ID (such as `duckcat`, `one-dark-pro`, `claude`) or `custom:<folder>` for a custom folder theme. Specifying `<folder>` directly also resolves to `custom:<folder>` as long as it does not collide with a built-in ID.
- **`appearance.appearance`**: Accepts `system` (or empty `""`), `light`, or `dark`.

---

## Troubleshooting

- **Theme does not appear in Settings**: Make sure the directory contains an `info.json` file and does not start with `.`. Click **Reload** in Settings to rescan.
- **Warning message appears under the theme grid**: Check the message in Settings for JSON syntax errors or file permission issues in `info.json`, `theme-dark.json`, or `theme-light.json`.
- **Custom folder shares a name with a built-in theme**: Built-in IDs take precedence on short names; custom folder themes always use the `custom:<folder>` ID (for example `custom:claude`), so both remain selectable side by side.
