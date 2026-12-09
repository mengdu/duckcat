<p align="center">
  <img src="resources/icon.png" width="128" height="128" alt="Duckcat icon">
</p>
<h2 align="center">Duckcat</h2>
<p align="center">
  <a href="https://awesomemygo.dev/apps/duckcat">
    <img src="https://awesomemygo.dev/badge.svg" />
  </a>
</p>
<p align="center">A fast, native desktop SQL client for DuckDB.</p>

<p align="center">
Built in Go with <a href="https://github.com/egoist/mygo">MyGo</a> and <a href="https://github.com/duckdb/duckdb-go">duckdb-go</a>, Duckcat delivers a GPU-rendered native interface for writing SQL, exploring attached databases, and inspecting large query results across macOS, Windows, and Linux.
</p>

<p align="center">
  <img src="./preview-light.png" width="49%" alt="Duckcat light preview">
  <img src="./preview.png" width="49%" alt="Duckcat dark preview">
</p>

## Features

- **Native Desktop UI**: GPU-rendered interface for macOS, Windows, and Linux.
- **SQL Editor**: Work with multiple query tabs, SQL completion, saved queries, and query history.
- **Database Explorer**: Attach databases and browse schemas, tables, and columns.
- **Query Execution**: Run SQL and cancel long-running queries.
- **Result Inspection**: Explore results in a data grid or JSON view, search values, and inspect individual cells.
- **Data Export**: Export query results as CSV, XLSX, JSON, or NDJSON.
- **Column Renderers**: Display images, badges, and other formatted values directly in query results. See [Column Renderers](./docs/column-renderers.md).
- **Extension Management**: Install and load DuckDB extensions from the app.
- **Customizable Appearance**: Choose from 12 built-in themes, switch between light and dark modes, or load custom themes.
- **Auto-Updates**: Check for new releases from the application menu.

## Themes

- **12 Built-In Themes**: `Duckcat`, `The Matrix`, `Claude`, `Qoder`, `Grok Bot`, `Cursor`, `Purple Gold`, `Jack-o'-Lantern`, `Witch's Brew`, `Blood Moon`, `GTA VI`, and `One Dark Pro`.
- **Appearance Modes**: Follow `System`, or lock to `Light` or `Dark` in **Settings** (`⌘,`).
- **Custom Folder Themes**: Load custom themes from disk with JSONC support, built-in theme inheritance (`base`), live reload, and VS Code color theme compatibility. See [Custom Themes Documentation](./docs/themes.md).

## Auto-Updates

Built-in application updater accessible from the application menu (**Check for Updates…**) backed by GitHub Releases.

## Result Column Renderers

Use aliases such as `"User:image(32,32,16)"` or `"Status:badge"` to format result columns. See [Column Renderers](./docs/column-renderers.md) for supported types and a complete SQL example.

## Download

Pre-built binaries and installers for macOS (`arm64` / `amd64`), Windows (`amd64` / `arm64`), and Linux (`amd64` / `arm64`) are published on [GitHub Releases](https://github.com/mengdu/duckcat/releases).

### macOS Installation

Requires macOS 13 Ventura or later on Intel or Apple silicon.

Duckcat is currently not signed with an Apple Developer ID or notarized by Apple, so macOS may block it on first launch.

1. Download the `.dmg` for your Mac: `arm64` for Apple silicon or `amd64` for Intel.
2. Open the `.dmg` and drag **Duckcat.app** into **Applications**.
3. Open Duckcat from **Applications**. If macOS blocks it, dismiss the warning.
4. Open **System Settings → Privacy & Security**, scroll to **Security**, and click **Open Anyway** for Duckcat.
5. Authenticate if prompted, then click **Open** to confirm. You can open Duckcat normally afterward.

Only grant this exception to a copy downloaded from this project's [GitHub Releases](https://github.com/mengdu/duckcat/releases). See [Apple's instructions for opening blocked apps](https://support.apple.com/en-us/102445).

## Development

```bash
./dev.sh # dev
./build.sh # build
```

## Acknowledgments

- **[Mayoi](https://github.com/sorrycc/Mayoi)** — Duckcat's theme color palettes and theme system design reference and draw inspiration from Mayoi.
- **[DuckDB](https://duckdb.org/)** & **[duckdb-go](https://github.com/duckdb/duckdb-go)** — In-process analytical SQL database engine and Go driver.
- **[MyGo](https://github.com/egoist/mygo)** — Native desktop application framework and GPU-rendered UI toolkit for Go.
- **[Lucide](https://lucide.dev/)** — Clean and consistent SVG icon set.

## License

[MIT](LICENSE)
